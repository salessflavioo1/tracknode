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
		ID: p.ID, CompanyID: p.CompanyID, Name: p.Name, Sku: p.SKU,
		Origin: db.NullString(p.Origin), LotCode: db.NullString(p.LotCode), Description: db.NullString(p.Description),
		CurrentStatus: string(p.CurrentStatus), CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
		ModelID: db.NullString(p.ModelID), CollectionName: db.NullString(p.Collection), ModelCode: db.NullString(p.ModelCode),
		SerialNumber: int32(p.Serial), EditionSize: int32(p.EditionSize), Attributes: db.NullString(p.Attributes),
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

func (r *PGRepository) FindByIDForUpdate(ctx context.Context, id string) (Product, error) {
	row, err := r.q(ctx).GetProductForUpdate(ctx, id)
	return fromPG(row, err)
}

func (r *PGRepository) FindInCompany(ctx context.Context, companyID, id string) (Product, error) {
	row, err := r.q(ctx).GetCompanyProduct(ctx, dbpg.GetCompanyProductParams{CompanyID: companyID, ID: id})
	return fromPG(row, err)
}

func (r *PGRepository) FindBySKU(ctx context.Context, companyID, sku string) (Product, error) {
	row, err := r.q(ctx).GetProductBySKU(ctx, dbpg.GetProductBySKUParams{CompanyID: companyID, Sku: sku})
	return fromPG(row, err)
}

func (r *PGRepository) ListBySerial(ctx context.Context, companyID, modelID string, first, last int) ([]Product, error) {
	return listPG(r.q(ctx).ListProductsBySerial(ctx, dbpg.ListProductsBySerialParams{
		CompanyID: companyID, ModelID: db.NullString(modelID), FirstSerial: int32(first), LastSerial: int32(last),
	}))
}

func (r *PGRepository) List(ctx context.Context, companyID string, f Filter, p Page) ([]Product, error) {
	if f.Text != "" || f.Collection != "" || f.Status != "" || (f.Lot != "" && f.ModelID != "") {
		return r.search(ctx, companyID, f, p)
	}
	q, limit, lot, model := r.q(ctx), int32(p.Limit), db.NullString(f.Lot), db.NullString(f.ModelID)
	if p.After == nil {
		switch {
		case f.ModelID != "":
			return listPG(q.ListProductsByModel(ctx, dbpg.ListProductsByModelParams{CompanyID: companyID, ModelID: model, Limit: limit}))
		case f.Lot != "":
			return listPG(q.ListProductsByLot(ctx, dbpg.ListProductsByLotParams{CompanyID: companyID, Lot: lot, Limit: limit}))
		}
		return listPG(q.ListProducts(ctx, dbpg.ListProductsParams{CompanyID: companyID, Limit: limit}))
	}
	at, id := p.After.At, p.After.ID
	switch {
	case f.ModelID != "":
		return listPG(q.ListProductsByModelAfter(ctx, dbpg.ListProductsByModelAfterParams{CompanyID: companyID, ModelID: model, AfterAt: at, AfterID: id, Limit: limit}))
	case f.Lot != "":
		return listPG(q.ListProductsByLotAfter(ctx, dbpg.ListProductsByLotAfterParams{CompanyID: companyID, Lot: lot, AfterAt: at, AfterID: id, Limit: limit}))
	}
	return listPG(q.ListProductsAfter(ctx, dbpg.ListProductsAfterParams{CompanyID: companyID, AfterAt: at, AfterID: id, Limit: limit}))
}

// search atende as combinações de filtros; as listas de um filtro só têm consultas próprias, que usam os índices.
func (r *PGRepository) search(ctx context.Context, companyID string, f Filter, p Page) ([]Product, error) {
	after := Cursor{At: firstPage, ID: ""}
	if p.After != nil {
		after = *p.After
	}
	return listPG(r.q(ctx).SearchProducts(ctx, dbpg.SearchProductsParams{
		CompanyID: companyID, ModelID: db.NullString(f.ModelID), CollectionName: db.NullString(f.Collection), Lot: db.NullString(f.Lot), Status: string(f.Status),
		Pattern: likePattern(f.Text), AfterAt: after.At, AfterID: after.ID, Limit: int32(p.Limit),
	}))
}

func (r *PGRepository) CountByStatus(ctx context.Context, companyID string, f Filter) (map[Status]int, error) {
	rows, err := r.q(ctx).CountProductsByStatus(ctx, dbpg.CountProductsByStatusParams{
		CompanyID: companyID, ModelID: db.NullString(f.ModelID), CollectionName: db.NullString(f.Collection), Lot: db.NullString(f.Lot), Status: string(f.Status), Pattern: likePattern(f.Text),
	})
	if err != nil {
		return nil, fmt.Errorf("contar por status: %w", err)
	}
	out := make(map[Status]int, len(rows))
	for _, row := range rows {
		out[Status(row.CurrentStatus)] = int(row.Total)
	}
	return out, nil
}

func (r *PGRepository) UpdateStatus(ctx context.Context, companyID, id string, s Status, at time.Time) error {
	n, err := r.q(ctx).UpdateProductStatus(ctx, dbpg.UpdateProductStatusParams{CurrentStatus: string(s), UpdatedAt: at, CompanyID: companyID, ID: id})
	if err != nil {
		return fmt.Errorf("atualizar status: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func listPG(rows []dbpg.Product, err error) ([]Product, error) {
	if err != nil {
		return nil, fmt.Errorf("listar produtos: %w", err)
	}
	out := make([]Product, len(rows))
	for i, row := range rows {
		out[i] = toProductPG(row)
	}
	return out, nil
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
		ID: row.ID, CompanyID: row.CompanyID, Name: row.Name, SKU: row.Sku,
		Origin: row.Origin.String, LotCode: row.LotCode.String, Description: row.Description.String,
		CurrentStatus: Status(row.CurrentStatus), CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(),
		Numbered: Numbered{
			ModelID: row.ModelID.String, Collection: row.CollectionName.String, ModelCode: row.ModelCode.String,
			Serial: int(row.SerialNumber), EditionSize: int(row.EditionSize), Attributes: row.Attributes.String,
		},
	}
}
