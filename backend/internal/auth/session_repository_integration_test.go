package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
)

// h64 devolve um hash de 64 caracteres hexadecimais, como o SHA-256 real (a coluna é CHAR(64)).
func h64(c string) string { return strings.Repeat(c, 64) }

func newSessionRepo(e dbtest.Env) SessionRepository {
	if e.Dialect == db.Postgres {
		return NewPGRepository(e.M)
	}
	return NewMySQLRepository(e.M)
}

func TestSessionRepositoryContrato(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		users := newSQLRepo(e)
		sess := newSessionRepo(e)
		t0 := time.Date(2026, 12, 5, 14, 32, 10, 123456000, time.UTC)
		for _, u := range []User{
			{CompanyID: empInicial, ID: "u1", Email: "a@b.example", PasswordHash: "h", Role: RoleOperator, Active: true, CreatedAt: t0, UpdatedAt: t0},
			{CompanyID: empInicial, ID: "u2", Email: "c@d.example", PasswordHash: "h", Role: RoleAdmin, Active: true, CreatedAt: t0, UpdatedAt: t0},
		} {
			if err := users.Insert(ctx, u); err != nil {
				t.Fatal(err)
			}
		}
		mk := func(id, user, fam, hash string) RefreshToken {
			return RefreshToken{ID: id, UserID: user, FamilyID: fam, TokenHash: hash, CreatedAt: t0, ExpiresAt: t0.Add(24 * time.Hour)}
		}
		a, b, c := mk("t1", "u1", "f1", h64("a")), mk("t2", "u1", "f1", h64("b")), mk("t3", "u2", "f2", h64("c"))
		for _, rt := range []RefreshToken{a, b, c} {
			if err := sess.InsertRefresh(ctx, rt); err != nil {
				t.Fatalf("InsertRefresh: %v", err)
			}
		}

		t.Run("ida e volta", func(t *testing.T) {
			got, err := sess.FindRefreshByHash(ctx, h64("a"))
			if err != nil || got != a {
				t.Fatalf("got=%+v err=%v", got, err)
			}
			if got.ExpiresAt.Nanosecond() != 123456000 {
				t.Fatalf("perdeu µs: %v", got.ExpiresAt)
			}
		})
		t.Run("hash duplicado é recusado", func(t *testing.T) {
			if err := sess.InsertRefresh(ctx, mk("t9", "u1", "f9", h64("a"))); err == nil {
				t.Fatal("token_hash é UNIQUE")
			}
		})
		t.Run("desconhecido", func(t *testing.T) {
			if _, err := sess.FindRefreshByHash(ctx, "nada"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("erro = %v", err)
			}
		})
		t.Run("uso único e atômico", func(t *testing.T) {
			at := t0.Add(time.Minute)
			if ok, err := sess.MarkRefreshUsed(ctx, "t1", at); err != nil || !ok {
				t.Fatalf("primeiro uso: ok=%v err=%v", ok, err)
			}
			if ok, err := sess.MarkRefreshUsed(ctx, "t1", at.Add(time.Second)); err != nil || ok {
				t.Fatalf("segundo uso deveria falhar: ok=%v err=%v", ok, err)
			}
			got, _ := sess.FindRefreshByHash(ctx, h64("a"))
			if got.UsedAt == nil || !got.UsedAt.Equal(at) {
				t.Fatalf("UsedAt = %v, quero %v (o primeiro uso é o que vale)", got.UsedAt, at)
			}
		})
		t.Run("revogar a família não toca em outras", func(t *testing.T) {
			at := t0.Add(2 * time.Minute)
			if err := sess.RevokeFamily(ctx, "f1", at); err != nil {
				t.Fatal(err)
			}
			gb, _ := sess.FindRefreshByHash(ctx, h64("b"))
			gc, _ := sess.FindRefreshByHash(ctx, h64("c"))
			if gb.RevokedAt == nil || gc.RevokedAt != nil {
				t.Fatalf("f1 revogada=%v, f2 revogada=%v", gb.RevokedAt != nil, gc.RevokedAt != nil)
			}
			if ok, _ := sess.MarkRefreshUsed(ctx, "t2", at); ok {
				t.Fatal("token revogado não pode ser usado")
			}
		})
		t.Run("revogar todas as sessões do usuário", func(t *testing.T) {
			if err := sess.RevokeUserSessions(ctx, "u2", t0.Add(3*time.Minute)); err != nil {
				t.Fatal(err)
			}
			if gc, _ := sess.FindRefreshByHash(ctx, h64("c")); gc.RevokedAt == nil {
				t.Fatal("t3 deveria estar revogado")
			}
		})
	})
}
