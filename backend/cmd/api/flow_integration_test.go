package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/auth"
	"github.com/salessflavioo1/tracknode/backend/internal/event"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
	"github.com/salessflavioo1/tracknode/backend/internal/product"
	"github.com/salessflavioo1/tracknode/backend/internal/proof"
	"golang.org/x/crypto/bcrypt"
)

type memChain struct {
	down bool
	set  map[proof.Hash]bool
}

func (c *memChain) Register(_ context.Context, h proof.Hash) (string, error) {
	if c.down {
		return "", errors.New("rpc fora do ar")
	}
	c.set[h] = true
	return "0x" + h.Hex(), nil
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

		stored := func() proof.EventData {
			list, _ := a.events.ListByProduct(ctx, p.ID)
			return proofDataFromEvent(list[0])
		}
		t.Run("o que está no banco confere com a prova gravada na criação (selo pendente)", func(t *testing.T) {
			v, err := a.proofs.Verify(ctx, stored())
			if err != nil || v.Seal != proof.SealPending || !v.LocalMatches {
				t.Fatalf("v=%+v err=%v", v, err)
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
			if v, _ := a.proofs.Verify(ctx, stored()); v.Seal != proof.SealIntact {
				t.Fatalf("selo = %s", v.Seal)
			}
		})
		t.Run("edição direta no banco vira adulterado", func(t *testing.T) {
			e.Exec(t, `UPDATE events SET description = ? WHERE id = ?`, "editado direto no banco", ev.ID)
			list, _ := a.events.ListByProduct(ctx, p.ID)
			var edited event.Event
			for _, x := range list {
				if x.ID == ev.ID {
					edited = x
				}
			}
			if v, _ := a.proofs.Verify(ctx, proofDataFromEvent(edited)); v.Seal != proof.SealTampered {
				t.Fatalf("selo = %s, quero TAMPERED", v.Seal)
			}
		})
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
