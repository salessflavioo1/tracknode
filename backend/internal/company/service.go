package company

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Repository é a porta de persistência consumida pelo service.
type Repository interface {
	// Insert e Update devolvem ErrNameConflict quando o nome já existe.
	Insert(ctx context.Context, c Company) error
	Update(ctx context.Context, c Company) error
	FindByID(ctx context.Context, id string) (Company, error)
	// FindByIDForUpdate trava a linha até o fim da transação.
	FindByIDForUpdate(ctx context.Context, id string) (Company, error)
	List(ctx context.Context) ([]Company, error)
}

type TxRunner interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

// Admins é a porta para o módulo de contas: cria o primeiro administrador na transação do ctx. Devolve ErrInvalid
// ou ErrAdminEmailConflict quando os dados não servem.
type Admins interface {
	CreateFirstAdmin(ctx context.Context, companyID, email, password string) error
}

type Service struct {
	repo        Repository
	tx          TxRunner
	admins      Admins
	validStatus func(string) bool
	now         func() time.Time
}

// NewService recebe validStatus, que diz se um status de evento existe (vem do módulo de eventos, por cmd/api).
func NewService(repo Repository, tx TxRunner, admins Admins, validStatus func(string) bool) *Service {
	return &Service{repo: repo, tx: tx, admins: admins, validStatus: validStatus,
		now: func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }}
}

// Create cria a empresa e o primeiro administrador dela: os dois, ou nenhum.
func (s *Service) Create(ctx context.Context, in CreateInput) (Company, error) {
	now := s.now()
	c := Company{ID: uuid.NewString(), Name: strings.TrimSpace(in.Name), Active: true, CollectionLabel: "Coleção", ItemLabel: "Item", CollectionLabelPlural: "Coleções", ItemLabelPlural: "Itens", CreatedAt: now, UpdatedAt: now}
	if err := s.validate(c); err != nil {
		return Company{}, err
	}
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.repo.Insert(ctx, c); err != nil {
			return fmt.Errorf("cadastrar empresa: %w", err)
		}
		// O hash da senha roda dentro da transação: é raro (só a plataforma cria empresas) e só a linha nova está travada.
		if err := s.admins.CreateFirstAdmin(ctx, c.ID, in.AdminEmail, in.AdminPassword); err != nil {
			return fmt.Errorf("criar administrador da empresa: %w", err)
		}
		return nil
	})
	if err != nil {
		return Company{}, err
	}
	return c, nil
}

func (s *Service) Get(ctx context.Context, id string) (Company, error) {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return Company{}, fmt.Errorf("buscar empresa: %w", err)
	}
	return c, nil
}

func (s *Service) List(ctx context.Context) ([]Company, error) {
	cs, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("listar empresas: %w", err)
	}
	return cs, nil
}

// UpdateSettings aplica os ajustes do administrador da própria empresa.
func (s *Service) UpdateSettings(ctx context.Context, id string, p Settings) (Company, error) {
	return s.update(ctx, id, func(c *Company) {
		set(&c.CollectionLabel, p.CollectionLabel)
		set(&c.ItemLabel, p.ItemLabel)
		set(&c.CollectionLabelPlural, p.CollectionLabelPlural)
		set(&c.ItemLabelPlural, p.ItemLabelPlural)
		if p.Steps != nil {
			c.Steps = make([]Step, len(*p.Steps))
			for i, st := range *p.Steps {
				c.Steps[i] = Step{Status: st.Status, Label: strings.TrimSpace(st.Label)}
			}
		}
	})
}

// UpdateByPlatform renomeia, desativa ou reativa uma empresa. Desativada, a equipe não entra nem grava; a página
// pública dos itens dela continua no ar.
func (s *Service) UpdateByPlatform(ctx context.Context, id string, p PlatformPatch) (Company, error) {
	return s.update(ctx, id, func(c *Company) {
		set(&c.Name, p.Name)
		if p.Active != nil {
			c.Active = *p.Active
		}
	})
}

func set(dst, v *string) {
	if v != nil {
		*dst = strings.TrimSpace(*v)
	}
}

func (s *Service) update(ctx context.Context, id string, change func(*Company)) (Company, error) {
	var out Company
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := s.repo.FindByIDForUpdate(ctx, id)
		if err != nil {
			return fmt.Errorf("buscar empresa: %w", err)
		}
		change(&c)
		if err := s.validate(c); err != nil {
			return err
		}
		c.UpdatedAt = s.now()
		if err := s.repo.Update(ctx, c); err != nil {
			return fmt.Errorf("atualizar empresa: %w", err)
		}
		out = c
		return nil
	})
	if err != nil {
		return Company{}, err
	}
	return out, nil
}

func (s *Service) validate(c Company) error {
	if c.Name == "" || len(c.Name) > 200 {
		return fmt.Errorf("%w: nome é obrigatório (máx. 200)", ErrInvalid)
	}
	for _, l := range []string{c.CollectionLabel, c.ItemLabel, c.CollectionLabelPlural, c.ItemLabelPlural} {
		if l == "" || len(l) > 40 {
			return fmt.Errorf("%w: nome de exibição é obrigatório (máx. 40)", ErrInvalid)
		}
	}
	seen := map[string]bool{}
	for _, st := range c.Steps {
		if !s.validStatus(st.Status) || seen[st.Status] {
			return fmt.Errorf("%w: etapa %q desconhecida ou repetida", ErrInvalid, st.Status)
		}
		if st.Label == "" || len(st.Label) > 40 {
			return fmt.Errorf("%w: nome da etapa %q é obrigatório (máx. 40)", ErrInvalid, st.Status)
		}
		seen[st.Status] = true
	}
	return nil
}
