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
	successor map[string]SuccessorCheck // id do evento → o que a blockchain diz da sucessora
	succErr   error
	succOf    []string // eventos cuja sucessora foi consultada
}

func (f *fakeVerifier) CheckSuccessor(_ context.Context, e EventInfo) (SuccessorCheck, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.succOf = append(f.succOf, e.ID)
	return f.successor[e.ID], f.succErr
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
	s := f.bySeal[e.ID]
	return Check{Seal: s, LocalMatches: s == SealIntact || s == SealPending, OnChainChecked: s == SealIntact}, f.err
}

// eventosQueMudam devolve [first] na primeira leitura e [then] nas seguintes (um evento novo chegando no meio).
type eventosQueMudam struct {
	first, then []EventInfo
	reads       int
}

func (f *eventosQueMudam) ListByProduct(context.Context, string) ([]EventInfo, error) {
	f.reads++
	if f.reads == 1 {
		return f.first, nil
	}
	return f.then, nil
}

// decisão sucessora-no-proofregistry: a sucessora anotada on-chain de cada evento tem de ser o evento seguinte da linha do tempo (nenhum, no topo).
func TestFimDaCorrenteConferidoNaBlockchain(t *testing.T) {
	e2, e1 := EventInfo{ID: "e2", ProofHash: "h2"}, EventInfo{ID: "e1", ProofHash: "h1"}
	seals := map[string]Seal{"e1": SealIntact, "e2": SealIntact}
	tests := []struct {
		name      string
		successor map[string]SuccessorCheck
		then      []EventInfo // a linha do tempo na releitura
		want      [2]Seal     // topo (e2), anterior (e1)
	}{
		{"corrente certa: íntegro", map[string]SuccessorCheck{"e1": {Successors: []string{"H2"}}}, nil, [2]Seal{SealIntact, SealIntact}},
		{"seguinte ainda pendente on-chain: íntegro", map[string]SuccessorCheck{}, nil, [2]Seal{SealIntact, SealIntact}},
		{"sucessora do topo e nenhum evento novo: o último foi apagado",
			map[string]SuccessorCheck{"e1": {Successors: []string{"h2"}}, "e2": {Successors: []string{"h3"}}}, []EventInfo{e2, e1}, [2]Seal{SealTampered, SealIntact}},
		{"sucessora do topo é um evento que chegou depois da leitura: íntegro",
			map[string]SuccessorCheck{"e1": {Successors: []string{"h2"}}, "e2": {Successors: []string{"h3"}}}, []EventInfo{{ID: "e3"}, e2, e1}, [2]Seal{SealIntact, SealIntact}},
		// Troca de contrato: o legado tem a sucessora apagada, o atual a do evento novo; uma divergente basta.
		{"contratos com sucessoras diferentes", map[string]SuccessorCheck{"e1": {Successors: []string{"h2", "h-apagado"}}}, nil, [2]Seal{SealIntact, SealTampered}},
		// e1 tinha uma sucessora (apagada) e um evento novo, e2, apontou de novo para e1: o galho acusa e1.
		{"galho no meio: outra sucessora registrada", map[string]SuccessorCheck{"e1": {Successors: []string{"h-apagado"}}}, nil, [2]Seal{SealIntact, SealTampered}},
		{"rede fora na consulta: pendente, nunca adulterado",
			map[string]SuccessorCheck{"e1": {Unavailable: true}, "e2": {Unavailable: true}}, nil, [2]Seal{SealPending, SealPending}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			v := &fakeVerifier{bySeal: seals, successor: tc.successor}
			svc := NewService(&fakeProducts{}, &eventosQueMudam{first: []EventInfo{e2, e1}, then: tc.then}, v).WithCacheTTL(0)
			r, err := svc.Verify(context.Background(), "p1")
			if err != nil {
				t.Fatal(err)
			}
			if got := [2]Seal{r.Events[0].Check.Seal, r.Events[1].Check.Seal}; got != tc.want {
				t.Fatalf("selos (topo, anterior) = %v, quero %v", got, tc.want)
			}
			if len(v.succOf) != 2 {
				t.Fatalf("sucessora consultada em %v, quero nos dois eventos", v.succOf)
			}
		})
	}
	t.Run("prova local que não confere não consulta a blockchain; pendente consulta", func(t *testing.T) {
		v := &fakeVerifier{bySeal: map[string]Seal{"e2": SealTampered, "e1": SealPending}, successor: map[string]SuccessorCheck{"e1": {Successors: []string{"h-apagado"}}}}
		r, _ := NewService(&fakeProducts{}, fakeEvents{[]EventInfo{e2, e1}}, v).Verify(context.Background(), "p1")
		if r.Seal != SealTampered || len(v.succOf) != 1 || v.succOf[0] != "e1" || r.Events[1].Check.Seal != SealTampered {
			t.Fatalf("selo=%s consultas=%v e1=%s", r.Seal, v.succOf, r.Events[1].Check.Seal)
		}
	})
	t.Run("erro de quem consulta vira erro, não veredito", func(t *testing.T) {
		v := &fakeVerifier{bySeal: seals, succErr: errors.New("cliente desistiu")}
		if _, err := NewService(&fakeProducts{}, fakeEvents{[]EventInfo{e2, e1}}, v).Verify(context.Background(), "p1"); err == nil {
			t.Fatal("quero erro")
		}
	})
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
