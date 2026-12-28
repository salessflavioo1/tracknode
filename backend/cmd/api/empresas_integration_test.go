package main

import (
	"context"
	"io/fs"
	"path"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/uuid"

	backenddb "github.com/salessflavioo1/tracknode/backend/db"
	"github.com/salessflavioo1/tracknode/backend/internal/catalog"
	"github.com/salessflavioo1/tracknode/backend/internal/company"
	"github.com/salessflavioo1/tracknode/backend/internal/event"
	"github.com/salessflavioo1/tracknode/backend/internal/ownership"
	pdb "github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
	"github.com/salessflavioo1/tracknode/backend/internal/proof"
	"github.com/salessflavioo1/tracknode/backend/internal/verification"
)

// secondCompany cria outra empresa pela plataforma e devolve o token do administrador dela.
func secondCompany(t *testing.T, w *ctWorld) string {
	t.Helper()
	r := w.c.call("POST", "/api/v1/companies", w.platform, map[string]any{"name": "Marca Dois", "adminEmail": "dona@dois.example", "adminPassword": "senha-da-dona-1234"})
	if r.Status != 201 {
		t.Fatalf("criar empresa = %d %s", r.Status, r.Raw)
	}
	return w.c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "dona@dois.example", "password": "senha-da-dona-1234"}).Obj(t)["accessToken"].(string)
}

// numbered cria coleção, modelo e n itens; devolve os ids da coleção, do modelo e dos itens.
func numbered(t *testing.T, w *ctWorld, tok string, n int) (col, model string, items []string) {
	t.Helper()
	col = w.c.call("POST", "/api/v1/collections", tok, map[string]any{"name": "Inverno"}).Obj(t)["id"].(string)
	model = w.c.call("POST", "/api/v1/models", tok, map[string]any{"collectionId": col, "name": "Jaqueta X", "code": "JAQX", "editionSize": 50}).Obj(t)["id"].(string)
	r := w.c.call("POST", "/api/v1/models/"+model+"/items", tok, map[string]any{"quantity": n, "clientBatchId": uuid.NewString(),
		"attributes": []map[string]string{{"name": "Tamanho", "value": "M"}}})
	if r.Status != 201 {
		t.Fatalf("gerar = %d %s", r.Status, r.Raw)
	}
	for _, it := range r.Obj(t)["items"].([]any) {
		items = append(items, it.(map[string]any)["id"].(string))
	}
	return col, model, items
}

// Duas empresas não se enxergam por nenhuma rota (decisão empresas-isoladas).
func TestEmpresasNaoSeEnxergam(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		col, model, items := numbered(t, w, w.admin, 2)
		w.c.call("POST", "/api/v1/products/"+w.pid+"/events", w.oper, ctEvent(c1, "STORED"))
		other := secondCompany(t, w)

		for _, p := range []string{"/products", "/collections", "/models", "/products?lot=" + w.lot, "/products?model=" + model, "/models?collection=" + col} {
			if l := w.c.call("GET", "/api/v1"+p, other, nil).List(t); len(l) != 0 {
				t.Errorf("GET %s mostrou %d itens de outra empresa", p, len(l))
			}
		}
		if l := w.c.call("GET", "/api/v1/users", other, nil).List(t); len(l) != 1 {
			t.Errorf("/users = %d contas, quero só a própria", len(l))
		}
		if st := w.c.call("GET", "/api/v1/blockchain/status", other, nil).Obj(t); st["totalProofs"].(float64) != 0 {
			t.Errorf("contagem de provas de outra empresa: %v", st)
		}
		for _, cs := range []struct {
			method, path string
			body         any
		}{
			{"GET", "/products/" + items[0], nil},
			{"GET", "/lookup/sku/JAQX-0001", nil},
			{"GET", "/products/" + w.pid + "/events", nil},
			{"POST", "/products/" + w.pid + "/events", ctEvent(c2, "STORED")},
			{"POST", "/products/" + w.pid + "/events", ctEvent(c1, "STORED")}, // clientEventId já usado pela dona
			{"POST", "/item-codes", map[string]any{"productIds": []string{items[0]}}},
			{"GET", "/collections/" + col, nil},
			{"PATCH", "/collections/" + col, map[string]any{"archived": true}},
			{"GET", "/models/" + model, nil},
			{"PATCH", "/models/" + model, map[string]any{"name": "x"}},
			{"POST", "/models/" + model + "/items", map[string]any{"quantity": 1, "clientBatchId": uuid.NewString()}},
			{"POST", "/models", map[string]any{"collectionId": col, "name": "x", "code": "X"}},
			{"PATCH", "/users/" + w.adminID, map[string]any{"active": false}},
		} {
			if r := w.c.call(cs.method, "/api/v1"+cs.path, other, cs.body); r.Status != 404 {
				t.Errorf("%s %s pela outra empresa = %d %s, quero 404", cs.method, cs.path, r.Status, r.Raw)
			}
		}
		batch := w.c.call("POST", "/api/v1/events/batch", other, map[string]any{"status": "STORED", "recordedAt": "2026-12-05T11:32:10Z",
			"items": []map[string]string{{"productId": items[0], "clientEventId": uuid.NewString()}}})
		if res := batch.Obj(t)["results"].([]any)[0].(map[string]any); res["event"] != nil || res["error"].(map[string]any)["code"] != "not_found" {
			t.Errorf("lote sobre item de outra empresa = %v", res)
		}
		if s := w.c.call("GET", "/api/v1/products/summary", other, nil).Obj(t); s["total"].(float64) != 0 {
			t.Errorf("contagem revelou itens de outra empresa: %v", s)
		}
		// Nomes e códigos iguais convivem: um conflito revelaria o que a outra tem.
		if _, _, its := numbered(t, w, other, 1); len(its) != 1 {
			t.Error("a outra empresa deveria poder usar os mesmos nomes e códigos")
		}
		// A página pública é de todos.
		if r := w.c.call("GET", "/api/v1/public/verifications/"+items[0], "", nil); r.Status != 200 {
			t.Errorf("verificação pública = %d", r.Status)
		}
	})
}

func TestEmpresaDesativadaNaRotaReal(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		if r := w.c.call("PATCH", "/api/v1/companies/"+company.InitialID, w.platform, map[string]any{"active": false}); r.Status != 200 {
			t.Fatalf("desativar = %d %s", r.Status, r.Raw)
		}
		if r := w.c.call("POST", "/api/v1/collections", w.oper, map[string]any{"name": "x"}); r.Status != 401 {
			t.Errorf("gravar = %d, quero 401", r.Status)
		}
		if r := w.c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "operador@tracknode.example", "password": w.operPass}); r.Status != 401 {
			t.Errorf("login = %d, quero 401", r.Status)
		}
		if r := w.c.call("GET", "/api/v1/public/verifications/"+w.pid, "", nil); r.Status != 200 {
			t.Errorf("a página pública continua no ar: %d", r.Status)
		}
	})
}

// Criar empresa com e-mail já usado não deixa empresa sem administrador.
func TestCriarEmpresaEhAtomico(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		r := w.c.call("POST", "/api/v1/companies", w.platform, map[string]any{"name": "Marca Três", "adminEmail": "admin@tracknode.example", "adminPassword": "senha-da-dona-1234"})
		if r.Status != 409 || r.ErrCode() != "email_conflict" {
			t.Fatalf("= %d %s", r.Status, r.Raw)
		}
		if l := w.c.call("GET", "/api/v1/companies", w.platform, nil).List(t); len(l) != 1 {
			t.Fatalf("empresas = %d, quero só a inicial", len(l))
		}
	})
}

func TestItensNumeradosPontaAPonta(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		w := newCTWorld(t, e)
		col, model, items := numbered(t, w, w.oper, 3)
		if _, err := w.app.proofs.RetryPending(ctx, 50); err != nil {
			t.Fatal(err)
		}
		seal := func(id string) any {
			return w.c.call("GET", "/api/v1/public/verifications/"+id, "", nil).Obj(t)["seal"]
		}
		p := w.c.call("GET", "/api/v1/products/"+items[2], w.aud, nil).Obj(t)
		if p["sku"] != "JAQX-0003" || p["serialNumber"].(float64) != 3 || p["editionSize"].(float64) != 50 || p["collection"] != "Inverno" || len(p["attributes"].([]any)) != 1 {
			t.Fatalf("item = %v", p)
		}
		if s := seal(items[0]); s != "INTACT" {
			t.Fatalf("selo = %v, quero INTACT", s)
		}
		if l := w.c.call("GET", "/api/v1/products?model="+model+"&limit=2", w.aud, nil).List(t); len(l) != 2 || l[0].(map[string]any)["sku"] != "JAQX-0003" {
			t.Fatalf("lista do modelo = %v", l)
		}
		for _, cs := range []struct{ path string }{{"/collections/" + col}, {"/models/" + model}} {
			if r := w.c.call("PATCH", "/api/v1"+cs.path, w.admin, map[string]any{"name": "Outro"}); r.Status != 409 || r.ErrCode() != "locked" {
				t.Errorf("PATCH %s = %d %s", cs.path, r.Status, r.Raw)
			}
		}
		if r := w.c.call("POST", "/api/v1/models/"+model+"/items", w.oper, map[string]any{"quantity": 48, "clientBatchId": uuid.NewString()}); r.ErrCode() != "edition_exceeded" {
			t.Errorf("acima da tiragem = %d %s", r.Status, r.Raw)
		}
		// Cada dado novo mexido direto no banco derruba o selo.
		for i, change := range []string{"collection_name = 'Verão'", "serial_number = 9", "attributes = '[]'"} {
			e.Exec(t, "UPDATE products SET "+change+" WHERE id = ?", items[i])
			if s := seal(items[i]); s != "TAMPERED" {
				t.Errorf("%s: selo = %v, quero TAMPERED", change, s)
			}
		}
		// Etapa fora de ordem: 409, e nada muda.
		for _, st := range []struct {
			status string
			want   int
		}{{"SOLD", 201}, {"STORED", 409}, {"IN_TRANSIT", 201}, {"DELIVERED", 201}, {"IN_TRANSIT", 409}, {"RETURNED", 201}, {"IN_TRANSIT", 201}, {"CANCELLED", 201}, {"STORED", 409}} {
			if r := w.c.call("POST", "/api/v1/products/"+w.pid2+"/events", w.oper, ctEvent(uuid.NewString(), st.status)); r.Status != st.want || st.want == 409 && r.ErrCode() != "event_out_of_order" {
				t.Fatalf("%s = %d %s, quero %d", st.status, r.Status, r.Raw, st.want)
			}
		}
	})
}

// Gerações simultâneas do mesmo modelo não repetem número, e o mesmo pedido em paralelo vale uma vez só.
func TestGeracoesSimultaneas(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		a := newTestApp(t, e, nil)
		c, err := a.catalog.CreateCollection(ctx, catalog.CollectionInput{CompanyID: company.InitialID, Name: "C"})
		if err != nil {
			t.Fatal(err)
		}
		m, err := a.catalog.CreateModel(ctx, catalog.ModelInput{CompanyID: company.InitialID, CollectionID: c.ID, Name: "M", Code: "M"})
		if err != nil {
			t.Fatal(err)
		}
		same := uuid.NewString()
		ids := []string{same, same, uuid.NewString(), uuid.NewString()}
		got := make([]catalog.Generated, len(ids))
		var wg sync.WaitGroup
		for i, id := range ids {
			wg.Add(1)
			go func() {
				defer wg.Done()
				var err error
				if got[i], err = a.catalog.Generate(ctx, catalog.GenerateInput{CompanyID: company.InitialID, ModelID: m.ID, Quantity: 5, ClientBatchID: id}); err != nil {
					t.Errorf("geração %d: %v", i, err)
				}
			}()
		}
		wg.Wait()
		if got[0].Batch.FirstSerial != got[1].Batch.FirstSerial {
			t.Errorf("o mesmo pedido gerou duas vezes: %+v %+v", got[0].Batch, got[1].Batch)
		}
		if m, _ = a.catalog.Model(ctx, company.InitialID, m.ID); m.Generated != 15 {
			t.Errorf("gerados = %d, quero 15", m.Generated)
		}
	})
}

// Um código já usado por produto avulso desfaz a geração inteira.
func TestGeracaoEhAtomica(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		w.c.call("POST", "/api/v1/products", w.oper, map[string]any{"name": "Avulso", "sku": "JAQX-0003"})
		col := w.c.call("POST", "/api/v1/collections", w.oper, map[string]any{"name": "Inverno"}).Obj(t)["id"]
		model := w.c.call("POST", "/api/v1/models", w.oper, map[string]any{"collectionId": col, "name": "J", "code": "JAQX"}).Obj(t)["id"].(string)
		r := w.c.call("POST", "/api/v1/models/"+model+"/items", w.oper, map[string]any{"quantity": 5, "clientBatchId": uuid.NewString()})
		if r.Status != 409 || r.ErrCode() != "sku_conflict" {
			t.Fatalf("= %d %s", r.Status, r.Raw)
		}
		if l := w.c.call("GET", "/api/v1/products?model="+model, w.oper, nil).List(t); len(l) != 0 {
			t.Fatalf("sobraram %d itens", len(l))
		}
		if m := w.c.call("GET", "/api/v1/models/"+model, w.oper, nil).Obj(t); m["generatedCount"].(float64) != 0 {
			t.Fatalf("contagem = %v", m["generatedCount"])
		}
	})
}

// O banco de hml já tem dados: as migrations de empresas precisam preservar contas, produtos e provas v2.
func TestMigracaoComDadosAnteriores(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		// O dbtest entrega o banco já migrado: apaga tudo e sobe só até a 0006.
		for _, tb := range []string{"item_transfers", "item_owners", "email_codes", "item_codes", "proofs", "events", "products", "item_batches", "product_models", "collections", "refresh_tokens", "users", "companies", "schema_migrations"} {
			e.Exec(t, "DROP TABLE "+tb)
		}
		dir := path.Join("migrations", string(e.Dialect))
		old := fstest.MapFS{}
		entries, err := fs.ReadDir(backenddb.Migrations, dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, en := range entries {
			if en.Name() < "0007" {
				b, _ := fs.ReadFile(backenddb.Migrations, path.Join(dir, en.Name()))
				old[path.Join(dir, en.Name())] = &fstest.MapFile{Data: b}
			}
		}
		if err := pdb.Migrate(ctx, e.DB, e.Dialect, old); err != nil {
			t.Fatal(err)
		}
		const uid, pid, eid = "a1000000-0000-4000-a000-000000000001", "a2000000-0000-4000-a000-000000000002", "a3000000-0000-4000-a000-000000000003"
		at := time.Date(2026, 12, 20, 10, 0, 0, 123456000, time.UTC)
		e.Exec(t, "INSERT INTO users (id, email, password_hash, role, active, created_at, updated_at) VALUES (?, 'velho@tracknode.example', 'x', 'ADMIN', TRUE, ?, ?)", uid, at, at)
		e.Exec(t, "INSERT INTO products (id, name, sku, current_status, created_at, updated_at) VALUES (?, 'Antigo', 'OLD-1', 'IN_WAREHOUSE', ?, ?)", pid, at, at)
		e.Exec(t, "INSERT INTO events (id, product_id, status, stage, occurred_at, recorded_at, client_event_id, created_at) VALUES (?, ?, 'STORED', 'RECEIPT', ?, ?, ?, ?)", eid, pid, at, at, c1, at)
		h, err := proof.ComputeHash(proof.CanonicalV2, proof.EventData{EventID: eid, ProductID: pid, Status: "STORED", OccurredAt: at, Product: proof.ProductData{Name: "Antigo", SKU: "OLD-1"}})
		if err != nil {
			t.Fatal(err)
		}
		e.Exec(t, "INSERT INTO proofs (event_id, hash, created_at, canonical_version) VALUES (?, ?, ?, 2)", eid, h.Hex(), at)

		if err := pdb.Migrate(ctx, e.DB, e.Dialect, backenddb.Migrations); err != nil {
			t.Fatalf("migrar com dados: %v", err)
		}
		a := newTestApp(t, e, &memChain{set: map[proof.Hash]bool{h: true}})
		a.verify.WithCacheTTL(0)
		if us, err := a.users.List(ctx, company.InitialID); err != nil || len(us) != 1 || us[0].ID != uid {
			t.Fatalf("contas = %v err=%v", us, err)
		}
		if p, err := a.products.Get(ctx, company.InitialID, pid); err != nil || p.Name != "Antigo" || p.Serial != 0 {
			t.Fatalf("produto = %+v err=%v", p, err)
		}
		if _, err := a.proofs.RetryPending(ctx, 10); err != nil {
			t.Fatal(err)
		}
		if r, err := a.verify.Verify(ctx, pid); err != nil || r.Seal != verification.SealIntact {
			t.Fatalf("prova v2 antiga: selo=%s err=%v", r.Seal, err)
		}
		// A corrente segue: o evento novo nasce na v3, ligado à prova v2.
		in := newEventInput(pid, c2, event.Status("IN_TRANSIT"))
		if _, err := a.events.Create(ctx, in); err != nil {
			t.Fatal(err)
		}
		if _, err := a.proofs.RetryPending(ctx, 10); err != nil {
			t.Fatal(err)
		}
		if r, err := a.verify.Verify(ctx, pid); err != nil || r.Seal != verification.SealIntact || len(r.Events) != 2 {
			t.Fatalf("corrente v2→v3: selo=%s eventos=%d err=%v", r.Seal, len(r.Events), err)
		}
		// Rollback: o código anterior grava sem company_id, e a linha cai na empresa inicial.
		e.SeedProduct(t, "a4000000-0000-4000-a000-000000000004", "OLD-2")
		if _, err := a.products.Get(ctx, company.InitialID, "a4000000-0000-4000-a000-000000000004"); err != nil {
			t.Fatalf("produto gravado pelo código anterior: %v", err)
		}
	})
}

// O lote máximo precisa caber com folga no WriteTimeout de 30 s do servidor.
func TestLoteMaximoCabeNoPrazo(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		start := time.Now()
		_, _, items := numbered(t, w, w.oper, 40)
		each := time.Since(start) / time.Duration(len(items))
		t.Logf("%s por item", each)
		if total := each * catalog.MaxBatch; total > 15*time.Second {
			t.Errorf("%d itens levariam %s", catalog.MaxBatch, total)
		}
	})
}

// O que o painel usa: códigos secretos, busca, contagem, último registro e a mesma etapa em vários itens.
func TestOperacaoDoPainel(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		w := newCTWorld(t, e)
		col := w.c.call("POST", "/api/v1/collections", w.oper, map[string]any{"name": "Inverno"}).Obj(t)["id"]
		model := w.c.call("POST", "/api/v1/models", w.oper, map[string]any{"collectionId": col, "name": "Jaqueta X", "code": "JAQX"}).Obj(t)["id"].(string)
		gen := map[string]any{"quantity": 3, "clientBatchId": uuid.NewString()}
		list := func(r map[string]any) []map[string]any {
			var out []map[string]any
			for _, it := range r["items"].([]any) {
				out = append(out, it.(map[string]any))
			}
			return out
		}
		items := list(w.c.call("POST", "/api/v1/models/"+model+"/items", w.oper, gen).Obj(t))
		stored := func(id any) string {
			var h string
			if err := e.DB.QueryRowContext(ctx, pdb.Rebind(e.Dialect, "SELECT code_hash FROM item_codes WHERE product_id = ?"), id).Scan(&h); err != nil {
				t.Fatal(err)
			}
			return h
		}
		id0, code0 := items[0]["id"].(string), items[0]["secretCode"].(string)
		if stored(id0) != ownership.HashCode(id0, code0) {
			t.Fatal("o hash gravado deve ser o do código entregue")
		}
		if again := list(w.c.call("POST", "/api/v1/models/"+model+"/items", w.oper, gen).Obj(t)); again[0]["id"] != id0 || again[0]["secretCode"] != nil {
			t.Fatalf("o pedido repetido não tem como mostrar o código de novo: %v", again[0])
		}
		re := w.c.call("POST", "/api/v1/item-codes", w.oper, map[string]any{"productIds": []string{id0}})
		if re.Status != 201 {
			t.Fatalf("emitir de novo = %d %s", re.Status, re.Raw)
		}
		if n := re.Obj(t)["codes"].([]any)[0].(map[string]any); n["sku"] != "JAQX-0001" || stored(id0) != ownership.HashCode(id0, n["secretCode"].(string)) {
			t.Fatalf("código novo = %v", n)
		}

		if r := w.c.call("POST", "/api/v1/products/"+id0+"/events", w.oper, ctEvent(c1, "CANCELLED")); r.Status != 201 {
			t.Fatalf("cancelar = %d %s", r.Status, r.Raw)
		}
		if r := w.c.call("POST", "/api/v1/item-codes", w.oper, map[string]any{"productIds": []string{id0}}); r.ErrCode() != "item_cancelled" {
			t.Errorf("código de item cancelado = %d %s", r.Status, r.Raw)
		}
		var sel []map[string]any
		for _, it := range items {
			sel = append(sel, map[string]any{"productId": it["id"], "clientEventId": uuid.NewString()})
		}
		batch := map[string]any{"status": "STORED", "location": "Ateliê", "recordedAt": "2026-12-05T11:32:10Z", "items": sel}
		for range 2 { // repetir devolve o mesmo resultado, sem duplicar
			r := w.c.call("POST", "/api/v1/events/batch", w.oper, batch)
			if r.Status != 200 {
				t.Fatalf("lote = %d %s", r.Status, r.Raw)
			}
			res := r.Obj(t)["results"].([]any)
			if x := res[0].(map[string]any); x["event"] != nil || x["error"].(map[string]any)["code"] != "event_out_of_order" {
				t.Fatalf("o cancelado deveria ser recusado: %v", x)
			}
			if x := res[2].(map[string]any); x["error"] != nil || x["event"].(map[string]any)["status"] != "STORED" {
				t.Fatalf("os outros deveriam entrar: %v", x)
			}
		}
		if evs := w.c.call("GET", "/api/v1/products/"+items[2]["id"].(string)+"/events", w.aud, nil).List(t); len(evs) != 2 {
			t.Fatalf("eventos do item = %d, quero Criado e Armazenado", len(evs))
		}

		s := w.c.call("GET", "/api/v1/products/summary?model="+model, w.aud, nil).Obj(t)
		if by := s["byStatus"].(map[string]any); s["total"].(float64) != 3 || by["IN_WAREHOUSE"].(float64) != 2 || by["CANCELLED"].(float64) != 1 {
			t.Errorf("contagem = %v", s)
		}
		found := w.c.call("GET", "/api/v1/products?q=jaqx&collection=Inverno&status=IN_WAREHOUSE&model="+model, w.aud, nil).List(t)
		if len(found) != 2 {
			t.Fatalf("busca = %v", found)
		}
		last := found[0].(map[string]any)["lastEvent"].(map[string]any)
		wantKeys(t, "último registro", last, "status", "location", "timestamp", "onChainTxHash")
		if last["status"] != "STORED" || last["location"] != "Ateliê" || last["onChainTxHash"] != nil {
			t.Errorf("último registro = %v", last)
		}
		if r := w.c.call("GET", "/api/v1/products?status=VOANDO", w.aud, nil); r.Status != 422 {
			t.Errorf("status desconhecido = %d, quero 422", r.Status)
		}
	})
}
