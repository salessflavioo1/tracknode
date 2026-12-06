// Package verification monta o relatório público de integridade de um produto.
// Não conhece os outros módulos: recebe o que precisa por portas ligadas em cmd/api.
package verification

import (
	"errors"
	"time"
)

var ErrProductNotFound = errors.New("produto não encontrado")

// Seal é o veredito de integridade (texto e ícone dizem o resultado; a cor só reforça).
type Seal string

const (
	SealIntact   Seal = "INTACT"
	SealPending  Seal = "PENDING"
	SealTampered Seal = "TAMPERED"
	// SealNone: o produto não tem eventos, então não há o que verificar.
	SealNone Seal = "NONE"
)

type ProductInfo struct {
	ID, Name, SKU, Origin, LotCode, Description string
	Status                                      string
}

// EventInfo traz do evento tudo o que entra na prova, mais os dados de exibição.
type EventInfo struct {
	ID, ProductID, Status, Stage, Location, Description string
	OccurredAt                                          time.Time
	LatitudeE5, LongitudeE5, AccuracyCm                 *int64
	ProofHash                                           string
	OnChainTxHash                                       string // vazio = pendente
}

// Check é o resultado da conferência de um evento.
type Check struct {
	Seal           Seal
	LocalMatches   bool
	OnChainChecked bool
	OnChainMatches bool
}

type EventReport struct {
	Event EventInfo
	Check Check
}

type Report struct {
	Product   ProductInfo
	Seal      Seal // o pior veredito entre os eventos
	CheckedAt time.Time
	Events    []EventReport // mais recente primeiro
}
