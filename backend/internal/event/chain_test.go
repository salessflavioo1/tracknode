package event

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

// decisão prova-v2-encadeada: a prova de cada evento leva o cadastro do produto e o hash da prova do evento anterior.
func TestCreateEncadeiaComOEventoAnterior(t *testing.T) {
	f := newFixture()
	first, err := f.svc.Create(context.Background(), input())
	if err != nil {
		t.Fatal(err)
	}
	if got := f.proofs.recorded[0]; got.PrevHash != "" || got.Product != snapshot {
		t.Fatalf("1º evento: elo = %q, produto = %+v; quero sem elo e com o cadastro", got.PrevHash, got.Product)
	}

	f.proofs.known = map[string]ProofInfo{first.ID: {Hash: "hash-do-primeiro"}}
	in := input()
	in.ClientEventID = "c1000000-0000-4000-a000-000000000002"
	if _, err := f.svc.Create(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	if got := f.proofs.recorded[1]; got.PrevHash != "hash-do-primeiro" || got.Product != snapshot {
		t.Fatalf("2º evento: elo = %q, produto = %+v", got.PrevHash, got.Product)
	}
}

// Evento anterior sem prova legível (apagada ou estragada no banco): recomeçar a corrente com elo vazio
// deixaria apagar o histórico anterior e o selo ainda dar Íntegro. Create recusa e não grava nada.
func TestCreateRecusaCorrenteQuebrada(t *testing.T) {
	f := newFixture()
	if _, err := f.svc.Create(context.Background(), input()); err != nil {
		t.Fatal(err)
	}
	in := input()
	in.ClientEventID = "c1000000-0000-4000-a000-000000000002"
	if _, err := f.svc.Create(context.Background(), in); !errors.Is(err, ErrBrokenChain) {
		t.Fatalf("erro = %v, quero ErrBrokenChain", err)
	}
	if len(f.proofs.recorded) != 1 {
		t.Fatalf("provas gravadas = %d, quero só a do 1º evento", len(f.proofs.recorded))
	}
}

// decisão sucessora-no-proofregistry: o reenvio confere o elo pela linha do tempo de agora; evento inexistente (prova órfã) não trava nada.
func TestPrevProofHashPelaLinhaDoTempo(t *testing.T) {
	f := newFixture()
	base := time.Date(2026, 12, 5, 14, 0, 0, 0, time.UTC)
	for i, id := range []string{"a", "b", "c"} {
		e := Event{ID: id, ProductID: pid, OccurredAt: base.Add(time.Duration(i) * time.Minute), ClientEventID: id}
		f.repo.byID[e.ID], f.repo.byClient[e.ClientEventID] = e, e
	}
	f.proofs.known = map[string]ProofInfo{"a": {Hash: "ha"}, "b": {Hash: "hb"}, "c": {Hash: "hc"}}
	ctx := context.Background()
	for id, want := range map[string]string{"a": "", "b": "ha", "c": "hb", "sumido": ""} {
		if got, err := f.svc.PrevProofHash(ctx, id); err != nil || got != want {
			t.Errorf("PrevProofHash(%s) = %q, %v; quero %q", id, got, err, want)
		}
	}
}

// Relógio que volta não pode inverter a ordem da linha do tempo, senão a corrente e a verificação divergem.
func TestCreateOccurredAtNuncaVoltaNoMesmoProduto(t *testing.T) {
	f := newFixture()
	first, err := f.svc.Create(context.Background(), input())
	if err != nil {
		t.Fatal(err)
	}
	f.proofs.known = map[string]ProofInfo{first.ID: {Hash: "hash-do-primeiro"}}
	f.svc.now = func() time.Time { return first.OccurredAt.Add(-time.Hour) }
	in := input()
	in.ClientEventID = "c1000000-0000-4000-a000-000000000002"
	second, err := f.svc.Create(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if !second.OccurredAt.After(first.OccurredAt) {
		t.Fatalf("2º evento em %s não vem depois do 1º (%s)", second.OccurredAt, first.OccurredAt)
	}
}

func TestListByProductPage(t *testing.T) {
	f := newFixture()
	base := time.Date(2026, 12, 5, 14, 0, 0, 0, time.UTC)
	for i := range 5 {
		e := Event{ID: string(rune('a' + i)), ProductID: pid, OccurredAt: base.Add(time.Duration(i) * time.Minute), ClientEventID: string(rune('a' + i))}
		f.repo.byID[e.ID], f.repo.byClient[e.ClientEventID] = e, e
	}

	page1, next, err := f.svc.ListByProductPage(context.Background(), emp, pid, Page{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page1) != 2 || page1[0].ID != "e" || page1[1].ID != "d" || next == nil || next.ID != "d" {
		t.Fatalf("1ª página = %v, cursor = %+v", ids(page1), next)
	}
	page2, next, _ := f.svc.ListByProductPage(context.Background(), emp, pid, Page{Limit: 2, After: next})
	page3, last, _ := f.svc.ListByProductPage(context.Background(), emp, pid, Page{Limit: 2, After: next})
	if ids(page2) != "cb" || ids(page3) != "a" || last != nil {
		t.Fatalf("páginas = %s, %s; cursor final = %+v", ids(page2), ids(page3), last)
	}

	all, next, _ := f.svc.ListByProductPage(context.Background(), emp, pid, Page{Limit: 10_000})
	if len(all) != 5 || next != nil {
		t.Fatalf("limite acima do teto: %d eventos, cursor %+v", len(all), next)
	}
}

func ids(es []Event) string {
	s := ""
	for _, e := range es {
		s += e.ID
	}
	return s
}

func TestHandlerListPaginaPorCursor(t *testing.T) {
	at := time.Date(2026, 12, 5, 14, 0, 0, 0, time.UTC)
	api := &fakeAPI{next: &Cursor{At: at, ID: "e9"}}
	w := httptest.NewRecorder()
	serve(api).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/products/p1/events?limit=7", nil))
	if w.Code != http.StatusOK || api.page.Limit != 7 || api.page.After != nil {
		t.Fatalf("status %d, página %+v", w.Code, api.page)
	}
	cursor := w.Header().Get(httpx.NextCursorHeader)
	if cursor == "" {
		t.Fatal("sem cabeçalho do próximo cursor")
	}

	w = httptest.NewRecorder()
	serve(api).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/products/p1/events?cursor="+cursor, nil))
	if w.Code != http.StatusOK || api.page.After == nil || api.page.After.ID != "e9" || !api.page.After.At.Equal(at) {
		t.Fatalf("cursor não voltou igual: status %d, página %+v", w.Code, api.page)
	}

	for _, q := range []string{"limit=0", "limit=abc", "cursor=***", "cursor=bm9wZQ"} {
		w = httptest.NewRecorder()
		serve(api).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/products/p1/events?"+q, nil))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("%s: status %d, quero 400", q, w.Code)
		}
	}
}
