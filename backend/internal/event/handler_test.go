package event

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

type fakeAPI struct {
	got  CreateInput
	ev   Event
	err  error
	page Page
	next *Cursor
}

func (f *fakeAPI) Create(_ context.Context, in CreateInput) (Event, error) {
	f.got = in
	return f.ev, f.err
}
func (f *fakeAPI) CreateMany(_ context.Context, in []CreateInput) ([]BatchResult, error) {
	return nil, f.err
}
func (f *fakeAPI) ListByProductPage(_ context.Context, _, _ string, p Page) ([]Event, *Cursor, error) {
	f.page = p
	return []Event{f.ev}, f.next, f.err
}

func serve(api *fakeAPI) http.Handler {
	mux := http.NewServeMux()
	pass := func(next http.Handler) http.Handler { return next }
	NewHandler(api, func(context.Context) string { return emp }).Register(mux, pass, pass)
	return mux
}

func post(h http.Handler, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/products/p1/events", strings.NewReader(body)))
	return w
}

const okBody = `{"status":"STORED","latitude":-2.5307,"longitude":-44.3068,"accuracyMeters":12.6,"clientEventId":"c1","recordedAt":"2026-12-05T11:32:10.5-03:00"}`

func TestCreateConverteUnidadesEEncaminha(t *testing.T) {
	api := &fakeAPI{ev: Event{ID: "e1", ProductID: "p1", Status: "STORED", OccurredAt: time.Date(2026, 12, 5, 14, 0, 0, 0, time.UTC),
		RecordedAt: time.Date(2026, 12, 5, 14, 0, 0, 0, time.UTC)}}
	w := post(serve(api), okBody)
	if w.Code != 201 {
		t.Fatalf("status %d: %s", w.Code, w.Body)
	}
	if api.got.ProductID != "p1" || *api.got.LatitudeE5 != -253070 || *api.got.LongitudeE5 != -4430680 || *api.got.AccuracyCm != 1260 {
		t.Fatalf("conversão: %+v", api.got)
	}
	if !api.got.RecordedAt.Equal(time.Date(2026, 12, 5, 14, 32, 10, 500000000, time.UTC)) {
		t.Fatalf("recordedAt = %v", api.got.RecordedAt)
	}
}

func TestCreateTraduzErros(t *testing.T) {
	tests := []struct {
		name string
		body string
		err  error
		want int
	}{
		{"corpo quebrado", `{`, nil, 400},
		{"campo desconhecido", `{"foo":1}`, nil, 400},
		{"recordedAt ruim", strings.Replace(okBody, "2026-12-05T11:32:10.5-03:00", "ontem", 1), nil, 422},
		{"coordenada absurda", strings.Replace(okBody, "-2.5307", "1e300", 1), nil, 422},
		{"regra de domínio", okBody, ErrInvalid, 422},
		{"produto inexistente", okBody, ErrProductNotFound, 404},
		{"clientEventId de outro produto", okBody, ErrClientEventConflict, 409},
		{"erro interno não vaza detalhe", okBody, errors.New("pq: connection refused 10.0.0.5"), 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := post(serve(&fakeAPI{err: tc.err}), tc.body)
			if w.Code != tc.want {
				t.Fatalf("status %d, quero %d: %s", w.Code, tc.want, w.Body)
			}
			if tc.want == 500 && strings.Contains(w.Body.String(), "10.0.0.5") {
				t.Fatal("erro interno vazou para o cliente")
			}
		})
	}
}

func TestToJSONExpoeProvaECoordenadas(t *testing.T) {
	lat, lon, acc := int64(-253070), int64(-4430680), int64(1260)
	j := toJSON(Event{ID: "e1", LatitudeE5: &lat, LongitudeE5: &lon, AccuracyCm: &acc, Proof: &ProofInfo{Hash: "abc", OnChainTxHash: ""}})
	b, _ := json.Marshal(j)
	for _, want := range []string{`"latitude":-2.5307`, `"longitude":-44.3068`, `"accuracyMeters":12.6`, `"transactionHash":"abc"`, `"onChainTxHash":null`, `"location":null`} {
		if !strings.Contains(string(b), want) {
			t.Fatalf("faltou %s em %s", want, b)
		}
	}
	if httpx.FormatTime(time.Time{}) == "" {
		t.Fatal("sanidade")
	}
}

func TestToFixed(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	nan := func() float64 { var z float64; return z / z }()
	tests := []struct {
		name      string
		lat, lon  *float64
		wantLat   int64
		wantOK    bool
		wantNilLa bool
	}{
		{"arredonda", f(-2.530705), f(1), -253071, true, false},
		{"ausente", nil, nil, 0, true, true},
		{"NaN recusado", f(nan), f(1), 0, false, true},
		{"enorme recusado", f(3e9), f(1), 0, false, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			la, _, _, ok := toFixed(tc.lat, tc.lon, nil)
			if ok != tc.wantOK || (tc.wantNilLa && la != nil) || (!tc.wantNilLa && ok && *la != tc.wantLat) {
				t.Fatalf("la=%v ok=%v", la, ok)
			}
		})
	}
}
