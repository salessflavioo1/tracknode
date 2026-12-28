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
	// Dados do item numerado, cobertos pela prova v3 (decisão prova-v3-itens).
	CompanyID, Collection, ModelCode, Attributes string
	Serial, EditionSize                          int
	// Só exibição, fora da prova: o nome da empresa e o endereço da foto do modelo (vazio = sem foto).
	CompanyName, PhotoURL string
	// Ownership: nil = não foi possível consultar. Também fora da prova.
	Ownership *Ownership
}

// Ownership diz só se o item tem dono e o que ele avisou, nunca quem é (decisão posse-dos-itens).
type Ownership struct {
	HasOwner bool
	Notice   string // LOST, STOLEN ou vazio
	NoticeAt *time.Time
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

// SuccessorCheck diz quais provas a blockchain registra como a seguinte à de um evento (decisão sucessora-no-proofregistry), em hexadecimal,
// uma por contrato com registro encadeado; vazio se não há. Unavailable = a rede não respondeu.
type SuccessorCheck struct {
	Successors  []string
	Unavailable bool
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
