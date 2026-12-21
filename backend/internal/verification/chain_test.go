package verification

import (
	"context"
	"testing"
)

// decisão prova-v2-encadeada: cada evento é conferido com o produto atual e com o hash do evento que hoje vem antes dele na linha
// do tempo (a lista vem do mais recente para o mais antigo). Um evento apagado do meio muda o elo do seguinte.
func TestVerifyPassaOProdutoEOEloAnterior(t *testing.T) {
	evs := []EventInfo{
		{ID: "e3", ProofHash: "h3"},
		{ID: "e2", ProofHash: "h2"},
		{ID: "e1", ProofHash: "h1"},
	}
	v := &fakeVerifier{}
	if _, err := NewService(&fakeProducts{}, fakeEvents{evs}, v).Verify(context.Background(), "p1"); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"e3": "h2", "e2": "h1", "e1": ""}
	for id, prev := range want {
		if v.prevOf[id] != prev {
			t.Fatalf("elo de %s = %q, quero %q", id, v.prevOf[id], prev)
		}
	}
	if v.product.ID != "p1" {
		t.Fatalf("produto passado ao verificador = %+v", v.product)
	}
}
