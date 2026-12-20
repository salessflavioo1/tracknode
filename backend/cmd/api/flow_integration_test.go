package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/auth"
	"github.com/salessflavioo1/tracknode/backend/internal/event"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
	"github.com/salessflavioo1/tracknode/backend/internal/product"
	"github.com/salessflavioo1/tracknode/backend/internal/proof"
	"github.com/salessflavioo1/tracknode/backend/internal/verification"
	"golang.org/x/crypto/bcrypt"
)

// memChain imita o contrato com registro encadeado (decisão sucessora-no-proofregistry); noLinks imita o contrato antigo, sem ele.
type memChain struct {
	down    bool
	noLinks bool
	set     map[proof.Hash]bool
	succ    map[proof.Hash]proof.Hash
}

func (c *memChain) Register(_ context.Context, h, prev proof.Hash) (string, error) {
	if c.down {
		return "", errors.New("rpc fora do ar")
	}
	c.set[h] = true
	if prev != (proof.Hash{}) && !c.noLinks {
		if c.succ == nil {
			c.succ = map[proof.Hash]proof.Hash{}
		}
		if _, ok := c.succ[prev]; !ok { // a primeira vence, como no contrato
			c.succ[prev] = h
		}
	}
	return "0x" + h.Hex(), nil
}

func (c *memChain) SuccessorsOf(_ context.Context, h proof.Hash) ([]proof.Hash, error) {
	if c.down {
		return nil, errors.New("rpc fora do ar")
	}
	if c.noLinks {
		return nil, proof.ErrLinksUnsupported
	}
	if next, ok := c.succ[h]; ok {
		return []proof.Hash{next}, nil
	}
	return nil, nil
}
func (c *memChain) Inspect(context.Context) (proof.ChainInfo, error) {
	if c.down {
		return proof.ChainInfo{}, errors.New("rpc fora do ar")
	}
	return proof.ChainInfo{ContractVerified: true, CurrentBlock: 42}, nil
}

func (c *memChain) Contract() string { return "0xmem" }

func (c *memChain) Exists(_ context.Context, _ string, h proof.Hash) (bool, error) {
	if c.down {
		return false, errors.New("rpc fora do ar")
	}
	return c.set[h], nil
}

func testAuthOpts(t *testing.T) authOpts {
	t.Helper()
	tokens, err := auth.NewJWTAccessTokens([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	return authOpts{Hasher: auth.BcryptHasher{Cost: bcrypt.MinCost}, Tokens: tokens}
}

func newTestApp(t *testing.T, e dbtest.Env, chain proof.ChainRegistry) *app {
	t.Helper()
	a, err := newApp(e.Dialect, e.M, chain, testAuthOpts(t))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func newEventInput(productID, clientID string, status event.Status) event.CreateInput {
	lat, lon := int64(-253070), int64(-4430680)
	return event.CreateInput{ProductID: productID, Status: status, Location: "CD São Luís", Description: "Conferido <ok> & liberado",
		LatitudeE5: &lat, LongitudeE5: &lon, ClientEventID: clientID, RecordedAt: time.Now().UTC()}
}

const (
	c1 = "c1000000-0000-4000-a000-000000000001"
	c2 = "c2000000-0000-4000-a000-000000000002"
)

func TestFluxoCriarVerificarAdulterar(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		chain := &memChain{set: map[proof.Hash]bool{}}
		a := newTestApp(t, e, chain)

		p, err := a.products.Create(ctx, product.CreateInput{Name: "Café 250 g", SKU: "789", LotCode: "L1"})
		if err != nil {
			t.Fatal(err)
		}
		ev, err := a.events.Create(ctx, newEventInput(p.ID, c1, "ARRIVED_AT_HUB"))
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		t.Run("o evento move o produto e grava a prova pendente", func(t *testing.T) {
			got, _ := a.products.Get(ctx, p.ID)
			if got.CurrentStatus != product.StatusInTransit {
				t.Fatalf("status do produto = %s", got.CurrentStatus)
			}
			list, err := a.events.ListByProduct(ctx, p.ID)
			if err != nil || len(list) != 1 || list[0].Proof == nil || list[0].Proof.OnChainTxHash != "" || len(list[0].Proof.Hash) != 64 {
				t.Fatalf("list=%+v err=%v", list, err)
			}
		})
		t.Run("repetir o clientEventId devolve o mesmo evento sem duplicar", func(t *testing.T) {
			again, err := a.events.Create(ctx, newEventInput(p.ID, c1, "ARRIVED_AT_HUB"))
			if err != nil || again.ID != ev.ID {
				t.Fatalf("again=%+v err=%v", again, err)
			}
			if list, _ := a.events.ListByProduct(ctx, p.ID); len(list) != 1 {
				t.Fatalf("eventos = %d, quero 1", len(list))
			}
		})

		// Pelo mesmo caminho da página pública (verification → adaptadores de cmd/api → proof), sem cache: um campo
		// esquecido no adaptador da verificação, e não só no da criação, quebraria este teste.
		a.verify.WithCacheTTL(0)
		report := func(t *testing.T) verification.Report {
			t.Helper()
			r, err := a.verify.Verify(ctx, p.ID)
			if err != nil {
				t.Fatal(err)
			}
			return r
		}
		t.Run("o que está no banco confere com a prova gravada na criação (selo pendente)", func(t *testing.T) {
			r := report(t)
			if r.Seal != verification.SealPending || !r.Events[0].Check.LocalMatches {
				t.Fatalf("relatório=%+v", r)
			}
		})
		t.Run("blockchain fora do ar: evento criado, prova segue pendente", func(t *testing.T) {
			chain.down = true
			if _, err := a.events.Create(ctx, newEventInput(p.ID, c2, "STORED")); err != nil {
				t.Fatalf("blockchain fora do ar não pode impedir o evento: %v", err)
			}
			if n, err := a.proofs.RetryPending(ctx, 10); err == nil || n != 0 {
				t.Fatalf("n=%d err=%v, quero falha sem registrar nada", n, err)
			}
			chain.down = false
		})
		t.Run("blockchain de volta: reenvio registra e o selo vira íntegro", func(t *testing.T) {
			n, err := a.proofs.RetryPending(ctx, 10)
			if err != nil || n != 2 {
				t.Fatalf("n=%d err=%v, quero 2", n, err)
			}
			if r := report(t); r.Seal != verification.SealIntact || len(r.Events) != 2 {
				t.Fatalf("selo = %s, eventos = %d", r.Seal, len(r.Events))
			}
		})
		t.Run("edição direta no banco vira adulterado", func(t *testing.T) {
			e.Exec(t, `UPDATE events SET description = ? WHERE id = ?`, "editado direto no banco", ev.ID)
			if r := report(t); r.Seal != verification.SealTampered {
				t.Fatalf("selo = %s, quero TAMPERED", r.Seal)
			}
		})
	})
}

// decisão prova-v2-encadeada: a prova v2 cobre o cadastro do produto e liga cada evento ao anterior.
func TestFluxoProvaCobreProdutoEDetectaEventoApagado(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		chain := &memChain{set: map[proof.Hash]bool{}}
		a := newTestApp(t, e, chain)
		a.verify.WithCacheTTL(0)

		p, err := a.products.Create(ctx, product.CreateInput{Name: "Café 250 g", SKU: "789", Origin: "Cerrado Mineiro", LotCode: "L1"})
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for i, st := range []event.Status{"MANUFACTURED", "PICKED_UP", "ARRIVED_AT_HUB"} {
			ev, err := a.events.Create(ctx, newEventInput(p.ID, "c3000000-0000-4000-a000-00000000000"+string(rune('1'+i)), st))
			if err != nil {
				t.Fatal(err)
			}
			ids = append(ids, ev.ID)
		}
		if _, err := a.proofs.RetryPending(ctx, 10); err != nil {
			t.Fatal(err)
		}
		seal := func(t *testing.T) verification.Seal {
			t.Helper()
			r, err := a.verify.Verify(ctx, p.ID)
			if err != nil {
				t.Fatal(err)
			}
			return r.Seal
		}
		if s := seal(t); s != verification.SealIntact {
			t.Fatalf("linha do tempo intacta: selo = %s", s)
		}

		t.Run("origem do produto alterada no banco vira adulterado", func(t *testing.T) {
			e.Exec(t, `UPDATE products SET origin = ? WHERE id = ?`, "Outra origem", p.ID)
			if s := seal(t); s != verification.SealTampered {
				t.Fatalf("selo = %s, quero TAMPERED", s)
			}
			e.Exec(t, `UPDATE products SET origin = ? WHERE id = ?`, "Cerrado Mineiro", p.ID)
			if s := seal(t); s != verification.SealIntact {
				t.Fatalf("origem restaurada: selo = %s", s)
			}
		})
		t.Run("evento do meio apagado com a prova vira adulterado", func(t *testing.T) {
			e.Exec(t, `DELETE FROM proofs WHERE event_id = ?`, ids[1])
			e.Exec(t, `DELETE FROM events WHERE id = ?`, ids[1])
			r, err := a.verify.Verify(ctx, p.ID)
			if err != nil {
				t.Fatal(err)
			}
			if r.Seal != verification.SealTampered || len(r.Events) != 2 || r.Events[0].Check.Seal != verification.SealTampered {
				t.Fatalf("selo = %s, eventos = %+v", r.Seal, r.Events)
			}
		})
	})
}

// decisão sucessora-no-proofregistry: o último evento apagado do banco (com a prova) deixa, on-chain, a marca de sucessora no evento que
// sobrou no topo. Pelo mesmo caminho da página pública, o selo vira Adulterado. Com o contrato antigo (sem registro
// encadeado), o limite da decisão prova-v2-encadeada continua: o selo fica Íntegro.
func TestFluxoUltimoEventoApagadoViraAdulterado(t *testing.T) {
	for _, tc := range []struct {
		nome    string
		noLinks bool
		want    verification.Seal
	}{
		{"contrato com registro encadeado", false, verification.SealTampered},
		{"contrato antigo: limite conhecido", true, verification.SealIntact},
	} {
		t.Run(tc.nome, func(t *testing.T) {
			dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
				ctx := context.Background()
				a := newTestApp(t, e, &memChain{set: map[proof.Hash]bool{}, noLinks: tc.noLinks})
				a.verify.WithCacheTTL(0)
				p, err := a.products.Create(ctx, product.CreateInput{Name: "Café 250 g", SKU: "791", LotCode: "L3"})
				if err != nil {
					t.Fatal(err)
				}
				var ids []string
				for i, st := range []event.Status{"MANUFACTURED", "PICKED_UP"} {
					ev, err := a.events.Create(ctx, newEventInput(p.ID, "c4000000-0000-4000-a000-00000000000"+string(rune('1'+i)), st))
					if err != nil {
						t.Fatal(err)
					}
					ids = append(ids, ev.ID)
				}
				if _, err := a.proofs.RetryPending(ctx, 10); err != nil {
					t.Fatal(err)
				}
				if r, err := a.verify.Verify(ctx, p.ID); err != nil || r.Seal != verification.SealIntact {
					t.Fatalf("corrente intacta: selo=%s err=%v", r.Seal, err)
				}

				e.Exec(t, `DELETE FROM proofs WHERE event_id = ?`, ids[1])
				e.Exec(t, `DELETE FROM events WHERE id = ?`, ids[1])
				r, err := a.verify.Verify(ctx, p.ID)
				if err != nil {
					t.Fatal(err)
				}
				if len(r.Events) != 1 || r.Seal != tc.want || r.Events[0].Check.Seal != tc.want {
					t.Fatalf("último evento apagado: selo=%s eventos=%+v, quero %s", r.Seal, r.Events, tc.want)
				}

				// Um evento novo, legítimo, aponta de novo para o que sobrou: o galho continua acusado.
				if _, err := a.events.Create(ctx, newEventInput(p.ID, "c4000000-0000-4000-a000-000000000009", "ARRIVED_AT_HUB")); err != nil {
					t.Fatal(err)
				}
				if _, err := a.proofs.RetryPending(ctx, 10); err != nil {
					t.Fatal(err)
				}
				r, err = a.verify.Verify(ctx, p.ID)
				if err != nil {
					t.Fatal(err)
				}
				if len(r.Events) != 2 || r.Seal != tc.want || r.Events[1].Check.Seal != tc.want {
					t.Fatalf("evento novo depois da remoção: selo=%s eventos=%+v, quero %s", r.Seal, r.Events, tc.want)
				}
			})
		})
	}
}

// Eventos criados ao mesmo tempo no mesmo produto (inclusive o primeiro) formam uma corrente válida:
// cada um aponta para a prova do anterior, sem elo vazio nem selo falso de Adulterado, nos quatro bancos.
func TestFluxoEventosSimultaneosFormamCorrenteValida(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		a := newTestApp(t, e, &memChain{set: map[proof.Hash]bool{}})
		a.verify.WithCacheTTL(0)
		p, err := a.products.Create(ctx, product.CreateInput{Name: "Café 250 g", SKU: "790", Origin: "Sul de Minas", LotCode: "L2"})
		if err != nil {
			t.Fatal(err)
		}
		const n = 8
		var wg sync.WaitGroup
		errs := make(chan error, n)
		start := make(chan struct{})
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				_, err := a.events.Create(ctx, newEventInput(p.ID, fmt.Sprintf("c4000000-0000-4000-a000-%012d", i), "PICKED_UP"))
				errs <- err
			}(i)
		}
		close(start)
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatalf("criação simultânea falhou: %v", err)
			}
		}
		if _, err := a.proofs.RetryPending(ctx, 50); err != nil {
			t.Fatal(err)
		}
		r, err := a.verify.Verify(ctx, p.ID)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Events) != n || r.Seal != verification.SealIntact {
			for _, ev := range r.Events {
				t.Logf("evento: %+v", ev.Check)
			}
			t.Fatalf("selo = %s com %d eventos, quero INTACT com %d", r.Seal, len(r.Events), n)
		}
	})
}

// Dois administradores que se rebaixam ao mesmo tempo: um passa, o outro é recusado, e sobra um ADMIN ativo.
// Quem perde a corrida já não é ADMIN quando ganha a trava: recebe ErrForbidden (decisão perfil-conferido-no-banco); ErrInvalid
// (último ADMIN) também é aceito, para o caso de a recusa vir da regra do último administrador.
func TestFluxoRebaixamentosSimultaneosNuncaDeixamSemAdmin(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		a := newTestApp(t, e, &memChain{set: map[proof.Hash]bool{}})
		x, err := a.users.CreateUser(ctx, "x@tracknode.example", "senha-bem-longa-x1", auth.RoleAdmin)
		if err != nil {
			t.Fatal(err)
		}
		y, err := a.users.CreateUser(ctx, "y@tracknode.example", "senha-bem-longa-y1", auth.RoleAdmin)
		if err != nil {
			t.Fatal(err)
		}
		operator := auth.RoleOperator
		var wg sync.WaitGroup
		errs := make([]error, 2)
		start := make(chan struct{})
		for i, pair := range [][2]string{{x.ID, y.ID}, {y.ID, x.ID}} {
			wg.Add(1)
			go func(i int, actor, target string) {
				defer wg.Done()
				<-start
				_, errs[i] = a.users.UpdateUser(ctx, actor, target, auth.UserPatch{Role: &operator})
			}(i, pair[0], pair[1])
		}
		close(start)
		wg.Wait()
		ok := 0
		for _, err := range errs {
			if err == nil {
				ok++
			} else if !errors.Is(err, auth.ErrForbidden) && !errors.Is(err, auth.ErrInvalid) {
				t.Fatalf("erro inesperado: %v", err)
			}
		}
		if ok != 1 {
			t.Fatalf("passaram %d rebaixamentos, quero exatamente 1: %v", ok, errs)
		}
		us, err := a.users.List(ctx)
		if err != nil {
			t.Fatal(err)
		}
		admins := 0
		for _, u := range us {
			if u.Role == auth.RoleAdmin && u.Active {
				admins++
			}
		}
		if admins != 1 {
			t.Fatalf("administradores ativos = %d, quero 1", admins)
		}
	})
}

// failingProofRepo simula falha de disco ao gravar a prova, depois de o evento e o produto já terem sido gravados.
type failingProofRepo struct{ proof.Repository }

func (failingProofRepo) Save(context.Context, proof.Proof) error { return errors.New("disco cheio") }

func TestCriarEventoEhAtomico(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		var users auth.Repository
		var sessions auth.SessionRepository
		var products product.Repository
		var events event.Repository
		var proofs proof.Repository
		if e.Dialect == db.Postgres {
			ar := auth.NewPGRepository(e.M)
			users, sessions = ar, ar
			products, events, proofs = product.NewPGRepository(e.M), event.NewPGRepository(e.M), proof.NewPGRepository(e.M)
		} else {
			ar := auth.NewMySQLRepository(e.M)
			users, sessions = ar, ar
			products, events, proofs = product.NewMySQLRepository(e.M), event.NewMySQLRepository(e.M), proof.NewMySQLRepository(e.M)
		}
		a, err := compose(e.M, users, sessions, products, events, failingProofRepo{proofs}, nil, testAuthOpts(t))
		if err != nil {
			t.Fatal(err)
		}
		p, err := a.products.Create(ctx, product.CreateInput{Name: "Mel", SKU: "M1"})
		if err != nil {
			t.Fatal(err)
		}

		if _, err := a.events.Create(ctx, newEventInput(p.ID, c1, "DELIVERED")); err == nil {
			t.Fatal("a falha ao gravar a prova deveria falhar o Create")
		}

		got, _ := a.products.Get(ctx, p.ID)
		if got.CurrentStatus != product.StatusCreated {
			t.Fatalf("o status do produto não foi desfeito: %s", got.CurrentStatus)
		}
		if list, _ := a.events.ListByProduct(ctx, p.ID); len(list) != 0 {
			t.Fatalf("o evento não foi desfeito: %+v", list)
		}
		// e o mesmo clientEventId continua livre para a fila do aparelho tentar de novo
		a2 := newTestApp(t, e, nil)
		if _, err := a2.events.Create(ctx, newEventInput(p.ID, c1, "DELIVERED")); err != nil {
			t.Fatalf("o reenvio do mesmo clientEventId deveria funcionar: %v", err)
		}
	})
}

func TestEventoDeProdutoInexistente(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		a := newTestApp(t, e, nil)
		_, err := a.events.Create(context.Background(), newEventInput("00000000-0000-4000-a000-000000000000", c1, "STORED"))
		if !errors.Is(err, event.ErrProductNotFound) {
			t.Fatalf("erro = %v, quero ErrProductNotFound", err)
		}
	})
}

func TestTodosOsStatusDeEventoSaoAceitosPeloProduto(t *testing.T) {
	// Cada status de evento leva o produto a um status que o módulo product reconhece.
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		a := newTestApp(t, e, nil)
		p, _ := a.products.Create(ctx, product.CreateInput{Name: "Queijo", SKU: "Q1"})
		for i, s := range []event.Status{"CREATED", "MANUFACTURED", "PICKED_UP", "IN_TRANSIT", "OUT_FOR_DELIVERY", "ARRIVED_AT_HUB", "STORED", "DELIVERED", "RETURNED", "CANCELLED"} {
			cid := "c9000000-0000-4000-a000-0000000000" + string(rune('0'+i/10)) + string(rune('0'+i%10))
			if _, err := a.events.Create(ctx, newEventInput(p.ID, cid, s)); err != nil {
				t.Fatalf("status %s: %v", s, err)
			}
		}
	})
}

func TestBootstrapAdmin(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		a := newTestApp(t, e, nil)
		if ok, err := a.bootstrapAdmin(ctx, "", ""); ok || err != nil {
			t.Fatalf("sem variáveis nada deve ser criado: ok=%v err=%v", ok, err)
		}
		if ok, err := a.bootstrapAdmin(ctx, "admin@tracknode.example", "senha-inicial-longa"); !ok || err != nil {
			t.Fatalf("ok=%v err=%v", ok, err)
		}
		if ok, err := a.bootstrapAdmin(ctx, "outro@tracknode.example", "senha-inicial-longa"); ok || err != nil {
			t.Fatalf("já há usuário: não cria outro admin. ok=%v err=%v", ok, err)
		}
		u, err := a.users.Authenticate(ctx, "admin@tracknode.example", "senha-inicial-longa")
		if err != nil || u.Role != auth.RoleAdmin {
			t.Fatalf("u=%+v err=%v", u, err)
		}
	})
}
