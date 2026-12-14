package httpx

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TC-01 (achado dos testes de contrato, corrigido em 2026-12-14): 404 e 405 do ServeMux vinham em text/plain.
func TestRouteErrorsAsJSON(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/products/{id}", func(w http.ResponseWriter, _ *http.Request) {
		JSON(w, http.StatusOK, map[string]string{"ok": "sim"})
	})
	mux.HandleFunc("POST /api/v1/products/{id}", func(w http.ResponseWriter, _ *http.Request) {})
	h := RouteErrorsAsJSON(mux)

	tests := []struct {
		name, method, path string
		want               int
		code, allow        string
	}{
		{"rota existente passa direto", "GET", "/api/v1/products/x", 200, "", ""},
		{"rota inexistente", "GET", "/api/v1/nao-existe", 404, "not_found", ""},
		{"método errado", "DELETE", "/api/v1/products/x", 405, "method_not_allowed", "GET, HEAD, POST"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.want {
				t.Fatalf("status %d, quero %d: %s", w.Code, tc.want, w.Body)
			}
			if !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
				t.Fatalf("Content-Type = %q, quero JSON", w.Header().Get("Content-Type"))
			}
			if tc.code != "" {
				var body errorBody
				if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.Error.Code != tc.code || body.Error.Message == "" {
					t.Fatalf("corpo = %s (err %v), quero envelope com code %q", w.Body, err, tc.code)
				}
			}
			if got := w.Header().Get("Allow"); got != tc.allow {
				t.Errorf("Allow = %q, quero %q", got, tc.allow)
			}
		})
	}
}
