// Código derivado de repository_pg.go por scripts/derive-mysql-repos.sh. Não edite à mão.

package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	dbmysql "github.com/salessflavioo1/tracknode/backend/internal/platform/dbgen/mysql"
)

// MySQLRepository persiste o catálogo no MySQL 8.0, MySQL LTS e MariaDB LTS (sqlc sobre database/sql).
type MySQLRepository struct{ m *db.Manager }

func NewMySQLRepository(m *db.Manager) *MySQLRepository { return &MySQLRepository{m: m} }

func (r *MySQLRepository) q(ctx context.Context) *dbmysql.Queries {
	return dbmysql.New(r.m.Executor(ctx))
}

func (r *MySQLRepository) InsertCollection(ctx context.Context, c Collection) error {
	return writeErr("inserir coleção", ErrCollectionConflict, r.q(ctx).InsertCollection(ctx, dbmysql.InsertCollectionParams{
		ID: c.ID, CompanyID: c.CompanyID, Name: c.Name, Description: db.NullString(c.Description), Archived: c.Archived, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}))
}

func (r *MySQLRepository) UpdateCollection(ctx context.Context, c Collection) error {
	n, err := r.q(ctx).UpdateCollection(ctx, dbmysql.UpdateCollectionParams{
		Name: c.Name, Description: db.NullString(c.Description), Archived: c.Archived, UpdatedAt: c.UpdatedAt, CompanyID: c.CompanyID, ID: c.ID,
	})
	if err == nil && n == 0 {
		return ErrCollectionNotFound
	}
	return writeErr("atualizar coleção", ErrCollectionConflict, err)
}

func (r *MySQLRepository) FindCollection(ctx context.Context, companyID, id string) (Collection, error) {
	row, err := r.q(ctx).GetCollection(ctx, dbmysql.GetCollectionParams{CompanyID: companyID, ID: id})
	return collectionFromMySQL(row, err)
}

func (r *MySQLRepository) FindCollectionForUpdate(ctx context.Context, companyID, id string) (Collection, error) {
	row, err := r.q(ctx).GetCollectionForUpdate(ctx, dbmysql.GetCollectionForUpdateParams{CompanyID: companyID, ID: id})
	return collectionFromMySQL(row, err)
}

func (r *MySQLRepository) ListCollections(ctx context.Context, companyID string) ([]Collection, error) {
	rows, err := r.q(ctx).ListCollections(ctx, companyID)
	if err != nil {
		return nil, fmt.Errorf("listar coleções: %w", err)
	}
	out := make([]Collection, len(rows))
	for i, row := range rows {
		out[i], _ = collectionFromMySQL(row, nil)
	}
	return out, nil
}

func (r *MySQLRepository) CollectionHasItems(ctx context.Context, collectionID string) (bool, error) {
	n, err := r.q(ctx).CountCollectionGenerated(ctx, collectionID)
	if err != nil {
		return false, fmt.Errorf("contar modelos com itens: %w", err)
	}
	return n > 0, nil
}

func (r *MySQLRepository) InsertModel(ctx context.Context, m Model) error {
	attrs, err := EncodeAttributes(m.Attributes)
	if err != nil {
		return err
	}
	return writeErr("inserir modelo", ErrCodeConflict, r.q(ctx).InsertModel(ctx, dbmysql.InsertModelParams{
		ID: m.ID, CompanyID: m.CompanyID, CollectionID: m.CollectionID, Name: m.Name, Code: m.Code, Origin: db.NullString(m.Origin),
		Description: db.NullString(m.Description), EditionSize: int32(m.EditionSize), Attributes: attrs, GeneratedCount: int32(m.Generated),
		CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
	}))
}

func (r *MySQLRepository) UpdateModel(ctx context.Context, m Model) error {
	attrs, err := EncodeAttributes(m.Attributes)
	if err != nil {
		return err
	}
	n, err := r.q(ctx).UpdateModel(ctx, dbmysql.UpdateModelParams{
		Name: m.Name, Code: m.Code, Origin: db.NullString(m.Origin), Description: db.NullString(m.Description), EditionSize: int32(m.EditionSize),
		Attributes: attrs, GeneratedCount: int32(m.Generated), UpdatedAt: m.UpdatedAt, CompanyID: m.CompanyID, ID: m.ID,
	})
	if err == nil && n == 0 {
		return ErrModelNotFound
	}
	return writeErr("atualizar modelo", ErrCodeConflict, err)
}

func (r *MySQLRepository) SetModelPhoto(ctx context.Context, m Model) error {
	n, err := r.q(ctx).SetModelPhoto(ctx, dbmysql.SetModelPhotoParams{PhotoID: db.NullString(m.PhotoID), UpdatedAt: m.UpdatedAt, CompanyID: m.CompanyID, ID: m.ID})
	if err != nil {
		return fmt.Errorf("gravar foto do modelo: %w", err)
	}
	if n == 0 {
		return ErrModelNotFound
	}
	return nil
}

func (r *MySQLRepository) FindModel(ctx context.Context, companyID, id string) (Model, error) {
	row, err := r.q(ctx).GetModel(ctx, dbmysql.GetModelParams{CompanyID: companyID, ID: id})
	return modelFromMySQL(row, err)
}

func (r *MySQLRepository) FindModelForUpdate(ctx context.Context, companyID, id string) (Model, error) {
	row, err := r.q(ctx).GetModelForUpdate(ctx, dbmysql.GetModelForUpdateParams{CompanyID: companyID, ID: id})
	return modelFromMySQL(row, err)
}

func (r *MySQLRepository) ListModels(ctx context.Context, companyID, collectionID string) ([]Model, error) {
	var (
		rows []dbmysql.ProductModel
		err  error
	)
	if collectionID == "" {
		rows, err = r.q(ctx).ListModels(ctx, companyID)
	} else {
		rows, err = r.q(ctx).ListModelsByCollection(ctx, dbmysql.ListModelsByCollectionParams{CompanyID: companyID, CollectionID: collectionID})
	}
	if err != nil {
		return nil, fmt.Errorf("listar modelos: %w", err)
	}
	out := make([]Model, len(rows))
	for i, row := range rows {
		if out[i], err = modelFromMySQL(row, nil); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *MySQLRepository) InsertBatch(ctx context.Context, b Batch) error {
	return writeErr("inserir geração", ErrDuplicateBatch, r.q(ctx).InsertBatch(ctx, dbmysql.InsertBatchParams{
		ID: b.ID, CompanyID: b.CompanyID, ModelID: b.ModelID, FirstSerial: int32(b.FirstSerial), Quantity: int32(b.Quantity), Attributes: b.Attributes, CreatedAt: b.CreatedAt,
	}))
}

func (r *MySQLRepository) FindBatch(ctx context.Context, id string) (Batch, bool, error) {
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

func collectionFromMySQL(row dbmysql.Collection, err error) (Collection, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return Collection{}, ErrCollectionNotFound
	}
	if err != nil {
		return Collection{}, fmt.Errorf("ler coleção: %w", err)
	}
	return Collection{ID: row.ID, CompanyID: row.CompanyID, Name: row.Name, Description: row.Description.String, Archived: row.Archived,
		CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC()}, nil
}

func modelFromMySQL(row dbmysql.ProductModel, err error) (Model, error) {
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
