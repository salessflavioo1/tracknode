package auth

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"
)

type fakeCodes map[string]EmailCode

func (f fakeCodes) FindCodeForUpdate(_ context.Context, email string, p CodePurpose) (EmailCode, error) {
	c, ok := f[string(p)+email]
	if !ok {
		return EmailCode{}, ErrNotFound
	}
	return c, nil
}
func (f fakeCodes) InsertCode(_ context.Context, c EmailCode) error {
	f[string(c.Purpose)+c.Email] = c
	return nil
}
func (f fakeCodes) UpdateCode(ctx context.Context, c EmailCode) error { return f.InsertCode(ctx, c) }
func (f fakeCodes) DeleteCodes(_ context.Context, email string) error {
	delete(f, string(PurposeSignup)+email)
	delete(f, string(PurposeReset)+email)
	return nil
}
func (f fakeCodes) DeleteCodesBefore(context.Context, time.Time) error { return nil }

type fakeMailer struct {
	sent []Mail
	err  error
}

func (m *fakeMailer) Enqueue(msg Mail) error {
	if m.err == nil {
		m.sent = append(m.sent, msg)
	}
	return m.err
}

// code devolve o código da última mensagem, ou "" se ela não leva nenhum.
func (m *fakeMailer) code() string {
	return regexp.MustCompile(`(?m)^\d{6}$`).FindString(m.sent[len(m.sent)-1].Text)
}

type fakePossessions struct{ released []string }

func (p *fakePossessions) ReleaseAll(_ context.Context, id string) error {
	p.released = append(p.released, id)
	return nil
}

type custFix struct {
	s     *Service
	repo  *fakeRepo
	mail  *fakeMailer
	codes fakeCodes
	poss  *fakePossessions
	now   time.Time
}

func newCust(t *testing.T) *custFix {
	t.Helper()
	s, repo, _ := newSvc(t)
	f := &custFix{s: s, repo: repo, mail: &fakeMailer{}, codes: fakeCodes{}, poss: &fakePossessions{}, now: time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)}
	s.codes, s.codeKey = f.codes, []byte("k")
	s.now = func() time.Time { return f.now }
	s.WithMailer(f.mail)
	s.WithPossessions(f.poss)
	return f
}

const cli = "carla@exemplo.example"

func (f *custFix) signup(t *testing.T) Session {
	t.Helper()
	ctx := context.Background()
	if err := f.s.RequestSignup(ctx, " Carla@Exemplo.example "); err != nil {
		t.Fatal(err)
	}
	sess, err := f.s.ConfirmSignup(ctx, cli, f.mail.code(), goodPass, true)
	if err != nil {
		t.Fatal(err)
	}
	return sess
}

func TestCadastroDeCliente(t *testing.T) {
	ctx := context.Background()
	f := newCust(t)
	if err := f.s.RequestSignup(ctx, cli); err != nil {
		t.Fatal(err)
	}
	code := f.mail.code()
	if code == "" || strings.Contains(f.codes["SIGNUP"+cli].Hash, code) || len(f.repo.byID) != 0 {
		t.Fatal("o código vai no e-mail, o banco guarda só o hash, e a conta ainda não existe")
	}
	if _, err := f.s.ConfirmSignup(ctx, cli, code, goodPass, false); !errors.Is(err, ErrInvalid) {
		t.Errorf("sem aceitar a política = %v", err)
	}
	if _, err := f.s.ConfirmSignup(ctx, cli, code, "curta", true); !errors.Is(err, ErrInvalid) {
		t.Errorf("senha curta = %v", err)
	}
	sess, err := f.s.ConfirmSignup(ctx, cli, code[:3]+" "+code[3:], goodPass, true)
	if err != nil || sess.User.Role != RoleCustomer || sess.User.CompanyID != "" || sess.User.PrivacyAcceptedAt == nil {
		t.Fatalf("confirmar = %+v, %v", sess.User, err)
	}
	if _, err := f.s.ConfirmSignup(ctx, cli, code, goodPass, true); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("código usado duas vezes = %v", err)
	}
	if _, err := f.s.Login(ctx, cli, goodPass); err != nil {
		t.Errorf("login do cliente = %v", err)
	}
}

func TestCodigoVenceEmTempoETentativas(t *testing.T) {
	ctx := context.Background()
	f := newCust(t)
	_ = f.s.RequestSignup(ctx, cli)
	code := f.mail.code()
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	for range codeAttempts {
		if _, err := f.s.ConfirmSignup(ctx, cli, wrong, goodPass, true); !errors.Is(err, ErrInvalidCode) {
			t.Fatal(err)
		}
	}
	if _, err := f.s.ConfirmSignup(ctx, cli, code, goodPass, true); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("depois de %d erros o código certo ainda vale: %v", codeAttempts, err)
	}
	f.now = f.now.Add(codeInterval)
	_ = f.s.RequestSignup(ctx, cli)
	code = f.mail.code()
	f.now = f.now.Add(codeTTL)
	if _, err := f.s.ConfirmSignup(ctx, cli, code, goodPass, true); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("código vencido = %v", err)
	}
}

func TestLimiteDeEnvios(t *testing.T) {
	ctx := context.Background()
	f := newCust(t)
	var wait WaitError
	for i := range codeWindowSends {
		if err := f.s.RequestSignup(ctx, cli); err != nil {
			t.Fatalf("envio %d: %v", i+1, err)
		}
		if err := f.s.RequestSignup(ctx, cli); !errors.As(err, &wait) || wait.After != codeInterval {
			t.Fatalf("logo em seguida = %v", err)
		}
		f.now = f.now.Add(codeInterval)
	}
	if err := f.s.RequestSignup(ctx, cli); !errors.As(err, &wait) || len(f.mail.sent) != codeWindowSends {
		t.Errorf("acima do limite do dia = %v (%d enviados)", err, len(f.mail.sent))
	}
	f.now = f.now.Add(codeWindow)
	if err := f.s.RequestSignup(ctx, cli); err != nil {
		t.Errorf("no dia seguinte = %v", err)
	}
}

// A resposta é a mesma com e sem conta; só a mensagem muda, e sem código que funcione.
func TestPedidoNaoRevelaQuemTemConta(t *testing.T) {
	ctx := context.Background()
	f := newCust(t)
	f.repo.semeiaAdmin()
	f.signup(t)
	f.now = f.now.Add(codeInterval)
	for name, call := range map[string]func() error{
		"cadastro com conta":     func() error { return f.s.RequestSignup(ctx, cli) },
		"senha sem conta":        func() error { return f.s.RequestPasswordReset(ctx, "ninguem@exemplo.example") },
		"senha de conta interna": func() error { return f.s.RequestPasswordReset(ctx, "root@b.example") },
	} {
		if err := call(); err != nil || f.mail.code() != "" {
			t.Errorf("%s: err=%v, código no e-mail=%q", name, err, f.mail.code())
		}
	}
}

func TestTrocaDeSenhaPorEmail(t *testing.T) {
	ctx := context.Background()
	f := newCust(t)
	old := f.signup(t)
	if err := f.s.RequestPasswordReset(ctx, cli); err != nil {
		t.Fatal(err)
	}
	code := f.mail.code()
	if _, err := f.s.ConfirmPasswordReset(ctx, cli, code, "outra-senha-longa"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.Refresh(ctx, old.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("a sessão antiga deveria cair: %v", err)
	}
	if _, err := f.s.Login(ctx, cli, goodPass); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("a senha antiga ainda entra: %v", err)
	}
	if _, err := f.s.ConfirmPasswordReset(ctx, cli, code, goodPass); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("código usado duas vezes = %v", err)
	}
}

func TestTrocarSenhaEExcluirContaPedemASenha(t *testing.T) {
	ctx := context.Background()
	f := newCust(t)
	sess := f.signup(t)
	id := sess.User.ID
	if _, err := f.s.ChangePassword(ctx, id, "errada-errada", "outra-senha-longa"); !errors.Is(err, ErrWrongPassword) {
		t.Errorf("trocar com senha errada = %v", err)
	}
	if _, err := f.s.ChangePassword(ctx, id, goodPass, "outra-senha-longa"); err != nil {
		t.Fatal(err)
	}
	if err := f.s.DeleteAccount(ctx, id, goodPass); !errors.Is(err, ErrWrongPassword) {
		t.Errorf("excluir com senha errada = %v", err)
	}
	if err := f.s.DeleteAccount(ctx, id, "outra-senha-longa"); err != nil {
		t.Fatal(err)
	}
	if len(f.repo.byID) != 0 || len(f.codes) != 0 || len(f.poss.released) != 1 {
		t.Errorf("sobrou conta (%d), código (%d) ou posse (%v)", len(f.repo.byID), len(f.codes), f.poss.released)
	}
	f.repo.semeiaAdmin()
	if err := f.s.DeleteAccount(ctx, "admin", goodPass); !errors.Is(err, ErrForbidden) {
		t.Errorf("conta de equipe não se exclui por aqui: %v", err)
	}
}

// folded imita um banco que ignora acentos na busca do e-mail.
type folded struct{ *fakeRepo }

func (f folded) FindByEmail(ctx context.Context, email string) (User, error) {
	return f.fakeRepo.FindByEmail(ctx, strings.ReplaceAll(email, "á", "a"))
}

func TestEmailParecidoNaoTrocaASenhaDeOutraConta(t *testing.T) {
	ctx := context.Background()
	f := newCust(t)
	f.signup(t)
	f.s.repo = folded{f.repo}
	const parecido = "cárla@exemplo.example"
	if err := f.s.RequestPasswordReset(ctx, parecido); err != nil || f.mail.code() != "" {
		t.Errorf("err=%v, código enviado=%q", err, f.mail.code())
	}
	f.codes[string(PurposeReset)+parecido] = EmailCode{Email: parecido, Purpose: PurposeReset, Hash: f.s.codeHash(PurposeReset, parecido, "123456"), ExpiresAt: f.now.Add(codeTTL)}
	if _, err := f.s.ConfirmPasswordReset(ctx, parecido, "123456", "senha-do-atacante"); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("confirmar com e-mail parecido = %v", err)
	}
}

func TestSemServidorDeEmail(t *testing.T) {
	f := newCust(t)
	f.mail.err = errors.New("cheia")
	if err := f.s.RequestSignup(context.Background(), cli); !errors.Is(err, ErrMailUnavailable) {
		t.Errorf("fila cheia = %v", err)
	}
	f.s.mailer = nil
	if err := f.s.RequestSignup(context.Background(), cli); !errors.Is(err, ErrMailUnavailable) {
		t.Errorf("desligado = %v", err)
	}
}
