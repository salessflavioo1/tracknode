package httpserver

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

func testLogger() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewJSONHandler(&buf, nil)), &buf
}

func TestRecovery(t *testing.T) {
	log, buf := testLogger()
	h := Recovery(log)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/boom" {
			panic("segredo interno")
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/boom", nil))
	if w.Code != 500 || !strings.Contains(w.Body.String(), `"code":"internal_error"`) || strings.Contains(w.Body.String(), "segredo") {
		t.Fatalf("code=%d body=%s", w.Code, w.Body)
	}
	if !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("content-type: %v", w.Header())
	}
	for _, want := range []string{"segredo interno", "/boom", `"metodo":"GET"`, "pilha"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("log sem %q: %s", want, buf)
		}
	}

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/ok", nil))
	if w.Code != 204 {
		t.Fatalf("servidor não seguiu respondendo: %d", w.Code)
	}
}

func TestRecoveryRespostaJaIniciada(t *testing.T) {
	log, _ := testLogger()
	h := Recovery(log)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		panic("depois do cabeçalho")
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 202 || w.Body.Len() != 0 {
		t.Fatalf("não devia reescrever: code=%d body=%s", w.Code, w.Body)
	}
}

func TestRecoveryRepassaErrAbortHandler(t *testing.T) {
	log, buf := testLogger()
	h := Recovery(log)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }))
	defer func() {
		if v := recover(); v != http.ErrAbortHandler {
			t.Fatalf("recover = %v, quero ErrAbortHandler", v)
		}
		if buf.Len() != 0 {
			t.Fatalf("aborto não deve ser logado como erro: %s", buf)
		}
	}()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
}

func TestSecurityHeaders(t *testing.T) {
	log, _ := testLogger()
	handlers := map[string]http.Handler{
		"200":   http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }),
		"404":   http.NotFoundHandler(),
		"500":   http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { httpx.InternalError(w) }),
		"panic": Recovery(log)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("x") })),
	}
	base := map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"Referrer-Policy":         "strict-origin-when-cross-origin",
		"Content-Security-Policy": DefaultCSP,
	}
	for name, inner := range handlers {
		t.Run(name, func(t *testing.T) {
			w := httptest.NewRecorder()
			SecurityHeaders(SecurityOptions{})(inner).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
			for k, v := range base {
				if got := w.Header().Get(k); got != v {
					t.Errorf("%s = %q, quero %q", k, got, v)
				}
			}
			if w.Header().Get("Permissions-Policy") == "" {
				t.Error("faltou Permissions-Policy")
			}
			if w.Header().Get("Strict-Transport-Security") != "" {
				t.Error("HSTS deve vir desligado por padrão")
			}
		})
	}
}

func TestSecurityHeadersOpcoes(t *testing.T) {
	tests := []struct {
		name     string
		opts     SecurityOptions
		wantCSP  string
		wantHSTS string
	}{
		{"padrão", SecurityOptions{}, DefaultCSP, ""},
		{"CSP própria", SecurityOptions{CSP: "default-src 'none'"}, "default-src 'none'", ""},
		{"HSTS ligado", SecurityOptions{HSTSMaxAge: 365 * 24 * time.Hour}, DefaultCSP, "max-age=31536000; includeSubDomains"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			SecurityHeaders(tc.opts)(http.NotFoundHandler()).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
			if got := w.Header().Get("Content-Security-Policy"); got != tc.wantCSP {
				t.Errorf("CSP = %q", got)
			}
			if got := w.Header().Get("Strict-Transport-Security"); got != tc.wantHSTS {
				t.Errorf("HSTS = %q", got)
			}
		})
	}
}

func TestLimitBodyMiddleware(t *testing.T) {
	h := LimitBodyMiddleware(4)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.ReadAll(r.Body); err != nil {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
		}
	}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/", strings.NewReader("12345")))
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("code=%d", w.Code)
	}
}

func TestNew(t *testing.T) {
	h := http.NotFoundHandler()
	def := New(h, Options{Addr: ":0"})
	if def.ReadHeaderTimeout != DefaultReadHeaderTimeout || def.ReadTimeout != DefaultReadTimeout ||
		def.WriteTimeout != DefaultWriteTimeout || def.IdleTimeout != DefaultIdleTimeout ||
		def.MaxHeaderBytes != DefaultMaxHeaderBytes || def.Addr != ":0" || def.Handler == nil {
		t.Fatalf("padrões: %+v", def)
	}
	got := New(h, Options{ReadHeaderTimeout: time.Second, ReadTimeout: 2 * time.Second,
		WriteTimeout: 3 * time.Second, IdleTimeout: 4 * time.Second, MaxHeaderBytes: 1024})
	if got.ReadHeaderTimeout != time.Second || got.ReadTimeout != 2*time.Second ||
		got.WriteTimeout != 3*time.Second || got.IdleTimeout != 4*time.Second || got.MaxHeaderBytes != 1024 {
		t.Fatalf("sobrescritos: %+v", got)
	}
}
