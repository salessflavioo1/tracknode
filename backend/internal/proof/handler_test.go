package proof

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeAPI struct {
	st  Status
	err error
}

func (f fakeAPI) Status(context.Context, string) (Status, error) { return f.st, f.err }

func get(api fakeAPI) *httptest.ResponseRecorder { return getOnChain(api, 11155111) }

func getOnChain(api fakeAPI, chainID int64) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	NewHandler(api, chainID, func(context.Context) string { return "emp-1" }).Register(mux, func(next http.Handler) http.Handler { return next })
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/blockchain/status", nil))
	return w
}

func TestStatusHandlerJSON(t *testing.T) {
	block := uint64(7812450)
	w := get(fakeAPI{st: Status{Enabled: true, Reachable: true, ContractVerified: true, CurrentBlock: &block, TotalProofs: 12, RegisteredProofs: 10, PendingProofs: 2, RegistrationFailures: 1}})
	if w.Code != 200 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	for _, want := range []string{`"enabled":true`, `"reachable":true`, `"contractVerified":true`, `"currentBlock":7812450`, `"totalProofs":12`, `"registeredProofs":10`, `"pendingProofs":2`, `"registrationFailures":1`, `"chainId":11155111`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("faltou %s em %s", want, w.Body)
		}
	}
}

func TestStatusHandlerBlocoNuloQuandoARedeNaoResponde(t *testing.T) {
	w := get(fakeAPI{st: Status{Enabled: true, TotalProofs: 3, PendingProofs: 3}})
	if !strings.Contains(w.Body.String(), `"currentBlock":null`) || !strings.Contains(w.Body.String(), `"reachable":false`) {
		t.Fatalf("corpo: %s", w.Body)
	}
}

func TestStatusHandlerSemRedeQuandoABlockchainEstaDesligada(t *testing.T) {
	if w := getOnChain(fakeAPI{}, 0); !strings.Contains(w.Body.String(), `"chainId":null`) {
		t.Fatalf("corpo: %s", w.Body)
	}
}

func TestStatusHandlerNaoVazaErroInterno(t *testing.T) {
	w := get(fakeAPI{err: errors.New("pq: connection refused 10.0.0.5")})
	if w.Code != 500 || strings.Contains(w.Body.String(), "10.0.0.5") {
		t.Fatalf("status %d corpo %s", w.Code, w.Body)
	}
}
