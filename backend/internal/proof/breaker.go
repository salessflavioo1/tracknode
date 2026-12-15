package proof

import (
	"sync"
	"time"
)

// Limites do disjuntor de leitura (vars para os testes encurtarem).
var (
	// slowReadThreshold: consulta que demora isto ou mais conta como rede degradada, mesmo que responda.
	slowReadThreshold = 1 * time.Second
	// maxReadsInFlight: acima disto, novas consultas não esperam a rede (selo pendente).
	maxReadsInFlight = 16
)

type readOutcome int

const (
	readOK        readOutcome = iota // a rede respondeu (o veredito vale)
	readFailed                       // erro ou prazo vencido: rede fora
	readAbandoned                    // quem pediu desistiu: a rede não tem culpa, nada muda
)

// readBreaker protege a verificação pública de uma blockchain fora do ar ou lenta.
//
//   - Fechado: consulta a rede, mas não deixa uma rajada inteira pagar o prazo: se alguma consulta em andamento já
//     passou de [slowReadThreshold], ou se há [maxReadsInFlight] em andamento, as novas desistem na hora.
//   - Aberto: depois de falha ou consulta lenta, pula a rede até downUntil.
//   - Meio-aberto: passado o tempo de espera, só UMA consulta de teste vai à rede; as demais seguem pulando até ela
//     terminar. Sucesso rápido fecha; falha ou lentidão abre de novo.
//
// downUntil usa o relógio do service (controlado nos testes); as durações usam o relógio monotônico (mono).
type readBreaker struct {
	mu        sync.Mutex
	downUntil time.Time // zero = fechado
	probing   bool
	inflight  map[uint64]time.Time // início (mono) das consultas em andamento
	seq       uint64
}

type readTicket struct {
	id    uint64
	start time.Time
	probe bool
}

// acquire diz se esta consulta pode ir à rede. Se false, o chamador devolve prova pendente sem consultar.
func (b *readBreaker) acquire(now, mono time.Time) (readTicket, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if now.Before(b.downUntil) {
		return readTicket{}, false
	}
	if !b.downUntil.IsZero() { // meio-aberto
		if b.probing {
			return readTicket{}, false
		}
		b.probing = true
		return b.register(mono, true), true
	}
	if len(b.inflight) >= maxReadsInFlight {
		return readTicket{}, false
	}
	for _, start := range b.inflight {
		if mono.Sub(start) >= slowReadThreshold {
			return readTicket{}, false
		}
	}
	return b.register(mono, false), true
}

func (b *readBreaker) register(mono time.Time, probe bool) readTicket {
	if b.inflight == nil {
		b.inflight = map[uint64]time.Time{}
	}
	b.seq++
	b.inflight[b.seq] = mono
	return readTicket{id: b.seq, start: mono, probe: probe}
}

// release encerra a consulta e atualiza o estado conforme o resultado.
func (b *readBreaker) release(t readTicket, out readOutcome, now, mono time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.inflight, t.id)
	if t.probe {
		b.probing = false
	}
	switch out {
	case readAbandoned:
		return
	case readFailed:
		b.downUntil = now.Add(readCooldown)
	case readOK:
		if mono.Sub(t.start) >= slowReadThreshold {
			b.downUntil = now.Add(readCooldown)
		} else if t.probe {
			// Só a consulta de teste fecha: um sucesso de uma consulta antiga não desfaz a falha de outra.
			b.downUntil = time.Time{}
		}
	}
}
