package verification

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

type fixedReport struct{}

func (fixedReport) Verify(context.Context, string) (Report, error) {
	return Report{Seal: SealNone}, nil
}

// O chain id leva a página ao explorador da rede certa; sem blockchain, vai null e a página não mostra link.
func TestRelatorioLevaChainID(t *testing.T) {
	noop := func(next http.Handler) http.Handler { return next }
	for _, c := range []struct {
		name    string
		chainID int64
		want    any
	}{
		{"Sepolia", 11155111, float64(11155111)},
		{"blockchain desligada", 0, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			mux := http.NewServeMux()
			NewHandler(fixedReport{}, c.chainID).Register(mux, httpx.Middleware(noop))
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/public/verifications/00000000-0000-4000-a000-000000000000", nil))
			var body map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != 200 {
				t.Fatalf("%d %s", w.Code, w.Body)
			}
			if got, ok := body["chainId"]; !ok || got != c.want {
				t.Errorf("chainId = %v (presente: %v), quero %v", got, ok, c.want)
			}
		})
	}
}
