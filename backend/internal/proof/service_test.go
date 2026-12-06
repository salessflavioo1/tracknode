package proof

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeRepo struct {
	proofs     map[string]Proof
	batchCalls int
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

func (r *fakeRepo) Count(context.Context) (int64, int64, error) {
	var total, onChain int64
	for _, p := range r.proofs {
		total++
		if p.OnChainTxHash != "" {
			onChain++
		}
	}
	return total, onChain, nil
}

func (r *fakeRepo) ListPendingOnChain(_ context.Context, limit int) ([]Proof, error) {
	var out []Proof
	for _, p := range r.proofs {
		if p.OnChainTxHash == "" && len(out) < limit {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *fakeRepo) MarkOnChain(_ context.Context, id, tx string, at time.Time) error {
	p := r.proofs[id]
	p.OnChainTxHash, p.OnChainAt = tx, &at
	r.proofs[id] = p
	return nil
}

type fakeChain struct {
	down       bool
	noContract bool // rede responde, mas não há contrato no endereço configurado
	hang       bool // a rede não responde: só devolve quando o contexto expira
	registered map[Hash]bool
}

func newFakeChain() *fakeChain { return &fakeChain{registered: map[Hash]bool{}} }

var errChainDown = errors.New("rpc indisponível")

func (c *fakeChain) Register(ctx context.Context, h Hash) (string, error) {
	if c.hang {
		<-ctx.Done()
		return "", ctx.Err()
	}
	if c.down {
		return "", errChainDown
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

func (c *fakeChain) Exists(ctx context.Context, h Hash) (bool, error) {
	if c.hang {
		<-ctx.Done()
		return false, ctx.Err()
	}
	if c.down {
		return false, errChainDown
	}
	return c.registered[h], nil
}

func sampleEvent() EventData {
	return EventData{
		EventID: "e1", ProductID: "p1", Status: "MANUFACTURED",
		Location: "Torrefação", Description: "Torra concluída",
		OccurredAt: time.Date(2026, 12, 5, 14, 32, 10, 123456000, time.UTC),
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

func TestRetryPendingRespeitaOPrazoDeRegistro(t *testing.T) {
	old := registerTimeout
	registerTimeout = 60 * time.Millisecond
	t.Cleanup(func() { registerTimeout = old })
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
