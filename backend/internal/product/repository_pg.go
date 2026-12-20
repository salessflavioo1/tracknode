package product

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	dbpg "github.com/salessflavioo1/tracknode/backend/internal/platform/dbgen/pg"
)

// PGRepository persiste produtos no PostgreSQL (sqlc sobre database/sql com pgx).
type PGRepository struct{ m *db.Manager }

func NewPGRepository(m *db.Manager) *PGRepository { return &PGRepository{m: m} }

func (r *PGRepository) q(ctx context.Context) *dbpg.Queries { return dbpg.New(r.m.Executor(ctx)) }

func (r *PGRepository) Insert(ctx context.Context, p Product) error {
	err := r.q(ctx).InsertProduct(ctx, dbpg.InsertProductParams{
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

func (r *PGRepository) FindByID(ctx context.Context, id string) (Product, error) {
	row, err := r.q(ctx).GetProduct(ctx, id)
	return fromPG(row, err)
}

func (r *PGRepository) FindBySKU(ctx context.Context, sku string) (Product, error) {
	row, err := r.q(ctx).GetProductBySKU(ctx, sku)
	return fromPG(row, err)
}

func (r *PGRepository) List(ctx context.Context, lot string, p Page) ([]Product, error) {
	var (
		rows []dbpg.Product
		err  error
	)
	limit := int32(p.Limit)
	switch {
	case lot == "" && p.After == nil:
		rows, err = r.q(ctx).ListProducts(ctx, limit)
	case lot == "":
		rows, err = r.q(ctx).ListProductsAfter(ctx, dbpg.ListProductsAfterParams{AfterAt: p.After.At, AfterID: p.After.ID, Limit: limit})
	case p.After == nil:
		rows, err = r.q(ctx).ListProductsByLot(ctx, dbpg.ListProductsByLotParams{Lot: db.NullString(lot), Limit: limit})
	default:
		rows, err = r.q(ctx).ListProductsByLotAfter(ctx, dbpg.ListProductsByLotAfterParams{
			Lot: db.NullString(lot), AfterAt: p.After.At, AfterID: p.After.ID, Limit: limit,
		})
	}
	if err != nil {
		return nil, fmt.Errorf("listar produtos: %w", err)
	}
	out := make([]Product, len(rows))
	for i, row := range rows {
		out[i] = toProductPG(row)
	}
	return out, nil
}

func (r *PGRepository) UpdateStatus(ctx context.Context, id string, s Status, at time.Time) error {
	n, err := r.q(ctx).UpdateProductStatus(ctx, dbpg.UpdateProductStatusParams{CurrentStatus: string(s), UpdatedAt: at, ID: id})
	if err != nil {
		return fmt.Errorf("atualizar status: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func fromPG(row dbpg.Product, err error) (Product, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, fmt.Errorf("ler produto: %w", err)
	}
	return toProductPG(row), nil
}

func toProductPG(row dbpg.Product) Product {
	return Product{
		ID: row.ID, Name: row.Name, SKU: row.Sku,
		Origin: row.Origin.String, LotCode: row.LotCode.String, Description: row.Description.String,
		CurrentStatus: Status(row.CurrentStatus), CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(),
	}
}
