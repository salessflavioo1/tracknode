package verification

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

type fakeProducts struct {
	err   error
	calls int
}

func (f *fakeProducts) Get(_ context.Context, id string) (ProductInfo, error) {
	f.calls++
	return ProductInfo{ID: id, Name: "Café"}, f.err
}

type fakeEvents struct{ list []EventInfo }

func (f fakeEvents) ListByProduct(context.Context, string) ([]EventInfo, error) { return f.list, nil }

type fakeVerifier struct {
	bySeal map[string]Seal
	err    error
	delay  time.Duration

	mu        sync.Mutex
	calls     int
	active    int
	maxActive int
	prevOf    map[string]string // id do evento → elo anterior recebido
	product   ProductInfo
}

func (f *fakeVerifier) Verify(ctx context.Context, p ProductInfo, e EventInfo, prev string) (Check, error) {
	f.mu.Lock()
	if f.prevOf == nil {
		f.prevOf = map[string]string{}
	}
	f.prevOf[e.ID], f.product = prev, p
	f.calls++
	f.active++
	f.maxActive = max(f.maxActive, f.active)
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		f.active--
		f.mu.Unlock()
	}()
	if f.delay > 0 {
		select {
		case <-time.After(f.delay):
		case <-ctx.Done():
			return Check{}, ctx.Err()
		}
	}
	return Check{Seal: f.bySeal[e.ID]}, f.err
}

func TestEventosVerificadosEmParaleloComLimiteEMantendoAOrdem(t *testing.T) {
	var evs []EventInfo
	seals := map[string]Seal{}
	for i := 0; i < 3*verifyParallelism; i++ {
		id := fmt.Sprintf("e%02d", i)
		evs = append(evs, EventInfo{ID: id})
		seals[id] = SealIntact
	}
	v := &fakeVerifier{bySeal: seals, delay: 30 * time.Millisecond}
	svc := NewService(&fakeProducts{}, fakeEvents{evs}, v)

	start := time.Now()
	r, err := svc.Verify(context.Background(), "p1")
	took := time.Since(start)
	if err != nil || r.Seal != SealIntact {
		t.Fatalf("seal=%s err=%v", r.Seal, err)
	}
	// em série seriam 24 x 30ms = 720ms; com 8 por vez, 3 rodadas
	if took > 400*time.Millisecond {
		t.Fatalf("verificação em série? levou %v", took)
	}
	if v.maxActive < 2 || v.maxActive > verifyParallelism {
		t.Fatalf("simultâneas = %d, quero entre 2 e %d", v.maxActive, verifyParallelism)
	}
	for i, er := range r.Events {
		if er.Event.ID != evs[i].ID {
			t.Fatalf("ordem da linha do tempo perdida na posição %d: %s", i, er.Event.ID)
		}
	}
}

func newSvc(seals map[string]Seal) (*Service, *fakeProducts, *fakeVerifier) {
	var evs []EventInfo
	for id := range seals {
		evs = append(evs, EventInfo{ID: id})
	}
	p, v := &fakeProducts{}, &fakeVerifier{bySeal: seals}
	return NewService(p, fakeEvents{evs}, v), p, v
}

func TestSeloGeralEOPiorDosEventos(t *testing.T) {
	tests := []struct {
		name  string
		seals map[string]Seal
		want  Seal
	}{
		{"sem eventos não tem o que verificar", map[string]Seal{}, SealNone},
		{"todos íntegros", map[string]Seal{"a": SealIntact, "b": SealIntact}, SealIntact},
		{"um pendente rebaixa para pendente", map[string]Seal{"a": SealIntact, "b": SealPending}, SealPending},
		{"um adulterado basta", map[string]Seal{"a": SealIntact, "b": SealPending, "c": SealTampered}, SealTampered},
		{"só adulterado", map[string]Seal{"a": SealTampered}, SealTampered},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, _, _ := newSvc(tc.seals)
			r, err := svc.Verify(context.Background(), "p1")
			if err != nil || r.Seal != tc.want || len(r.Events) != len(tc.seals) {
				t.Fatalf("seal=%s err=%v eventos=%d, quero %s", r.Seal, err, len(r.Events), tc.want)
			}
		})
	}
}

func TestProdutoInexistente(t *testing.T) {
	svc, p, _ := newSvc(nil)
	p.err = ErrProductNotFound
	if _, err := svc.Verify(context.Background(), "p1"); !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("erro = %v", err)
	}
}

func TestFalhaDoVerificadorPropaga(t *testing.T) {
	svc, _, v := newSvc(map[string]Seal{"a": SealIntact})
	v.err = errors.New("banco caiu")
	if _, err := svc.Verify(context.Background(), "p1"); err == nil {
		t.Fatal("falha ao verificar não pode virar selo verde")
	}
}

func TestCacheCurtoPoupaABlockchain(t *testing.T) {
	svc, p, v := newSvc(map[string]Seal{"a": SealIntact, "b": SealIntact})
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	for i := 0; i < 5; i++ {
		if _, err := svc.Verify(context.Background(), "p1"); err != nil {
			t.Fatal(err)
		}
	}
	if p.calls != 1 || v.calls != 2 {
		t.Fatalf("dentro do TTL deveria verificar uma vez só: produto=%d verificações=%d", p.calls, v.calls)
	}
	now = now.Add(defaultCacheTTL + time.Second)
	_, _ = svc.Verify(context.Background(), "p1")
	if p.calls != 2 || v.calls != 4 {
		t.Fatalf("depois do TTL deveria verificar de novo: produto=%d verificações=%d", p.calls, v.calls)
	}
	svc.WithCacheTTL(0)
	now = now.Add(defaultCacheTTL + time.Second) // a entrada anterior (TTL antigo) já expirou
	_, _ = svc.Verify(context.Background(), "p1")
	_, _ = svc.Verify(context.Background(), "p1")
	if p.calls != 4 {
		t.Fatalf("TTL 0 desliga o cache (esperava 4 consultas ao produto no total): produto=%d", p.calls)
	}
}

func TestCacheNaoCresceSemLimite(t *testing.T) {
	svc, _, _ := newSvc(map[string]Seal{"a": SealIntact})
	for i := 0; i < maxCacheEntries+50; i++ {
		_, _ = svc.Verify(context.Background(), string(rune('a'+i%26))+time.Duration(i).String())
	}
	if len(svc.cache) > maxCacheEntries {
		t.Fatalf("cache com %d entradas, limite %d", len(svc.cache), maxCacheEntries)
	}
}
