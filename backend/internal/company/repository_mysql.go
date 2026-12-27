// Código derivado de repository_pg.go por scripts/derive-mysql-repos.sh. Não edite à mão.

package company

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	dbmysql "github.com/salessflavioo1/tracknode/backend/internal/platform/dbgen/mysql"
)

// MySQLRepository persiste empresas no MySQL 8.0, MySQL LTS e MariaDB LTS (sqlc sobre database/sql).
type MySQLRepository struct{ m *db.Manager }

func NewMySQLRepository(m *db.Manager) *MySQLRepository { return &MySQLRepository{m: m} }

func (r *MySQLRepository) q(ctx context.Context) *dbmysql.Queries {
	return dbmysql.New(r.m.Executor(ctx))
}

func (r *MySQLRepository) Insert(ctx context.Context, c Company) error {
	steps, err := encodeSteps(c.Steps)
	if err != nil {
		return err
	}
	err = r.q(ctx).InsertCompany(ctx, dbmysql.InsertCompanyParams{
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

func (r *MySQLRepository) Update(ctx context.Context, c Company) error {
	steps, err := encodeSteps(c.Steps)
	if err != nil {
		return err
	}
	n, err := r.q(ctx).UpdateCompany(ctx, dbmysql.UpdateCompanyParams{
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

func (r *MySQLRepository) FindByID(ctx context.Context, id string) (Company, error) {
	row, err := r.q(ctx).GetCompany(ctx, id)
	return fromMySQL(row, err)
}

func (r *MySQLRepository) FindByIDForUpdate(ctx context.Context, id string) (Company, error) {
	row, err := r.q(ctx).GetCompanyForUpdate(ctx, id)
	return fromMySQL(row, err)
}

func (r *MySQLRepository) List(ctx context.Context) ([]Company, error) {
	rows, err := r.q(ctx).ListCompanies(ctx)
	if err != nil {
		return nil, fmt.Errorf("listar empresas: %w", err)
	}
	out := make([]Company, len(rows))
	for i, row := range rows {
		if out[i], err = fromMySQL(row, nil); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func fromMySQL(row dbmysql.Company, err error) (Company, error) {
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
