package product

import (
	"errors"
	"time"
)

var (
	ErrNotFound    = errors.New("produto não encontrado")
	ErrSKUConflict = errors.New("SKU já cadastrado")
	ErrInvalid     = errors.New("dados do produto inválidos")
)

// Status é o estado atual do produto na cadeia.
type Status string

const (
	StatusCreated     Status = "CREATED"
	StatusInProd      Status = "IN_PRODUCTION"
	StatusInTransit   Status = "IN_TRANSIT"
	StatusInWarehouse Status = "IN_WAREHOUSE"
	StatusDelivered   Status = "DELIVERED"
	StatusSold        Status = "SOLD"
	StatusReturned    Status = "RETURNED"
	StatusCancelled   Status = "CANCELLED"
)

func (s Status) Valid() bool {
	switch s {
	case StatusCreated, StatusInProd, StatusInTransit, StatusInWarehouse, StatusDelivered, StatusSold, StatusReturned, StatusCancelled:
		return true
	}
	return false
}

// Product usa string vazia para campos opcionais ausentes.
type Product struct {
	ID            string
	CompanyID     string // dona do item; toda consulta da equipe filtra por ela (decisão empresas-isoladas)
	Name          string
	SKU           string // código do item, único na empresa
	Origin        string
	LotCode       string
	Description   string
	CurrentStatus Status
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Numbered
}

// Numbered são os dados do item gerado por um modelo (zero value = produto avulso). É uma cópia feita na geração:
// entra na prova v3 e não muda mais (decisão itens-numerados).
type Numbered struct {
	ModelID     string
	Collection  string
	ModelCode   string
	Serial      int    // número da peça, a partir de 1
	EditionSize int    // tiragem; 0 = sem limite
	Attributes  string // JSON [{"name","value"}] exatamente como gravado
}

// Page pede uma página da lista: até Limit produtos, depois do cursor After (nil = dos mais recentes).
type Page struct {
	Limit int
	After *Cursor
}

// Cursor é a posição do último item de uma página (ordem: CreatedAt e ID, decrescentes).
type Cursor struct {
	At time.Time
	ID string
}

type CreateInput struct {
	CompanyID   string
	Name        string
	SKU         string
	Origin      string
	LotCode     string
	Description string
}

// Filter restringe a listagem; os vazios não filtram, e os preenchidos se somam.
type Filter struct {
	Lot        string
	ModelID    string
	Collection string // nome do agrupador, como está no item
	Status     Status
	Text       string // trecho do código ou do nome, sem diferenciar maiúsculas
}

// LastEvent é o registro mais recente de um item, para as listas da equipe. Não é um veredito: o selo só sai da
// verificação, que confere a prova.
type LastEvent struct {
	Status        string
	Location      string
	At            time.Time
	OnChainTxHash string // vazio = registro na blockchain pendente
}

// ItemInput é um item numerado a gravar. Quem o monta (o catálogo) já validou os dados.
type ItemInput struct {
	CompanyID, Name, SKU, Origin, Description string
	Numbered
}
