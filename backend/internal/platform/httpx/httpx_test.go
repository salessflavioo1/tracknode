package httpx

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDecode(t *testing.T) {
	type in struct {
		Name string `json:"name"`
	}
	tests := []struct {
		name, body string
		wantErr    string
	}{
		{"ok", `{"name":"x"}`, ""},
		{"campo desconhecido", `{"nome":"x"}`, "JSON inválido"},
		{"JSON quebrado", `{"name":`, "JSON inválido"},
		{"dois objetos", `{"name":"a"}{"name":"b"}`, "único objeto"},
		{"lixo depois do objeto", `{"name":"a"} xxx`, "único objeto"},
		{"maior que o limite", `{"name":"` + strings.Repeat("a", 100) + `"}`, "maior que"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
			var v in
			err := Decode(httptest.NewRecorder(), r, &v, 64)
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("erro = %v, quero conter %q", err, tc.wantErr)
			}
		})
	}
}

func TestErrorTemCorpoPadrao(t *testing.T) {
	w := httptest.NewRecorder()
	Error(w, http.StatusConflict, "sku_conflict", "SKU já cadastrado")
	if w.Code != 409 || !strings.Contains(w.Body.String(), `"error":{"code":"sku_conflict","message":"SKU já cadastrado"}`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w.Header().Get("Cache-Control") != "no-store" || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("cabeçalhos: %v", w.Header())
	}
}

func TestLimitBody(t *testing.T) {
	tests := []struct {
		name, body string
		tooBig     bool
	}{
		{"dentro do limite", "12345", false},
		{"no limite", "1234567890", false},
		{"acima do limite", "12345678901", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/", strings.NewReader(tc.body))
			LimitBody(httptest.NewRecorder(), r, 10)
			_, err := io.ReadAll(r.Body)
			if IsBodyTooLarge(err) != tc.tooBig || (!tc.tooBig && err != nil) {
				t.Fatalf("err = %v, tooBig esperado %v", err, tc.tooBig)
			}
		})
	}
}

func TestChainAplicaDeForaParaDentro(t *testing.T) {
	var order []string
	mk := func(n string) Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { order = append(order, n); next.ServeHTTP(w, r) })
		}
	}
	Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { order = append(order, "h") }), mk("a"), mk("b")).
		ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
	if strings.Join(order, "") != "abh" {
		t.Fatalf("ordem = %v", order)
	}
}

func TestFormatTimeUsaMicrossegundosEmUTC(t *testing.T) {
	loc := time.FixedZone("BRT", -3*3600)
	got := FormatTime(time.Date(2026, 12, 5, 11, 32, 10, 120000000, loc))
	if got != "2026-12-05T14:32:10.120000Z" {
		t.Fatalf("got %s", got)
	}
}

func TestPtr(t *testing.T) {
	if Ptr("") != nil || *Ptr("a") != "a" {
		t.Fatal("Ptr deve devolver nil só para vazio")
	}
}
