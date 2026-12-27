package proof

import (
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

var (
	ErrNotFound     = errors.New("prova não encontrada")
	ErrConflict     = errors.New("já existe prova para o evento")
	ErrInvalidEvent = errors.New("dados do evento inválidos para prova")
	// ErrUnknownContract: a prova foi registrada num contrato que o adaptador não consulta (nem o atual
	// nem um legado configurado). Não prova adulteração: o selo fica pendente.
	ErrUnknownContract = errors.New("prova registrada em contrato não configurado")
	// ErrLinksUnsupported: nenhum contrato configurado tem o registro encadeado (registerLinked/successorOf, decisão
	// sucessora-no-proofregistry), ou seja, o contrato novo ainda não foi publicado. Não dá para saber se há sucessora; não é adulteração.
	ErrLinksUnsupported = errors.New("contrato sem registro encadeado")
)

// Hash é o SHA-256 da serialização canônica de um evento.
type Hash [32]byte

func (h Hash) Hex() string { return hex.EncodeToString(h[:]) }

func ParseHash(s string) (Hash, error) {
	var h Hash
	b, err := hex.DecodeString(s)
	if err != nil {
		return h, fmt.Errorf("hash inválido: %w", err)
	}
	if len(b) != len(h) {
		return h, fmt.Errorf("hash inválido: esperado %d bytes, recebido %d", len(h), len(b))
	}
	copy(h[:], b)
	return h, nil
}

// EventData é a visão do evento que entra na prova. O módulo event
// converte o seu modelo para este DTO na composição (cmd/api).
// Coordenadas ficam em graus × 1e5 (inteiro) para a prova não depender de float.
type EventData struct {
	EventID     string
	ProductID   string
	Status      string
	Location    string
	Description string
	OccurredAt  time.Time
	LatitudeE5  *int64
	LongitudeE5 *int64
	// Product e PrevHash entram a partir da canonização v2 (decisão prova-v2-encadeada).
	Product ProductData
	// PrevHash é o hash hexadecimal da prova do evento imediatamente anterior do mesmo produto, vazio no primeiro.
	// Na criação, é o do último evento gravado; na verificação, o do evento que de fato vem antes na linha do
	// tempo atual. Um evento apagado do meio muda esse valor e o hash deixa de conferir.
	PrevHash string
}

// ProductData são os dados do cadastro do produto cobertos pela prova v2 (texto ausente = vazio).
type ProductData struct {
	Name        string
	SKU         string
	Origin      string
	LotCode     string
	Description string
	// Daqui para baixo, só na v3 (decisão prova-v3-itens). Produto avulso: vazio e zero, menos CompanyID.
	CompanyID   string
	Collection  string
	ModelCode   string
	Serial      int
	EditionSize int
	Attributes  string // o JSON gravado, como texto: qualquer mudança nele muda o hash
}

// Proof é a prova gravada no banco. OnChainTxHash vazio significa prova pendente.
type Proof struct {
	EventID string
	Hash    Hash
	// HashUnreadable: o hash gravado no banco não é um SHA-256 em hexadecimal (Hash fica zerado). Só existe se
	// alguém mexeu no banco: a verificação dá Adulterado, a prova sai das consultas de leitura (Lookup) e o
	// reenvio nunca a registra on-chain.
	HashUnreadable bool
	// PrevHash é o hash da prova anterior do mesmo produto (zero no primeiro evento, nas provas v1 e nas anteriores
	// à migration 0006). O registro on-chain o usa para marcar a anterior como tendo sucessora (decisão sucessora-no-proofregistry).
	PrevHash Hash
	// CanonicalVersion é a versão da canonização com que Hash foi calculado (CanonicalV1 a CanonicalV3).
	CanonicalVersion int
	CreatedAt        time.Time
	OnChainTxHash    string
	OnChainAt        *time.Time
	// OnChainContract identifica o contrato do registro; vazio nas provas registradas antes de ele ser gravado.
	OnChainContract string
	// OnChainAttempts conta as tentativas de registro adiadas por falha da própria prova.
	OnChainAttempts int
}

type Seal string

const (
	SealIntact   Seal = "INTACT"
	SealPending  Seal = "PENDING"
	SealTampered Seal = "TAMPERED"
)

// SuccessorCheck diz quais provas a blockchain registra como a seguinte a esta (decisão sucessora-no-proofregistry), uma por contrato com
// registro encadeado. Vazio = nenhuma, ou nenhum contrato com o registro encadeado. Unavailable = a rede não
// respondeu (não dá para confirmar nem negar).
type SuccessorCheck struct {
	Successors  []Hash
	Unavailable bool
}

// Verification é o resultado que alimenta o selo de integridade.
type Verification struct {
	EventID        string
	Seal           Seal
	LocalMatches   bool
	OnChainChecked bool
	OnChainMatches bool
}
