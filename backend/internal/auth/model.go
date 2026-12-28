package auth

import (
	"errors"
	"time"
)

var (
	ErrNotFound           = errors.New("usuário não encontrado")
	ErrEmailConflict      = errors.New("e-mail já cadastrado")
	ErrInvalid            = errors.New("dados do usuário inválidos")
	ErrInvalidCredentials = errors.New("e-mail ou senha incorretos")
	// ErrForbidden: quem pede não é, agora, um administrador ativo (o token pode estar atrasado).
	ErrForbidden = errors.New("ação permitida só a administrador ativo")
	// ErrInvalidToken vale para access e refresh: mal formado, expirado, revogado ou já usado.
	ErrInvalidToken = errors.New("token inválido ou expirado")
)

type Role string

const (
	RoleAdmin    Role = "ADMIN"
	RoleOperator Role = "OPERATOR"
	RoleAuditor  Role = "AUDITOR"
	// RolePlatform cria e desativa empresas. Não pertence a nenhuma e não vê os dados delas (decisão empresas-isoladas).
	RolePlatform Role = "PLATFORM"
	// RoleCustomer é a conta do cliente final, criada por ele mesmo no app. Não pertence a empresa nenhuma
	// (decisão contas-de-cliente).
	RoleCustomer Role = "CUSTOMER"
)

// Valid diz se é um perfil de equipe, o único tipo que a API deixa atribuir. RolePlatform e RoleCustomer ficam de fora de propósito:
// senão o administrador de uma empresa promoveria alguém a dono da plataforma.
func (r Role) Valid() bool { return r == RoleAdmin || r == RoleOperator || r == RoleAuditor }

// CanWrite: o auditor só lê (cadastra produto e registra evento são ações de ADMIN e OPERATOR).
func (r Role) CanWrite() bool { return r == RoleAdmin || r == RoleOperator }

const (
	MinPasswordLen = 12
	// MaxPasswordLen existe porque o bcrypt só considera os primeiros 72 bytes.
	MaxPasswordLen = 72
)

type User struct {
	ID           string
	CompanyID    string // nunca muda; vazio nas contas da plataforma e de cliente
	Email        string
	PasswordHash string
	Role         Role
	Active       bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
	// PrivacyAcceptedAt: quando o cliente aceitou a política de privacidade; nil nas contas de equipe.
	PrivacyAcceptedAt *time.Time
}

// Claims é o que o access token carrega.
type Claims struct {
	UserID    string
	CompanyID string
	Role      Role
}

// consistent: equipe sempre tem empresa; plataforma e cliente, nunca. Um token emitido antes de haver empresas não passa, e
// o cliente renova a sessão.
func (c Claims) consistent() bool {
	if c.Role == RolePlatform || c.Role == RoleCustomer {
		return c.CompanyID == ""
	}
	return c.Role.Valid() && c.CompanyID != ""
}

// RefreshToken é o registro do refresh token. O valor em si nunca é gravado, só o SHA-256 dele.
type RefreshToken struct {
	ID        string
	UserID    string
	FamilyID  string
	TokenHash string
	CreatedAt time.Time
	ExpiresAt time.Time
	UsedAt    *time.Time
	RevokedAt *time.Time
}

// Session é o que o cliente recebe no login e a cada renovação.
type Session struct {
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
	User             User
}
