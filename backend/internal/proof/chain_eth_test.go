package proof

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient/simulated"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/ethereum/proofregistry"
)

// Integração com o EVM real em processo (backend simulado do go-ethereum) e o
// bytecode compilado pelo Foundry: valida o adaptador sem rede nem anvil.
func newSimulatedRegistry(t *testing.T) (*EthRegistry, *simulated.Backend) {
	t.Helper()
	return newSimulatedRegistryMining(t, true)
}

// newSimulatedRegistryMining com autoMine=false só minera quando o teste chama sim.Commit().
func newSimulatedRegistryMining(t *testing.T, autoMine bool) (*EthRegistry, *simulated.Backend) {
	t.Helper()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	addr := crypto.PubkeyToAddress(key.PublicKey)
	sim := simulated.NewBackend(types.GenesisAlloc{addr: {Balance: new(big.Int).Mul(big.NewInt(100), big.NewInt(1e18))}})

	auth, err := bind.NewKeyedTransactorWithChainID(key, big.NewInt(1337))
	if err != nil {
		t.Fatal(err)
	}
	contractAddr, _, _, err := proofregistry.DeployProofRegistry(auth, sim.Client(), addr)
	if err != nil {
		t.Fatal(err)
	}
	sim.Commit()

	// minera um bloco a cada 10 ms para o WaitMined do adaptador concluir
	stop, done := make(chan struct{}), make(chan struct{})
	if !autoMine {
		close(done)
	}
	t.Cleanup(func() {
		close(stop)
		<-done // só fecha o backend depois que o minerador parou
		_ = sim.Close()
	})
	go func() {
		if !autoMine {
			return
		}
		defer close(done)
		tick := time.NewTicker(10 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				sim.Commit()
			}
		}
	}()

	reg, err := NewEthRegistry(sim.Client(), contractAddr, auth)
	if err != nil {
		t.Fatal(err)
	}
	return reg, sim
}

func TestEthRegistryRegistraEConsulta(t *testing.T) {
	reg, _ := newSimulatedRegistry(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	h, _ := ComputeHash(CanonicalV2, sampleEvent())

	if ok, err := reg.Exists(ctx, "", h); err != nil || ok {
		t.Fatalf("antes do registro: ok=%v err=%v", ok, err)
	}
	tx, err := reg.Register(ctx, h, Hash{})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if len(tx) != 66 || tx[:2] != "0x" {
		t.Fatalf("hash de transação inesperado: %q", tx)
	}
	if ok, err := reg.Exists(ctx, "", h); err != nil || !ok {
		t.Fatalf("depois do registro: ok=%v err=%v", ok, err)
	}
}

func TestEthRegistryRegisterRepetidoDevolveATransacaoOriginal(t *testing.T) {
	reg, _ := newSimulatedRegistry(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	h, _ := ComputeHash(CanonicalV2, sampleEvent())

	first, err := reg.Register(ctx, h, Hash{})
	if err != nil {
		t.Fatal(err)
	}
	second, err := reg.Register(ctx, h, Hash{})
	if err != nil {
		t.Fatalf("segundo Register deveria ser idempotente: %v", err)
	}
	if first != second {
		t.Fatalf("tx diferente no retry: %s vs %s", first, second)
	}
}

// decisão sucessora-no-proofregistry: com o hash anterior, o registro marca a anterior como tendo sucessora.
func TestEthRegistryRegistroEncadeado(t *testing.T) {
	reg, sim := newSimulatedRegistry(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	e1, e2 := sampleEvent(), sampleEvent()
	e2.EventID = "e2"
	h1, _ := ComputeHash(CanonicalV2, e1)
	h2, _ := ComputeHash(CanonicalV2, e2)

	if _, err := reg.Register(ctx, h1, Hash{}); err != nil {
		t.Fatal(err)
	}
	if next, err := reg.SuccessorsOf(ctx, h1); err != nil || len(next) != 0 {
		t.Fatalf("antes da segunda prova: next=%x err=%v", next, err)
	}
	if _, err := reg.Register(ctx, h2, h1); err != nil {
		t.Fatal(err)
	}
	if next, err := reg.SuccessorsOf(ctx, h1); err != nil || len(next) != 1 || next[0] != h2 {
		t.Fatalf("a sucessora da primeira é a segunda: next=%x err=%v", next, err)
	}
	if next, err := reg.SuccessorsOf(ctx, h2); err != nil || len(next) != 0 {
		t.Fatalf("a última não tem sucessora: next=%x err=%v", next, err)
	}

	// Troca de contrato: cada contrato com registro encadeado tem a sua sucessora, e as duas aparecem.
	novoAddr, deploy, _, err := proofregistry.DeployProofRegistry(reg.auth, sim.Client(), reg.auth.From)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bind.WaitDeployed(ctx, sim.Client(), deploy); err != nil { // o minerador do helper inclui o deploy
		t.Fatal(err)
	}
	novo, err := NewEthRegistry(sim.Client(), novoAddr, reg.auth, reg.address)
	if err != nil {
		t.Fatal(err)
	}
	e3 := sampleEvent()
	e3.EventID = "e3"
	h3, _ := ComputeHash(CanonicalV2, e3)
	if _, err := novo.Register(ctx, h3, h1); err != nil {
		t.Fatal(err)
	}
	if next, err := novo.SuccessorsOf(ctx, h1); err != nil || len(next) != 2 || next[0] != h3 || next[1] != h2 {
		t.Fatalf("sucessoras no atual e no legado = %x err=%v, quero [h3 h2]", next, err)
	}
	if ok, err := reg.Exists(ctx, "", h2); err != nil || !ok {
		t.Fatalf("o registro encadeado também registra: ok=%v err=%v", ok, err)
	}

	// Endereço sem o registro encadeado (aqui, sem código nenhum): não há o que dizer, e não é erro de rede.
	semLinks, err := NewEthRegistry(sim.Client(), common.HexToAddress("0x000000000000000000000000000000000000dEaD"), reg.auth)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := semLinks.SuccessorsOf(ctx, h1); !errors.Is(err, ErrLinksUnsupported) {
		t.Fatalf("erro = %v, quero ErrLinksUnsupported", err)
	}
}

func TestEthRegistryContratoLegadoContinuaVerificavel(t *testing.T) {
	old, sim := newSimulatedRegistry(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	h, _ := ComputeHash(CanonicalV2, sampleEvent())
	if _, err := old.Register(ctx, h, Hash{}); err != nil {
		t.Fatal(err)
	}

	// Troca de contrato (decisão redes-ethereum-por-ambiente): o novo grava, o antigo fica só para leitura.
	newAddr, deploy, _, err := proofregistry.DeployProofRegistry(old.auth, sim.Client(), old.auth.From)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bind.WaitDeployed(ctx, sim.Client(), deploy); err != nil { // o minerador do helper inclui o deploy
		t.Fatal(err)
	}
	reg, err := NewEthRegistry(sim.Client(), newAddr, old.auth, old.address)
	if err != nil {
		t.Fatal(err)
	}
	if reg.Contract() == old.Contract() {
		t.Fatal("o contrato atual deveria ser o novo")
	}

	if ok, err := reg.Exists(ctx, old.Contract(), h); err != nil || !ok {
		t.Fatalf("prova do contrato legado: ok=%v err=%v", ok, err)
	}
	if ok, err := reg.Exists(ctx, "", h); err != nil || !ok {
		t.Fatalf("prova antiga sem contrato gravado procura nos legados: ok=%v err=%v", ok, err)
	}
	if ok, err := reg.Exists(ctx, reg.Contract(), h); err != nil || ok {
		t.Fatalf("o contrato novo não tem o hash: ok=%v err=%v", ok, err)
	}
	if _, err := reg.Exists(ctx, "0x000000000000000000000000000000000000dead", h); !errors.Is(err, ErrUnknownContract) {
		t.Fatalf("contrato não configurado: err=%v, quero ErrUnknownContract", err)
	}
}

func TestServiceComContratoReal(t *testing.T) {
	reg, _ := newSimulatedRegistry(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	svc := NewService(newFakeRepo(), reg)
	e := sampleEvent()

	if _, err := svc.Record(ctx, e); err != nil {
		t.Fatal(err)
	}
	if v, _ := svc.Verify(ctx, e); v.Seal != SealPending {
		t.Fatalf("antes de registrar: %s", v.Seal)
	}
	if n, err := svc.RetryPending(ctx, 10); err != nil || n != 1 {
		t.Fatalf("RetryPending n=%d err=%v", n, err)
	}
	if v, _ := svc.Verify(ctx, e); v.Seal != SealIntact {
		t.Fatalf("depois de registrar: %s", v.Seal)
	}
	e.Location = "outro lugar"
	if v, _ := svc.Verify(ctx, e); v.Seal != SealTampered {
		t.Fatalf("dados alterados: %s", v.Seal)
	}
}

func TestEthRegistryInspect(t *testing.T) {
	reg, _ := newSimulatedRegistry(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	info, err := reg.Inspect(ctx)
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	if !info.ContractVerified || info.CurrentBlock == 0 {
		t.Fatalf("contrato implantado deveria constar: %+v", info)
	}

	// o mesmo nó, mas um endereço sem contrato: a rede responde e o contrato não é verificado
	wrong, err := NewEthRegistry(reg.backend, common.HexToAddress("0x000000000000000000000000000000000000dEaD"), reg.auth)
	if err != nil {
		t.Fatal(err)
	}
	info, err = wrong.Inspect(ctx)
	if err != nil || info.ContractVerified {
		t.Fatalf("endereço sem contrato: %+v err=%v", info, err)
	}
}

func TestEthRegistryPrazoVencidoNaoReenviaATransacao(t *testing.T) {
	reg, sim := newSimulatedRegistryMining(t, false)
	h, _ := ComputeHash(CanonicalV2, sampleEvent())
	from := reg.auth.From
	nonceBefore, err := sim.Client().PendingNonceAt(context.Background(), from)
	if err != nil {
		t.Fatal(err)
	}

	// 1ª tentativa: ninguém minera, o prazo vence com a transação já no pool.
	short, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if _, err := reg.Register(short, h, Hash{}); err == nil {
		t.Fatal("sem mineração o registro deveria estourar o prazo")
	}
	// 2ª tentativa: espera a MESMA transação; o bloco sai no meio da espera.
	go func() { time.Sleep(100 * time.Millisecond); sim.Commit() }()
	long, cancel2 := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel2()
	tx, err := reg.Register(long, h, Hash{})
	if err != nil {
		t.Fatalf("segunda tentativa: %v", err)
	}

	nonceAfter, _ := sim.Client().PendingNonceAt(context.Background(), from)
	if nonceAfter != nonceBefore+1 {
		t.Fatalf("foram enviadas %d transações; esperava 1 (sem reenvio)", nonceAfter-nonceBefore)
	}
	if ok, err := reg.Exists(long, "", h); err != nil || !ok {
		t.Fatalf("hash deveria estar registrado: ok=%v err=%v", ok, err)
	}
	if len(tx) != 66 {
		t.Fatalf("hash de transação inesperado: %q", tx)
	}
}

func TestEthRegistryTransacaoPerdidaEReenviadaDepoisDoTTL(t *testing.T) {
	old := inflightTTL
	inflightTTL = time.Millisecond
	t.Cleanup(func() { inflightTTL = old })
	reg, sim := newSimulatedRegistryMining(t, false)
	h, _ := ComputeHash(CanonicalV2, sampleEvent())
	nonceBefore, _ := sim.Client().PendingNonceAt(context.Background(), reg.auth.From)

	short, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := reg.Register(short, h, Hash{}); err == nil {
		t.Fatal("sem mineração o registro deveria estourar o prazo")
	}
	time.Sleep(5 * time.Millisecond) // passou o TTL: a transação anotada é dada como perdida
	if _, ok := reg.pending(h); ok {
		t.Fatal("transação além do TTL não deveria mais ser aguardada")
	}
	if n, _ := sim.Client().PendingNonceAt(context.Background(), reg.auth.From); n != nonceBefore+1 {
		t.Fatalf("a primeira transação deveria estar no pool: nonce %d -> %d", nonceBefore, n)
	}
}
