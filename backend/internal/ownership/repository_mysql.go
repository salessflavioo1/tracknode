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

func (r *MySQLRepository) CodeHash(ctx context.Context, productID string) (string, error) {
	h, err := r.q(ctx).GetItemCode(ctx, productID)
	return h, readErr("ler código", err)
}

func (r *MySQLRepository) DeleteCode(ctx context.Context, productID string) error {
	return writeErr("apagar código", r.q(ctx).DeleteItemCode(ctx, productID))
}

func (r *MySQLRepository) Find(ctx context.Context, productID string) (Possession, error) {
	row, err := r.q(ctx).GetOwnedItem(ctx, productID)
	if err != nil {
		return Possession{}, readErr("ler posse", err)
	}
	return toPossessionMySQL(dbmysql.ListOwnedItemsRow(row)), nil
}

func (r *MySQLRepository) ListByUser(ctx context.Context, userID string) ([]Possession, error) {
	rows, err := r.q(ctx).ListOwnedItems(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("listar posses: %w", err)
	}
	out := make([]Possession, len(rows))
	for i, row := range rows {
		out[i] = toPossessionMySQL(row)
	}
	return out, nil
}

func (r *MySQLRepository) Insert(ctx context.Context, productID, userID string, at time.Time) error {
	return writeErr("gravar dono", r.q(ctx).InsertItemOwner(ctx, dbmysql.InsertItemOwnerParams{ProductID: productID, UserID: userID, Since: at}))
}

func (r *MySQLRepository) Move(ctx context.Context, productID, userID string, at time.Time) (bool, error) {
	n, err := r.q(ctx).MoveItemOwner(ctx, dbmysql.MoveItemOwnerParams{UserID: userID, Since: at, ProductID: productID})
	return n == 1, writeErr("trocar dono", err)
}

func (r *MySQLRepository) SetNotice(ctx context.Context, productID string, n Notice, at *time.Time) error {
	return writeErr("gravar aviso", r.q(ctx).SetItemNotice(ctx, dbmysql.SetItemNoticeParams{
		Notice: db.NullString(string(n)), NoticeAt: db.NullTime(at), ProductID: productID,
	}))
}

func (r *MySQLRepository) Delete(ctx context.Context, productID string) error {
	return writeErr("encerrar posse", r.q(ctx).DeleteItemOwner(ctx, productID))
}

func (r *MySQLRepository) DeleteByUser(ctx context.Context, userID string) error {
	return writeErr("encerrar posses da conta", r.q(ctx).DeleteUserItems(ctx, userID))
}

func (r *MySQLRepository) SaveTransfer(ctx context.Context, t Transfer) error {
	return writeErr("gravar convite", r.q(ctx).SaveItemTransfer(ctx, dbmysql.SaveItemTransferParams{ProductID: t.ProductID, CodeHash: t.CodeHash, ExpiresAt: t.ExpiresAt}))
}

func (r *MySQLRepository) FindTransfer(ctx context.Context, codeHash string) (Transfer, error) {
	row, err := r.q(ctx).GetItemTransferByHash(ctx, codeHash)
	if err != nil {
		return Transfer{}, readErr("ler convite", err)
	}
	return Transfer{ProductID: row.ProductID, CodeHash: row.CodeHash, ExpiresAt: row.ExpiresAt.UTC()}, nil
}

func (r *MySQLRepository) DeleteTransfer(ctx context.Context, productID string) error {
	return writeErr("apagar convite", r.q(ctx).DeleteItemTransfer(ctx, productID))
}

func toPossessionMySQL(row dbmysql.ListOwnedItemsRow) Possession {
	return Possession{
		ProductID: row.ProductID, UserID: row.UserID, Since: row.Since.UTC(), Notice: Notice(row.Notice.String),
		NoticeAt: db.TimePtr(row.NoticeAt), TransferExpiresAt: db.TimePtr(row.TransferExpiresAt),
	}
}
