// Código derivado de repository_pg.go por scripts/derive-mysql-repos.sh. Não edite à mão.

package product

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	dbmysql "github.com/salessflavioo1/tracknode/backend/internal/platform/dbgen/mysql"
)

// MySQLRepository persiste produtos no MySQL 8.0, MySQL LTS e MariaDB LTS (sqlc sobre database/sql).
type MySQLRepository struct{ m *db.Manager }

func NewMySQLRepository(m *db.Manager) *MySQLRepository { return &MySQLRepository{m: m} }

func (r *MySQLRepository) q(ctx context.Context) *dbmysql.Queries {
	return dbmysql.New(r.m.Executor(ctx))
}

func (r *MySQLRepository) Insert(ctx context.Context, p Product) error {
	err := r.q(ctx).InsertProduct(ctx, dbmysql.InsertProductParams{
		ID: p.ID, Name: p.Name, Sku: p.SKU,
		Origin: db.NullString(p.Origin), LotCode: db.NullString(p.LotCode), Description: db.NullString(p.Description),
		CurrentStatus: string(p.CurrentStatus), CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	})
	if db.IsUniqueViolation(err) {
		return ErrSKUConflict
	}
	if err != nil {
		return fmt.Errorf("inserir produto: %w", err)
	}
	return nil
}

func (r *MySQLRepository) FindByID(ctx context.Context, id string) (Product, error) {
	row, err := r.q(ctx).GetProduct(ctx, id)
	return fromMySQL(row, err)
}

func (r *MySQLRepository) FindBySKU(ctx context.Context, sku string) (Product, error) {
	row, err := r.q(ctx).GetProductBySKU(ctx, sku)
	return fromMySQL(row, err)
}

func (r *MySQLRepository) List(ctx context.Context, lot string, p Page) ([]Product, error) {
	var (
		rows []dbmysql.Product
		err  error
	)
	limit := int32(p.Limit)
	switch {
	case lot == "" && p.After == nil:
		rows, err = r.q(ctx).ListProducts(ctx, limit)
	case lot == "":
		rows, err = r.q(ctx).ListProductsAfter(ctx, dbmysql.ListProductsAfterParams{AfterAt: p.After.At, AfterID: p.After.ID, Limit: limit})
	case p.After == nil:
		rows, err = r.q(ctx).ListProductsByLot(ctx, dbmysql.ListProductsByLotParams{Lot: db.NullString(lot), Limit: limit})
	default:
		rows, err = r.q(ctx).ListProductsByLotAfter(ctx, dbmysql.ListProductsByLotAfterParams{
			Lot: db.NullString(lot), AfterAt: p.After.At, AfterID: p.After.ID, Limit: limit,
		})
	}
	if err != nil {
		return nil, fmt.Errorf("listar produtos: %w", err)
	}
	out := make([]Product, len(rows))
	for i, row := range rows {
		out[i] = toProductMySQL(row)
	}
	return out, nil
}

func (r *MySQLRepository) UpdateStatus(ctx context.Context, id string, s Status, at time.Time) error {
	n, err := r.q(ctx).UpdateProductStatus(ctx, dbmysql.UpdateProductStatusParams{CurrentStatus: string(s), UpdatedAt: at, ID: id})
	if err != nil {
		return fmt.Errorf("atualizar status: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func fromMySQL(row dbmysql.Product, err error) (Product, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, fmt.Errorf("ler produto: %w", err)
	}
	return toProductMySQL(row), nil
}

func toProductMySQL(row dbmysql.Product) Product {
	return Product{
		ID: row.ID, Name: row.Name, SKU: row.Sku,
		Origin: row.Origin.String, LotCode: row.LotCode.String, Description: row.Description.String,
		CurrentStatus: Status(row.CurrentStatus), CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(),
	}
}
