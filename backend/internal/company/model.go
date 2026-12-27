// Package company cuida das empresas: cada item, coleção e conta de equipe pertence a uma só, e nenhuma enxerga as
// outras (decisão empresas-isoladas).
package company

import (
	"errors"
	"time"
)

// InitialID é a empresa criada pela migration 0007: recebeu tudo o que existia antes de haver empresas.
const InitialID = "00000000-0000-4000-8000-000000000001"

var (
	ErrNotFound     = errors.New("empresa não encontrada")
	ErrNameConflict = errors.New("já existe uma empresa com esse nome")
	ErrInvalid      = errors.New("dados da empresa inválidos")
	// ErrAdminEmailConflict: o e-mail do primeiro administrador já é de outra conta.
	ErrAdminEmailConflict = errors.New("e-mail já cadastrado")
)

// Step é uma etapa que a empresa usa, com o nome que ela dá. O significado do status é fixo, igual para todas.
type Step struct {
	Status string `json:"status"`
	Label  string `json:"label"`
}

type Company struct {
	ID              string
	Name            string
	Active          bool
	CollectionLabel string // como a empresa chama o agrupador: "Coleção", "Safra", "Linha"
	ItemLabel       string // como chama o item: "Peça", "Garrafa"
	// Os plurais vão no menu e nos títulos: não há regra que os derive ("Coleções", "Itens").
	CollectionLabelPlural string
	ItemLabelPlural       string
	// Steps são as etapas oferecidas nas telas; vazio = todas, com os nomes padrão. É apresentação: a API aceita
	// qualquer status conhecido, para um app desatualizado ou uma fila offline não perder registro.
	Steps     []Step
	CreatedAt time.Time
	UpdatedAt time.Time
}

type CreateInput struct {
	Name          string
	AdminEmail    string
	AdminPassword string
}

// Settings é o que o administrador da empresa ajusta (nil = manter). O nome fica fora: ele é único no sistema, e o
// conflito revelaria ao administrador quem são as outras empresas. Só a plataforma renomeia.
type Settings struct {
	CollectionLabel       *string
	ItemLabel             *string
	CollectionLabelPlural *string
	ItemLabelPlural       *string
	Steps                 *[]Step
}

// PlatformPatch é o que a plataforma ajusta (nil = manter).
type PlatformPatch struct {
	Name   *string
	Active *bool
}
