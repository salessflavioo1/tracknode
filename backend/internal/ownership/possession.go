package ownership

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// change roda fn com a conta e o item travados, nessa ordem (decisão posse-dos-itens). Item que não existe é ErrItemNotFound.
func (s *Service) change(ctx context.Context, userID, productID string, fn func(ctx context.Context, it Item) error) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.accounts.Lock(ctx, userID); err != nil {
			return fmt.Errorf("travar conta: %w", err)
		}
		it, err := s.items.Lock(ctx, productID)
		if err != nil {
			return fmt.Errorf("travar item: %w", err)
		}
		return fn(ctx, it)
	})
}

// changeOwned é change para quem já é o dono; o item dos outros é ErrItemNotFound.
func (s *Service) changeOwned(ctx context.Context, userID, productID string, fn func(ctx context.Context, it Item, p Possession) error) error {
	productID, err := canonicalID(productID)
	if err != nil {
		return err
	}
	return s.change(ctx, userID, productID, func(ctx context.Context, it Item) error {
		p, err := s.repo.Find(ctx, productID)
		if errors.Is(err, ErrNotFound) || err == nil && p.UserID != userID {
			return ErrItemNotFound
		}
		if err != nil {
			return err
		}
		return fn(ctx, it, p)
	})
}

func canonicalID(id string) (string, error) {
	u, err := uuid.Parse(id)
	if err != nil {
		return "", ErrItemNotFound
	}
	return u.String(), nil
}

// Claim dá o item a quem tem o código secreto e gasta o código. Repetir depois de assumir devolve o item, sem conferir de
// novo: a resposta anterior pode ter se perdido no caminho.
func (s *Service) Claim(ctx context.Context, userID, productID, code string) (Owned, error) {
	id, err := canonicalID(productID)
	if err != nil {
		return Owned{}, err
	}
	err = s.change(ctx, userID, id, func(ctx context.Context, it Item) error {
		p, err := s.repo.Find(ctx, id)
		switch {
		case err == nil && p.UserID == userID:
			return nil
		case err == nil:
			return ErrOwned
		case !errors.Is(err, ErrNotFound):
			return err
		case it.Cancelled:
			return ErrCancelled
		}
		hash, err := s.repo.CodeHash(ctx, id)
		if errors.Is(err, ErrNotFound) {
			return ErrInvalidCode
		}
		if err != nil {
			return err
		}
		if subtle.ConstantTimeCompare([]byte(hash), []byte(HashCode(id, code))) != 1 {
			return ErrInvalidCode
		}
		if err := s.repo.Insert(ctx, id, userID, s.now()); err != nil {
			return err
		}
		if err := s.repo.DeleteCode(ctx, id); err != nil {
			return err
		}
		return s.timeline.Record(ctx, id, Claimed)
	})
	if err != nil {
		return Owned{}, err
	}
	return s.Mine(ctx, userID, id)
}

// Mine devolve um item do cliente; o que é de outra pessoa é ErrItemNotFound.
func (s *Service) Mine(ctx context.Context, userID, productID string) (Owned, error) {
	id, err := canonicalID(productID)
	if err != nil {
		return Owned{}, err
	}
	p, err := s.repo.Find(ctx, id)
	if errors.Is(err, ErrNotFound) || err == nil && p.UserID != userID {
		return Owned{}, ErrItemNotFound
	}
	if err != nil {
		return Owned{}, err
	}
	return s.describe(ctx, p)
}

func (s *Service) List(ctx context.Context, userID string) ([]Owned, error) {
	ps, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]Owned, len(ps))
	for i, p := range ps {
		if out[i], err = s.describe(ctx, p); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *Service) describe(ctx context.Context, p Possession) (Owned, error) {
	d, err := s.items.Details(ctx, p.ProductID)
	if err != nil {
		return Owned{}, fmt.Errorf("ler item: %w", err)
	}
	if p.TransferExpiresAt != nil && !s.now().Before(*p.TransferExpiresAt) {
		p.TransferExpiresAt = nil
	}
	return Owned{Details: d, Possession: p}, nil
}

// Release devolve o item à empresa: ele fica sem dono até ela emitir um código novo.
func (s *Service) Release(ctx context.Context, userID, productID string) error {
	return s.changeOwned(ctx, userID, productID, func(ctx context.Context, it Item, _ Possession) error {
		// O código também: só a emissão feita depois da devolução pode dar o item a alguém.
		if err := s.repo.DeleteCode(ctx, it.ID); err != nil {
			return err
		}
		return s.repo.Delete(ctx, it.ID)
	})
}

// ReleaseAll encerra a posse de todos os itens da conta, na transação do ctx. É da exclusão da conta, que já a travou:
// nenhum item entra nela agora. Os itens são travados antes, em ordem de id, para não cruzar com quem aceita um convite.
func (s *Service) ReleaseAll(ctx context.Context, userID string) error {
	owned, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return err
	}
	slices.SortFunc(owned, func(a, b Possession) int { return strings.Compare(a.ProductID, b.ProductID) })
	for _, p := range owned {
		if _, err := s.items.Lock(ctx, p.ProductID); err != nil {
			return fmt.Errorf("travar item: %w", err)
		}
		if err := s.repo.DeleteCode(ctx, p.ProductID); err != nil {
			return err
		}
	}
	return s.repo.DeleteByUser(ctx, userID)
}

// SetNotice publica o aviso de perda ou roubo e cancela o convite em aberto: item com aviso não muda de dono.
func (s *Service) SetNotice(ctx context.Context, userID, productID string, n Notice) error {
	if !n.valid() {
		return fmt.Errorf("%w: aviso deve ser LOST ou STOLEN", ErrInvalid)
	}
	return s.changeOwned(ctx, userID, productID, func(ctx context.Context, it Item, p Possession) error {
		if p.Notice == n {
			return nil // repetir não muda a data do aviso
		}
		if err := s.repo.DeleteTransfer(ctx, it.ID); err != nil {
			return err
		}
		now := s.now()
		return s.repo.SetNotice(ctx, it.ID, n, &now)
	})
}

func (s *Service) ClearNotice(ctx context.Context, userID, productID string) error {
	return s.changeOwned(ctx, userID, productID, func(ctx context.Context, it Item, _ Possession) error {
		return s.repo.SetNotice(ctx, it.ID, "", nil)
	})
}

// Invite é o convite recém-criado. O código aparece só aqui: o banco guarda o hash.
type Invite struct {
	Code      string
	ExpiresAt time.Time
}

// StartTransfer cria o convite de transferência; o anterior deixa de valer. O item continua do dono até alguém aceitar.
func (s *Service) StartTransfer(ctx context.Context, userID, productID string) (Invite, error) {
	code, err := newCode()
	if err != nil {
		return Invite{}, err
	}
	inv := Invite{Code: code, ExpiresAt: s.now().Add(TransferTTL)}
	err = s.changeOwned(ctx, userID, productID, func(ctx context.Context, it Item, p Possession) error {
		if it.Cancelled {
			return ErrCancelled
		}
		if p.Notice != "" {
			return ErrNotice
		}
		return s.repo.SaveTransfer(ctx, Transfer{ProductID: it.ID, CodeHash: hashInvite(code), ExpiresAt: inv.ExpiresAt})
	})
	if err != nil {
		return Invite{}, err
	}
	return inv, nil
}

func (s *Service) CancelTransfer(ctx context.Context, userID, productID string) error {
	return s.changeOwned(ctx, userID, productID, func(ctx context.Context, it Item, _ Possession) error {
		return s.repo.DeleteTransfer(ctx, it.ID)
	})
}

// PreviewTransfer mostra o item de um convite antes de a pessoa aceitar.
func (s *Service) PreviewTransfer(ctx context.Context, userID, code string) (Details, error) {
	t, err := s.findInvite(ctx, code)
	if err != nil {
		return Details{}, err
	}
	if p, err := s.repo.Find(ctx, t.ProductID); err == nil && p.UserID == userID {
		return Details{}, ErrOwnTransfer
	} else if err != nil && !errors.Is(err, ErrNotFound) {
		return Details{}, err
	}
	d, err := s.items.Details(ctx, t.ProductID)
	if err != nil {
		return Details{}, fmt.Errorf("ler item: %w", err)
	}
	return d, nil
}

// AcceptTransfer passa o item para quem tem o convite e o gasta.
func (s *Service) AcceptTransfer(ctx context.Context, userID, code string) (Owned, error) {
	t, err := s.findInvite(ctx, code) // diz qual item travar; é relido depois da trava
	if err != nil {
		return Owned{}, err
	}
	err = s.change(ctx, userID, t.ProductID, func(ctx context.Context, it Item) error {
		if t, err := s.findInvite(ctx, code); err != nil {
			return err
		} else if t.ProductID != it.ID {
			return ErrInvalidCode
		}
		p, err := s.repo.Find(ctx, it.ID)
		if errors.Is(err, ErrNotFound) {
			return ErrInvalidCode
		}
		if err != nil {
			return err
		}
		switch {
		case p.UserID == userID:
			return ErrOwnTransfer
		case it.Cancelled:
			return ErrCancelled
		}
		moved, err := s.repo.Move(ctx, it.ID, userID, s.now())
		if err != nil {
			return err
		}
		if !moved { // o dono apagou a conta neste instante
			return ErrInvalidCode
		}
		if err := s.repo.DeleteTransfer(ctx, it.ID); err != nil {
			return err
		}
		return s.timeline.Record(ctx, it.ID, Transferred)
	})
	if err != nil {
		return Owned{}, err
	}
	return s.Mine(ctx, userID, t.ProductID)
}

func (s *Service) findInvite(ctx context.Context, code string) (Transfer, error) {
	t, err := s.repo.FindTransfer(ctx, hashInvite(code))
	if errors.Is(err, ErrNotFound) || err == nil && !s.now().Before(t.ExpiresAt) {
		return Transfer{}, ErrInvalidCode
	}
	return t, err
}

func hashInvite(code string) string { return hashOf("transfer:" + cleanCode(code)) }

// Public diz se o item tem dono e qual o aviso, para a página pública. Nunca diz quem é: UserID sai vazio.
func (s *Service) Public(ctx context.Context, productID string) (*Possession, error) {
	p, err := s.repo.Find(ctx, productID)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &Possession{ProductID: p.ProductID, Since: p.Since, Notice: p.Notice, NoticeAt: p.NoticeAt}, nil
}

// ForCompany é Public para a equipe: item de outra empresa é ErrItemNotFound.
func (s *Service) ForCompany(ctx context.Context, companyID, productID string) (*Possession, error) {
	id, err := canonicalID(productID)
	if err != nil {
		return nil, err
	}
	if _, err := s.items.Find(ctx, companyID, id); err != nil {
		return nil, fmt.Errorf("buscar item: %w", err)
	}
	return s.Public(ctx, id)
}
