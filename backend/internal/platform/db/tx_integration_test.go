package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
)

func countProducts(t *testing.T, e dbtest.Env) int {
	t.Helper()
	var n int
	if err := e.DB.QueryRow("SELECT COUNT(*) FROM products").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestWithinTx(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		boom := errors.New("falha de regra")

		t.Run("commit quando fn retorna nil", func(t *testing.T) {
			err := e.M.WithinTx(ctx, func(ctx context.Context) error {
				_, err := e.M.Executor(ctx).ExecContext(ctx, db.Rebind(e.Dialect, `INSERT INTO products (id, name, sku, current_status, created_at, updated_at) VALUES (?, 'a', 'S1', 'CREATED', ?, ?)`), "p1", nowUTC(), nowUTC())
				return err
			})
			if err != nil || countProducts(t, e) != 1 {
				t.Fatalf("err=%v count=%d", err, countProducts(t, e))
			}
		})
		t.Run("rollback quando fn falha, devolvendo o erro original", func(t *testing.T) {
			err := e.M.WithinTx(ctx, func(ctx context.Context) error {
				if _, err := e.M.Executor(ctx).ExecContext(ctx, db.Rebind(e.Dialect, `INSERT INTO products (id, name, sku, current_status, created_at, updated_at) VALUES (?, 'b', 'S2', 'CREATED', ?, ?)`), "p2", nowUTC(), nowUTC()); err != nil {
					return err
				}
				return boom
			})
			if !errors.Is(err, boom) || countProducts(t, e) != 1 {
				t.Fatalf("err=%v count=%d (quero 1)", err, countProducts(t, e))
			}
		})
		t.Run("chamada aninhada reaproveita a transação externa", func(t *testing.T) {
			err := e.M.WithinTx(ctx, func(ctx context.Context) error {
				inner := e.M.WithinTx(ctx, func(ctx context.Context) error {
					_, err := e.M.Executor(ctx).ExecContext(ctx, db.Rebind(e.Dialect, `INSERT INTO products (id, name, sku, current_status, created_at, updated_at) VALUES (?, 'c', 'S3', 'CREATED', ?, ?)`), "p3", nowUTC(), nowUTC())
					return err
				})
				if inner != nil {
					return inner
				}
				return boom // a externa desfaz o que a interna fez
			})
			if !errors.Is(err, boom) || countProducts(t, e) != 1 {
				t.Fatalf("err=%v count=%d (quero 1)", err, countProducts(t, e))
			}
		})
	})
}
