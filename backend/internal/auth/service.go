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
	List(ctx context.Context, companyID string) ([]User, error)
	// Update grava senha, perfil e situação; devolve ErrNotFound se o usuário não existe.
	Update(ctx context.Context, u User) error
	// FindByIDForUpdate e LockActiveAdmins travam as linhas lidas até o fim da transação.
	FindByIDForUpdate(ctx context.Context, id string) (User, error)
	LockActiveAdmins(ctx context.Context, companyID string) ([]string, error)
	// Delete apaga a conta e as sessões dela.
	Delete(ctx context.Context, id string) error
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

// Companies é a porta para o módulo de empresas: a equipe de uma empresa desativada não entra nem grava.
type Companies interface {
	Active(ctx context.Context, companyID string) (bool, error)
}

type Deps struct {
	Users      Repository
	Companies  Companies
	Sessions   SessionRepository
	Hasher     PasswordHasher
	Tokens     AccessTokens
	Tx         TxRunner
	AccessTTL  time.Duration // padrão 15 min
	RefreshTTL time.Duration // padrão 30 dias
	Codes      CodeRepository
	CodeKey    []byte // chave do HMAC dos códigos enviados por e-mail
}

type Service struct {
	repo       Repository
	companies  Companies
	sessions   SessionRepository
	hasher     PasswordHasher
	tokens     AccessTokens
	tx         TxRunner
	accessTTL  time.Duration
	refreshTTL time.Duration
	now        func() time.Time
	// dummyHash é comparado quando o e-mail não existe, para o tempo de resposta não revelar quais e-mails estão cadastrados.
	dummyHash string
	codes     CodeRepository
	codeKey   []byte
	mailer    Mailer      // nil = cadastro de cliente e troca de senha por e-mail desligados
	ownership Possessions // ligado depois da construção, porque o módulo de posse depende deste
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
		repo: d.Users, companies: d.Companies, sessions: d.Sessions, hasher: d.Hasher, tokens: d.Tokens, tx: d.Tx,
		accessTTL: d.AccessTTL, refreshTTL: d.RefreshTTL, dummyHash: dummy, codes: d.Codes, codeKey: d.CodeKey,
		now: func() time.Time { return time.Now().UTC().Truncate(time.Microsecond) },
	}, nil
}

// CreateUser cadastra sem conferir quem pede: serve à criação do primeiro ADMIN (bootstrap) e aos
// testes. Pedido de um usuário passa por CreateUserAs.
func (s *Service) CreateUser(ctx context.Context, companyID, email, password string, role Role) (User, error) {
	u, err := s.newUser(companyID, email, password, role)
	if err != nil {
		return User{}, err
	}
	if err := s.repo.Insert(ctx, u); err != nil {
		return User{}, fmt.Errorf("cadastrar usuário: %w", err)
	}
	return u, nil
}

// EnsurePlatformUser cria a conta da plataforma se o e-mail ainda não existe. Se existe com outra senha, grava a
// nova e encerra as sessões: é assim que essa credencial se troca, porque nenhuma rota a edita. E-mail de uma conta de
// equipe dá ErrEmailConflict, em vez de promovê-la.
func (s *Service) EnsurePlatformUser(ctx context.Context, email, password string) (bool, error) {
	u, err := s.newUser("", email, password, RolePlatform)
	if err != nil {
		return false, err
	}
	existing, err := s.repo.FindByEmail(ctx, u.Email)
	if err == nil {
		if existing.Role != RolePlatform {
			return false, fmt.Errorf("%w: o e-mail da plataforma já é de outra conta", ErrEmailConflict)
		}
		if s.hasher.Verify(existing.PasswordHash, password) == nil {
			return false, nil
		}
		return false, s.tx.WithinTx(ctx, func(ctx context.Context) error {
			cur, err := s.repo.FindByIDForUpdate(ctx, existing.ID)
			if err != nil {
				return fmt.Errorf("travar conta da plataforma: %w", err)
			}
			cur.PasswordHash, cur.UpdatedAt = u.PasswordHash, s.now()
			if err := s.repo.Update(ctx, cur); err != nil {
				return fmt.Errorf("trocar senha da plataforma: %w", err)
			}
			if err := s.sessions.RevokeUserSessions(ctx, cur.ID, cur.UpdatedAt); err != nil {
				return fmt.Errorf("revogar sessões da plataforma: %w", err)
			}
			return nil
		})
	}
	if !errors.Is(err, ErrNotFound) {
		return false, fmt.Errorf("buscar conta da plataforma: %w", err)
	}
	if err := s.repo.Insert(ctx, u); err != nil {
		return false, fmt.Errorf("cadastrar conta da plataforma: %w", err)
	}
	return true, nil
}

// enabled diz se a conta pode ter sessão e gravar agora: ela e a empresa dela, se houver, precisam estar ativas.
func (s *Service) enabled(ctx context.Context, u User) (bool, error) {
	if !u.Active || !(Claims{CompanyID: u.CompanyID, Role: u.Role}).consistent() {
		return false, nil
	}
	if u.CompanyID == "" {
		return true, nil
	}
	ok, err := s.companies.Active(ctx, u.CompanyID)
	if err != nil {
		return false, fmt.Errorf("conferir empresa da conta: %w", err)
	}
	return ok, nil
}

// companyOf devolve a empresa de quem pede. Ela nunca muda, então não precisa de trava; a situação e o perfil de
// quem pede são conferidos por LockActiveAdmins, na transação.
func (s *Service) companyOf(ctx context.Context, actorID string) (string, error) {
	actor, err := s.repo.FindByID(ctx, actorID)
	if errors.Is(err, ErrNotFound) || err == nil && actor.CompanyID == "" {
		return "", ErrForbidden
	}
	if err != nil {
		return "", fmt.Errorf("buscar quem pede: %w", err)
	}
	return actor.CompanyID, nil
}

// CreateUserAs cadastra na empresa de actorID, que precisa ser, dentro da transação, um administrador
// ativo; senão, ErrForbidden. Os administradores ativos ficam travados até a gravação, então um
// rebaixamento de quem pede não passa no meio (decisão perfil-conferido-no-banco).
func (s *Service) CreateUserAs(ctx context.Context, actorID, email, password string, role Role) (User, error) {
	companyID, err := s.companyOf(ctx, actorID)
	if err != nil {
		return User{}, err
	}
	u, err := s.newUser(companyID, email, password, role) // fora da transação: o bcrypt é lento
	if err != nil {
		return User{}, err
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		admins, err := s.repo.LockActiveAdmins(ctx, companyID)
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
func (s *Service) newUser(companyID, email, password string, role Role) (User, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return User{}, err
	}
	if err := validatePassword(password); err != nil {
		return User{}, err
	}
	if !(Claims{CompanyID: companyID, Role: role}).consistent() {
		return User{}, fmt.Errorf("%w: perfil %q desconhecido ou sem empresa", ErrInvalid, role)
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return User{}, fmt.Errorf("gerar hash da senha: %w", err)
	}
	now := s.now()
	return User{ID: uuid.NewString(), CompanyID: companyID, Email: email, PasswordHash: hash, Role: role, Active: true, CreatedAt: now, UpdatedAt: now}, nil
}

// Authenticate confere e-mail e senha. Qualquer falha (e-mail inexistente, senha errada,
// usuário ou empresa inativos) devolve o mesmo ErrInvalidCredentials, sem dizer qual foi.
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
	if err := s.hasher.Verify(u.PasswordHash, password); err != nil {
		return User{}, ErrInvalidCredentials
	}
	ok, err := s.enabled(ctx, u)
	if err != nil {
		return User{}, err
	}
	if !ok {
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

// List devolve as contas da empresa.
func (s *Service) List(ctx context.Context, companyID string) ([]User, error) {
	us, err := s.repo.List(ctx, companyID)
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
//   - só contas da mesma empresa; a de outra é ErrNotFound, sem dizer que existe;
//   - quem edita não desativa nem rebaixa a própria conta;
//   - a empresa nunca fica sem administrador ativo. Os administradores ativos são travados antes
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
	companyID, err := s.companyOf(ctx, actorID)
	if err != nil {
		return User{}, err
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
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		admins, err := s.repo.LockActiveAdmins(ctx, companyID)
		if err != nil {
			return fmt.Errorf("travar administradores: %w", err)
		}
		if !slices.Contains(admins, actorID) {
			return ErrForbidden
		}
		// A empresa nunca muda: conferir antes de travar evita que dois administradores de empresas diferentes
		// travem as contas um do outro (deadlock).
		if target, err := s.repo.FindByID(ctx, id); err != nil {
			return fmt.Errorf("buscar usuário: %w", err)
		} else if target.CompanyID != companyID {
			return fmt.Errorf("buscar usuário: %w", ErrNotFound)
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
