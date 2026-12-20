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
	StatusReturned    Status = "RETURNED"
	StatusCancelled   Status = "CANCELLED"
)

func (s Status) Valid() bool {
	switch s {
	case StatusCreated, StatusInProd, StatusInTransit, StatusInWarehouse, StatusDelivered, StatusReturned, StatusCancelled:
		return true
	}
	return false
}

// Product usa string vazia para campos opcionais ausentes.
type Product struct {
	ID            string
	Name          string
	SKU           string
	Origin        string
	LotCode       string
	Description   string
	CurrentStatus Status
	CreatedAt     time.Time
	UpdatedAt     time.Time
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
	Name        string
	SKU         string
	Origin      string
	LotCode     string
	Description string
}
