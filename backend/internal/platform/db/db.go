// Package db concentra infraestrutura técnica de banco: abertura de conexão por
// dialeto, transação propagada pelo contexto e migrations. Não contém regra de negócio.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib" // registra o driver "pgx"
)

// Dialect identifica a família de SQL. MySQL 8.0, MySQL LTS e MariaDB LTS compartilham "mysql".
type Dialect string

const (
	Postgres Dialect = "postgres"
	MySQL    Dialect = "mysql"
)

// ParseDriver traduz o valor de DB_DRIVER (escolhido em cmd/api) para o dialeto.
func ParseDriver(name string) (Dialect, error) {
	switch name {
	case "postgres":
		return Postgres, nil
	case "mysql", "mariadb":
		return MySQL, nil
	default:
		return "", fmt.Errorf("DB_DRIVER %q não suportado (use postgres, mysql ou mariadb)", name)
	}
}

// Open abre o pool e confere a conexão. No MySQL/MariaDB força UTC, parseTime e
// "found rows" (UPDATE que não muda valor ainda conta como linha encontrada).
func Open(ctx context.Context, d Dialect, dsn string) (*sql.DB, error) {
	var (
		conn *sql.DB
		err  error
	)
	switch d {
	case Postgres:
		conn, err = sql.Open("pgx", dsn)
	case MySQL:
		var cfg *mysql.Config
		if cfg, err = mysql.ParseDSN(dsn); err != nil {
			return nil, fmt.Errorf("DSN MySQL inválido: %w", err)
		}
		cfg.ParseTime = true
		cfg.Loc = time.UTC
		cfg.ClientFoundRows = true
		if cfg.Params == nil {
			cfg.Params = map[string]string{}
		}
		cfg.Params["time_zone"] = "'+00:00'"
		conn, err = sql.Open("mysql", cfg.FormatDSN())
	default:
		return nil, fmt.Errorf("dialeto %q não suportado", d)
	}
	if err != nil {
		return nil, fmt.Errorf("abrir banco: %w", err)
	}
	if err := conn.PingContext(ctx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("conectar ao banco: %w", err)
	}
	return conn, nil
}
