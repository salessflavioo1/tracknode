package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Repository é a porta de persistência consumida pelo service.
type Repository interface {
	// Insert devolve ErrEmailConflict quando o e-mail já existe.
	Insert(ctx context.Context, u User) error
	FindByID(ctx context.Context, id string) (User, error)
	FindByEmail(ctx context.Context, email string) (User, error)
	List(ctx context.Context) ([]User, error)
	// Update grava senha, perfil e situação; devolve ErrNotFound se o usuário não existe.
	Update(ctx context.Context, u User) error
	// FindByIDForUpdate e LockActiveAdmins travam as linhas lidas até o fim da transação.
	FindByIDForUpdate(ctx context.Context, id string) (User, error)
	LockActiveAdmins(ctx context.Context) ([]string, error)
}

// PasswordHasher esconde o algoritmo de hash (bcrypt hoje) do service.
type PasswordHasher interface {
	Hash(password string) (string, error)
	// Verify devolve nil se a senha confere com o hash.
	Verify(hash, password string) error
}

// SessionRepository é a porta de persistência dos refresh tokens.
type SessionRepository interface {
	InsertRefresh(ctx context.Context, t RefreshToken) error
	// FindRefreshByHash devolve ErrNotFound se não existir.
	FindRefreshByHash(ctx context.Context, hash string) (RefreshToken, error)
	// MarkRefreshUsed marca o token como usado e devolve true só se ele ainda não tinha sido usado nem revogado.
	MarkRefreshUsed(ctx context.Context, id string, at time.Time) (bool, error)
	RevokeFamily(ctx context.Context, familyID string, at time.Time) error
	RevokeUserSessions(ctx context.Context, userID string, at time.Time) error
}

// AccessTokens emite e valida o token de acesso curto (JWT hoje).
type AccessTokens interface {
	Issue(c Claims, ttl time.Duration) (token string, expiresAt time.Time, err error)
	// Parse devolve ErrInvalidToken para qualquer token mal formado, expirado ou com assinatura errada.
	Parse(token string) (Claims, error)
}

// TxRunner roda fn numa transação (a mesma porta que o módulo event usa).
type TxRunner interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type Deps struct {
	Users      Repository
	Sessions   SessionRepository
	Hasher     PasswordHasher
	Tokens     AccessTokens
	Tx         TxRunner
	AccessTTL  time.Duration // padrão 15 min
	RefreshTTL time.Duration // padrão 30 dias
}

type Service struct {
	repo       Repository
	sessions   SessionRepository
	hasher     PasswordHasher
	tokens     AccessTokens
	tx         TxRunner
	accessTTL  time.Duration
	refreshTTL time.Duration
	now        func() time.Time
	// dummyHash é comparado quando o e-mail não existe, para o tempo de resposta não revelar quais e-mails estão cadastrados.
	dummyHash string
}

func NewService(d Deps) (*Service, error) {
	dummy, err := d.Hasher.Hash("senha-que-nunca-sera-usada")
	if err != nil {
		return nil, fmt.Errorf("preparar hash de referência: %w", err)
	}
	if d.AccessTTL == 0 {
		d.AccessTTL = 15 * time.Minute
	}
	if d.RefreshTTL == 0 {
		d.RefreshTTL = 30 * 24 * time.Hour
	}
	return &Service{
		repo: d.Users, sessions: d.Sessions, hasher: d.Hasher, tokens: d.Tokens, tx: d.Tx,
		accessTTL: d.AccessTTL, refreshTTL: d.RefreshTTL, dummyHash: dummy,
		now: func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) },
	}, nil
}

// CreateUser cadastra sem conferir quem pede: serve à criação do primeiro ADMIN (bootstrap) e aos
// testes. Pedido de um usuário passa por CreateUserAs.
func (s *Service) CreateUser(ctx context.Context, email, password string, role Role) (User, error) {
	u, err := s.newUser(email, password, role)
	if err != nil {
		return User{}, err
	}
	if err := s.repo.Insert(ctx, u); err != nil {
		return User{}, fmt.Errorf("cadastrar usuário: %w", err)
	}
	return u, nil
}

// CreateUserAs cadastra a pedido de actorID, que precisa ser, dentro da transação, um administrador
// ativo; senão, ErrForbidden. Os administradores ativos ficam travados até a gravação, então um
// rebaixamento de quem pede não passa no meio (decisão perfil-conferido-no-banco).
func (s *Service) CreateUserAs(ctx context.Context, actorID, email, password string, role Role) (User, error) {
	u, err := s.newUser(email, password, role) // fora da transação: o bcrypt é lento
	if err != nil {
		return User{}, err
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		admins, err := s.repo.LockActiveAdmins(ctx)
		if err != nil {
			return fmt.Errorf("travar administradores: %w", err)
		}
		if !slices.Contains(admins, actorID) {
			return ErrForbidden
		}
		if err := s.repo.Insert(ctx, u); err != nil {
			return fmt.Errorf("cadastrar usuário: %w", err)
		}
		return nil
	})
	if err != nil {
		return User{}, err
	}
	return u, nil
}

// newUser valida os dados e prepara o usuário ativo, com o hash da senha.
func (s *Service) newUser(email, password string, role Role) (User, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return User{}, err
	}
	if err := validatePassword(password); err != nil {
		return User{}, err
	}
	if !role.Valid() {
		return User{}, fmt.Errorf("%w: perfil %q desconhecido", ErrInvalid, role)
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return User{}, fmt.Errorf("gerar hash da senha: %w", err)
	}
	now := s.now()
	return User{ID: uuid.NewString(), Email: email, PasswordHash: hash, Role: role, Active: true, CreatedAt: now, UpdatedAt: now}, nil
}

// Authenticate confere e-mail e senha. Qualquer falha (e-mail inexistente, senha errada,
// usuário inativo) devolve o mesmo ErrInvalidCredentials, sem dizer qual foi.
func (s *Service) Authenticate(ctx context.Context, email, password string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := s.repo.FindByEmail(ctx, email)
	if errors.Is(err, ErrNotFound) {
		_ = s.hasher.Verify(s.dummyHash, password)
		return User{}, ErrInvalidCredentials
	}
	if err != nil {
		return User{}, fmt.Errorf("buscar usuário: %w", err)
	}
	if err := s.hasher.Verify(u.PasswordHash, password); err != nil || !u.Active {
		return User{}, ErrInvalidCredentials
	}
	return u, nil
}

func (s *Service) Get(ctx context.Context, id string) (User, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return User{}, fmt.Errorf("buscar usuário: %w", err)
	}
	return u, nil
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	us, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("listar usuários: %w", err)
	}
	return us, nil
}

// UserPatch traz só os campos a mudar (nil = manter).
type UserPatch struct {
	Role     *Role
	Active   *bool
	Password *string
}

// UpdateUser aplica a mudança inteira numa só transação: ou tudo grava, ou nada. Regras:
//   - quem edita (actorID) precisa ser, dentro da transação, um administrador ativo; senão,
//     ErrForbidden. O perfil do token pode estar até 15 min atrasado, e um ADMIN recém-desativado
//     ou rebaixado não pode reativar nem promover a si mesmo;
//   - quem edita não desativa nem rebaixa a própria conta;
//   - o sistema nunca fica sem administrador ativo. Os administradores ativos são travados antes
//     do usuário, sempre nessa ordem, então dois rebaixamentos simultâneos não passam juntos, e
//     ninguém rebaixa quem edita enquanto a edição corre;
//   - desativar ou trocar a senha encerra todas as sessões do usuário.
func (s *Service) UpdateUser(ctx context.Context, actorID, id string, p UserPatch) (User, error) {
	if p.Role == nil && p.Active == nil && p.Password == nil {
		return User{}, fmt.Errorf("%w: informe role, active ou password", ErrInvalid)
	}
	if p.Role != nil && !p.Role.Valid() {
		return User{}, fmt.Errorf("%w: perfil %q desconhecido", ErrInvalid, *p.Role)
	}
	demotes := p.Active != nil && !*p.Active || p.Role != nil && *p.Role != RoleAdmin
	if actorID == id && demotes {
		return User{}, fmt.Errorf("%w: você não pode desativar nem rebaixar a própria conta", ErrInvalid)
	}
	hash := ""
	if p.Password != nil {
		if err := validatePassword(*p.Password); err != nil {
			return User{}, err
		}
		h, err := s.hasher.Hash(*p.Password) // fora da transação: o bcrypt é lento
		if err != nil {
			return User{}, fmt.Errorf("gerar hash da senha: %w", err)
		}
		hash = h
	}

	var out User
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		admins, err := s.repo.LockActiveAdmins(ctx)
		if err != nil {
			return fmt.Errorf("travar administradores: %w", err)
		}
		if !slices.Contains(admins, actorID) {
			return ErrForbidden
		}
		u, err := s.repo.FindByIDForUpdate(ctx, id)
		if err != nil {
			return fmt.Errorf("buscar usuário: %w", err)
		}
		if demotes && u.Role == RoleAdmin && u.Active && len(admins) <= 1 {
			return fmt.Errorf("%w: é o último administrador ativo", ErrInvalid)
		}
		if p.Role != nil {
			u.Role = *p.Role
		}
		if p.Active != nil {
			u.Active = *p.Active
		}
		if p.Password != nil {
			u.PasswordHash = hash
		}
		u.UpdatedAt = s.now()
		if err := s.repo.Update(ctx, u); err != nil {
			return fmt.Errorf("atualizar usuário: %w", err)
		}
		if p.Password != nil || p.Active != nil && !*p.Active {
			if err := s.sessions.RevokeUserSessions(ctx, id, u.UpdatedAt); err != nil {
				return fmt.Errorf("revogar sessões do usuário: %w", err)
			}
		}
		out = u
		return nil
	})
	if err != nil {
		return User{}, err
	}
	return out, nil
}

func normalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > 254 {
		return "", fmt.Errorf("%w: e-mail inválido", ErrInvalid)
	}
	return email, nil
}

func validatePassword(p string) error {
	if len([]rune(p)) < MinPasswordLen {
		return fmt.Errorf("%w: a senha precisa de pelo menos %d caracteres", ErrInvalid, MinPasswordLen)
	}
	if len(p) > MaxPasswordLen {
		return fmt.Errorf("%w: a senha pode ter no máximo %d bytes", ErrInvalid, MaxPasswordLen)
	}
	return nil
}
