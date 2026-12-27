package ownership

import (
	"context"
	"fmt"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	dbpg "github.com/salessflavioo1/tracknode/backend/internal/platform/dbgen/pg"
)

// PGRepository persiste a posse dos itens no PostgreSQL (sqlc sobre database/sql com pgx).
type PGRepository struct{ m *db.Manager }

func NewPGRepository(m *db.Manager) *PGRepository { return &PGRepository{m: m} }

func (r *PGRepository) q(ctx context.Context) *dbpg.Queries { return dbpg.New(r.m.Executor(ctx)) }

func (r *PGRepository) Save(ctx context.Context, productID, codeHash string, at time.Time) error {
	if err := r.q(ctx).SaveItemCode(ctx, dbpg.SaveItemCodeParams{ProductID: productID, CodeHash: codeHash, IssuedAt: at}); err != nil {
		return fmt.Errorf("gravar código: %w", err)
	}
	return nil
}
