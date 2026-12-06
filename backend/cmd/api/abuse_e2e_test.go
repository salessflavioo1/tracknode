package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
	"github.com/salessflavioo1/tracknode/backend/internal/proof"
)

func abuseServer(t *testing.T, e dbtest.Env, opts routeOpts) *httptest.Server {
	t.Helper()
	a := newTestApp(t, e, &memChain{set: map[proof.Hash]bool{}})
	if _, err := a.bootstrapAdmin(context.Background(), "admin@tracknode.example", "senha-do-admin-1234"); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.routes(slog.New(slog.NewTextHandler(io.Discard, nil)), opts))
	t.Cleanup(srv.Close)
	return srv
}

// attempt faz um login; xff (opcional) simula o cabeçalho que um cliente ou proxy mandaria.
func attempt(t *testing.T, srv *httptest.Server, email, pass, xff string) (int, http.Header) {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"email": email, "password": pass})
	req, _ := http.NewRequest("POST", srv.URL+"/api/v1/auth/login", bytes.NewReader(b))
	if xff != "" {
		req.Header.Set("X-Forwarded-For", xff)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, res.Body)
	return res.StatusCode, res.Header
}

func TestLoginTemLimitePorIP(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		srv := abuseServer(t, e, routeOpts{RateLimit: true})
		for i := 1; i <= loginPerIP; i++ {
			if status, _ := attempt(t, srv, "admin@tracknode.example", "senha-errada-1234", ""); status != http.StatusUnauthorized {
				t.Fatalf("tentativa %d = %d, quero 401", i, status)
			}
		}
		status, h := attempt(t, srv, "admin@tracknode.example", "senha-do-admin-1234", "")
		if status != http.StatusTooManyRequests || h.Get("Retry-After") == "" {
			t.Fatalf("depois do limite = %d (Retry-After=%q), quero 429 — nem a senha certa passa", status, h.Get("Retry-After"))
		}
	})
}

func TestCabecalhoForjadoNaoBurlaOLimiteDeIP(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		// sem proxy declarado, X-Forwarded-For é ignorado: trocar o cabeçalho a cada tentativa não ajuda
		srv := abuseServer(t, e, routeOpts{RateLimit: true})
		for i := 1; i <= loginPerIP; i++ {
			attempt(t, srv, fmt.Sprintf("alvo%d@x.example", i), "qualquer-senha-123", fmt.Sprintf("198.51.100.%d", i))
		}
		if status, _ := attempt(t, srv, "outro@x.example", "qualquer-senha-123", "203.0.113.77"); status != http.StatusTooManyRequests {
			t.Fatalf("o IP forjado burlou o limite: status %d", status)
		}
	})
}

func TestLoginTemLimitePorEmailMesmoTrocandoDeIP(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		// o proxy (127.0.0.1) é confiável: cada tentativa vem de um "IP de cliente" diferente,
		// então o limite por IP nunca dispara, mas o do e-mail sim.
		srv := abuseServer(t, e, routeOpts{RateLimit: true, TrustedProxies: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}})
		for i := 1; i <= loginPerEmail; i++ {
			if status, _ := attempt(t, srv, "Admin@TrackNode.example", "senha-errada-1234", fmt.Sprintf("198.51.100.%d", i)); status != http.StatusUnauthorized {
				t.Fatalf("tentativa %d = %d, quero 401", i, status)
			}
		}
		if status, _ := attempt(t, srv, "admin@tracknode.example", "senha-do-admin-1234", "198.51.100.200"); status != http.StatusTooManyRequests {
			t.Fatalf("o e-mail (sem diferenciar maiúsculas) deveria estar travado: status %d", status)
		}
		// outro e-mail, outro IP: segue livre
		if status, _ := attempt(t, srv, "outro@x.example", "senha-errada-1234", "198.51.100.201"); status != http.StatusUnauthorized {
			t.Fatalf("outro e-mail não deve ser afetado: %d", status)
		}
	})
}

func TestRotaPublicaTemLimite(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		srv := abuseServer(t, e, routeOpts{RateLimit: true})
		url := srv.URL + "/api/v1/public/verifications/00000000-0000-4000-a000-000000000000"
		var last int
		for i := 0; i < publicPerIP+1; i++ {
			res, err := http.Get(url)
			if err != nil {
				t.Fatal(err)
			}
			_ = res.Body.Close()
			last = res.StatusCode
			if i < publicPerIP && last != http.StatusNotFound {
				t.Fatalf("requisição %d = %d, quero 404 (produto inexistente)", i+1, last)
			}
		}
		if last != http.StatusTooManyRequests {
			t.Fatalf("a %dª requisição deveria dar 429, deu %d", publicPerIP+1, last)
		}
	})
}

func TestSemLimiteNaoBarraNada(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		srv := abuseServer(t, e, routeOpts{})
		for i := 0; i < loginPerIP+5; i++ {
			if status, _ := attempt(t, srv, "admin@tracknode.example", "senha-errada-1234", ""); status != http.StatusUnauthorized {
				t.Fatalf("tentativa %d = %d", i+1, status)
			}
		}
	})
}

func TestCORSNaRotaReal(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		srv := abuseServer(t, e, routeOpts{CORSOrigins: []string{"https://verificar.tracknode.example"}})
		pre := func(origin string) *http.Response {
			req, _ := http.NewRequest("OPTIONS", srv.URL+"/api/v1/auth/login", nil)
			req.Header.Set("Origin", origin)
			req.Header.Set("Access-Control-Request-Method", "POST")
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = res.Body.Close()
			return res
		}
		if r := pre("https://verificar.tracknode.example"); r.StatusCode != 204 || r.Header.Get("Access-Control-Allow-Origin") == "" {
			t.Fatalf("origem liberada: %d %v", r.StatusCode, r.Header)
		}
		if r := pre("https://evil.example"); r.Header.Get("Access-Control-Allow-Origin") != "" {
			t.Fatalf("origem desconhecida foi liberada: %v", r.Header)
		}
	})
}
