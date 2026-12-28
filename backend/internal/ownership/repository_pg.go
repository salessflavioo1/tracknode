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

func (r *PGRepository) CodeHash(ctx context.Context, productID string) (string, error) {
	h, err := r.q(ctx).GetItemCode(ctx, productID)
	return h, readErr("ler código", err)
}

func (r *PGRepository) DeleteCode(ctx context.Context, productID string) error {
	return writeErr("apagar código", r.q(ctx).DeleteItemCode(ctx, productID))
}

func (r *PGRepository) Find(ctx context.Context, productID string) (Possession, error) {
	row, err := r.q(ctx).GetOwnedItem(ctx, productID)
	if err != nil {
		return Possession{}, readErr("ler posse", err)
	}
	return toPossessionPG(dbpg.ListOwnedItemsRow(row)), nil
}

func (r *PGRepository) ListByUser(ctx context.Context, userID string) ([]Possession, error) {
	rows, err := r.q(ctx).ListOwnedItems(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("listar posses: %w", err)
	}
	out := make([]Possession, len(rows))
	for i, row := range rows {
		out[i] = toPossessionPG(row)
	}
	return out, nil
}

func (r *PGRepository) Insert(ctx context.Context, productID, userID string, at time.Time) error {
	return writeErr("gravar dono", r.q(ctx).InsertItemOwner(ctx, dbpg.InsertItemOwnerParams{ProductID: productID, UserID: userID, Since: at}))
}

func (r *PGRepository) Move(ctx context.Context, productID, userID string, at time.Time) (bool, error) {
	n, err := r.q(ctx).MoveItemOwner(ctx, dbpg.MoveItemOwnerParams{UserID: userID, Since: at, ProductID: productID})
	return n == 1, writeErr("trocar dono", err)
}

func (r *PGRepository) SetNotice(ctx context.Context, productID string, n Notice, at *time.Time) error {
	return writeErr("gravar aviso", r.q(ctx).SetItemNotice(ctx, dbpg.SetItemNoticeParams{
		Notice: db.NullString(string(n)), NoticeAt: db.NullTime(at), ProductID: productID,
	}))
}

func (r *PGRepository) Delete(ctx context.Context, productID string) error {
	return writeErr("encerrar posse", r.q(ctx).DeleteItemOwner(ctx, productID))
}

func (r *PGRepository) DeleteByUser(ctx context.Context, userID string) error {
	return writeErr("encerrar posses da conta", r.q(ctx).DeleteUserItems(ctx, userID))
}

func (r *PGRepository) SaveTransfer(ctx context.Context, t Transfer) error {
	return writeErr("gravar convite", r.q(ctx).SaveItemTransfer(ctx, dbpg.SaveItemTransferParams{ProductID: t.ProductID, CodeHash: t.CodeHash, ExpiresAt: t.ExpiresAt}))
}

func (r *PGRepository) FindTransfer(ctx context.Context, codeHash string) (Transfer, error) {
	row, err := r.q(ctx).GetItemTransferByHash(ctx, codeHash)
	if err != nil {
		return Transfer{}, readErr("ler convite", err)
	}
	return Transfer{ProductID: row.ProductID, CodeHash: row.CodeHash, ExpiresAt: row.ExpiresAt.UTC()}, nil
}

func (r *PGRepository) DeleteTransfer(ctx context.Context, productID string) error {
	return writeErr("apagar convite", r.q(ctx).DeleteItemTransfer(ctx, productID))
}

func toPossessionPG(row dbpg.ListOwnedItemsRow) Possession {
	return Possession{
		ProductID: row.ProductID, UserID: row.UserID, Since: row.Since.UTC(), Notice: Notice(row.Notice.String),
		NoticeAt: db.TimePtr(row.NoticeAt), TransferExpiresAt: db.TimePtr(row.TransferExpiresAt),
	}
}
