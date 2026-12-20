package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

// loginAs monta um login vindo da origem informada (a função de origem lê o cabeçalho X-Test-Origin).
func loginAs(t *testing.T, h http.Handler, origin, email, pass string) int {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"email": email, "password": pass})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(b))
	r.Header.Set("X-Test-Origin", origin)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code
}

func TestLoginContaSoAsFalhasPorOrigemEEmail(t *testing.T) {
	f := newSessFixture(t)
	const limit = 3
	mux := http.NewServeMux()
	NewHandler(f.svc, WithLoginFailureLimiter(httpx.NewRateLimiter(limit, time.Hour),
		func(r *http.Request) string { return r.Header.Get("X-Test-Origin") })).Register(mux)

	// login certo não gasta ficha: muitos logins seguidos continuam passando
	for i := 0; i < limit+2; i++ {
		if got := loginAs(t, mux, "A", "op@b.example", goodPass); got != http.StatusOK {
			t.Fatalf("login certo %d = %d, quero 200", i+1, got)
		}
	}
	// as falhas contam até o limite; depois, a origem fica barrada para esse e-mail, mesmo com a senha certa
	for i := 0; i < limit; i++ {
		if got := loginAs(t, mux, "A", "OP@b.example ", "senha-errada-qualquer"); got != http.StatusUnauthorized {
			t.Fatalf("falha %d = %d, quero 401", i+1, got)
		}
	}
	if got := loginAs(t, mux, "A", "op@b.example", goodPass); got != http.StatusTooManyRequests {
		t.Fatalf("depois de %d falhas = %d, quero 429", limit, got)
	}
	// quem errou em outra origem não trava o dono da conta
	if got := loginAs(t, mux, "B", "op@b.example", goodPass); got != http.StatusOK {
		t.Fatalf("outra origem = %d, quero 200", got)
	}
	// a mesma origem, com outro e-mail, segue livre
	if got := loginAs(t, mux, "A", "outro@b.example", "senha-errada-qualquer"); got != http.StatusUnauthorized {
		t.Fatalf("outro e-mail = %d, quero 401", got)
	}
}
