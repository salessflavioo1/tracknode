package product

import (
	"encoding/json"
	"testing"
)

// O painel e o app recusam a resposta inteira se uma característica vier sem nome ou valor.
func TestCaracteristicasSempreNoContrato(t *testing.T) {
	for raw, want := range map[string]string{
		`[{"name":"Cor","value":"Azul"}]`: `[{"name":"Cor","value":"Azul"}]`,
		`[{"name":"Cor"}]`:                `[{"name":"Cor","value":""}]`,
		`[null]`:                          `[{"name":"","value":""}]`,
		`{}`:                              `[]`,
		`null`:                            `[]`,
		`estragado`:                       `[]`,
		``:                                `[]`,
	} {
		got, err := json.Marshal(toJSON(Product{Attributes: raw}).Attributes)
		if err != nil || string(got) != want {
			t.Errorf("%q = %s (%v), quero %s", raw, got, err, want)
		}
	}
}
