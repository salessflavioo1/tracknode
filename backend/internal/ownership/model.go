// Package ownership cuida da posse dos itens. Nesta fase, só do código secreto que prova a posse na primeira vez
// (decisão codigo-secreto); assumir e transferir entram na fase 4 da proposta.
package ownership

import "errors"

var (
	ErrInvalid      = errors.New("pedido de códigos inválido")
	ErrItemNotFound = errors.New("item não encontrado")
	ErrCancelled    = errors.New("item cancelado não recebe código")
)

// MaxCodes é quantos códigos saem por pedido: o mesmo limite da geração de itens.
const MaxCodes = 500

// Item é o que este módulo precisa saber de um item.
type Item struct {
	ID        string
	SKU       string
	Cancelled bool
}

// Issued é um código recém-emitido. É a única vez que ele existe fora do cartão: o banco guarda só o hash.
type Issued struct {
	Item Item
	Code string
}
