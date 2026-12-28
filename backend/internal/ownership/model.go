// Package ownership cuida da posse dos itens (decisões codigo-secreto e posse-dos-itens): o código secreto prova a posse
// na primeira vez, e depois disso só o dono passa o item adiante. A pessoa nunca aparece na linha do tempo, na prova nem
// para a empresa.
package ownership

import (
	"errors"
	"time"
)

var (
	ErrInvalid      = errors.New("pedido inválido")
	ErrItemNotFound = errors.New("item não encontrado")
	ErrCancelled    = errors.New("item cancelado")
	ErrOwned        = errors.New("item já tem dono")
	// ErrInvalidCode vale para código secreto e convite: errado, vencido, já usado ou nunca emitido.
	ErrInvalidCode = errors.New("código incorreto ou que já não vale")
	// ErrOwnTransfer: o dono tentou receber o próprio item.
	ErrOwnTransfer = errors.New("este item já é seu")
	// ErrNotice: item com aviso de perda ou roubo não muda de dono.
	ErrNotice = errors.New("retire o aviso de perda ou roubo antes de transferir")
	// ErrAccount: a conta deixou de existir ou de ser de cliente.
	ErrAccount = errors.New("conta indisponível")
	// ErrNotFound é do Repository: não há o registro pedido.
	ErrNotFound = errors.New("registro de posse não encontrado")
	// ErrBrokenChain: a linha do tempo do item foi mexida no banco, e nada novo é gravado nela.
	ErrBrokenChain = errors.New("corrente de provas do item quebrada")
)

// MaxCodes é quantos códigos saem por pedido: o mesmo limite da geração de itens.
const MaxCodes = 500

// TransferTTL é a validade do convite de transferência.
const TransferTTL = 48 * time.Hour

// Item é o que este módulo precisa saber de um item.
type Item struct {
	ID        string
	SKU       string
	Cancelled bool
}

// Details é o que o dono vê do item, além da posse. Texto ausente = vazio.
type Details struct {
	ID, Name, SKU, Status             string
	Collection, CompanyName, PhotoURL string
	Serial, EditionSize               int
}

// Issued é um código recém-emitido. É a única vez que ele existe fora do cartão: o banco guarda só o hash.
type Issued struct {
	Item Item
	Code string
}

// Notice é o aviso do dono. Não muda o selo, que fala dos registros e não de quem está com o item.
type Notice string

const (
	NoticeLost   Notice = "LOST"
	NoticeStolen Notice = "STOLEN"
)

func (n Notice) valid() bool { return n == NoticeLost || n == NoticeStolen }

// Possession é a posse de um item.
type Possession struct {
	ProductID         string
	UserID            string
	Since             time.Time
	Notice            Notice // vazio = sem aviso
	NoticeAt          *time.Time
	TransferExpiresAt *time.Time // nil = sem convite em aberto
}

type Transfer struct {
	ProductID string
	CodeHash  string
	ExpiresAt time.Time
}

// Owned é um item do cliente.
type Owned struct {
	Details
	Possession
}

// Change é a mudança de dono que vai para a linha do tempo.
type Change int

const (
	Claimed Change = iota
	Transferred
)
