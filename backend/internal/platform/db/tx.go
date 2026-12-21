package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// DBTX é o que o código gerado pelo sqlc exige; *sql.DB e *sql.Tx satisfazem.
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type txKey struct{}

// Manager entrega o executor certo (transação do contexto ou o pool) aos repositories
// e roda funções dentro de uma transação. Módulos diferentes compartilham a transação
// só pelo contexto, sem se importarem.
type Manager struct {
	db *sql.DB
}

func NewManager(db *sql.DB) *Manager { return &Manager{db: db} }

// Executor devolve a transação em andamento no ctx ou, se não houver, o pool.
func (m *Manager) Executor(ctx context.Context) DBTX {
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return tx
	}
	return m.db
}

// WithinTx executa fn numa transação: Commit se fn retornar nil, Rollback caso contrário.
// Chamadas aninhadas reaproveitam a transação externa (quem abriu decide o Commit).
func (m *Manager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return fn(ctx)
	}
	// READ COMMITTED em todo banco: é o padrão do PostgreSQL (hml e produção), e no MySQL/MariaDB
	// (padrão REPEATABLE READ) evita que uma leitura comum depois de esperar uma trava enxergue a foto
	// antiga do início da transação (elo vazio na corrente de provas, decisão prova-v2-encadeada), as travas de intervalo
	// e o erro 1020 do innodb_snapshot_isolation da MariaDB 11.6+.
	tx, err := m.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return fmt.Errorf("iniciar transação: %w", err)
	}
	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
			return fmt.Errorf("%w (rollback também falhou: %v)", err, rbErr)
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("confirmar transação: %w", err)
	}
	return nil
}
