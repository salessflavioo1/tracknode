package dbtest

import (
	"errors"
	"testing"
)

// tbFalso registra se o teste foi pulado ou falhou, sem parar o teste de verdade.
type tbFalso struct {
	testing.TB
	pulou, falhou bool
}

func (f *tbFalso) Helper()               {}
func (f *tbFalso) Skipf(string, ...any)  { f.pulou = true }
func (f *tbFalso) Fatalf(string, ...any) { f.falhou = true }

func TestSemBancoPulaOuFalhaSeObrigatorio(t *testing.T) {
	casos := []struct {
		nome          string
		ci, exigir    string
		pulou, falhou bool
	}{
		{"go test local pula", "", "", true, false},
		{"CI falha", "true", "", false, true},
		{"make backend-test falha", "", "1", false, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			t.Setenv("CI", c.ci)
			t.Setenv("TEST_DB_OBRIGATORIO", c.exigir)
			f := &tbFalso{TB: t}
			semBanco(f, bancoObrigatorio(), "postgres18", errors.New("connection refused"))
			if f.pulou != c.pulou || f.falhou != c.falhou {
				t.Fatalf("pulou=%v falhou=%v, esperado pulou=%v falhou=%v", f.pulou, f.falhou, c.pulou, c.falhou)
			}
		})
	}
}
