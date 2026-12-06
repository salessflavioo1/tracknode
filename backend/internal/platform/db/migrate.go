package db

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// Migrate aplica, em ordem, as migrations *.up.sql do dialeto que ainda não constam em
// schema_migrations. Cada arquivo pode ter vários comandos separados por ";" no fim de linha.
func Migrate(ctx context.Context, conn *sql.DB, d Dialect, migrations fs.FS) error {
	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    VARCHAR(255) NOT NULL PRIMARY KEY,
		applied_at TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP)`); err != nil {
		return fmt.Errorf("criar schema_migrations: %w", err)
	}

	dir := path.Join("migrations", string(d))
	entries, err := fs.ReadDir(migrations, dir)
	if err != nil {
		return fmt.Errorf("ler migrations de %s: %w", d, err)
	}
	var files []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".up.sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	for _, name := range files {
		version := strings.TrimSuffix(name, ".up.sql")
		var applied int
		if err := conn.QueryRowContext(ctx, Rebind(d, "SELECT COUNT(*) FROM schema_migrations WHERE version = ?"), version).Scan(&applied); err != nil {
			return fmt.Errorf("consultar migration %s: %w", version, err)
		}
		if applied > 0 {
			continue
		}
		body, err := fs.ReadFile(migrations, path.Join(dir, name))
		if err != nil {
			return fmt.Errorf("ler migration %s: %w", version, err)
		}
		if err := apply(ctx, conn, d, version, string(body)); err != nil {
			return err
		}
	}
	return nil
}

func apply(ctx context.Context, conn *sql.DB, d Dialect, version, body string) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar migration %s: %w", version, err)
	}
	// No PostgreSQL o DDL é transacional; no MySQL/MariaDB ele confirma sozinho (limite do SGBD).
	for _, stmt := range splitStatements(body) {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migration %s: %w", version, err)
		}
	}
	if _, err := tx.ExecContext(ctx, Rebind(d, "INSERT INTO schema_migrations (version) VALUES (?)"), version); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("registrar migration %s: %w", version, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("confirmar migration %s: %w", version, err)
	}
	return nil
}

func splitStatements(body string) []string {
	var out []string
	for _, part := range strings.Split(body, ";\n") {
		if s := strings.TrimSpace(part); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// Rebind troca "?" por $1, $2... no PostgreSQL e mantém "?" no MySQL/MariaDB.
func Rebind(d Dialect, q string) string {
	if d != Postgres {
		return q
	}
	n := 0
	var b strings.Builder
	for _, r := range q {
		if r == '?' {
			n++
			fmt.Fprintf(&b, "$%d", n)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
