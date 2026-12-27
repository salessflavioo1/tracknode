package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Repository é a porta de persistência consumida pelo service. Toda busca é de uma empresa: o que é de outra não
// é encontrado. Os métodos ForUpdate travam a linha até o fim da transação.
type Repository interface {
	InsertCollection(ctx context.Context, c Collection) error // ErrCollectionConflict se o nome existe
	UpdateCollection(ctx context.Context, c Collection) error
	FindCollection(ctx context.Context, companyID, id string) (Collection, error)
	FindCollectionForUpdate(ctx context.Context, companyID, id string) (Collection, error)
	ListCollections(ctx context.Context, companyID string) ([]Collection, error)
	// CollectionHasItems diz se algum modelo da coleção já gerou itens.
	CollectionHasItems(ctx context.Context, collectionID string) (bool, error)

	InsertModel(ctx context.Context, m Model) error // ErrCodeConflict se o código existe
	UpdateModel(ctx context.Context, m Model) error
	SetModelPhoto(ctx context.Context, m Model) error // grava só PhotoID e UpdatedAt
	FindModel(ctx context.Context, companyID, id string) (Model, error)
	FindModelForUpdate(ctx context.Context, companyID, id string) (Model, error)
	// ListModels com collectionID vazio devolve os de todas as coleções.
	ListModels(ctx context.Context, companyID, collectionID string) ([]Model, error)

	InsertBatch(ctx context.Context, b Batch) error // ErrDuplicateBatch se o id existe
	FindBatch(ctx context.Context, id string) (Batch, bool, error)
}

type TxRunner interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Items é a porta para os itens. Create grava cada item com o evento Criado, a prova local e o código secreto, na transação do ctx, e
// devolve ErrItemCodeConflict se um código já existe. BySerial relê os itens de uma geração.
type Items interface {
	Create(ctx context.Context, items []NewItem) ([]Item, error)
	BySerial(ctx context.Context, companyID, modelID string, first, last int) ([]Item, error)
}

type Service struct {
	repo   Repository
	tx     TxRunner
	items  Items
	now    func() time.Time
	photos Photos // nil = sem armazenamento
	// Uma imagem por vez: aberta, ela ocupa dezenas de MB, e o processo também atende a página pública.
	photoSlot chan struct{}
}

func NewService(repo Repository, tx TxRunner, items Items) *Service {
	return &Service{repo: repo, tx: tx, items: items, now: func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }}
}

func (s *Service) CreateCollection(ctx context.Context, in CollectionInput) (Collection, error) {
	now := s.now()
	c := Collection{ID: uuid.NewString(), CompanyID: in.CompanyID, Name: strings.TrimSpace(in.Name), Description: strings.TrimSpace(in.Description), CreatedAt: now, UpdatedAt: now}
	if err := validateCollection(c); err != nil {
		return Collection{}, err
	}
	if err := s.repo.InsertCollection(ctx, c); err != nil {
		return Collection{}, fmt.Errorf("cadastrar coleção: %w", err)
	}
	return c, nil
}

func (s *Service) Collection(ctx context.Context, companyID, id string) (Collection, error) {
	c, err := s.repo.FindCollection(ctx, companyID, id)
	if err != nil {
		return Collection{}, fmt.Errorf("buscar coleção: %w", err)
	}
	return c, nil
}

func (s *Service) Collections(ctx context.Context, companyID string) ([]Collection, error) {
	cs, err := s.repo.ListCollections(ctx, companyID)
	if err != nil {
		return nil, fmt.Errorf("listar coleções: %w", err)
	}
	return cs, nil
}

// UpdateCollection muda a coleção. O nome entra na prova dos itens: com itens gerados, ErrLocked.
func (s *Service) UpdateCollection(ctx context.Context, companyID, id string, p CollectionPatch) (Collection, error) {
	var out Collection
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := s.repo.FindCollectionForUpdate(ctx, companyID, id)
		if err != nil {
			return fmt.Errorf("buscar coleção: %w", err)
		}
		before := c.Name
		set(&c.Name, p.Name)
		set(&c.Description, p.Description)
		if p.Archived != nil {
			c.Archived = *p.Archived
		}
		if err := validateCollection(c); err != nil {
			return err
		}
		if c.Name != before {
			has, err := s.repo.CollectionHasItems(ctx, id)
			if err != nil {
				return fmt.Errorf("conferir itens da coleção: %w", err)
			}
			if has {
				return ErrLocked
			}
		}
		c.UpdatedAt = s.now()
		if err := s.repo.UpdateCollection(ctx, c); err != nil {
			return fmt.Errorf("atualizar coleção: %w", err)
		}
		out = c
		return nil
	})
	if err != nil {
		return Collection{}, err
	}
	return out, nil
}

func (s *Service) CreateModel(ctx context.Context, in ModelInput) (Model, error) {
	now := s.now()
	m := Model{
		ID: uuid.NewString(), CompanyID: in.CompanyID, CollectionID: in.CollectionID, Name: strings.TrimSpace(in.Name), Code: strings.TrimSpace(in.Code),
		Origin: strings.TrimSpace(in.Origin), Description: strings.TrimSpace(in.Description), EditionSize: in.EditionSize,
		Attributes: trimAttributes(in.Attributes), CreatedAt: now, UpdatedAt: now,
	}
	if err := validateModel(m); err != nil {
		return Model{}, err
	}
	c, err := s.repo.FindCollection(ctx, in.CompanyID, in.CollectionID)
	if err != nil {
		return Model{}, fmt.Errorf("buscar coleção do modelo: %w", err)
	}
	if c.Archived {
		return Model{}, ErrArchived
	}
	if err := s.repo.InsertModel(ctx, m); err != nil {
		return Model{}, fmt.Errorf("cadastrar modelo: %w", err)
	}
	return m, nil
}

func (s *Service) Model(ctx context.Context, companyID, id string) (Model, error) {
	m, err := s.repo.FindModel(ctx, companyID, id)
	if err != nil {
		return Model{}, fmt.Errorf("buscar modelo: %w", err)
	}
	return m, nil
}

func (s *Service) Models(ctx context.Context, companyID, collectionID string) ([]Model, error) {
	ms, err := s.repo.ListModels(ctx, companyID, collectionID)
	if err != nil {
		return nil, fmt.Errorf("listar modelos: %w", err)
	}
	return ms, nil
}

// UpdateModel muda o modelo enquanto ele não tem itens. Todo campo entra na prova: com itens gerados, ErrLocked.
func (s *Service) UpdateModel(ctx context.Context, companyID, id string, p ModelPatch) (Model, error) {
	var out Model
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		m, err := s.repo.FindModelForUpdate(ctx, companyID, id)
		if err != nil {
			return fmt.Errorf("buscar modelo: %w", err)
		}
		if m.Generated > 0 {
			return ErrLocked
		}
		set(&m.Name, p.Name)
		set(&m.Code, p.Code)
		set(&m.Origin, p.Origin)
		set(&m.Description, p.Description)
		if p.EditionSize != nil {
			m.EditionSize = *p.EditionSize
		}
		if p.Attributes != nil {
			m.Attributes = trimAttributes(*p.Attributes)
		}
		if err := validateModel(m); err != nil {
			return err
		}
		m.UpdatedAt = s.now()
		if err := s.repo.UpdateModel(ctx, m); err != nil {
			return fmt.Errorf("atualizar modelo: %w", err)
		}
		out = m
		return nil
	})
	if err != nil {
		return Model{}, err
	}
	return out, nil
}

// Generate cria os próximos itens numerados do modelo, cada um com o evento Criado e a prova: todos, ou nenhum.
// Repetir o clientBatchId com o mesmo pedido devolve os itens já gerados; com outro pedido, ErrBatchConflict.
func (s *Service) Generate(ctx context.Context, in GenerateInput) (Generated, error) {
	if in.Quantity < 1 || in.Quantity > MaxBatch {
		return Generated{}, fmt.Errorf("%w: quantidade deve ficar entre 1 e %d", ErrInvalid, MaxBatch)
	}
	bid, err := uuid.Parse(in.ClientBatchID)
	if err != nil {
		return Generated{}, fmt.Errorf("%w: clientBatchId deve ser um UUID", ErrInvalid)
	}
	in.ClientBatchID = bid.String() // forma canônica: os bancos divergem sobre maiúsculas
	in.Attributes = trimAttributes(in.Attributes)
	own, err := EncodeAttributes(in.Attributes)
	if err != nil {
		return Generated{}, err
	}

	var out Generated
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		m, err := s.repo.FindModel(ctx, in.CompanyID, in.ModelID)
		if err != nil {
			return fmt.Errorf("buscar modelo: %w", err)
		}
		// Trava sempre na ordem coleção, depois modelo: UpdateCollection trava a coleção antes de olhar os modelos,
		// então o nome não muda enquanto os itens nascem com ele.
		c, err := s.repo.FindCollectionForUpdate(ctx, in.CompanyID, m.CollectionID)
		if err != nil {
			return fmt.Errorf("travar coleção: %w", err)
		}
		if m, err = s.repo.FindModelForUpdate(ctx, in.CompanyID, in.ModelID); err != nil {
			return fmt.Errorf("travar modelo: %w", err)
		}
		// Só agora, com o modelo travado: um pedido repetido que corria junto já confirmou e aparece aqui.
		b, found, err := s.repo.FindBatch(ctx, in.ClientBatchID)
		if err != nil {
			return fmt.Errorf("conferir clientBatchId: %w", err)
		}
		if found {
			if b.CompanyID != in.CompanyID || b.ModelID != in.ModelID || b.Quantity != in.Quantity || b.Attributes != own {
				return ErrBatchConflict
			}
			items, err := s.items.BySerial(ctx, b.CompanyID, b.ModelID, b.FirstSerial, b.FirstSerial+b.Quantity-1)
			if err != nil {
				return fmt.Errorf("reler itens da geração: %w", err)
			}
			out = Generated{Batch: b, Items: items}
			return nil
		}
		if c.Archived {
			return ErrArchived
		}
		limit := MaxEdition
		if m.EditionSize > 0 {
			limit = m.EditionSize
		}
		if m.Generated+in.Quantity > limit {
			return fmt.Errorf("%w: restam %d", ErrEditionExceeded, limit-m.Generated)
		}
		all := append(append([]Attribute{}, m.Attributes...), in.Attributes...)
		if err := validateAttributes(all); err != nil {
			return err
		}
		attrs, err := EncodeAttributes(all)
		if err != nil {
			return err
		}
		b = Batch{ID: in.ClientBatchID, CompanyID: in.CompanyID, ModelID: m.ID, FirstSerial: m.Generated + 1, Quantity: in.Quantity, Attributes: own, CreatedAt: s.now()}
		if err := s.repo.InsertBatch(ctx, b); err != nil {
			return fmt.Errorf("gravar geração: %w", err)
		}
		news := make([]NewItem, in.Quantity)
		for i := range news {
			serial := b.FirstSerial + i
			news[i] = NewItem{
				CompanyID: in.CompanyID, Name: m.Name, SKU: ItemCode(m.Code, serial), Origin: m.Origin, Description: m.Description,
				ModelID: m.ID, ModelCode: m.Code, Collection: c.Name, Serial: serial, EditionSize: m.EditionSize, Attributes: attrs,
			}
		}
		items, err := s.items.Create(ctx, news)
		if err != nil {
			return fmt.Errorf("gerar itens: %w", err)
		}
		m.Generated += in.Quantity
		m.UpdatedAt = b.CreatedAt
		if err := s.repo.UpdateModel(ctx, m); err != nil {
			return fmt.Errorf("atualizar contagem do modelo: %w", err)
		}
		out = Generated{Batch: b, Items: items}
		return nil
	})
	if errors.Is(err, ErrDuplicateBatch) {
		return Generated{}, ErrBatchConflict // o mesmo id correu junto em outro modelo ou empresa
	}
	if err != nil {
		return Generated{}, err
	}
	return out, nil
}

// ItemCode monta o código do item: código do modelo e número com pelo menos 4 casas (JAQX-0007).
func ItemCode(modelCode string, serial int) string { return fmt.Sprintf("%s-%04d", modelCode, serial) }

// EncodeAttributes devolve o JSON gravado no item e coberto pela prova. A ordem é a do cadastro.
func EncodeAttributes(as []Attribute) (string, error) {
	if as == nil {
		as = []Attribute{}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(as); err != nil {
		return "", fmt.Errorf("serializar atributos: %w", err)
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

func set(dst, v *string) {
	if v != nil {
		*dst = strings.TrimSpace(*v)
	}
}

func trimAttributes(as []Attribute) []Attribute {
	out := make([]Attribute, len(as))
	for i, a := range as {
		out[i] = Attribute{Name: strings.TrimSpace(a.Name), Value: strings.TrimSpace(a.Value)}
	}
	return out
}

func validateCollection(c Collection) error {
	switch {
	case c.CompanyID == "":
		return fmt.Errorf("%w: empresa é obrigatória", ErrInvalid)
	case c.Name == "" || len(c.Name) > 200:
		return fmt.Errorf("%w: nome da coleção é obrigatório (máx. 200)", ErrInvalid)
	case len(c.Description) > 2000:
		return fmt.Errorf("%w: descrição longa demais (máx. 2000)", ErrInvalid)
	}
	return nil
}

// O código vai em etiqueta, URL de busca e planilha: só letras sem acento, números, ponto, hífen e sublinhado.
var codePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,49}$`)

func validateModel(m Model) error {
	switch {
	case m.CompanyID == "":
		return fmt.Errorf("%w: empresa é obrigatória", ErrInvalid)
	case m.Name == "" || len(m.Name) > 200:
		return fmt.Errorf("%w: nome do modelo é obrigatório (máx. 200)", ErrInvalid)
	case !codePattern.MatchString(m.Code):
		return fmt.Errorf("%w: código do modelo aceita letras sem acento, números, ponto, hífen e sublinhado (máx. 50)", ErrInvalid)
	case len(m.Origin) > 200 || len(m.Description) > 2000:
		return fmt.Errorf("%w: origem (máx. 200) ou descrição (máx. 2000) longa demais", ErrInvalid)
	case m.EditionSize < 0 || m.EditionSize > MaxEdition:
		return fmt.Errorf("%w: tiragem deve ficar entre 0 (sem limite) e %d", ErrInvalid, MaxEdition)
	}
	return validateAttributes(m.Attributes)
}

func validateAttributes(as []Attribute) error {
	if len(as) > MaxAttributes {
		return fmt.Errorf("%w: no máximo %d atributos", ErrInvalid, MaxAttributes)
	}
	seen := map[string]bool{}
	for _, a := range as {
		if a.Name == "" || len(a.Name) > 40 || a.Value == "" || len(a.Value) > 100 {
			return fmt.Errorf("%w: atributo precisa de nome (máx. 40) e valor (máx. 100)", ErrInvalid)
		}
		k := strings.ToLower(a.Name)
		if seen[k] {
			return fmt.Errorf("%w: atributo %q repetido", ErrInvalid, a.Name)
		}
		seen[k] = true
	}
	return nil
}
