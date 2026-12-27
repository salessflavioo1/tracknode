package proof

import (
	"context"
	"errors"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// registeredEvent grava e registra on-chain um evento de exemplo, com a rede ainda respondendo.
func registeredEvent(t *testing.T, svc *Service) EventData {
	t.Helper()
	e := sampleEvent()
	if _, err := svc.Record(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RetryPending(context.Background(), 10); err != nil {
		t.Fatal(err)
	}
	return e
}

func shortenBreaker(t *testing.T, exists, slow time.Duration) {
	t.Helper()
	oldE, oldS := existsTimeout, slowReadThreshold
	existsTimeout, slowReadThreshold = exists, slow
	t.Cleanup(func() { existsTimeout, slowReadThreshold = oldE, oldS })
}

func TestVerifyRedeLentaQueRespondeAbreODisjuntor(t *testing.T) {
	shortenBreaker(t, time.Second, 30*time.Millisecond)
	ctx := context.Background()
	chain := newFakeChain()
	svc := NewService(newFakeRepo(), chain)
	e := registeredEvent(t, svc)
	clock := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return clock }
	chain.delay = 60 * time.Millisecond

	if v, err := svc.Verify(ctx, e); err != nil || v.Seal != SealIntact {
		t.Fatalf("a resposta lenta ainda vale para este evento: %+v err=%v", v, err)
	}
	start := time.Now()
	for i := 0; i < 5; i++ {
		if v, _ := svc.Verify(ctx, e); v.Seal != SealPending {
			t.Fatalf("depois de uma consulta lenta as próximas pulam a rede: %+v", v)
		}
	}
	if took := time.Since(start); took > 50*time.Millisecond {
		t.Fatalf("pulando a rede não deveria esperar: %v", took)
	}
	if n := chain.existsCalls.Load(); n != 1 {
		t.Fatalf("consultas à rede = %d, quero 1", n)
	}

	chain.delay = 0
	clock = clock.Add(readCooldown + time.Second)
	if v, _ := svc.Verify(ctx, e); v.Seal != SealIntact {
		t.Fatalf("rede rápida de novo: a consulta de teste fecha o disjuntor: %+v", v)
	}
	if v, _ := svc.Verify(ctx, e); v.Seal != SealIntact {
		t.Fatalf("disjuntor fechado consulta normalmente: %+v", v)
	}
}

func TestVerifyRajadaComARedeTravadaNaoPagaOPrazoToda(t *testing.T) {
	shortenBreaker(t, 300*time.Millisecond, 20*time.Millisecond)
	ctx := context.Background()
	chain := newFakeChain()
	svc := NewService(newFakeRepo(), chain)
	e := registeredEvent(t, svc)
	chain.hang = true

	first := make(chan struct{})
	go func() { // a primeira requisição pega a rede travada e paga o prazo
		defer close(first)
		_, _ = svc.Verify(ctx, e)
	}()
	time.Sleep(40 * time.Millisecond) // já passou do limiar de lentidão

	var wg sync.WaitGroup
	var slow atomic.Int64
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := time.Now()
			v, err := svc.Verify(ctx, e)
			if err != nil || v.Seal != SealPending {
				t.Errorf("rajada com a rede travada deve dar pendente: %+v err=%v", v, err)
			}
			if time.Since(start) > 100*time.Millisecond {
				slow.Add(1)
			}
		}()
	}
	wg.Wait()
	<-first
	if n := slow.Load(); n != 0 {
		t.Fatalf("%d requisições da rajada esperaram a rede travada", n)
	}
	if n := chain.existsCalls.Load(); n != 1 {
		t.Fatalf("consultas à rede = %d, quero só a primeira", n)
	}
}

func TestVerifyFimDaEsperaUmaUnicaConsultaDeTeste(t *testing.T) {
	shortenBreaker(t, 200*time.Millisecond, time.Second)
	ctx := context.Background()
	chain := newFakeChain()
	svc := NewService(newFakeRepo(), chain)
	e := registeredEvent(t, svc)
	var mu sync.Mutex
	clock := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { mu.Lock(); defer mu.Unlock(); return clock }

	chain.down = true
	if v, _ := svc.Verify(ctx, e); v.Seal != SealPending { // abre o disjuntor
		t.Fatalf("%+v", v)
	}
	chain.down, chain.hang = false, true
	mu.Lock()
	clock = clock.Add(readCooldown + time.Second)
	mu.Unlock()
	before := chain.existsCalls.Load()

	probe := make(chan struct{})
	go func() {
		defer close(probe)
		_, _ = svc.Verify(ctx, e)
	}()
	for chain.existsCalls.Load() == before { // espera a consulta de teste chegar na rede
		time.Sleep(time.Millisecond)
	}
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start := time.Now()
			if v, _ := svc.Verify(ctx, e); v.Seal != SealPending || time.Since(start) > 100*time.Millisecond {
				t.Errorf("com a consulta de teste em andamento as demais pulam a rede: %+v em %v", v, time.Since(start))
			}
		}()
	}
	wg.Wait()
	<-probe
	if n := chain.existsCalls.Load() - before; n != 1 {
		t.Fatalf("consultas de teste = %d, quero 1", n)
	}
	// a consulta de teste falhou: o disjuntor abre de novo
	chain.hang = false
	if v, _ := svc.Verify(ctx, e); v.Seal != SealPending {
		t.Fatalf("falha da consulta de teste reabre o disjuntor: %+v", v)
	}
}

type fakeRepo struct {
	proofs     map[string]Proof
	batchCalls int
	nextAt     map[string]time.Time
}

func newFakeRepo() *fakeRepo { return &fakeRepo{proofs: map[string]Proof{}} }

func (r *fakeRepo) Save(_ context.Context, p Proof) error {
	if _, ok := r.proofs[p.EventID]; ok {
		return ErrConflict
	}
	r.proofs[p.EventID] = p
	return nil
}

func (r *fakeRepo) FindByEventID(_ context.Context, id string) (Proof, error) {
	p, ok := r.proofs[id]
	if !ok {
		return Proof{}, ErrNotFound
	}
	return p, nil
}

func (r *fakeRepo) FindByEventIDs(_ context.Context, ids []string) (map[string]Proof, error) {
	r.batchCalls++
	out := map[string]Proof{}
	for _, id := range ids {
		if p, ok := r.proofs[id]; ok {
			out[id] = p
		}
	}
	return out, nil
}

func (r *fakeRepo) Count(context.Context, string) (int64, int64, error) {
	var total, onChain int64
	for _, p := range r.proofs {
		total++
		if p.OnChainTxHash != "" {
			onChain++
		}
	}
	return total, onChain, nil
}

func (r *fakeRepo) ListPendingOnChain(_ context.Context, now time.Time, limit int) ([]Proof, error) {
	var out []Proof
	for _, p := range r.proofs {
		if p.OnChainTxHash == "" && !r.nextAt[p.EventID].After(now) {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].EventID < out[j].EventID }) // ordem estável, como no banco
	return out[:min(limit, len(out))], nil
}

func (r *fakeRepo) MarkOnChain(_ context.Context, id, tx, contract string, at time.Time) error {
	p := r.proofs[id]
	p.OnChainTxHash, p.OnChainContract, p.OnChainAt = tx, contract, &at
	r.proofs[id] = p
	return nil
}

func (r *fakeRepo) DeferRetry(_ context.Context, id string, next time.Time) error {
	p := r.proofs[id]
	p.OnChainAttempts++
	r.proofs[id] = p
	if r.nextAt == nil {
		r.nextAt = map[string]time.Time{}
	}
	r.nextAt[id] = next
	return nil
}

type fakeChain struct {
	down        bool
	noContract  bool // rede responde, mas não há contrato no endereço configurado
	hang        bool // a rede não responde: só devolve quando o contexto expira
	registered  map[Hash]bool
	reverts     map[Hash]bool // o registro DESTE hash falha com a rede no ar (revert, log podado...)
	contract    string        // contrato atual; vazio = "0xatual"
	known       map[string]bool
	delay       time.Duration // Exists demora isto e depois responde normalmente
	noLinks     bool          // contrato antigo, sem registro encadeado (decisão sucessora-no-proofregistry)
	successorOf map[Hash]Hash
	prevOf      []Hash // o prev de cada chamada de Register, em ordem

	existsCalls atomic.Int64
}

var errReverted = errors.New("transação revertida")

func (c *fakeChain) Contract() string {
	if c.contract == "" {
		return "0xatual"
	}
	return c.contract
}

func newFakeChain() *fakeChain { return &fakeChain{registered: map[Hash]bool{}} }

var errChainDown = errors.New("rpc indisponível")

func (c *fakeChain) SuccessorsOf(ctx context.Context, h Hash) ([]Hash, error) {
	if c.hang {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if c.down {
		return nil, errChainDown
	}
	if c.noLinks {
		return nil, ErrLinksUnsupported
	}
	if next, ok := c.successorOf[h]; ok {
		return []Hash{next}, nil
	}
	return nil, nil
}

func (c *fakeChain) Register(ctx context.Context, h Hash, prev Hash) (string, error) {
	c.prevOf = append(c.prevOf, prev)
	if prev != (Hash{}) && !c.noLinks {
		if c.successorOf == nil {
			c.successorOf = map[Hash]Hash{}
		}
		defer func() {
			if _, ok := c.successorOf[prev]; !ok && c.registered[h] {
				c.successorOf[prev] = h // a primeira vence, como no contrato
			}
		}()
	}
	if c.hang {
		<-ctx.Done()
		return "", ctx.Err()
	}
	if c.down {
		return "", errChainDown
	}
	if c.reverts[h] {
		return "", errReverted
	}
	c.registered[h] = true
	return "0xtx", nil
}

func (c *fakeChain) Inspect(ctx context.Context) (ChainInfo, error) {
	if c.hang {
		<-ctx.Done()
		return ChainInfo{}, ctx.Err()
	}
	if c.down {
		return ChainInfo{}, errChainDown
	}
	return ChainInfo{ContractVerified: !c.noContract, CurrentBlock: 7812450}, nil
}

func (c *fakeChain) Exists(ctx context.Context, contract string, h Hash) (bool, error) {
	c.existsCalls.Add(1)
	if c.delay > 0 { // rede lenta que ainda responde
		select {
		case <-time.After(c.delay):
		case <-ctx.Done():
			return false, ctx.Err()
		}
	}
	if c.hang {
		<-ctx.Done()
		return false, ctx.Err()
	}
	if c.down {
		return false, errChainDown
	}
	if contract != "" && contract != c.Contract() && !c.known[contract] {
		return false, ErrUnknownContract
	}
	return c.registered[h], nil
}

func sampleEvent() EventData {
	return EventData{
		EventID: "e1", ProductID: "p1", Status: "MANUFACTURED",
		Location: "Torrefação", Description: "Torra concluída",
		OccurredAt: time.Date(2026, 12, 5, 14, 32, 10, 123456000, time.UTC),
		Product:    ProductData{Name: "Café Especial", SKU: "CAF-001", Origin: "Cerrado Mineiro", LotCode: "L-2026-12", CompanyID: "emp-1"},
	}
}

func TestRecordNaoDependeDaBlockchain(t *testing.T) {
	chain := newFakeChain()
	chain.down = true
	svc := NewService(newFakeRepo(), chain)

	p, err := svc.Record(context.Background(), sampleEvent())
	if err != nil {
		t.Fatalf("Record com blockchain fora do ar falhou: %v", err)
	}
	if p.OnChainTxHash != "" {
		t.Fatalf("prova deveria nascer pendente, veio %q", p.OnChainTxHash)
	}
}

func TestVerifySelo(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		setup  func(svc *Service, chain *fakeChain, e EventData) EventData
		want   Seal
		onChec bool
	}{
		{"pendente antes do registro on-chain", func(svc *Service, _ *fakeChain, e EventData) EventData { return e }, SealPending, false},
		{"íntegro após registro on-chain", func(svc *Service, _ *fakeChain, e EventData) EventData {
			if _, err := svc.RetryPending(ctx, 10); err != nil {
				t.Fatal(err)
			}
			return e
		}, SealIntact, true},
		{"adulterado quando os dados mudam", func(svc *Service, _ *fakeChain, e EventData) EventData {
			e.Description = "editado direto no banco"
			return e
		}, SealTampered, false},
		{"adulterado quando o hash sumiu da blockchain", func(svc *Service, chain *fakeChain, e EventData) EventData {
			if _, err := svc.RetryPending(ctx, 10); err != nil {
				t.Fatal(err)
			}
			chain.registered = map[Hash]bool{}
			return e
		}, SealTampered, true},
		{"pendente quando a blockchain cai na verificação", func(svc *Service, chain *fakeChain, e EventData) EventData {
			if _, err := svc.RetryPending(ctx, 10); err != nil {
				t.Fatal(err)
			}
			chain.down = true
			return e
		}, SealPending, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			chain := newFakeChain()
			svc := NewService(newFakeRepo(), chain)
			e := sampleEvent()
			if _, err := svc.Record(ctx, e); err != nil {
				t.Fatal(err)
			}
			current := tc.setup(svc, chain, e)

			v, err := svc.Verify(ctx, current)
			if err != nil {
				t.Fatal(err)
			}
			if v.Seal != tc.want || v.OnChainChecked != tc.onChec {
				t.Fatalf("selo = %s (onChainChecked=%v), quero %s (%v)", v.Seal, v.OnChainChecked, tc.want, tc.onChec)
			}
		})
	}
}

func TestVerifyProvaInexistente(t *testing.T) {
	svc := NewService(newFakeRepo(), newFakeChain())
	_, err := svc.Verify(context.Background(), sampleEvent())
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("erro = %v, quero ErrNotFound", err)
	}
}

// decisão sucessora-no-proofregistry: a prova guarda o hash da anterior, o reenvio o passa ao registro on-chain, e CheckSuccessor lê a marca.
// fakeTimeline: id do evento → hash da prova do anterior, como a linha do tempo do banco diz hoje.
type fakeTimeline map[string]string

func (f fakeTimeline) PrevProofHash(_ context.Context, id string) (string, error) { return f[id], nil }

// semResposta: nenhuma sucessora e a rede respondeu (ou não há o que consultar).
func semResposta(sc SuccessorCheck) bool { return len(sc.Successors) == 0 && !sc.Unavailable }

func TestCorrenteOnChainMarcaASucessora(t *testing.T) {
	ctx := context.Background()
	repo, chain := newFakeRepo(), newFakeChain()
	linha := fakeTimeline{}
	svc := NewService(repo, chain).WithTimeline(linha)
	e1 := sampleEvent()
	p1, err := svc.Record(ctx, e1)
	if err != nil {
		t.Fatal(err)
	}
	e2 := sampleEvent()
	e2.EventID, e2.PrevHash = "e2", p1.Hash.Hex()
	p2, err := svc.Record(ctx, e2)
	if err != nil || p2.PrevHash != p1.Hash || repo.proofs["e2"].PrevHash != p1.Hash {
		t.Fatalf("a prova não guardou o hash da anterior: %+v err=%v", p2, err)
	}
	linha["e2"] = p1.Hash.Hex()

	// R2: um prev_hash trocado no banco (aqui, apontando para a prova de outro produto) não vira marca on-chain.
	e3 := sampleEvent()
	e3.EventID, e3.ProductID = "e3", "p2"
	p3, _ := svc.Record(ctx, e3)
	outro := repo.proofs["e3"]
	outro.PrevHash = p2.Hash
	repo.proofs["e3"] = outro

	if sc, err := svc.CheckSuccessor(ctx, "e1"); err != nil || !semResposta(sc) {
		t.Fatalf("antes do registro: %+v err=%v", sc, err)
	}
	if n, err := svc.RetryPending(ctx, 10); err != nil || n != 3 {
		t.Fatalf("RetryPending: n=%d err=%v", n, err)
	}
	if len(chain.prevOf) != 3 || chain.prevOf[0] != (Hash{}) || chain.prevOf[1] != p1.Hash || chain.prevOf[2] != (Hash{}) {
		t.Fatalf("prev enviados = %v; o de e3 não confere com a linha do tempo e vai sem elo", chain.prevOf)
	}
	if sc, err := svc.CheckSuccessor(ctx, "e1"); err != nil || len(sc.Successors) != 1 || sc.Successors[0] != p2.Hash {
		t.Fatalf("a sucessora de e1 é e2: %+v err=%v", sc, err)
	}
	if sc, err := svc.CheckSuccessor(ctx, "e2"); err != nil || !semResposta(sc) {
		t.Fatalf("e2 é o fim da corrente (o prev trocado de %x não a marcou): %+v err=%v", p3.Hash[:4], sc, err)
	}

	chain.down = true
	if sc, err := svc.CheckSuccessor(ctx, "e2"); err != nil || !sc.Unavailable || len(sc.Successors) != 0 {
		t.Fatalf("rede fora é indisponível, não veredito: %+v err=%v", sc, err)
	}
	chain.down = false
	svc.reads = readBreaker{} // fecha o disjuntor aberto pela falha acima
	chain.noLinks = true
	if sc, err := svc.CheckSuccessor(ctx, "e1"); err != nil || !semResposta(sc) {
		t.Fatalf("contrato sem registro encadeado não diz nada: %+v err=%v", sc, err)
	}
	if sc, err := NewService(repo, nil).CheckSuccessor(ctx, "e1"); err != nil || !semResposta(sc) {
		t.Fatalf("sem blockchain: %+v err=%v", sc, err)
	}
}

// Hash ilegível no banco (o repository marca HashUnreadable): Adulterado na verificação, fora do Lookup e nunca
// registrado on-chain, sem travar a fila do reenvio.
func TestProvaComHashIlegivel(t *testing.T) {
	ctx := context.Background()
	repo, chain := newFakeRepo(), newFakeChain()
	svc := NewService(repo, chain)
	e := sampleEvent()
	if _, err := svc.Record(ctx, e); err != nil {
		t.Fatal(err)
	}
	outro := sampleEvent()
	outro.EventID = "e2"
	if _, err := svc.Record(ctx, outro); err != nil {
		t.Fatal(err)
	}
	p := repo.proofs["e1"]
	p.Hash, p.HashUnreadable = Hash{}, true
	repo.proofs["e1"] = p

	if v, err := svc.Verify(ctx, e); err != nil || v.Seal != SealTampered || v.LocalMatches {
		t.Errorf("Verify = %+v, err=%v; quero Adulterado sem erro", v, err)
	}
	found, err := svc.Lookup(ctx, []string{"e1", "e2"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := found["e1"]; ok || len(found) != 1 {
		t.Errorf("Lookup = %v; a prova ilegível não sai como hash para quem lê", found)
	}
	n, err := svc.RetryPending(ctx, 10)
	if err != nil || n != 1 {
		t.Fatalf("RetryPending: n=%d err=%v; quero registrar só a legível", n, err)
	}
	if chain.registered[Hash{}] || repo.proofs["e1"].OnChainTxHash != "" {
		t.Error("prova ilegível não pode ser registrada on-chain")
	}
	if repo.nextAt["e1"].IsZero() {
		t.Error("a prova ilegível deveria ser adiada, para não ocupar a fila do reenvio")
	}
}

func TestRetryPendingParaNaPrimeiraFalhaDaBlockchain(t *testing.T) {
	ctx := context.Background()
	chain := newFakeChain()
	svc := NewService(newFakeRepo(), chain)
	for _, id := range []string{"e1", "e2"} {
		e := sampleEvent()
		e.EventID = id
		if _, err := svc.Record(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	chain.down = true
	n, err := svc.RetryPending(ctx, 10)
	if !errors.Is(err, errChainDown) || n != 0 {
		t.Fatalf("n=%d err=%v, quero 0 e errChainDown", n, err)
	}
	chain.down = false
	n, err = svc.RetryPending(ctx, 10)
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v, quero 2 registradas", n, err)
	}
}

func TestSemBlockchainConfiguradaTudoFicaPendente(t *testing.T) {
	ctx := context.Background()
	svc := NewService(newFakeRepo(), nil)
	if _, err := svc.Record(ctx, sampleEvent()); err != nil {
		t.Fatal(err)
	}
	if n, err := svc.RetryPending(ctx, 10); err != nil || n != 0 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	v, err := svc.Verify(ctx, sampleEvent())
	if err != nil || v.Seal != SealPending {
		t.Fatalf("selo=%s err=%v, quero PENDING", v.Seal, err)
	}
}

func TestLookupFazUmaConsultaEIgnoraInexistentes(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	svc := NewService(repo, nil)
	for _, id := range []string{"e1", "e2"} {
		e := sampleEvent()
		e.EventID = id
		if _, err := svc.Record(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	got, err := svc.Lookup(ctx, []string{"e1", "e2", "sem-prova"})
	if err != nil || len(got) != 2 || repo.batchCalls != 1 {
		t.Fatalf("got=%v err=%v consultas=%d, quero 2 provas em 1 consulta", got, err, repo.batchCalls)
	}
	if got, _ := svc.Lookup(ctx, nil); len(got) != 0 || repo.batchCalls != 1 {
		t.Fatalf("lista vazia não deveria consultar o banco: %v consultas=%d", got, repo.batchCalls)
	}
}

func TestVerifyNaoEsperaUmaRedeQueNaoResponde(t *testing.T) {
	old := existsTimeout
	existsTimeout = 60 * time.Millisecond
	t.Cleanup(func() { existsTimeout = old })
	ctx := context.Background()
	chain := newFakeChain()
	svc := NewService(newFakeRepo(), chain)
	e := sampleEvent()
	if _, err := svc.Record(ctx, e); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RetryPending(ctx, 10); err != nil { // registrada enquanto a rede ainda responde
		t.Fatal(err)
	}
	chain.hang = true
	clock := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return clock }

	start := time.Now()
	for i := 0; i < 5; i++ { // vários eventos do mesmo produto
		v, err := svc.Verify(ctx, e)
		if err != nil || v.Seal != SealPending || v.OnChainChecked {
			t.Fatalf("rede travada deve dar prova pendente, não erro nem adulterado: %+v err=%v", v, err)
		}
	}
	if took := time.Since(start); took > 500*time.Millisecond {
		t.Fatalf("a verificação travou %v esperando a rede (o disjuntor deveria pular as demais)", took)
	}

	// com a rede de volta, o disjuntor ainda segura até o fim do tempo de espera; depois disso a rede é consultada de novo
	chain.hang = false
	if v, _ := svc.Verify(ctx, e); v.Seal != SealPending {
		t.Fatalf("dentro do tempo de espera a rede é pulada: %+v", v)
	}
	clock = clock.Add(readCooldown + time.Second)
	if v, _ := svc.Verify(ctx, e); v.Seal != SealIntact {
		t.Fatalf("passado o tempo de espera o selo volta a íntegro: %+v", v)
	}
}

func TestVerifyDesistenciaDoClienteNaoAbreODisjuntor(t *testing.T) {
	ctx := context.Background()
	chain := newFakeChain()
	svc := NewService(newFakeRepo(), chain)
	e := sampleEvent()
	if _, err := svc.Record(ctx, e); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RetryPending(ctx, 10); err != nil {
		t.Fatal(err)
	}
	chain.hang = true
	gone, cancel := context.WithCancel(ctx)
	cancel() // o cliente fechou a conexão

	if _, err := svc.Verify(gone, e); !errors.Is(err, context.Canceled) {
		t.Fatalf("desistência deve voltar como erro (e não virar veredito para o cache): %v", err)
	}
	chain.hang = false
	if v, err := svc.Verify(ctx, e); err != nil || v.Seal != SealIntact {
		t.Fatalf("a desistência de um cliente não pode derrubar o selo dos outros: %+v err=%v", v, err)
	}
}

func TestRetryPendingAdiaAProvaProblematicaENaoTravaAFila(t *testing.T) {
	ctx := context.Background()
	chain := newFakeChain()
	repo := newFakeRepo()
	svc := NewService(repo, chain)
	recordN(t, svc, 3) // a, b, c: "a" é a cabeça da fila
	bad := repo.proofs["a"].Hash
	chain.reverts = map[Hash]bool{bad: true}

	n, err := svc.RetryPending(ctx, 10)
	if n != 2 || !errors.Is(err, errReverted) {
		t.Fatalf("n=%d err=%v: as outras provas devem passar e o erro da problemática aparecer", n, err)
	}
	if p := repo.proofs["a"]; p.OnChainAttempts != 1 || p.OnChainTxHash != "" {
		t.Fatalf("a problemática fica pendente com uma tentativa: %+v", p)
	}
	if p := repo.proofs["b"]; p.OnChainContract != "0xatual" {
		t.Fatalf("o registro grava o contrato atual: %+v", p)
	}
	if n, err := svc.RetryPending(ctx, 10); n != 0 || err != nil {
		t.Fatalf("durante o adiamento ela não é tentada de novo: n=%d err=%v", n, err)
	}
}

func TestRetryPendingComARedeForaNaoAdiaNinguem(t *testing.T) {
	ctx := context.Background()
	chain := newFakeChain()
	repo := newFakeRepo()
	svc := NewService(repo, chain)
	recordN(t, svc, 2)
	chain.down = true

	if _, err := svc.RetryPending(ctx, 10); !errors.Is(err, errChainDown) {
		t.Fatalf("err=%v", err)
	}
	for id, p := range repo.proofs {
		if p.OnChainAttempts != 0 || !repo.nextAt[id].IsZero() {
			t.Fatalf("rede fora não é culpa da prova %s: %+v", id, p)
		}
	}
}

func TestRetryBackoffCresceAteOTeto(t *testing.T) {
	want := []time.Duration{time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute, 16 * time.Minute, 30 * time.Minute, 30 * time.Minute}
	for attempts, w := range want {
		if got := retryBackoff(attempts); got != w {
			t.Fatalf("tentativas=%d: %v, quero %v", attempts, got, w)
		}
	}
	if got := retryBackoff(1000); got != 30*time.Minute {
		t.Fatalf("sem estouro com muitas tentativas: %v", got)
	}
}

func TestVerifyContratoDoRegistro(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name     string
		contract string
		onChain  bool
		want     Seal
	}{
		{"prova antiga sem contrato gravado é conferida", "", true, SealIntact},
		{"contrato atual", "0xatual", true, SealIntact},
		{"contrato legado configurado", "0xlegado", true, SealIntact},
		{"contrato não configurado não é adulteração", "0xsumiu", true, SealPending},
		{"contrato conhecido sem o hash é adulteração", "0xlegado", false, SealTampered},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			chain := newFakeChain()
			chain.known = map[string]bool{"0xlegado": true}
			repo := newFakeRepo()
			svc := NewService(repo, chain)
			p, err := svc.Record(ctx, sampleEvent())
			if err != nil {
				t.Fatal(err)
			}
			at := time.Now()
			p.OnChainTxHash, p.OnChainContract, p.OnChainAt = "0xtx", tc.contract, &at
			repo.proofs[p.EventID] = p
			chain.registered[p.Hash] = tc.onChain

			v, err := svc.Verify(ctx, sampleEvent())
			if err != nil || v.Seal != tc.want {
				t.Fatalf("selo=%s err=%v, quero %s", v.Seal, err, tc.want)
			}
		})
	}
}

func TestRetryPendingRespeitaOPrazoDeRegistro(t *testing.T) {
	old, oldInspect := registerTimeout, inspectTimeout
	registerTimeout, inspectTimeout = 60*time.Millisecond, 60*time.Millisecond
	t.Cleanup(func() { registerTimeout, inspectTimeout = old, oldInspect })
	ctx := context.Background()
	chain := newFakeChain()
	chain.hang = true
	svc := NewService(newFakeRepo(), chain)
	recordN(t, svc, 1)

	start := time.Now()
	n, err := svc.RetryPending(ctx, 10)
	if err == nil || n != 0 || time.Since(start) > time.Second {
		t.Fatalf("n=%d err=%v em %v", n, err, time.Since(start))
	}
	if svc.failures.Load() != 1 {
		t.Fatalf("falha de rede deve ser contada: %d", svc.failures.Load())
	}
}
