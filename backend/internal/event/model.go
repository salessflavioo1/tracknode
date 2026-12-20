package event

import (
	"errors"
	"time"
)

var (
	ErrProductNotFound = errors.New("produto não encontrado")
	ErrNotFound        = errors.New("evento não encontrado")
	ErrInvalid         = errors.New("dados do evento inválidos")
	// ErrDuplicateClientEvent é devolvido pelo Repository quando o clientEventId já existe.
	ErrDuplicateClientEvent = errors.New("clientEventId já registrado")
	// ErrClientEventConflict: o clientEventId já identifica um evento de OUTRO produto. Repetir a chave
	// só é idempotente para o mesmo produto; devolver o evento alheio faria o cliente achar que gravou.
	ErrClientEventConflict = errors.New("clientEventId já usado em outro produto")
	// ErrBrokenChain: o último evento do produto não tem prova legível (só acontece se alguém mexeu no banco).
	// Create recusa, em vez de recomeçar a corrente de provas (decisão prova-v2-encadeada). HTTP 409 proof_chain_broken.
	ErrBrokenChain = errors.New("corrente de provas do produto quebrada")
)

type Status string

type Stage string

const (
	StageOrigin    Stage = "ORIGIN"
	StageTransport Stage = "TRANSPORT"
	StageReceipt   Stage = "RECEIPT"
	StageDelivery  Stage = "DELIVERY"
	StageException Stage = "EXCEPTION"
)

// transition liga o status do evento à etapa e ao status que o produto assume (mesma tabela do protótipo).
type transition struct {
	Stage         Stage
	ProductStatus string
}

var transitions = map[Status]transition{
	"CREATED":          {StageOrigin, "CREATED"},
	"MANUFACTURED":     {StageOrigin, "IN_PRODUCTION"},
	"PICKED_UP":        {StageTransport, "IN_TRANSIT"},
	"IN_TRANSIT":       {StageTransport, "IN_TRANSIT"},
	"OUT_FOR_DELIVERY": {StageTransport, "IN_TRANSIT"},
	"ARRIVED_AT_HUB":   {StageReceipt, "IN_TRANSIT"},
	"STORED":           {StageReceipt, "IN_WAREHOUSE"},
	"DELIVERED":        {StageDelivery, "DELIVERED"},
	"RETURNED":         {StageException, "RETURNED"},
	"CANCELLED":        {StageException, "CANCELLED"},
}

// Event usa string vazia para texto ausente e nil para coordenadas ausentes.
// Coordenadas em graus × 1e5; precisão em centímetros.
type Event struct {
	ID            string
	ProductID     string
	Status        Status
	Stage         Stage
	Location      string
	Description   string
	OccurredAt    time.Time // instante do servidor, UTC, em microssegundos
	RecordedAt    time.Time // instante do aparelho (ordem da fila offline)
	LatitudeE5    *int64
	LongitudeE5   *int64
	AccuracyCm    *int64
	ClientEventID string
	CreatedAt     time.Time
	Proof         *ProofInfo // preenchido nas leituras; nil se o evento não tem prova
}

type ProofInfo struct {
	Hash          string
	OnChainTxHash string // vazio = prova pendente
}

type CreateInput struct {
	ProductID     string
	Status        Status
	Location      string
	Description   string
	LatitudeE5    *int64
	LongitudeE5   *int64
	AccuracyCm    *int64
	ClientEventID string
	RecordedAt    time.Time
}

// ProofInput é o que o módulo de prova precisa saber do evento recém-criado.
type ProofInput struct {
	EventID     string
	ProductID   string
	Status      string
	Location    string
	Description string
	OccurredAt  time.Time
	LatitudeE5  *int64
	LongitudeE5 *int64
	// Product é o cadastro do produto no momento do evento; entra na prova (decisão prova-v2-encadeada).
	Product ProductSnapshot
	// PrevHash é o hash da prova do evento anterior do mesmo produto (vazio no primeiro): liga as provas em corrente.
	PrevHash string
}

// ProductSnapshot são os dados do cadastro do produto que a prova cobre (texto ausente = vazio).
type ProductSnapshot struct {
	Name        string
	SKU         string
	Origin      string
	LotCode     string
	Description string
}

// Page pede uma página da linha do tempo: até Limit eventos, depois do cursor After (nil = do mais recente).
type Page struct {
	Limit int
	After *Cursor
}

// Cursor é a posição do último item de uma página (ordem: OccurredAt e ID, decrescentes).
type Cursor struct {
	At time.Time
	ID string
}
