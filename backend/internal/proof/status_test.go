package proof

import (
	"context"
	"errors"
	"testing"
	"time"
)

func recordN(t *testing.T, svc *Service, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		e := sampleEvent()
		e.EventID = string(rune('a' + i))
		if _, err := svc.Record(context.Background(), e); err != nil {
			t.Fatal(err)
		}
	}
}

func TestStatusSemBlockchainConfigurada(t *testing.T) {
	svc := NewService(newFakeRepo(), nil)
	recordN(t, svc, 3)

	st, err := svc.Status(context.Background(), "emp-1")

	if err != nil {
		t.Fatal(err)
	}
	if st.Enabled || st.Reachable || st.ContractVerified || st.CurrentBlock != nil {
		t.Fatalf("desligada não pode parecer ligada: %+v", st)
	}
	if st.TotalProofs != 3 || st.PendingProofs != 3 || st.RegisteredProofs != 0 {
		t.Fatalf("contagens: %+v", st)
	}
}

func TestStatusComBlockchainNoAr(t *testing.T) {
	ctx := context.Background()
	svc := NewService(newFakeRepo(), newFakeChain())
	recordN(t, svc, 3)
	if n, err := svc.RetryPending(ctx, 2); err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}

	st, err := svc.Status(ctx, "emp-1")

	if err != nil {
		t.Fatal(err)
	}
	if !st.Enabled || !st.Reachable || !st.ContractVerified || st.CurrentBlock == nil || *st.CurrentBlock != 7812450 {
		t.Fatalf("rede: %+v", st)
	}
	if st.TotalProofs != 3 || st.RegisteredProofs != 2 || st.PendingProofs != 1 {
		t.Fatalf("contagens: %+v", st)
	}
}

func TestStatusComBlockchainForaDoArAindaDevolveOQueOBancoSabe(t *testing.T) {
	chain := newFakeChain()
	svc := NewService(newFakeRepo(), chain)
	recordN(t, svc, 2)
	chain.down = true

	st, err := svc.Status(context.Background(), "emp-1")

	if err != nil {
		t.Fatalf("rede fora do ar não é erro do status: %v", err)
	}
	if !st.Enabled || st.Reachable || st.ContractVerified || st.CurrentBlock != nil {
		t.Fatalf("fora do ar: %+v", st)
	}
	if st.TotalProofs != 2 || st.PendingProofs != 2 {
		t.Fatalf("o banco continua respondendo: %+v", st)
	}
}

func TestStatusContratoAusenteNoEndereco(t *testing.T) {
	chain := newFakeChain()
	chain.noContract = true
	st, err := NewService(newFakeRepo(), chain).Status(context.Background(), "emp-1")
	if err != nil || !st.Reachable || st.ContractVerified {
		t.Fatalf("rede responde mas sem contrato: %+v err=%v", st, err)
	}
}

func TestStatusNaoEsperaUmaRedeQueNaoResponde(t *testing.T) {
	old := inspectTimeout
	inspectTimeout = 60 * time.Millisecond
	t.Cleanup(func() { inspectTimeout = old })
	chain := newFakeChain()
	chain.hang = true

	start := time.Now()
	st, err := NewService(newFakeRepo(), chain).Status(context.Background(), "emp-1")

	if err != nil || st.Reachable {
		t.Fatalf("st=%+v err=%v", st, err)
	}
	if took := time.Since(start); took > time.Second {
		t.Fatalf("o status travou %v esperando a rede", took)
	}
}

func TestFalhasDeRegistroSaoContadas(t *testing.T) {
	ctx := context.Background()
	chain := newFakeChain()
	svc := NewService(newFakeRepo(), chain)
	recordN(t, svc, 2)
	chain.down = true

	for i := 0; i < 3; i++ {
		if _, err := svc.RetryPending(ctx, 10); !errors.Is(err, errChainDown) {
			t.Fatalf("erro = %v", err)
		}
	}
	st, _ := svc.Status(ctx, "emp-1")
	if st.RegistrationFailures != 3 {
		t.Fatalf("falhas = %d, quero 3", st.RegistrationFailures)
	}
	chain.down = false
	if n, err := svc.RetryPending(ctx, 10); err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if st, _ := svc.Status(ctx, "emp-1"); st.RegistrationFailures != 3 || st.PendingProofs != 0 {
		t.Fatalf("depois de recuperar: %+v", st)
	}
}
