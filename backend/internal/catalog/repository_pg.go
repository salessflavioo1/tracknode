package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	dbpg "github.com/salessflavioo1/tracknode/backend/internal/platform/dbgen/pg"
)

// PGRepository persiste o catálogo no PostgreSQL (sqlc sobre database/sql com pgx).
type PGRepository struct{ m *db.Manager }

func NewPGRepository(m *db.Manager) *PGRepository { return &PGRepository{m: m} }

func (r *PGRepository) q(ctx context.Context) *dbpg.Queries { return dbpg.New(r.m.Executor(ctx)) }

func (r *PGRepository) InsertCollection(ctx context.Context, c Collection) error {
	return writeErr("inserir coleção", ErrCollectionConflict, r.q(ctx).InsertCollection(ctx, dbpg.InsertCollectionParams{
		ID: c.ID, CompanyID: c.CompanyID, Name: c.Name, Description: db.NullString(c.Description), Archived: c.Archived, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}))
}

func (r *PGRepository) UpdateCollection(ctx context.Context, c Collection) error {
	n, err := r.q(ctx).UpdateCollection(ctx, dbpg.UpdateCollectionParams{
		Name: c.Name, Description: db.NullString(c.Description), Archived: c.Archived, UpdatedAt: c.UpdatedAt, CompanyID: c.CompanyID, ID: c.ID,
	})
	if err == nil && n == 0 {
		return ErrCollectionNotFound
	}
	return writeErr("atualizar coleção", ErrCollectionConflict, err)
}

func (r *PGRepository) FindCollection(ctx context.Context, companyID, id string) (Collection, error) {
	row, err := r.q(ctx).GetCollection(ctx, dbpg.GetCollectionParams{CompanyID: companyID, ID: id})
	return collectionFromPG(row, err)
}

func (r *PGRepository) FindCollectionForUpdate(ctx context.Context, companyID, id string) (Collection, error) {
	row, err := r.q(ctx).GetCollectionForUpdate(ctx, dbpg.GetCollectionForUpdateParams{CompanyID: companyID, ID: id})
	return collectionFromPG(row, err)
}

func (r *PGRepository) ListCollections(ctx context.Context, companyID string) ([]Collection, error) {
	rows, err := r.q(ctx).ListCollections(ctx, companyID)
	if err != nil {
		return nil, fmt.Errorf("listar coleções: %w", err)
	}
	out := make([]Collection, len(rows))
	for i, row := range rows {
		out[i], _ = collectionFromPG(row, nil)
	}
	return out, nil
}

func (r *PGRepository) CollectionHasItems(ctx context.Context, collectionID string) (bool, error) {
	n, err := r.q(ctx).CountCollectionGenerated(ctx, collectionID)
	if err != nil {
		return false, fmt.Errorf("contar modelos com itens: %w", err)
	}
	return n > 0, nil
}

func (r *PGRepository) InsertModel(ctx context.Context, m Model) error {
	attrs, err := EncodeAttributes(m.Attributes)
	if err != nil {
		return err
	}
	return writeErr("inserir modelo", ErrCodeConflict, r.q(ctx).InsertModel(ctx, dbpg.InsertModelParams{
		ID: m.ID, CompanyID: m.CompanyID, CollectionID: m.CollectionID, Name: m.Name, Code: m.Code, Origin: db.NullString(m.Origin),
		Description: db.NullString(m.Description), EditionSize: int32(m.EditionSize), Attributes: attrs, GeneratedCount: int32(m.Generated),
		CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}))
}

func (r *PGRepository) UpdateModel(ctx context.Context, m Model) error {
	attrs, err := EncodeAttributes(m.Attributes)
	if err != nil {
		return err
	}
	n, err := r.q(ctx).UpdateModel(ctx, dbpg.UpdateModelParams{
		Name: m.Name, Code: m.Code, Origin: db.NullString(m.Origin), Description: db.NullString(m.Description), EditionSize: int32(m.EditionSize),
		Attributes: attrs, GeneratedCount: int32(m.Generated), UpdatedAt: m.UpdatedAt, CompanyID: m.CompanyID, ID: m.ID,
	})
	if err == nil && n == 0 {
		return ErrModelNotFound
	}
	return writeErr("atualizar modelo", ErrCodeConflict, err)
}

func (r *PGRepository) SetModelPhoto(ctx context.Context, m Model) error {
	n, err := r.q(ctx).SetModelPhoto(ctx, dbpg.SetModelPhotoParams{PhotoID: db.NullString(m.PhotoID), UpdatedAt: m.UpdatedAt, CompanyID: m.CompanyID, ID: m.ID})
	if err != nil {
		return fmt.Errorf("gravar foto do modelo: %w", err)
	}
	if n == 0 {
		return ErrModelNotFound
	}
	return nil
}

func (r *PGRepository) FindModel(ctx context.Context, companyID, id string) (Model, error) {
	row, err := r.q(ctx).GetModel(ctx, dbpg.GetModelParams{CompanyID: companyID, ID: id})
	return modelFromPG(row, err)
}

func (r *PGRepository) FindModelForUpdate(ctx context.Context, companyID, id string) (Model, error) {
	row, err := r.q(ctx).GetModelForUpdate(ctx, dbpg.GetModelForUpdateParams{CompanyID: companyID, ID: id})
	return modelFromPG(row, err)
}

func (r *PGRepository) ListModels(ctx context.Context, companyID, collectionID string) ([]Model, error) {
	var (
		rows []dbpg.ProductModel
		err  error
	)
	if collectionID == "" {
		rows, err = r.q(ctx).ListModels(ctx, companyID)
	} else {
		rows, err = r.q(ctx).ListModelsByCollection(ctx, dbpg.ListModelsByCollectionParams{CompanyID: companyID, CollectionID: collectionID})
	}
	if err != nil {
		return nil, fmt.Errorf("listar modelos: %w", err)
	}
	out := make([]Model, len(rows))
	for i, row := range rows {
		if out[i], err = modelFromPG(row, nil); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *PGRepository) InsertBatch(ctx context.Context, b Batch) error {
	return writeErr("inserir geração", ErrDuplicateBatch, r.q(ctx).InsertBatch(ctx, dbpg.InsertBatchParams{
		ID: b.ID, CompanyID: b.CompanyID, ModelID: b.ModelID, FirstSerial: int32(b.FirstSerial), Quantity: int32(b.Quantity), Attributes: b.Attributes, CreatedAt: b.CreatedAt,
	}))
}

func (r *PGRepository) FindBatch(ctx context.Context, id string) (Batch, bool, error) {
	row, err := r.q(ctx).GetBatch(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return Batch{}, false, nil
	}
	if err != nil {
		return Batch{}, false, fmt.Errorf("ler geração: %w", err)
	}
	return Batch{ID: row.ID, CompanyID: row.CompanyID, ModelID: row.ModelID, FirstSerial: int(row.FirstSerial), Quantity: int(row.Quantity),
		Attributes: row.Attributes, CreatedAt: row.CreatedAt.UTC()}, true, nil
}

func collectionFromPG(row dbpg.Collection, err error) (Collection, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return Collection{}, ErrCollectionNotFound
	}
	if err != nil {
		return Collection{}, fmt.Errorf("ler coleção: %w", err)
	}
	return Collection{ID: row.ID, CompanyID: row.CompanyID, Name: row.Name, Description: row.Description.String, Archived: row.Archived,
		CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC()}, nil
}

func modelFromPG(row dbpg.ProductModel, err error) (Model, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return Model{}, ErrModelNotFound
	}
	if err != nil {
		return Model{}, fmt.Errorf("ler modelo: %w", err)
	}
	m := Model{ID: row.ID, CompanyID: row.CompanyID, CollectionID: row.CollectionID, Name: row.Name, Code: row.Code, Origin: row.Origin.String,
		Description: row.Description.String, EditionSize: int(row.EditionSize), Generated: int(row.GeneratedCount), PhotoID: row.PhotoID.String, CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC()}
	if err := json.Unmarshal([]byte(row.Attributes), &m.Attributes); err != nil {
		return Model{}, fmt.Errorf("ler atributos do modelo %s: %w", row.ID, err)
	}
	return m, nil
}
