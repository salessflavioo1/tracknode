package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Contas de cliente (decisão contas-de-cliente): a pessoa se cadastra sozinha e confirma o e-mail com um código de 6
// números. A conta só nasce na confirmação, então endereço não confirmado nunca ocupa um e-mail.

var (
	ErrInvalidCode  = errors.New("código incorreto ou vencido")
	ErrCodeConflict = errors.New("já há um código para este e-mail")
	// ErrMailUnavailable: sem servidor de e-mail configurado, ou com a fila cheia.
	ErrMailUnavailable = errors.New("envio de e-mail indisponível")
	ErrWrongPassword   = errors.New("senha incorreta")
)

// WaitError: é cedo demais para outro código.
type WaitError struct{ After time.Duration }

func (e WaitError) Error() string { return "aguarde para pedir outro código" }

type CodePurpose string

const (
	PurposeSignup CodePurpose = "SIGNUP"
	PurposeReset  CodePurpose = "RESET"
)

const (
	codeTTL         = 15 * time.Minute
	codeInterval    = time.Minute // entre dois envios
	codeWindow      = 24 * time.Hour
	codeWindowSends = 10 // por e-mail e janela: com 5 tentativas cada, são 50 palpites por dia em 1 milhão
	codeAttempts    = 5
)

// noCode não é o hash de código nenhum: marca o código já usado e o de quem não tem o que confirmar.
var noCode = strings.Repeat("0", 64)

type EmailCode struct {
	Email       string
	Purpose     CodePurpose
	Hash        string // HMAC do código: 6 números num SHA-256 comum sairiam por força bruta de quem lesse o banco
	Attempts    int
	SentAt      time.Time
	ExpiresAt   time.Time
	WindowStart time.Time
	WindowSends int
}

// CodeRepository é a porta de persistência dos códigos enviados por e-mail.
type CodeRepository interface {
	// FindCodeForUpdate trava a linha até o fim da transação; devolve ErrNotFound se não existir.
	FindCodeForUpdate(ctx context.Context, email string, p CodePurpose) (EmailCode, error)
	// InsertCode devolve ErrCodeConflict se outro pedido gravou primeiro.
	InsertCode(ctx context.Context, c EmailCode) error
	UpdateCode(ctx context.Context, c EmailCode) error
	DeleteCodes(ctx context.Context, email string) error
	DeleteCodesBefore(ctx context.Context, t time.Time) error
}

// Mail é uma mensagem pronta. Mailer só a põe na fila: não espera o servidor de e-mail.
type Mail struct{ To, Subject, Text, HTML string }

type Mailer interface{ Enqueue(m Mail) error }

// Possessions é a porta para o módulo de posse: encerra a posse de todos os itens da conta, na transação do ctx.
type Possessions interface {
	ReleaseAll(ctx context.Context, userID string) error
}

// WithMailer liga o envio de e-mail. Chame antes de servir requisições.
func (s *Service) WithMailer(m Mailer) { s.mailer = m }

// WithPossessions liga o módulo de posse depois da construção, porque ele depende deste.
func (s *Service) WithPossessions(p Possessions) { s.ownership = p }

// RequestSignup manda o código de cadastro. O resultado é o mesmo se o e-mail já tem conta, para não revelar quem tem:
// nesse caso, a mensagem é que diz.
func (s *Service) RequestSignup(ctx context.Context, email string) error {
	return s.requestCode(ctx, PurposeSignup, email)
}

// RequestPasswordReset manda o código de troca de senha. Só conta de cliente a usa: o e-mail das contas de equipe
// nunca foi confirmado, e quem troca a senha delas é o administrador da empresa.
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	return s.requestCode(ctx, PurposeReset, email)
}

func (s *Service) requestCode(ctx context.Context, p CodePurpose, raw string) error {
	if s.mailer == nil {
		return ErrMailUnavailable
	}
	email, err := normalizeEmail(raw)
	if err != nil {
		return err
	}
	u, err := s.findExact(ctx, email)
	exists := err == nil
	if err != nil && !errors.Is(err, ErrNotFound) {
		return fmt.Errorf("buscar conta: %w", err)
	}
	code, err := newNumericCode()
	if err != nil {
		return err
	}
	usable := p == PurposeSignup && !exists || p == PurposeReset && exists && u.Role == RoleCustomer && u.Active
	hash := noCode
	if usable {
		hash = s.codeHash(p, email, code)
	}
	return s.saveCode(ctx, p, email, hash, func() error {
		if err := s.mailer.Enqueue(codeMail(p, email, code, usable, exists)); err != nil {
			return fmt.Errorf("%w: %v", ErrMailUnavailable, err)
		}
		return nil
	})
}

// findExact só aceita a conta com o e-mail idêntico. Um banco que ignora acentos acharia a conta de outra pessoa, e o
// código dela iria para o endereço parecido que alguém digitou.
func (s *Service) findExact(ctx context.Context, email string) (User, error) {
	u, err := s.repo.FindByEmail(ctx, email)
	if err == nil && u.Email != email {
		return User{}, ErrNotFound
	}
	return u, err
}

// saveCode grava o código e, por último na transação, o põe na fila de envio: se ela recusa, o código anterior continua
// valendo e o envio não é contado.
func (s *Service) saveCode(ctx context.Context, p CodePurpose, email, hash string, send func() error) error {
	now := s.now()
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		next := EmailCode{Email: email, Purpose: p, Hash: hash, SentAt: now, ExpiresAt: now.Add(codeTTL), WindowStart: now, WindowSends: 1}
		cur, err := s.codes.FindCodeForUpdate(ctx, email, p)
		if errors.Is(err, ErrNotFound) {
			if err := s.codes.InsertCode(ctx, next); err != nil {
				return err
			}
			return send()
		}
		if err != nil {
			return err
		}
		if wait := cur.SentAt.Add(codeInterval).Sub(now); wait > 0 {
			return WaitError{wait}
		}
		if end := cur.WindowStart.Add(codeWindow); now.Before(end) {
			if cur.WindowSends >= codeWindowSends {
				return WaitError{end.Sub(now)}
			}
			next.WindowStart, next.WindowSends = cur.WindowStart, cur.WindowSends+1
		}
		if err := s.codes.UpdateCode(ctx, next); err != nil {
			return err
		}
		return send()
	})
	if errors.Is(err, ErrCodeConflict) {
		return WaitError{codeInterval}
	}
	if err != nil {
		return fmt.Errorf("gravar código: %w", err)
	}
	return nil
}

// consumeCode confere o código na transação do ctx e o gasta se confere. O palpite errado também precisa ser
// confirmado no banco: com false, quem chama termina a transação sem erro.
func (s *Service) consumeCode(ctx context.Context, p CodePurpose, email, code string) (bool, error) {
	c, err := s.codes.FindCodeForUpdate(ctx, email, p)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("buscar código: %w", err)
	}
	if c.Attempts >= codeAttempts || !s.now().Before(c.ExpiresAt) {
		return false, nil
	}
	ok := hmac.Equal([]byte(c.Hash), []byte(s.codeHash(p, email, code)))
	if ok {
		c.Hash = noCode
	} else {
		c.Attempts++
	}
	if err := s.codes.UpdateCode(ctx, c); err != nil {
		return false, fmt.Errorf("gastar código: %w", err)
	}
	return ok, nil
}

// ConfirmSignup confere o código, cria a conta e já abre a sessão.
func (s *Service) ConfirmSignup(ctx context.Context, email, code, password string, acceptedPrivacy bool) (Session, error) {
	if !acceptedPrivacy {
		return Session{}, fmt.Errorf("%w: é preciso aceitar a política de privacidade", ErrInvalid)
	}
	u, err := s.newUser("", email, password, RoleCustomer) // fora da transação: o bcrypt é lento
	if err != nil {
		return Session{}, err
	}
	u.PrivacyAcceptedAt = &u.CreatedAt
	return s.withCode(ctx, PurposeSignup, u.Email, code, func(ctx context.Context) (User, error) {
		err := s.repo.Insert(ctx, u)
		if errors.Is(err, ErrEmailConflict) { // a conta nasceu por outro caminho depois do envio do código
			return User{}, ErrInvalidCode
		}
		return u, err
	})
}

// ConfirmPasswordReset confere o código, troca a senha, encerra as outras sessões e abre uma nova.
func (s *Service) ConfirmPasswordReset(ctx context.Context, email, code, password string) (Session, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return Session{}, err
	}
	hash, err := s.hashNew(password)
	if err != nil {
		return Session{}, err
	}
	return s.withCode(ctx, PurposeReset, email, code, func(ctx context.Context) (User, error) {
		u, err := s.findExact(ctx, email)
		if errors.Is(err, ErrNotFound) || err == nil && u.Role != RoleCustomer {
			return User{}, ErrInvalidCode
		}
		if err != nil {
			return User{}, fmt.Errorf("buscar conta: %w", err)
		}
		return s.replacePassword(ctx, u.ID, "", hash)
	})
}

// withCode gasta o código e roda apply na mesma transação, com a sessão aberta no fim. Falha de apply devolve o código.
func (s *Service) withCode(ctx context.Context, p CodePurpose, email, code string, apply func(context.Context) (User, error)) (Session, error) {
	var out Session
	accepted := false
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		ok, err := s.consumeCode(ctx, p, email, code)
		if err != nil || !ok {
			return err
		}
		u, err := apply(ctx)
		if err != nil {
			return err
		}
		accepted = true
		out, err = s.issue(ctx, u, uuid.NewString())
		return err
	})
	if err != nil {
		return Session{}, err
	}
	if !accepted {
		return Session{}, ErrInvalidCode
	}
	return out, nil
}

// replacePassword grava o hash novo e encerra as sessões, na transação do ctx. Com wantHash, só se ele ainda é o do banco.
func (s *Service) replacePassword(ctx context.Context, userID, wantHash, hash string) (User, error) {
	u, err := s.repo.FindByIDForUpdate(ctx, userID)
	if err != nil {
		return User{}, fmt.Errorf("travar conta: %w", err)
	}
	if !u.Active || wantHash != "" && u.PasswordHash != wantHash {
		return User{}, ErrWrongPassword
	}
	u.PasswordHash, u.UpdatedAt = hash, s.now()
	if err := s.repo.Update(ctx, u); err != nil {
		return User{}, fmt.Errorf("trocar senha: %w", err)
	}
	if err := s.sessions.RevokeUserSessions(ctx, u.ID, u.UpdatedAt); err != nil {
		return User{}, fmt.Errorf("revogar sessões: %w", err)
	}
	return u, nil
}

// ChangePassword troca a senha de quem está logado e devolve a única sessão que continua valendo.
func (s *Service) ChangePassword(ctx context.Context, userID, current, next string) (Session, error) {
	u, err := s.checkPassword(ctx, userID, current)
	if err != nil {
		return Session{}, err
	}
	hash, err := s.hashNew(next)
	if err != nil {
		return Session{}, err
	}
	var out Session
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		cur, err := s.replacePassword(ctx, userID, u.PasswordHash, hash)
		if err != nil {
			return err
		}
		out, err = s.issue(ctx, cur, uuid.NewString())
		return err
	})
	if err != nil {
		return Session{}, err
	}
	return out, nil
}

// DeleteAccount apaga a conta do cliente: e-mail, sessões e códigos somem, e os itens ficam sem dono.
func (s *Service) DeleteAccount(ctx context.Context, userID, password string) error {
	u, err := s.checkPassword(ctx, userID, password)
	if err != nil {
		return err
	}
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		// Os códigos antes da conta: a troca de senha trava nessa ordem.
		if err := s.codes.DeleteCodes(ctx, u.Email); err != nil {
			return err
		}
		// A conta travada segura as mudanças de posse dela, que também a travam primeiro (LockCustomer).
		cur, err := s.repo.FindByIDForUpdate(ctx, userID)
		if err != nil {
			return fmt.Errorf("travar conta: %w", err)
		}
		if cur.PasswordHash != u.PasswordHash {
			return ErrWrongPassword
		}
		if err := s.ownership.ReleaseAll(ctx, userID); err != nil {
			return fmt.Errorf("encerrar posses: %w", err)
		}
		if err := s.repo.Delete(ctx, userID); err != nil {
			return fmt.Errorf("apagar conta: %w", err)
		}
		return nil
	})
}

// checkPassword só atende conta de cliente ativa.
func (s *Service) checkPassword(ctx context.Context, userID, password string) (User, error) {
	u, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return User{}, fmt.Errorf("buscar conta: %w", err)
	}
	if u.Role != RoleCustomer || !u.Active {
		return User{}, ErrForbidden
	}
	if s.hasher.Verify(u.PasswordHash, password) != nil {
		return User{}, ErrWrongPassword
	}
	return u, nil
}

// LockCustomer trava a conta até o fim da transação do ctx; ErrForbidden se ela não é, agora, de um cliente ativo. O
// módulo de posse a chama antes de travar o item, para nenhuma posse nascer durante a exclusão da conta.
func (s *Service) LockCustomer(ctx context.Context, userID string) error {
	u, err := s.repo.FindByIDForUpdate(ctx, userID)
	if errors.Is(err, ErrNotFound) || err == nil && (u.Role != RoleCustomer || !u.Active) {
		return ErrForbidden
	}
	if err != nil {
		return fmt.Errorf("travar conta: %w", err)
	}
	return nil
}

// PurgeCodes apaga os códigos cuja janela de envios já passou: o e-mail de quem não terminou o cadastro não fica guardado.
func (s *Service) PurgeCodes(ctx context.Context) error {
	return s.codes.DeleteCodesBefore(ctx, s.now().Add(-codeWindow))
}

func (s *Service) hashNew(password string) (string, error) {
	if err := validatePassword(password); err != nil {
		return "", err
	}
	h, err := s.hasher.Hash(password)
	if err != nil {
		return "", fmt.Errorf("gerar hash da senha: %w", err)
	}
	return h, nil
}

func newNumericCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("sortear código: %w", err)
	}
	return fmt.Sprintf("%06d", n), nil
}

func (s *Service) codeHash(p CodePurpose, email, code string) string {
	m := hmac.New(sha256.New, s.codeKey)
	m.Write([]byte("email-code:" + string(p) + ":" + email + ":" + strings.ReplaceAll(strings.TrimSpace(code), " ", "")))
	return hex.EncodeToString(m.Sum(nil))
}
