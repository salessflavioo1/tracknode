package proof

import (
	"context"
	"strings"
	"testing"
)

// decisão prova-v2-encadeada: provas novas nascem na versão atual (v3, decisão prova-v3-itens); a verificação usa a versão gravada em cada prova.
func TestRecordGravaNaVersaoAtual(t *testing.T) {
	repo := newFakeRepo()
	p, err := NewService(repo, nil).Record(context.Background(), sampleEvent())
	if err != nil {
		t.Fatal(err)
	}
	if p.CanonicalVersion != CanonicalV3 || repo.proofs["e1"].CanonicalVersion != CanonicalV3 {
		t.Fatalf("versão gravada = %d, quero %d", p.CanonicalVersion, CanonicalV3)
	}
}

func TestVerifyV2(t *testing.T) {
	elo := strings.Repeat("ab", 32)
	tests := map[string]struct {
		mut  func(e *EventData)
		want Seal
	}{
		"tudo igual":              {func(*EventData) {}, SealPending},
		"nome do produto trocado": {func(e *EventData) { e.Product.Name = "Café Falso" }, SealTampered},
		"origem trocada":          {func(e *EventData) { e.Product.Origin = "Outro lugar" }, SealTampered},
		"lote trocado":            {func(e *EventData) { e.Product.LotCode = "L-0000" }, SealTampered},
		// O anterior de hoje não é o da criação: um evento do meio foi apagado.
		"elo anterior diferente": {func(e *EventData) { e.PrevHash = strings.Repeat("cd", 32) }, SealTampered},
		"elo anterior sumiu":     {func(e *EventData) { e.PrevHash = "" }, SealTampered},
		// Produto sem nome nem forma uma prova v2: só existe assim se mexeram no banco.
		"produto sem nome": {func(e *EventData) { e.Product.Name = "" }, SealTampered},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			svc := NewService(newFakeRepo(), nil)
			ev := sampleEvent()
			ev.PrevHash = elo
			if _, err := svc.Record(context.Background(), ev); err != nil {
				t.Fatal(err)
			}
			tc.mut(&ev)
			v, err := svc.Verify(context.Background(), ev)
			if err != nil {
				t.Fatal(err)
			}
			if v.Seal != tc.want {
				t.Fatalf("selo = %s, quero %s", v.Seal, tc.want)
			}
		})
	}
}

// Prova antiga (v1) continua conferindo: produto e elo não entram nela.
func TestVerifyProvaV1Antiga(t *testing.T) {
	repo := newFakeRepo()
	ev := sampleEvent()
	h, err := ComputeHash(CanonicalV1, ev)
	if err != nil {
		t.Fatal(err)
	}
	repo.proofs[ev.EventID] = Proof{EventID: ev.EventID, Hash: h, CanonicalVersion: CanonicalV1}
	ev.Product.Name = "qualquer"
	ev.PrevHash = strings.Repeat("cd", 32)
	v, err := NewService(repo, nil).Verify(context.Background(), ev)
	if err != nil {
		t.Fatal(err)
	}
	if !v.LocalMatches || v.Seal != SealPending {
		t.Fatalf("v1 deveria conferir localmente: %+v", v)
	}
}

func TestVerifyVersaoDesconhecidaEhAdulterado(t *testing.T) {
	repo := newFakeRepo()
	ev := sampleEvent()
	h, _ := ComputeHash(CanonicalV2, ev)
	repo.proofs[ev.EventID] = Proof{EventID: ev.EventID, Hash: h, CanonicalVersion: 9}
	v, err := NewService(repo, nil).Verify(context.Background(), ev)
	if err != nil {
		t.Fatal(err)
	}
	if v.Seal != SealTampered {
		t.Fatalf("selo = %s, quero TAMPERED", v.Seal)
	}
}
