package company

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	dbpg "github.com/salessflavioo1/tracknode/backend/internal/platform/dbgen/pg"
)

// PGRepository persiste empresas no PostgreSQL (sqlc sobre database/sql com pgx).
type PGRepository struct{ m *db.Manager }

func NewPGRepository(m *db.Manager) *PGRepository { return &PGRepository{m: m} }

func (r *PGRepository) q(ctx context.Context) *dbpg.Queries { return dbpg.New(r.m.Executor(ctx)) }

func (r *PGRepository) Insert(ctx context.Context, c Company) error {
	steps, err := encodeSteps(c.Steps)
	if err != nil {
		return err
	}
	err = r.q(ctx).InsertCompany(ctx, dbpg.InsertCompanyParams{
		ID: c.ID, Name: c.Name, Active: c.Active, CollectionLabel: c.CollectionLabel, ItemLabel: c.ItemLabel, Steps: steps,
		CollectionLabelPlural: c.CollectionLabelPlural, ItemLabelPlural: c.ItemLabelPlural,
		CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	})
	if db.IsUniqueViolation(err) {
		return ErrNameConflict
	}
	if err != nil {
		return fmt.Errorf("inserir empresa: %w", err)
	}
	return nil
}

func (r *PGRepository) Update(ctx context.Context, c Company) error {
	steps, err := encodeSteps(c.Steps)
	if err != nil {
		return err
	}
	n, err := r.q(ctx).UpdateCompany(ctx, dbpg.UpdateCompanyParams{
		Name: c.Name, Active: c.Active, CollectionLabel: c.CollectionLabel, ItemLabel: c.ItemLabel, Steps: steps,
		CollectionLabelPlural: c.CollectionLabelPlural, ItemLabelPlural: c.ItemLabelPlural, UpdatedAt: c.UpdatedAt, ID: c.ID,
	})
	if db.IsUniqueViolation(err) {
		return ErrNameConflict
	}
	if err != nil {
		return fmt.Errorf("atualizar empresa: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PGRepository) FindByID(ctx context.Context, id string) (Company, error) {
	row, err := r.q(ctx).GetCompany(ctx, id)
	return fromPG(row, err)
}

func (r *PGRepository) FindByIDForUpdate(ctx context.Context, id string) (Company, error) {
	row, err := r.q(ctx).GetCompanyForUpdate(ctx, id)
	return fromPG(row, err)
}

func (r *PGRepository) List(ctx context.Context) ([]Company, error) {
	rows, err := r.q(ctx).ListCompanies(ctx)
	if err != nil {
		return nil, fmt.Errorf("listar empresas: %w", err)
	}
	out := make([]Company, len(rows))
	for i, row := range rows {
		if out[i], err = fromPG(row, nil); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func fromPG(row dbpg.Company, err error) (Company, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return Company{}, ErrNotFound
	}
	if err != nil {
		return Company{}, fmt.Errorf("ler empresa: %w", err)
	}
	c := Company{ID: row.ID, Name: row.Name, Active: row.Active, CollectionLabel: row.CollectionLabel, ItemLabel: row.ItemLabel,
		CollectionLabelPlural: row.CollectionLabelPlural, ItemLabelPlural: row.ItemLabelPlural,
		CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC()}
	if err := json.Unmarshal([]byte(row.Steps), &c.Steps); err != nil {
		return Company{}, fmt.Errorf("ler etapas da empresa %s: %w", row.ID, err)
	}
	return c, nil
}
