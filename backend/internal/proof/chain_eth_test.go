package proof

import (
	"context"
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
	t.Cleanup(func() {
		close(stop)
		<-done // só fecha o backend depois que o minerador parou
		_ = sim.Close()
	})
	go func() {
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
	h, _ := ComputeHash(sampleEvent())

	if ok, err := reg.Exists(ctx, h); err != nil || ok {
		t.Fatalf("antes do registro: ok=%v err=%v", ok, err)
	}
	tx, err := reg.Register(ctx, h)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if len(tx) != 66 || tx[:2] != "0x" {
		t.Fatalf("hash de transação inesperado: %q", tx)
	}
	if ok, err := reg.Exists(ctx, h); err != nil || !ok {
		t.Fatalf("depois do registro: ok=%v err=%v", ok, err)
	}
}

func TestEthRegistryRegisterRepetidoDevolveATransacaoOriginal(t *testing.T) {
	reg, _ := newSimulatedRegistry(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	h, _ := ComputeHash(sampleEvent())

	first, err := reg.Register(ctx, h)
	if err != nil {
		t.Fatal(err)
	}
	second, err := reg.Register(ctx, h)
	if err != nil {
		t.Fatalf("segundo Register deveria ser idempotente: %v", err)
	}
	if first != second {
		t.Fatalf("tx diferente no retry: %s vs %s", first, second)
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
