// Package catalog cuida das coleções e dos modelos de uma empresa e gera os itens numerados (decisão itens-numerados).
package catalog

import (
	"errors"
	"time"
)

var (
	ErrCollectionNotFound = errors.New("coleção não encontrada")
	ErrModelNotFound      = errors.New("modelo não encontrado")
	ErrInvalid            = errors.New("dados do catálogo inválidos")
	ErrCollectionConflict = errors.New("já existe uma coleção com esse nome")
	ErrCodeConflict       = errors.New("já existe um modelo com esse código")
	// ErrLocked: há itens gerados, e o que entra na prova deles não muda mais.
	ErrLocked = errors.New("cadastro travado: já há itens gerados")
	// ErrArchived: coleção arquivada não recebe modelo nem gera item.
	ErrArchived = errors.New("coleção arquivada")
	// ErrEditionExceeded: a quantidade passa da tiragem do modelo.
	ErrEditionExceeded = errors.New("quantidade acima da tiragem do modelo")
	// ErrBatchConflict: o clientBatchId já identifica outra geração.
	ErrBatchConflict = errors.New("clientBatchId já usado em outra geração")
	// ErrDuplicateBatch é devolvido pelo Repository quando o clientBatchId já existe.
	ErrDuplicateBatch = errors.New("clientBatchId já registrado")
	// ErrItemCodeConflict: um produto avulso já usa o código que o item receberia.
	ErrItemCodeConflict = errors.New("já existe um item com um dos códigos a gerar")
	ErrPhotoNotFound    = errors.New("foto não encontrada")
	// ErrPhotosUnavailable: o servidor não tem onde guardar fotos (PHOTOS_DIR).
	ErrPhotosUnavailable = errors.New("as fotos estão indisponíveis no momento")
)

const (
	MaxBatch      = 500    // itens por geração
	MaxEdition    = 999999 // tiragem e número máximos
	MaxAttributes = 20     // por item, somando os do modelo e os da geração
)

// Attribute é um dado livre do ramo da empresa: tamanho, cor, voltagem.
type Attribute struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type Collection struct {
	ID          string
	CompanyID   string
	Name        string
	Description string
	Archived    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Model struct {
	ID           string
	CompanyID    string
	CollectionID string
	Name         string
	Code         string
	Origin       string
	Description  string
	EditionSize  int // tiragem; 0 = sem limite
	Attributes   []Attribute
	// Generated é quantos itens já existem: o próximo número é Generated+1, e acima de zero o cadastro está travado.
	Generated int
	PhotoID   string // vazio = sem foto; não entra na prova
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Batch é uma geração já feita. O ID é o clientBatchId, o que torna o pedido repetível.
type Batch struct {
	ID          string
	CompanyID   string
	ModelID     string
	FirstSerial int
	Quantity    int
	Attributes  string // o JSON dos atributos da geração, para reconhecer o pedido repetido
	CreatedAt   time.Time
}

// NewItem é o que o módulo de produtos precisa para gravar um item. Attributes é o JSON que entra na prova.
type NewItem struct {
	CompanyID, Name, SKU, Origin, Description string
	ModelID, ModelCode, Collection            string
	Serial, EditionSize                       int
	Attributes                                string
}

// Item é o item gerado, como sai na resposta.
type Item struct {
	ID     string
	SKU    string
	Serial int
	// SecretCode só vem na geração; no pedido repetido vem vazio, porque o banco guarda só o hash (decisão codigo-secreto).
	SecretCode string
}

type CollectionInput struct {
	CompanyID   string
	Name        string
	Description string
}

type CollectionPatch struct {
	Name        *string
	Description *string
	Archived    *bool
}

type ModelInput struct {
	CompanyID    string
	CollectionID string
	Name         string
	Code         string
	Origin       string
	Description  string
	EditionSize  int
	Attributes   []Attribute
}

type ModelPatch struct {
	Name        *string
	Code        *string
	Origin      *string
	Description *string
	EditionSize *int
	Attributes  *[]Attribute
}

type GenerateInput struct {
	CompanyID     string
	ModelID       string
	Quantity      int
	Attributes    []Attribute // valem para todos os itens desta geração (ex.: Tamanho M)
	ClientBatchID string
}

type Generated struct {
	Batch Batch
	Items []Item
}
