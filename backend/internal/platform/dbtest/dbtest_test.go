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

func TestSemBancoPulaNaMaquinaLocalEFalhaNoCI(t *testing.T) {
	casos := []struct {
		nome          string
		ci            bool
		pulou, falhou bool
	}{
		{"local pula", false, true, false},
		{"CI falha", true, false, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			f := &tbFalso{TB: t}
			semBanco(f, c.ci, "postgres18", errors.New("connection refused"))
			if f.pulou != c.pulou || f.falhou != c.falhou {
				t.Fatalf("pulou=%v falhou=%v, esperado pulou=%v falhou=%v", f.pulou, f.falhou, c.pulou, c.falhou)
			}
		})
	}
}
