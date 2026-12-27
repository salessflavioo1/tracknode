package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMiddlewareAutenticacaoEPerfis(t *testing.T) {
	f := newSessFixture(t)
	reached := false
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
		if c, has := ClaimsFrom(r.Context()); !has || c.UserID == "" {
			t.Error("o handler deveria receber as claims no contexto")
		}
		w.WriteHeader(http.StatusNoContent)
	})
	authn := f.svc.Authenticated()
	tests := []struct {
		name   string
		header string
		chain  http.Handler
		want   int
	}{
		{"sem cabeçalho", "", authn(ok), 401},
		{"esquema errado", "Basic abc", authn(ok), 401},
		{"Bearer vazio", "Bearer  ", authn(ok), 401},
		{"token lixo", "Bearer lixo", authn(ok), 401},
		{"perfil inexistente no token", "Bearer acc:u1:ROOT", authn(ok), 401},
		{"leitura: auditor passa", "Bearer acc:u1:AUDITOR", authn(ok), 204},
		{"bearer minúsculo também vale", "bearer acc:u1:AUDITOR", authn(ok), 204},
		{"guarda de perfil sem autenticar antes dá 401", "Bearer acc:u1:OPERATOR", f.svc.RequireActiveWrite()(ok), 401},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reached = false
			r := httptest.NewRequest("GET", "/", nil)
			if tc.header != "" {
				r.Header.Set("Authorization", tc.header)
			}
			w := httptest.NewRecorder()
			tc.chain.ServeHTTP(w, r)
			if w.Code != tc.want || reached != (tc.want == 204) {
				t.Fatalf("status=%d alcançou=%v, quero %d", w.Code, reached, tc.want)
			}
			if tc.want == 401 && w.Header().Get("WWW-Authenticate") == "" {
				t.Fatal("401 deve trazer WWW-Authenticate")
			}
		})
	}
}

// N1: o perfil do token pode estar até 15 min atrasado; a guarda de admin vale pelo banco.
func TestRequireActiveAdminConfereNoBanco(t *testing.T) {
	f := newSessFixture(t)
	adm, err := f.svc.CreateUser(context.Background(), emp, "adm@b.example", goodPass, RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}
	var gotRole Role
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := ClaimsFrom(r.Context())
		gotRole = c.Role
		w.WriteHeader(http.StatusNoContent)
	})
	chain := f.svc.Authenticated()(f.svc.RequireActiveAdmin()(ok))
	tests := []struct {
		name  string
		token string
		banco func(u *User) // estado atual no banco
		want  int
	}{
		{"admin ativo passa", "acc:" + adm.ID + ":ADMIN", func(*User) {}, 204},
		{"desativado com token de admin: 401", "acc:" + adm.ID + ":ADMIN", func(u *User) { u.Active = false }, 401},
		{"rebaixado com token de admin: 403", "acc:" + adm.ID + ":ADMIN", func(u *User) { u.Role = RoleOperator }, 403},
		{"usuário apagado: 401", "acc:nao-existe:ADMIN", func(*User) {}, 401},
		{"operador com token de operador: 403", "acc:" + f.user.ID + ":OPERATOR", func(*User) {}, 403},
		{"promovido com token antigo de operador passa", "acc:" + adm.ID + ":OPERATOR", func(*User) {}, 204},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := adm
			tc.banco(&u)
			f.repo.byID[adm.ID] = u
			gotRole = ""
			r := httptest.NewRequest("GET", "/", nil)
			r.Header.Set("Authorization", "Bearer "+tc.token)
			w := httptest.NewRecorder()
			chain.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status=%d, quero %d", w.Code, tc.want)
			}
			if tc.want == 204 && gotRole != RoleAdmin {
				t.Fatalf("as claims devem seguir com o perfil do banco, veio %q", gotRole)
			}
		})
	}
}

// decisão perfil-conferido-no-banco: gravar produto ou evento também vale pelo perfil do banco, não pelo do token.
func TestRequireActiveWriteConfereNoBanco(t *testing.T) {
	f := newSessFixture(t)
	op := f.user // OPERATOR no banco
	var gotRole Role
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, _ := ClaimsFrom(r.Context())
		gotRole = c.Role
		w.WriteHeader(http.StatusNoContent)
	})
	chain := f.svc.Authenticated()(f.svc.RequireActiveWrite()(ok))
	tests := []struct {
		name  string
		token string
		banco func(u *User)
		want  int
		role  Role
	}{
		{"operador ativo passa", "acc:" + op.ID + ":OPERATOR", func(*User) {}, 204, RoleOperator},
		{"admin passa", "acc:" + op.ID + ":OPERATOR", func(u *User) { u.Role = RoleAdmin }, 204, RoleAdmin},
		{"rebaixado a auditor com token de operador: 403", "acc:" + op.ID + ":OPERATOR", func(u *User) { u.Role = RoleAuditor }, 403, ""},
		{"desativado com token de operador: 401", "acc:" + op.ID + ":OPERATOR", func(u *User) { u.Active = false }, 401, ""},
		{"usuário apagado: 401", "acc:nao-existe:OPERATOR", func(*User) {}, 401, ""},
		{"promovido de auditor com token antigo passa", "acc:" + op.ID + ":AUDITOR", func(*User) {}, 204, RoleOperator},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := op
			tc.banco(&u)
			f.repo.byID[op.ID] = u
			gotRole = ""
			r := httptest.NewRequest("POST", "/", nil)
			r.Header.Set("Authorization", "Bearer "+tc.token)
			w := httptest.NewRecorder()
			chain.ServeHTTP(w, r)
			if w.Code != tc.want || gotRole != tc.role {
				t.Fatalf("status=%d perfil=%q, quero %d %q", w.Code, gotRole, tc.want, tc.role)
			}
		})
	}
}
