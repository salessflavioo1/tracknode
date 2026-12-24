// Package dbtest cria um banco isolado por teste em cada SGBD alvo. Por padrão o alvo é só o
// PostgreSQL, o banco da hml e da produção (decisão testes-so-postgresql); TEST_DB_TODOS=1 inclui MySQL 8.0, MySQL 8.4
// e MariaDB 11.8. Os endereços vêm de variáveis de ambiente (padrões = docker-compose.test.yml,
// "make db-up"); um alvo inalcançável é pulado com t.Skip, nunca simulado. No CI (CI=true) e no
// "make backend-test" (TEST_DB_OBRIGATORIO=1), o alvo inalcançável falha o teste: um banco que não
// subiu não pode passar como verde.
package dbtest

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/salessflavioo1/tracknode/backend/db"
	pdb "github.com/salessflavioo1/tracknode/backend/internal/platform/db"
)

type Target struct {
	Name    string
	Dialect pdb.Dialect
	DSN     string
}

func Targets() []Target {
	env := func(k, def string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return def
	}
	alvos := []Target{
		{"postgres18", pdb.Postgres, env("TEST_DB_PG", "postgres://tracknode:tracknode@127.0.0.1:15432/tracknode?sslmode=disable")},
	}
	if !todosOsBancos() {
		return alvos
	}
	return append(alvos,
		Target{"mysql8.0", pdb.MySQL, env("TEST_DB_MYSQL80", "root:tracknode@tcp(127.0.0.1:13380)/tracknode")},
		Target{"mysql8.4", pdb.MySQL, env("TEST_DB_MYSQL84", "root:tracknode@tcp(127.0.0.1:13384)/tracknode")},
		Target{"mariadb11.8", pdb.MySQL, env("TEST_DB_MARIADB118", "root:tracknode@tcp(127.0.0.1:13318)/tracknode")},
	)
}

// todosOsBancos diz se TEST_DB_TODOS=1 pediu os quatro SGBDs, e não só o PostgreSQL.
func todosOsBancos() bool { return os.Getenv("TEST_DB_TODOS") == "1" }

// Env é um banco migrado e vazio, descartado ao fim do teste.
type Env struct {
	Dialect pdb.Dialect
	DB      *sql.DB
	M       *pdb.Manager
}

// Each roda fn como subteste em cada SGBD disponível.
func Each(t *testing.T, fn func(t *testing.T, e Env)) {
	t.Helper()
	for _, tg := range Targets() {
		t.Run(tg.Name, func(t *testing.T) { fn(t, open(t, tg)) })
	}
}

func open(t *testing.T, tg Target) Env {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	admin, err := pdb.Open(ctx, tg.Dialect, tg.DSN)
	if err != nil {
		semBanco(t, bancoObrigatorio(), tg.Name, err)
	}
	name := "t_" + randHex(6)
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+name); err != nil {
		_ = admin.Close()
		t.Fatalf("criar banco %s: %v", name, err)
	}
	conn, err := pdb.Open(ctx, tg.Dialect, withDB(t, tg, name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = conn.Close()
		_, _ = admin.Exec("DROP DATABASE " + name)
		_ = admin.Close()
	})
	if err := pdb.Migrate(ctx, conn, tg.Dialect, db.Migrations); err != nil {
		t.Fatalf("migrar %s: %v", tg.Name, err)
	}
	return Env{Dialect: tg.Dialect, DB: conn, M: pdb.NewManager(conn)}
}

// bancoObrigatorio diz se um alvo inalcançável falha o teste (CI e "make backend-test") em vez de pulá-lo.
func bancoObrigatorio() bool {
	return os.Getenv("CI") == "true" || os.Getenv("TEST_DB_OBRIGATORIO") == "1"
}

// semBanco trata um alvo inalcançável: falha o teste se o banco é obrigatório e o pula se não é.
func semBanco(t testing.TB, obrigatorio bool, alvo string, err error) {
	t.Helper()
	if obrigatorio {
		t.Fatalf("%s indisponível (o banco de teste não subiu? rode 'make db-up'): %v", alvo, err)
		return
	}
	t.Skipf("%s indisponível (rode 'make db-up'): %v", alvo, err)
}

func withDB(t *testing.T, tg Target, name string) string {
	t.Helper()
	if tg.Dialect == pdb.Postgres {
		u, err := url.Parse(tg.DSN)
		if err != nil {
			t.Fatal(err)
		}
		u.Path = "/" + name
		return u.String()
	}
	cfg, err := mysql.ParseDSN(tg.DSN)
	if err != nil {
		t.Fatal(err)
	}
	cfg.DBName = name
	return cfg.FormatDSN()
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Exec roda SQL portável ("?" vira $n no PostgreSQL) — usado só para semear dados de outros módulos.
func (e Env) Exec(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := e.DB.Exec(pdb.Rebind(e.Dialect, q), args...); err != nil {
		t.Fatalf("semear: %v", err)
	}
}

func (e Env) SeedProduct(t *testing.T, id, sku string) {
	t.Helper()
	now := time.Now().UTC()
	e.Exec(t, `INSERT INTO products (id, name, sku, current_status, created_at, updated_at) VALUES (?, ?, ?, 'CREATED', ?, ?)`, id, "Produto "+sku, sku, now, now)
}

func (e Env) SeedEvent(t *testing.T, id, productID string) {
	t.Helper()
	now := time.Now().UTC()
	e.Exec(t, `INSERT INTO events (id, product_id, status, stage, occurred_at, recorded_at, client_event_id, created_at) VALUES (?, ?, 'CREATED', 'ORIGIN', ?, ?, ?, ?)`, id, productID, now, now, id, now)
}
