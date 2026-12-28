package ownership

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Repository é a porta de persistência consumida pelo service.
type Repository interface {
	// Save grava o hash do código do item, trocando o anterior.
	Save(ctx context.Context, productID, codeHash string, at time.Time) error
	// CodeHash, Find e FindTransfer devolvem ErrNotFound se não há o registro.
	CodeHash(ctx context.Context, productID string) (string, error)
	DeleteCode(ctx context.Context, productID string) error

	Find(ctx context.Context, productID string) (Possession, error)
	// ListByUser devolve do mais recente para o mais antigo.
	ListByUser(ctx context.Context, userID string) ([]Possession, error)
	Insert(ctx context.Context, productID, userID string, at time.Time) error
	// Move troca o dono e apaga o aviso; false se o item já não tem dono.
	Move(ctx context.Context, productID, userID string, at time.Time) (bool, error)
	SetNotice(ctx context.Context, productID string, n Notice, at *time.Time) error
	// Delete e DeleteByUser levam junto os convites em aberto.
	Delete(ctx context.Context, productID string) error
	DeleteByUser(ctx context.Context, userID string) error

	// SaveTransfer troca o convite em aberto do item, se houver.
	SaveTransfer(ctx context.Context, t Transfer) error
	FindTransfer(ctx context.Context, codeHash string) (Transfer, error)
	DeleteTransfer(ctx context.Context, productID string) error
}

type TxRunner interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Items é a porta para o módulo de produtos. Devolve ErrItemNotFound se o item não existe ou é de outra empresa.
type Items interface {
	Find(ctx context.Context, companyID, id string) (Item, error)
	// Lock trava o item de qualquer empresa até o fim da transação do ctx.
	Lock(ctx context.Context, id string) (Item, error)
	Details(ctx context.Context, id string) (Details, error)
}

// Accounts é a porta para o módulo de contas: trava a conta do cliente até o fim da transação; ErrAccount se ela já não
// serve. Toda mudança de posse trava a conta de quem pede e depois o item, sempre nessa ordem.
type Accounts interface {
	Lock(ctx context.Context, userID string) error
}

// Timeline é a porta para o módulo de eventos: registra a mudança de dono, sem dizer de quem, na transação do ctx.
type Timeline interface {
	Record(ctx context.Context, productID string, c Change) error
}

type Service struct {
	repo     Repository
	tx       TxRunner
	items    Items
	accounts Accounts
	timeline Timeline
	now      func() time.Time
}

func NewService(repo Repository, tx TxRunner, items Items, accounts Accounts, timeline Timeline) *Service {
	return &Service{repo: repo, tx: tx, items: items, accounts: accounts, timeline: timeline, now: func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }}
}

// Reissue emite códigos novos para itens da empresa, na ordem pedida: todos, ou nenhum. Os anteriores deixam de valer.
// Item com dono é recusado: um código novo o tomaria de quem o tem.
func (s *Service) Reissue(ctx context.Context, companyID string, ids []string) ([]Issued, error) {
	if len(ids) == 0 || len(ids) > MaxCodes {
		return nil, fmt.Errorf("%w: informe de 1 a %d itens", ErrInvalid, MaxCodes)
	}
	seen := make(map[string]bool, len(ids))
	canonical := make([]string, len(ids))
	for i, id := range ids {
		u, err := uuid.Parse(id)
		if err != nil {
			return nil, fmt.Errorf("%w: item deve ser um UUID", ErrInvalid)
		}
		canonical[i] = u.String()
		if seen[canonical[i]] {
			return nil, fmt.Errorf("%w: item repetido", ErrInvalid)
		}
		seen[canonical[i]] = true
	}
	var out []Issued
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		items := make([]Item, len(canonical))
		for i, id := range canonical {
			it, err := s.items.Find(ctx, companyID, id)
			if err != nil {
				return fmt.Errorf("buscar item: %w", err)
			}
			if it.Cancelled {
				return fmt.Errorf("%w: %s", ErrCancelled, it.SKU)
			}
			items[i] = it
		}
		// Trava em ordem fixa de id e só então confere o dono: um cliente pode estar assumindo o item agora.
		for _, id := range slices.Sorted(slices.Values(canonical)) {
			it, err := s.items.Lock(ctx, id)
			if err != nil {
				return fmt.Errorf("travar item: %w", err)
			}
			if _, err := s.repo.Find(ctx, id); err == nil {
				return fmt.Errorf("%w: %s", ErrOwned, it.SKU)
			} else if !errors.Is(err, ErrNotFound) {
				return fmt.Errorf("conferir dono: %w", err)
			}
		}
		var err error
		out, err = s.Issue(ctx, items)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Issue emite um código para cada item, na transação do ctx. Quem chama já conferiu a empresa.
func (s *Service) Issue(ctx context.Context, items []Item) ([]Issued, error) {
	out := make([]Issued, len(items))
	for i, it := range items {
		code, err := newCode()
		if err != nil {
			return nil, err
		}
		out[i] = Issued{Item: it, Code: code}
	}
	// Grava em ordem fixa de id: dois pedidos com os mesmos itens esperam um pelo outro em vez de se travarem.
	byID := slices.Clone(out)
	slices.SortFunc(byID, func(a, b Issued) int { return strings.Compare(a.Item.ID, b.Item.ID) })
	now := s.now()
	for _, is := range byID {
		if err := s.repo.Save(ctx, is.Item.ID, HashCode(is.Item.ID, is.Code), now); err != nil {
			return nil, fmt.Errorf("gravar código do item %s: %w", is.Item.SKU, err)
		}
	}
	return out, nil
}

// 32 símbolos, sem os que se confundem no papel (0 e O, 1 e I): 12 deles dão 60 bits.
const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func newCode() (string, error) {
	var raw [12]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("sortear código: %w", err)
	}
	for i, b := range raw {
		raw[i] = alphabet[b&31] // 256 é múltiplo de 32: todo símbolo tem a mesma chance
	}
	return string(raw[:4]) + "-" + string(raw[4:8]) + "-" + string(raw[8:]), nil
}

// HashCode é o que o banco guarda. O id do item entra no hash, então quem lesse o banco teria de atacar um item por
// vez. Hífens, espaços e caixa não importam, porque a pessoa digita o código do cartão.
func HashCode(productID, code string) string {
	return hashOf(productID + ":" + cleanCode(code))
}

func cleanCode(code string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code))
}

func hashOf(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
