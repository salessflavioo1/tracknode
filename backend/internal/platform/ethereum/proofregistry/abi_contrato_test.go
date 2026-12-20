package proofregistry

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Contrato entre o binding Go e o ProofRegistry.sol: os mesmos seletores e topic0 estão fixados em
// contracts/test/ProofRegistryContrato.t.sol. Se o contrato mudar e o binding não for regenerado
// (make bindings), um dos dois lados quebra aqui em vez de falhar só contra a rede real.
func TestBindingBateComOContratoFixadoNoForge(t *testing.T) {
	abi, err := ProofRegistryMetaData.GetAbi()
	if err != nil {
		t.Fatal(err)
	}
	// registerLinked e successorOf: registro encadeado (decisão sucessora-no-proofregistry). As quatro primeiras não mudam.
	selectors := map[string]string{"register": "e1fa8e84", "exists": "38a699a4", "registeredAt": "3dd8a007", "owner": "8da5cb5b",
		"registerLinked": "048fa5a0", "successorOf": "aaa8ab21"}
	if len(abi.Methods) != len(selectors) {
		t.Errorf("o binding tem %d funções, o contrato fixado tem %d (nada de remover/alterar registro): %v", len(abi.Methods), len(selectors), abi.Methods)
	}
	for name, want := range selectors {
		m, ok := abi.Methods[name]
		if !ok {
			t.Errorf("função %s ausente no binding", name)
			continue
		}
		if got := common.Bytes2Hex(m.ID); got != want {
			t.Errorf("seletor de %s = %s, quero %s", name, got, want)
		}
	}
	ev, ok := abi.Events["ProofRegistered"]
	if !ok || len(abi.Events) != 2 {
		t.Fatalf("eventos do binding = %v, quero ProofRegistered e ProofLinked", abi.Events)
	}
	if linked, ok := abi.Events["ProofLinked"]; !ok || linked.ID.Hex() != "0x73de424a4ffd1107e03ff6aceafd3c98758863b16f4b79006752eb510d7498ae" ||
		!linked.Inputs[0].Indexed || !linked.Inputs[1].Indexed {
		t.Errorf("ProofLinked = %+v, quero ProofLinked(bytes32 indexed hash, bytes32 indexed prev)", linked)
	}
	const topic0 = "0x6979dae16feac53541a63b91de904f762731ce0f18bdbc8d6a6b7b1a506bed14"
	if ev.ID.Hex() != topic0 {
		t.Errorf("topic0 = %s, quero %s", ev.ID.Hex(), topic0)
	}
	if ev.Sig != "ProofRegistered(bytes32,address,uint256)" {
		t.Errorf("assinatura = %s", ev.Sig)
	}
	for i, wantIndexed := range []bool{true, true, false} { // hash e registrar indexados; timestamp nos dados
		if ev.Inputs[i].Indexed != wantIndexed {
			t.Errorf("entrada %d (%s): indexed = %v, quero %v", i, ev.Inputs[i].Name, ev.Inputs[i].Indexed, wantIndexed)
		}
	}
	for _, name := range []string{"AlreadyRegistered", "EmptyHash", "NotOwner", "ZeroOwner", "SelfLink"} {
		if _, ok := abi.Errors[name]; !ok {
			t.Errorf("erro %s ausente no binding", name)
		}
	}
}
