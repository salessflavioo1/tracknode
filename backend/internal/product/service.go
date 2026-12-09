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
	FindByID(ctx context.Context, id string) (Product, error)
	FindBySKU(ctx context.Context, sku string) (Product, error)
	// List devolve os mais recentes primeiro; lot vazio significa "todos os lotes".
	List(ctx context.Context, lot string) ([]Product, error)
	// UpdateStatus devolve ErrNotFound se o produto não existe.
	UpdateStatus(ctx context.Context, id string, s Status, at time.Time) error
}

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }}
}

func (s *Service) Create(ctx context.Context, in CreateInput) (Product, error) {
	name, sku := strings.TrimSpace(in.Name), strings.TrimSpace(in.SKU)
	switch {
	case name == "" || sku == "":
		return Product{}, fmt.Errorf("%w: nome e SKU são obrigatórios", ErrInvalid)
	case len(name) > 200 || len(sku) > 64:
		return Product{}, fmt.Errorf("%w: nome (máx. 200) ou SKU (máx. 64) longo demais", ErrInvalid)
	}
	now := s.now()
	p := Product{
		ID: uuid.NewString(), Name: name, SKU: sku,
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

func (s *Service) Get(ctx context.Context, id string) (Product, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Product{}, fmt.Errorf("buscar produto: %w", err)
	}
	return p, nil
}

func (s *Service) FindBySKU(ctx context.Context, sku string) (Product, error) {
	p, err := s.repo.FindBySKU(ctx, strings.TrimSpace(sku))
	if err != nil {
		return Product{}, fmt.Errorf("buscar produto por SKU: %w", err)
	}
	return p, nil
}

func (s *Service) List(ctx context.Context, lot string) ([]Product, error) {
	ps, err := s.repo.List(ctx, strings.TrimSpace(lot))
	if err != nil {
		return nil, fmt.Errorf("listar produtos: %w", err)
	}
	return ps, nil
}

// ApplyStatus move o produto para o novo status. É a porta que o módulo event usa, ligada em cmd/api.
func (s *Service) ApplyStatus(ctx context.Context, id string, status Status) error {
	if !status.Valid() {
		return fmt.Errorf("%w: status %q desconhecido", ErrInvalid, status)
	}
	if err := s.repo.UpdateStatus(ctx, id, status, s.now()); err != nil {
		return fmt.Errorf("atualizar status do produto: %w", err)
	}
	return nil
}
