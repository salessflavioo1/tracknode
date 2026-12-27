// Código derivado de repository_pg.go por scripts/derive-mysql-repos.sh. Não edite à mão.

package ownership

import (
	"context"
	"fmt"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	dbmysql "github.com/salessflavioo1/tracknode/backend/internal/platform/dbgen/mysql"
)

// MySQLRepository persiste a posse dos itens no MySQL 8.0, MySQL LTS e MariaDB LTS (sqlc sobre database/sql).
type MySQLRepository struct{ m *db.Manager }

func NewMySQLRepository(m *db.Manager) *MySQLRepository { return &MySQLRepository{m: m} }

func (r *MySQLRepository) q(ctx context.Context) *dbmysql.Queries {
	return dbmysql.New(r.m.Executor(ctx))
}

func (r *MySQLRepository) Save(ctx context.Context, productID, codeHash string, at time.Time) error {
	if err := r.q(ctx).SaveItemCode(ctx, dbmysql.SaveItemCodeParams{ProductID: productID, CodeHash: codeHash, IssuedAt: at}); err != nil {
		return fmt.Errorf("gravar código: %w", err)
	}
	return nil
}
