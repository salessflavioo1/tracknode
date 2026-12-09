package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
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

func (s *Service) CreateUser(ctx context.Context, email, password string, role Role) (User, error) {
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
	u := User{ID: uuid.NewString(), Email: email, PasswordHash: hash, Role: role, Active: true, CreatedAt: now, UpdatedAt: now}
	if err := s.repo.Insert(ctx, u); err != nil {
		return User{}, fmt.Errorf("cadastrar usuário: %w", err)
	}
	return u, nil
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

func (s *Service) SetRole(ctx context.Context, id string, role Role) (User, error) {
	if !role.Valid() {
		return User{}, fmt.Errorf("%w: perfil %q desconhecido", ErrInvalid, role)
	}
	return s.update(ctx, id, func(u *User) error { u.Role = role; return nil })
}

func (s *Service) SetActive(ctx context.Context, id string, active bool) (User, error) {
	u, err := s.update(ctx, id, func(u *User) error { u.Active = active; return nil })
	if err != nil {
		return User{}, err
	}
	if !active {
		if err := s.sessions.RevokeUserSessions(ctx, id, s.now()); err != nil {
			return User{}, fmt.Errorf("revogar sessões do usuário desativado: %w", err)
		}
	}
	return u, nil
}

func (s *Service) SetPassword(ctx context.Context, id, password string) (User, error) {
	if err := validatePassword(password); err != nil {
		return User{}, err
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return User{}, fmt.Errorf("gerar hash da senha: %w", err)
	}
	u, err := s.update(ctx, id, func(u *User) error { u.PasswordHash = hash; return nil })
	if err != nil {
		return User{}, err
	}
	// trocar a senha encerra todas as sessões abertas
	if err := s.sessions.RevokeUserSessions(ctx, id, s.now()); err != nil {
		return User{}, fmt.Errorf("revogar sessões após troca de senha: %w", err)
	}
	return u, nil
}

func (s *Service) update(ctx context.Context, id string, change func(*User) error) (User, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return User{}, fmt.Errorf("buscar usuário: %w", err)
	}
	if err := change(&u); err != nil {
		return User{}, err
	}
	u.UpdatedAt = s.now()
	if err := s.repo.Update(ctx, u); err != nil {
		return User{}, fmt.Errorf("atualizar usuário: %w", err)
	}
	return u, nil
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
