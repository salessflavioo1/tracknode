package auth

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
)

// portao segura uma goroutine num ponto até o teste mandar seguir. Fechar é idempotente, então o
// teste pode fechá-lo também no defer: um t.Fatal no meio não deixa a transação pendurada.
type portao struct {
	chegou chan struct{}
	segue  chan struct{}
	uma    sync.Once
	fecha  sync.Once
}

func novoPortao() *portao {
	return &portao{chegou: make(chan struct{}), segue: make(chan struct{})}
}

func (p *portao) parar() {
	if p == nil {
		return
	}
	p.uma.Do(func() {
		close(p.chegou)
		<-p.segue
	})
}

func (p *portao) liberar() { p.fecha.Do(func() { close(p.segue) }) }

// sessoesComPausa segura o Refresh logo depois de marcar o token como usado, com a transação aberta.
// É o ponto em que o deadlock (MySQL/MariaDB) e a revogação que não vê o token novo (PostgreSQL)
// aconteciam.
type sessoesComPausa struct {
	SessionRepository
	pausa *portao
}

func (s *sessoesComPausa) MarkRefreshUsed(ctx context.Context, id string, at time.Time) (bool, error) {
	ok, err := s.SessionRepository.MarkRefreshUsed(ctx, id, at)
	s.pausa.parar()
	return ok, err
}

// senhaComPausa segura o Login depois de conferir a senha, antes de abrir a sessão.
type senhaComPausa struct {
	PasswordHasher
	pausa *portao
}

func (h *senhaComPausa) Verify(hash, password string) error {
	err := h.PasswordHasher.Verify(hash, password)
	h.pausa.parar()
	return err
}

// hasherRapido evita o bcrypt nos testes de concorrência: o que importa aqui é a ordem das travas.
type hasherRapido struct{}

func (hasherRapido) Hash(p string) (string, error) { return "h:" + p, nil }
func (hasherRapido) Verify(hash, p string) error {
	if hash != "h:"+p {
		return errors.New("senha não confere")
	}
	return nil
}

// esperarTravaPendente espera até uma transação do banco deste teste estar parada esperando uma
// trava. Só conta o banco do teste: os pacotes rodam em paralelo no mesmo servidor.
func esperarTravaPendente(t *testing.T, e dbtest.Env) bool {
	t.Helper()
	q := `SELECT COUNT(*) FROM information_schema.innodb_trx t
		JOIN information_schema.processlist p ON p.id = t.trx_mysql_thread_id
		WHERE t.trx_state = 'LOCK WAIT' AND p.db = DATABASE()`
	if e.Dialect == db.Postgres {
		q = "SELECT COUNT(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'"
	}
	limite := time.Now().Add(10 * time.Second)
	for time.Now().Before(limite) {
		var n int
		if err := e.DB.QueryRow(q).Scan(&n); err != nil {
			t.Errorf("consultar travas: %v", err)
			return false
		}
		if n > 0 {
			return true
		}
		// O InnoDB só renova o cache de innodb_trx se a última leitura tiver mais de 0,1 s: ler
		// mais depressa que isso devolve sempre a mesma foto.
		time.Sleep(150 * time.Millisecond)
	}
	return false
}

// sessoesVivas conta, direto no banco, os refresh tokens não revogados do usuário.
func sessoesVivas(t *testing.T, e dbtest.Env, userID string) int {
	t.Helper()
	var n int
	q := db.Rebind(e.Dialect, "SELECT COUNT(*) FROM refresh_tokens WHERE user_id = ? AND revoked_at IS NULL")
	if err := e.DB.QueryRow(q, userID).Scan(&n); err != nil {
		t.Fatalf("contar sessões: %v", err)
	}
	return n
}

const (
	idAdmin    = "11111111-1111-4111-8111-111111111111"
	idOperador = "22222222-2222-4222-8222-222222222222"
	mailAlvo   = "operador@exemplo.test"
	senhaVelha = "senha-antiga-123"
)

func novoServicoComPausas(t *testing.T, e dbtest.Env) (*Service, *sessoesComPausa, *senhaComPausa) {
	t.Helper()
	ctx := context.Background()
	users := newSQLRepo(e)
	t0 := time.Now().UTC().Truncate(time.Microsecond)
	for _, u := range []User{
		{CompanyID: empInicial, ID: idAdmin, Email: "admin@exemplo.test", PasswordHash: "h:senha-do-admin-1", Role: RoleAdmin, Active: true, CreatedAt: t0, UpdatedAt: t0},
		{CompanyID: empInicial, ID: idOperador, Email: mailAlvo, PasswordHash: "h:" + senhaVelha, Role: RoleOperator, Active: true, CreatedAt: t0, UpdatedAt: t0},
	} {
		if err := users.Insert(ctx, u); err != nil {
			t.Fatal(err)
		}
	}
	tokens, err := NewJWTAccessTokens([]byte("segredo-de-teste-com-32-bytes-ok!"))
	if err != nil {
		t.Fatal(err)
	}
	sess := &sessoesComPausa{SessionRepository: newSessionRepo(e)}
	hasher := &senhaComPausa{PasswordHasher: hasherRapido{}}
	svc, err := NewService(Deps{Companies: fakeCompanies{}, Users: users, Sessions: sess, Hasher: hasher, Tokens: tokens, Tx: e.M})
	if err != nil {
		t.Fatal(err)
	}
	return svc, sess, hasher
}

// TestRefreshDuranteTrocaDeSenhaOuDesativacao corre um refresh do usuário contra um PATCH que troca a
// senha ou desativa a conta. Os dois pedidos têm de terminar sem erro de banco (no MySQL/MariaDB, sem
// deadlock) e nenhuma sessão do usuário pode sobrar não revogada depois do PATCH (no PostgreSQL, o
// token novo escapava da revogação).
func TestRefreshDuranteTrocaDeSenhaOuDesativacao(t *testing.T) {
	nova := "senha-nova-12345"
	desativa := false
	casos := []struct {
		nome  string
		patch UserPatch
	}{
		{"troca de senha", UserPatch{Password: &nova}},
		{"desativação", UserPatch{Active: &desativa}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
				ctx := context.Background()
				svc, sessoes, _ := novoServicoComPausas(t, e)
				login, err := svc.Login(ctx, mailAlvo, senhaVelha)
				if err != nil {
					t.Fatal(err)
				}

				p := novoPortao()
				sessoes.pausa = p
				defer p.liberar()
				type resultado struct {
					sess Session
					err  error
				}
				refresh := make(chan resultado, 1)
				go func() {
					s, err := svc.Refresh(ctx, login.RefreshToken)
					refresh <- resultado{s, err}
				}()
				select {
				case <-p.chegou:
				case r := <-refresh:
					t.Fatalf("o refresh terminou antes de marcar o token: %v", r.err)
				}

				patch := make(chan error, 1)
				go func() {
					_, err := svc.UpdateUser(ctx, idAdmin, idOperador, c.patch)
					patch <- err
				}()
				ok := esperarTravaPendente(t, e)
				p.liberar()
				if !ok {
					t.Fatalf("o PATCH não ficou esperando trava: o teste não montou a corrida (PATCH: %v)", <-patch)
				}

				r := <-refresh
				if err := <-patch; err != nil {
					t.Fatalf("PATCH falhou (deadlock?): %v", err)
				}
				if r.err != nil && !errors.Is(r.err, ErrInvalidToken) {
					t.Fatalf("refresh falhou com erro de banco (deadlock?): %v", r.err)
				}
				if n := sessoesVivas(t, e, idOperador); n != 0 {
					t.Fatalf("%d sessão(ões) do usuário sobreviveram ao PATCH (refresh renovou? %v)", n, r.err == nil)
				}
			})
		})
	}
}

// TestLoginComSenhaAntigaDuranteATrocaNaoAbreSessao: quem conferiu a senha antiga antes da troca não
// pode abrir uma sessão depois que a troca foi gravada.
func TestLoginComSenhaAntigaDuranteATrocaNaoAbreSessao(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		svc, _, senha := novoServicoComPausas(t, e)
		p := novoPortao()
		senha.pausa = p
		defer p.liberar()
		type resultado struct {
			sess Session
			err  error
		}
		login := make(chan resultado, 1)
		go func() {
			s, err := svc.Login(ctx, mailAlvo, senhaVelha)
			login <- resultado{s, err}
		}()
		select {
		case <-p.chegou:
		case r := <-login:
			t.Fatalf("o login terminou antes de conferir a senha: %v", r.err)
		}
		nova := "senha-nova-12345"
		if _, err := svc.UpdateUser(ctx, idAdmin, idOperador, UserPatch{Password: &nova}); err != nil {
			t.Fatal(err)
		}
		p.liberar()
		r := <-login
		if !errors.Is(r.err, ErrInvalidCredentials) {
			t.Fatalf("login com a senha antiga depois da troca: err=%v (sessão aberta: %v)", r.err, r.sess.RefreshToken != "")
		}
		if n := sessoesVivas(t, e, idOperador); n != 0 {
			t.Fatalf("%d sessão(ões) vivas depois da troca de senha", n)
		}
	})
}
