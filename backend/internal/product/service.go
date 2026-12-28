package product

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Repository é a porta de persistência consumida pelo service.
type Repository interface {
	// Insert devolve ErrSKUConflict quando o SKU já existe.
	Insert(ctx context.Context, p Product) error
	// FindByID não filtra por empresa: é da verificação pública. A equipe usa FindInCompany.
	FindByID(ctx context.Context, id string) (Product, error)
	// FindByIDForUpdate também não filtra por empresa, e trava o produto até o fim da transação.
	FindByIDForUpdate(ctx context.Context, id string) (Product, error)
	// FindInCompany devolve ErrNotFound também quando o produto é de outra empresa.
	FindInCompany(ctx context.Context, companyID, id string) (Product, error)
	FindBySKU(ctx context.Context, companyID, sku string) (Product, error)
	// ListBySerial devolve os itens do modelo com número entre first e last, em ordem.
	ListBySerial(ctx context.Context, companyID, modelID string, first, last int) ([]Product, error)
	// List devolve uma página, os mais recentes primeiro.
	List(ctx context.Context, companyID string, f Filter, p Page) ([]Product, error)
	// CountByStatus conta os produtos do filtro por status.
	CountByStatus(ctx context.Context, companyID string, f Filter) (map[Status]int, error)
	// UpdateStatus devolve ErrNotFound se o produto não existe na empresa.
	UpdateStatus(ctx context.Context, companyID, id string, s Status, at time.Time) error
}

// Timeline é a porta para o módulo de eventos: o registro mais recente de cada produto (os sem evento ficam fora).
type Timeline interface {
	LastByProducts(ctx context.Context, ids []string) (map[string]LastEvent, error)
}

type Service struct {
	repo     Repository
	timeline Timeline
	now      func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }}
}

// WithTimeline liga a linha do tempo depois da construção, porque o módulo de eventos depende deste.
func (s *Service) WithTimeline(t Timeline) { s.timeline = t }

// LastEvents devolve o registro mais recente de cada produto da lista.
func (s *Service) LastEvents(ctx context.Context, ps []Product) (map[string]LastEvent, error) {
	if s.timeline == nil || len(ps) == 0 {
		return map[string]LastEvent{}, nil
	}
	ids := make([]string, len(ps))
	for i, p := range ps {
		ids[i] = p.ID
	}
	last, err := s.timeline.LastByProducts(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("buscar últimos registros: %w", err)
	}
	return last, nil
}

func (s *Service) Create(ctx context.Context, in CreateInput) (Product, error) {
	name, sku := strings.TrimSpace(in.Name), strings.TrimSpace(in.SKU)
	switch {
	case in.CompanyID == "":
		return Product{}, fmt.Errorf("%w: empresa é obrigatória", ErrInvalid)
	case name == "" || sku == "":
		return Product{}, fmt.Errorf("%w: nome e SKU são obrigatórios", ErrInvalid)
	case len(name) > 200 || len(sku) > 64:
		return Product{}, fmt.Errorf("%w: nome (máx. 200) ou SKU (máx. 64) longo demais", ErrInvalid)
	}
	now := s.now()
	p := Product{
		ID: uuid.NewString(), CompanyID: in.CompanyID, Name: name, SKU: sku,
		Origin: strings.TrimSpace(in.Origin), LotCode: strings.TrimSpace(in.LotCode), Description: strings.TrimSpace(in.Description),
		CurrentStatus: StatusCreated, CreatedAt: now, UpdatedAt: now,
	}
	if len(p.Origin) > 200 || len(p.LotCode) > 64 {
		return Product{}, fmt.Errorf("%w: origem (máx. 200) ou lote (máx. 64) longo demais", ErrInvalid)
	}
	if err := s.repo.Insert(ctx, p); err != nil {
		return Product{}, fmt.Errorf("cadastrar produto: %w", err)
	}
	return p, nil
}

// CreateItems grava itens numerados na ordem recebida. Roda na transação do chamador (a geração é tudo ou nada).
// CreatedAt cresce 1 µs por item, então a listagem por data sai também na ordem dos números.
func (s *Service) CreateItems(ctx context.Context, in []ItemInput) ([]Product, error) {
	now := s.now()
	out := make([]Product, len(in))
	for i, it := range in {
		if it.CompanyID == "" || it.ModelID == "" || it.Serial < 1 || it.Name == "" || it.SKU == "" {
			return nil, fmt.Errorf("%w: item numerado incompleto", ErrInvalid)
		}
		at := now.Add(time.Duration(i) * time.Microsecond)
		out[i] = Product{
			ID: uuid.NewString(), CompanyID: it.CompanyID, Name: it.Name, SKU: it.SKU, Origin: it.Origin, Description: it.Description,
			CurrentStatus: StatusCreated, CreatedAt: at, UpdatedAt: at, Numbered: it.Numbered,
		}
		if err := s.repo.Insert(ctx, out[i]); err != nil {
			return nil, fmt.Errorf("gravar item %s: %w", it.SKU, err)
		}
	}
	return out, nil
}

// ItemsBySerial devolve os itens de um modelo com número entre first e last.
func (s *Service) ItemsBySerial(ctx context.Context, companyID, modelID string, first, last int) ([]Product, error) {
	ps, err := s.repo.ListBySerial(ctx, companyID, modelID, first, last)
	if err != nil {
		return nil, fmt.Errorf("listar itens do modelo: %w", err)
	}
	return ps, nil
}

// Get devolve o produto da empresa; o de outra empresa é ErrNotFound, sem dizer que existe.
func (s *Service) Get(ctx context.Context, companyID, id string) (Product, error) {
	p, err := s.repo.FindInCompany(ctx, companyID, id)
	if err != nil {
		return Product{}, fmt.Errorf("buscar produto: %w", err)
	}
	return p, nil
}

// Lock trava o produto de qualquer empresa até o fim da transação do ctx. É da posse: o cliente não pertence a
// empresa nenhuma, e as mudanças de dono e as etapas do mesmo item ficam em fila.
func (s *Service) Lock(ctx context.Context, id string) (Product, error) {
	p, err := s.repo.FindByIDForUpdate(ctx, id)
	if err != nil {
		return Product{}, fmt.Errorf("travar produto: %w", err)
	}
	return p, nil
}

// GetPublic devolve o produto de qualquer empresa. Só a verificação pública e a posse usam.
func (s *Service) GetPublic(ctx context.Context, id string) (Product, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Product{}, fmt.Errorf("buscar produto: %w", err)
	}
	return p, nil
}

func (s *Service) FindBySKU(ctx context.Context, companyID, sku string) (Product, error) {
	p, err := s.repo.FindBySKU(ctx, companyID, strings.TrimSpace(sku))
	if err != nil {
		return Product{}, fmt.Errorf("buscar produto por SKU: %w", err)
	}
	return p, nil
}

// Limites de página da listagem.
const (
	DefaultPageLimit = 100
	MaxPageLimit     = 500
)

// List devolve uma página de produtos (mais recentes primeiro) e o cursor da próxima (nil se esta foi a última).
func (s *Service) List(ctx context.Context, companyID string, f Filter, p Page) ([]Product, *Cursor, error) {
	if p.Limit <= 0 {
		p.Limit = DefaultPageLimit
	}
	p.Limit = min(p.Limit, MaxPageLimit)
	want := p.Limit
	p.Limit++ // um a mais diz se há próxima página
	f, err := normalize(f)
	if err != nil {
		return nil, nil, err
	}
	ps, err := s.repo.List(ctx, companyID, f, p)
	if err != nil {
		return nil, nil, fmt.Errorf("listar produtos: %w", err)
	}
	var next *Cursor
	if len(ps) > want {
		ps = ps[:want]
		last := ps[want-1]
		next = &Cursor{At: last.CreatedAt, ID: last.ID}
	}
	return ps, next, nil
}

func normalize(f Filter) (Filter, error) {
	f.Lot, f.ModelID = strings.TrimSpace(f.Lot), strings.ToLower(strings.TrimSpace(f.ModelID))
	f.Collection, f.Text = strings.TrimSpace(f.Collection), strings.TrimSpace(f.Text)
	if f.Status != "" && !f.Status.Valid() {
		return Filter{}, fmt.Errorf("%w: status %q desconhecido", ErrInvalid, f.Status)
	}
	if len(f.Text) > 200 {
		return Filter{}, fmt.Errorf("%w: busca longa demais (máx. 200)", ErrInvalid)
	}
	return f, nil
}

// Summary conta os produtos do filtro por status.
func (s *Service) Summary(ctx context.Context, companyID string, f Filter) (map[Status]int, error) {
	f, err := normalize(f)
	if err != nil {
		return nil, err
	}
	n, err := s.repo.CountByStatus(ctx, companyID, f)
	if err != nil {
		return nil, fmt.Errorf("contar produtos: %w", err)
	}
	return n, nil
}

// ApplyStatus move o produto para o novo status. É a porta que o módulo event usa, ligada em cmd/api.
func (s *Service) ApplyStatus(ctx context.Context, companyID, id string, status Status) error {
	if !status.Valid() {
		return fmt.Errorf("%w: status %q desconhecido", ErrInvalid, status)
	}
	if err := s.repo.UpdateStatus(ctx, companyID, id, status, s.now()); err != nil {
		return fmt.Errorf("atualizar status do produto: %w", err)
	}
	return nil
}
