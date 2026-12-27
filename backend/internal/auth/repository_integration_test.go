package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
)

func newSQLRepo(e dbtest.Env) Repository {
	if e.Dialect == db.Postgres {
		return NewPGRepository(e.M)
	}
	return NewMySQLRepository(e.M)
}

// empInicial é a empresa criada pela migration 0007.
const empInicial = "00000000-0000-4000-8000-000000000001"

func TestRepositoryContrato(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		repo := newSQLRepo(e)
		t0 := time.Date(2026, 12, 5, 14, 32, 10, 123456000, time.UTC)
		mk := func(id, email string, role Role) User {
			return User{ID: id, CompanyID: empInicial, Email: email, PasswordHash: "$2a$12$hash", Role: role, Active: true, CreatedAt: t0, UpdatedAt: t0}
		}
		admin := mk("11111111-1111-4111-a111-111111111111", "admin@tracknode.example", RoleAdmin)
		op := mk("22222222-2222-4222-a222-222222222222", "operador@tracknode.example", RoleOperator)
		for _, u := range []User{op, admin} {
			if err := repo.Insert(ctx, u); err != nil {
				t.Fatalf("Insert: %v", err)
			}
		}

		t.Run("ida e volta", func(t *testing.T) {
			got, err := repo.FindByEmail(ctx, "admin@tracknode.example")
			if err != nil || got != admin {
				t.Fatalf("got=%+v err=%v", got, err)
			}
		})
		t.Run("e-mail duplicado", func(t *testing.T) {
			dup := mk("33333333-3333-4333-a333-333333333333", "admin@tracknode.example", RoleAuditor)
			if err := repo.Insert(ctx, dup); !errors.Is(err, ErrEmailConflict) {
				t.Fatalf("erro = %v, quero ErrEmailConflict", err)
			}
		})
		t.Run("lista ordenada por e-mail", func(t *testing.T) {
			us, err := repo.List(ctx, empInicial)
			if err != nil || len(us) != 2 || us[0].Email != admin.Email || us[1].Email != op.Email {
				t.Fatalf("us=%v err=%v", us, err)
			}
		})
		t.Run("atualiza senha, perfil e situação", func(t *testing.T) {
			up := op
			up.PasswordHash, up.Role, up.Active, up.UpdatedAt = "$2a$12$novo", RoleAuditor, false, t0.Add(time.Hour)
			if err := repo.Update(ctx, up); err != nil {
				t.Fatal(err)
			}
			got, _ := repo.FindByID(ctx, op.ID)
			if got != up {
				t.Fatalf("got=%+v want=%+v", got, up)
			}
			if err := repo.Update(ctx, got); err != nil {
				t.Fatalf("regravar o mesmo valor falhou: %v", err)
			}
		})
		t.Run("não encontrado", func(t *testing.T) {
			if _, err := repo.FindByID(ctx, "nada"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("erro = %v", err)
			}
			if err := repo.Update(ctx, mk("nada", "x@y.example", RoleAdmin)); !errors.Is(err, ErrNotFound) {
				t.Fatalf("Update erro = %v", err)
			}
		})
		t.Run("perfil fora da lista é recusado pelo banco", func(t *testing.T) {
			bad := mk("44444444-4444-4444-a444-444444444444", "bad@tracknode.example", Role("ROOT"))
			if err := repo.Insert(ctx, bad); err == nil {
				t.Fatal("o CHECK de role deveria recusar ROOT")
			}
		})
	})
}
