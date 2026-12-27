package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// decisão empresas-isoladas

func TestGestaoDeUsuariosFicaNaEmpresa(t *testing.T) {
	ctx := context.Background()
	s, repo, _ := newSvc(t)
	a, _ := s.CreateUser(ctx, "emp-a", "a@b.example", goodPass, RoleAdmin)
	b, _ := s.CreateUser(ctx, "emp-b", "b@b.example", goodPass, RoleAdmin)

	t.Run("não edita conta de outra empresa", func(t *testing.T) {
		if _, err := s.UpdateUser(ctx, a.ID, b.ID, UserPatch{Active: ptr(false)}); !errors.Is(err, ErrNotFound) {
			t.Fatalf("erro = %v, quero ErrNotFound", err)
		}
		if !repo.byID[b.ID].Active {
			t.Fatal("a conta da outra empresa mudou")
		}
	})
	t.Run("a conta criada é da empresa de quem pede", func(t *testing.T) {
		u, err := s.CreateUserAs(ctx, a.ID, "op@b.example", goodPass, RoleOperator)
		if err != nil || u.CompanyID != "emp-a" {
			t.Fatalf("u=%+v err=%v", u, err)
		}
		us, _ := s.List(ctx, "emp-b")
		if len(us) != 1 || us[0].ID != b.ID {
			t.Fatalf("emp-b vê %v", us)
		}
	})
	t.Run("ninguém vira plataforma pela API", func(t *testing.T) {
		if _, err := s.CreateUserAs(ctx, a.ID, "p@b.example", goodPass, RolePlatform); !errors.Is(err, ErrInvalid) {
			t.Fatalf("criar: %v", err)
		}
		op, _ := s.CreateUser(ctx, "emp-a", "op2@b.example", goodPass, RoleOperator)
		if _, err := s.UpdateUser(ctx, a.ID, op.ID, UserPatch{Role: ptr(RolePlatform)}); !errors.Is(err, ErrInvalid) {
			t.Fatalf("promover: %v", err)
		}
	})
}

func TestEmpresaDesativadaBloqueiaAEquipe(t *testing.T) {
	ctx := context.Background()
	f := newSessFixture(t)
	sess, err := f.svc.Login(ctx, "op@b.example", goodPass)
	if err != nil {
		t.Fatal(err)
	}
	f.svc.companies = fakeCompanies{inactive: map[string]bool{emp: true}}

	if _, err := f.svc.Login(ctx, "op@b.example", goodPass); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("login = %v", err)
	}
	if _, err := f.svc.Refresh(ctx, sess.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("refresh = %v", err)
	}
	h := f.svc.Authenticated()(f.svc.RequireActiveWrite()(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })))
	r := httptest.NewRequest("POST", "/", nil)
	r.Header.Set("Authorization", "Bearer acc:"+f.user.ID+":OPERATOR")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatalf("gravação com token antigo = %d, quero 401", w.Code)
	}
}

func TestContaDaPlataforma(t *testing.T) {
	ctx := context.Background()
	s, repo, _ := newSvc(t)
	if ok, err := s.EnsurePlatformUser(ctx, "Dono@b.example", goodPass); !ok || err != nil {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if ok, err := s.EnsurePlatformUser(ctx, "dono@b.example", goodPass); ok || err != nil {
		t.Fatalf("repetir não cria outra: ok=%v err=%v", ok, err)
	}
	old, err := s.Login(ctx, "dono@b.example", goodPass)
	if err != nil {
		t.Fatal(err)
	}
	const newPass = "outra-senha-longa-2"
	if ok, err := s.EnsurePlatformUser(ctx, "dono@b.example", newPass); ok || err != nil {
		t.Fatalf("trocar a senha: ok=%v err=%v", ok, err)
	}
	if _, err := s.Login(ctx, "dono@b.example", goodPass); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("a senha antiga continua valendo: %v", err)
	}
	if _, err := s.Refresh(ctx, old.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("a sessão antiga continua viva: %v", err)
	}
	u, _ := repo.FindByEmail(ctx, "dono@b.example")
	if u.CompanyID != "" || u.Role != RolePlatform || u.PasswordHash != "h:"+newPass {
		t.Fatalf("u=%+v", u)
	}
	if _, err := s.CreateUserAs(ctx, u.ID, "x@b.example", goodPass, RoleOperator); !errors.Is(err, ErrForbidden) {
		t.Fatalf("a plataforma não gere a equipe de empresas: %v", err)
	}
	if _, err := s.CreateUser(ctx, emp, "adm@b.example", goodPass, RoleAdmin); err != nil {
		t.Fatal(err)
	}
	if _, err := s.EnsurePlatformUser(ctx, "adm@b.example", goodPass); !errors.Is(err, ErrEmailConflict) {
		t.Fatalf("conta de empresa não vira plataforma: %v", err)
	}
}

func TestClaimsCoerentes(t *testing.T) {
	for _, tc := range []struct {
		c  Claims
		ok bool
	}{
		{Claims{CompanyID: emp, Role: RoleAdmin}, true},
		{Claims{Role: RoleAdmin}, false}, // token de antes de haver empresas: o cliente renova
		{Claims{Role: RolePlatform}, true},
		{Claims{CompanyID: emp, Role: RolePlatform}, false},
		{Claims{CompanyID: emp, Role: "ROOT"}, false},
	} {
		if got := tc.c.consistent(); got != tc.ok {
			t.Errorf("%+v = %v, quero %v", tc.c, got, tc.ok)
		}
	}
	j, _ := NewJWTAccessTokens(testSecret)
	tok, _, _ := j.Issue(Claims{UserID: "u1", CompanyID: emp, Role: RoleAdmin}, time.Minute)
	if c, err := j.Parse(tok); err != nil || c.CompanyID != emp {
		t.Fatalf("a empresa deve ir e voltar no token: %+v %v", c, err)
	}
}
