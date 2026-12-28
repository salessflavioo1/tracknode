package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	dbpg "github.com/salessflavioo1/tracknode/backend/internal/platform/dbgen/pg"
)

// PGRepository persiste usuários no PostgreSQL (sqlc sobre database/sql com pgx).
type PGRepository struct{ m *db.Manager }

func NewPGRepository(m *db.Manager) *PGRepository { return &PGRepository{m: m} }

func (r *PGRepository) q(ctx context.Context) *dbpg.Queries { return dbpg.New(r.m.Executor(ctx)) }

func (r *PGRepository) Insert(ctx context.Context, u User) error {
	err := r.q(ctx).InsertUser(ctx, dbpg.InsertUserParams{
		ID: u.ID, CompanyID: db.NullString(u.CompanyID), Email: u.Email, PasswordHash: u.PasswordHash, Role: string(u.Role), Active: u.Active,
		CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt, PrivacyAcceptedAt: db.NullTime(u.PrivacyAcceptedAt),
	})
	if db.IsUniqueViolation(err) {
		return ErrEmailConflict
	}
	if err != nil {
		return fmt.Errorf("inserir usuário: %w", err)
	}
	return nil
}

func (r *PGRepository) FindByID(ctx context.Context, id string) (User, error) {
	row, err := r.q(ctx).GetUser(ctx, id)
	return fromPG(row, err)
}

// FindByIDForUpdate lê o usuário travando a linha até o fim da transação.
func (r *PGRepository) FindByIDForUpdate(ctx context.Context, id string) (User, error) {
	row, err := r.q(ctx).GetUserForUpdate(ctx, id)
	return fromPG(row, err)
}

// LockActiveAdmins trava as linhas dos administradores ativos da empresa e devolve seus ids.
func (r *PGRepository) LockActiveAdmins(ctx context.Context, companyID string) ([]string, error) {
	ids, err := r.q(ctx).LockActiveAdmins(ctx, db.NullString(companyID))
	if err != nil {
		return nil, fmt.Errorf("travar administradores ativos: %w", err)
	}
	return ids, nil
}

func (r *PGRepository) FindByEmail(ctx context.Context, email string) (User, error) {
	row, err := r.q(ctx).GetUserByEmail(ctx, email)
	return fromPG(row, err)
}

func (r *PGRepository) List(ctx context.Context, companyID string) ([]User, error) {
	rows, err := r.q(ctx).ListUsers(ctx, db.NullString(companyID))
	if err != nil {
		return nil, fmt.Errorf("listar usuários: %w", err)
	}
	out := make([]User, len(rows))
	for i, row := range rows {
		out[i] = toUserPG(row)
	}
	return out, nil
}

func (r *PGRepository) Update(ctx context.Context, u User) error {
	n, err := r.q(ctx).UpdateUser(ctx, dbpg.UpdateUserParams{
		PasswordHash: u.PasswordHash, Role: string(u.Role), Active: u.Active, UpdatedAt: u.UpdatedAt, ID: u.ID,
	})
	if err != nil {
		return fmt.Errorf("atualizar usuário: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PGRepository) Delete(ctx context.Context, id string) error {
	if err := r.q(ctx).DeleteUserRefreshTokens(ctx, id); err != nil {
		return fmt.Errorf("apagar sessões do usuário: %w", err)
	}
	n, err := r.q(ctx).DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("apagar usuário: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func fromPG(row dbpg.User, err error) (User, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("ler usuário: %w", err)
	}
	return toUserPG(row), nil
}

func toUserPG(row dbpg.User) User {
	return User{
		ID: row.ID, CompanyID: row.CompanyID.String, Email: row.Email, PasswordHash: row.PasswordHash, Role: Role(row.Role), Active: row.Active,
		CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(), PrivacyAcceptedAt: db.TimePtr(row.PrivacyAcceptedAt),
	}
}

func (r *PGRepository) InsertRefresh(ctx context.Context, t RefreshToken) error {
	err := r.q(ctx).InsertRefreshToken(ctx, dbpg.InsertRefreshTokenParams{
		ID: t.ID, UserID: t.UserID, FamilyID: t.FamilyID, TokenHash: t.TokenHash, CreatedAt: t.CreatedAt, ExpiresAt: t.ExpiresAt,
	})
	if err != nil {
		return fmt.Errorf("inserir refresh token: %w", err)
	}
	return nil
}

func (r *PGRepository) FindRefreshByHash(ctx context.Context, hash string) (RefreshToken, error) {
	row, err := r.q(ctx).GetRefreshTokenByHash(ctx, hash)
	if errors.Is(err, sql.ErrNoRows) {
		return RefreshToken{}, ErrNotFound
	}
	if err != nil {
		return RefreshToken{}, fmt.Errorf("ler refresh token: %w", err)
	}
	return RefreshToken{
		ID: row.ID, UserID: row.UserID, FamilyID: row.FamilyID, TokenHash: row.TokenHash,
		CreatedAt: row.CreatedAt.UTC(), ExpiresAt: row.ExpiresAt.UTC(), UsedAt: db.TimePtr(row.UsedAt), RevokedAt: db.TimePtr(row.RevokedAt),
	}, nil
}

// MarkRefreshUsed é atômico: só uma chamada concorrente recebe true para o mesmo token.
func (r *PGRepository) MarkRefreshUsed(ctx context.Context, id string, at time.Time) (bool, error) {
	n, err := r.q(ctx).MarkRefreshTokenUsed(ctx, dbpg.MarkRefreshTokenUsedParams{UsedAt: db.NullTime(&at), ID: id})
	if err != nil {
		return false, fmt.Errorf("marcar refresh token como usado: %w", err)
	}
	return n == 1, nil
}

func (r *PGRepository) RevokeFamily(ctx context.Context, familyID string, at time.Time) error {
	if _, err := r.q(ctx).RevokeRefreshFamily(ctx, dbpg.RevokeRefreshFamilyParams{RevokedAt: db.NullTime(&at), FamilyID: familyID}); err != nil {
		return fmt.Errorf("revogar família: %w", err)
	}
	return nil
}

func (r *PGRepository) RevokeUserSessions(ctx context.Context, userID string, at time.Time) error {
	if _, err := r.q(ctx).RevokeUserRefreshTokens(ctx, dbpg.RevokeUserRefreshTokensParams{RevokedAt: db.NullTime(&at), UserID: userID}); err != nil {
		return fmt.Errorf("revogar sessões do usuário: %w", err)
	}
	return nil
}

func (r *PGRepository) FindCodeForUpdate(ctx context.Context, email string, p CodePurpose) (EmailCode, error) {
	row, err := r.q(ctx).GetEmailCodeForUpdate(ctx, dbpg.GetEmailCodeForUpdateParams{Email: email, Purpose: string(p)})
	if errors.Is(err, sql.ErrNoRows) {
		return EmailCode{}, ErrNotFound
	}
	if err != nil {
		return EmailCode{}, fmt.Errorf("ler código de e-mail: %w", err)
	}
	return EmailCode{
		Email: row.Email, Purpose: CodePurpose(row.Purpose), Hash: row.CodeHash, Attempts: int(row.Attempts),
		SentAt: row.SentAt.UTC(), ExpiresAt: row.ExpiresAt.UTC(), WindowStart: row.WindowStart.UTC(), WindowSends: int(row.WindowSends),
	}, nil
}

func (r *PGRepository) InsertCode(ctx context.Context, c EmailCode) error {
	err := r.q(ctx).InsertEmailCode(ctx, dbpg.InsertEmailCodeParams{
		Email: c.Email, Purpose: string(c.Purpose), CodeHash: c.Hash, Attempts: int32(c.Attempts),
		SentAt: c.SentAt, ExpiresAt: c.ExpiresAt, WindowStart: c.WindowStart, WindowSends: int32(c.WindowSends),
	})
	if db.IsUniqueViolation(err) {
		return ErrCodeConflict
	}
	if err != nil {
		return fmt.Errorf("gravar código de e-mail: %w", err)
	}
	return nil
}

func (r *PGRepository) UpdateCode(ctx context.Context, c EmailCode) error {
	if err := r.q(ctx).UpdateEmailCode(ctx, dbpg.UpdateEmailCodeParams{
		CodeHash: c.Hash, Attempts: int32(c.Attempts), SentAt: c.SentAt, ExpiresAt: c.ExpiresAt,
		WindowStart: c.WindowStart, WindowSends: int32(c.WindowSends), Email: c.Email, Purpose: string(c.Purpose),
	}); err != nil {
		return fmt.Errorf("atualizar código de e-mail: %w", err)
	}
	return nil
}

func (r *PGRepository) DeleteCodes(ctx context.Context, email string) error {
	if err := r.q(ctx).DeleteEmailCodes(ctx, email); err != nil {
		return fmt.Errorf("apagar códigos de e-mail: %w", err)
	}
	return nil
}

func (r *PGRepository) DeleteCodesBefore(ctx context.Context, t time.Time) error {
	if err := r.q(ctx).DeleteOldEmailCodes(ctx, t); err != nil {
		return fmt.Errorf("apagar códigos vencidos: %w", err)
	}
	return nil
}
