package auth

import (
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
		{"escrita: auditor barrado", "Bearer acc:u1:AUDITOR", authn(RequireWrite()(ok)), 403},
		{"escrita: operador passa", "Bearer acc:u1:OPERATOR", authn(RequireWrite()(ok)), 204},
		{"admin: operador barrado", "Bearer acc:u1:OPERATOR", authn(RequireAdmin()(ok)), 403},
		{"admin: admin passa", "Bearer acc:u1:ADMIN", authn(RequireAdmin()(ok)), 204},
		{"guarda de perfil sem autenticar antes dá 401", "Bearer acc:u1:ADMIN", RequireAdmin()(ok), 401},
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
