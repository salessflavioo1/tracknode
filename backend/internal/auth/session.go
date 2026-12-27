package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// Login confere as credenciais e abre uma sessão nova (uma família de refresh tokens).
func (s *Service) Login(ctx context.Context, email, password string) (Session, error) {
	u, err := s.Authenticate(ctx, email, password) // fora da transação: o bcrypt é lento
	if err != nil {
		return Session{}, err
	}
	// A sessão só abre se a senha conferida ainda é a do banco, com o usuário travado: uma troca de
	// senha ou desativação confirmada depois do bcrypt derruba este login, como derruba as sessões
	// que já existiam (UpdateUser revoga com o usuário travado).
	var sess Session
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		cur, err := s.repo.FindByIDForUpdate(ctx, u.ID)
		if errors.Is(err, ErrNotFound) {
			return ErrInvalidCredentials
		}
		if err != nil {
			return fmt.Errorf("travar usuário do login: %w", err)
		}
		if !cur.Active || cur.PasswordHash != u.PasswordHash {
			return ErrInvalidCredentials
		}
		sess, err = s.issue(ctx, cur, uuid.NewString())
		return err
	})
	if err != nil {
		return Session{}, err
	}
	return sess, nil
}

type refreshOutcome int

const (
	refreshOK refreshOutcome = iota
	refreshRejected
)

// Refresh troca um refresh token por um par novo. O token é de uso único: reapresentar um
// token já usado (ou usar dois ao mesmo tempo) revoga a família inteira, pois indica roubo.
func (s *Service) Refresh(ctx context.Context, raw string) (Session, error) {
	hash := hashToken(raw)
	var (
		out     Session
		outcome = refreshRejected
	)
	// A revogação por reuso precisa ser confirmada (commit) mesmo quando o resultado é recusa,
	// por isso a recusa é sinalizada por "outcome" e não por erro de dentro da transação.
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		rt, err := s.sessions.FindRefreshByHash(ctx, hash)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("buscar refresh token: %w", err)
		}
		// Trava o usuário antes de qualquer token, na mesma ordem de UpdateUser (usuário, depois os
		// tokens dele): sem isso, o MySQL/MariaDB fecha um ciclo (o refresh trava o token e pede o
		// usuário pela chave estrangeira; o PATCH trava o usuário e pede os tokens) e, no PostgreSQL,
		// o token novo confirmado durante a revogação escapa dela. Releitura do token depois da trava:
		// uma revogação confirmada enquanto esperávamos já aparece (READ COMMITTED).
		u, err := s.repo.FindByIDForUpdate(ctx, rt.UserID)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("travar usuário da sessão: %w", err)
		}
		if rt, err = s.sessions.FindRefreshByHash(ctx, hash); err != nil {
			return fmt.Errorf("reler refresh token: %w", err)
		}
		now := s.now()
		if rt.RevokedAt != nil || !now.Before(rt.ExpiresAt) {
			return nil
		}
		used, err := s.sessions.MarkRefreshUsed(ctx, rt.ID, now)
		if err != nil {
			return fmt.Errorf("marcar refresh token como usado: %w", err)
		}
		if rt.UsedAt != nil || !used {
			if err := s.sessions.RevokeFamily(ctx, rt.FamilyID, now); err != nil {
				return fmt.Errorf("revogar família por reuso: %w", err)
			}
			return nil
		}
		enabled, err := s.enabled(ctx, u)
		if err != nil {
			return err
		}
		if !enabled {
			if err := s.sessions.RevokeFamily(ctx, rt.FamilyID, now); err != nil {
				return fmt.Errorf("revogar família de conta ou empresa inativa: %w", err)
			}
			return nil
		}
		if out, err = s.issue(ctx, u, rt.FamilyID); err != nil {
			return err
		}
		outcome = refreshOK
		return nil
	})
	if err != nil {
		return Session{}, err
	}
	if outcome != refreshOK {
		return Session{}, ErrInvalidToken
	}
	return out, nil
}

// Logout revoga a família do refresh token. É idempotente: token desconhecido não é erro.
func (s *Service) Logout(ctx context.Context, raw string) error {
	rt, err := s.sessions.FindRefreshByHash(ctx, hashToken(raw))
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("buscar refresh token: %w", err)
	}
	// Trava o usuário antes, na mesma ordem do Refresh: uma renovação em curso termina primeiro, e o token que ela
	// emitiu também é revogado aqui.
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := s.repo.FindByIDForUpdate(ctx, rt.UserID); err != nil && !errors.Is(err, ErrNotFound) {
			return fmt.Errorf("travar usuário: %w", err)
		}
		if err := s.sessions.RevokeFamily(ctx, rt.FamilyID, s.now()); err != nil {
			return fmt.Errorf("revogar sessão: %w", err)
		}
		return nil
	})
}

// ParseAccess valida o access token do cabeçalho Authorization.
func (s *Service) ParseAccess(token string) (Claims, error) {
	c, err := s.tokens.Parse(token)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	if !c.consistent() || c.UserID == "" {
		return Claims{}, ErrInvalidToken
	}
	return c, nil
}

func (s *Service) issue(ctx context.Context, u User, familyID string) (Session, error) {
	access, accessExp, err := s.tokens.Issue(Claims{UserID: u.ID, CompanyID: u.CompanyID, Role: u.Role}, s.accessTTL)
	if err != nil {
		return Session{}, fmt.Errorf("emitir access token: %w", err)
	}
	raw, err := newRefreshValue()
	if err != nil {
		return Session{}, err
	}
	now := s.now()
	rt := RefreshToken{
		ID: uuid.NewString(), UserID: u.ID, FamilyID: familyID, TokenHash: hashToken(raw),
		CreatedAt: now, ExpiresAt: now.Add(s.refreshTTL),
	}
	if err := s.sessions.InsertRefresh(ctx, rt); err != nil {
		return Session{}, fmt.Errorf("gravar refresh token: %w", err)
	}
	return Session{AccessToken: access, AccessExpiresAt: accessExp, RefreshToken: raw, RefreshExpiresAt: rt.ExpiresAt, User: u}, nil
}

func newRefreshValue() (string, error) {
	b := make([]byte, 32) // 256 bits
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("gerar refresh token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(raw)))
	return hex.EncodeToString(sum[:])
}
