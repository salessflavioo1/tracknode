package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/salessflavioo1/tracknode/backend/internal/auth"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
)

// inbox é o envio simulado: guarda a última mensagem de cada endereço.
type inbox struct {
	mu   sync.Mutex
	full bool
	last map[string]auth.Mail
}

func (i *inbox) Enqueue(m auth.Mail) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.full {
		return errors.New("fila cheia")
	}
	i.last[m.To] = m
	return nil
}

func (i *inbox) code(to string) string {
	i.mu.Lock()
	defer i.mu.Unlock()
	return regexp.MustCompile(`(?m)^\d{6}$`).FindString(i.last[to].Text)
}

const custPass = "senha-do-cliente-1"

// customer cadastra um cliente pela API e devolve o token dele.
func customer(t *testing.T, w *ctWorld, box *inbox, email string) string {
	t.Helper()
	if r := w.c.call("POST", "/api/v1/auth/signup", "", map[string]any{"email": email}); r.Status != 204 {
		t.Fatalf("pedir código = %d %s", r.Status, r.Raw)
	}
	r := w.c.call("POST", "/api/v1/auth/signup/confirm", "", map[string]any{"email": email, "code": box.code(email), "password": custPass, "acceptedPrivacy": true})
	if r.Status != 201 {
		t.Fatalf("confirmar = %d %s", r.Status, r.Raw)
	}
	return r.Obj(t)["accessToken"].(string)
}

func newPosseWorld(t *testing.T, e dbtest.Env) (*ctWorld, *inbox) {
	t.Helper()
	w := newCTWorld(t, e)
	box := &inbox{last: map[string]auth.Mail{}}
	w.app.users.WithMailer(box)
	return w, box
}

// coded gera n itens e devolve ids e códigos secretos.
func coded(t *testing.T, w *ctWorld, n int) (ids, codes []string) {
	t.Helper()
	_, _, ids = numbered(t, w, w.admin, n)
	return ids, reissue(t, w, ids...)
}

func reissue(t *testing.T, w *ctWorld, ids ...string) (codes []string) {
	t.Helper()
	r := w.c.call("POST", "/api/v1/item-codes", w.oper, map[string]any{"productIds": ids})
	if r.Status != 201 {
		t.Fatalf("emitir código = %d %s", r.Status, r.Raw)
	}
	for _, c := range r.Obj(t)["codes"].([]any) {
		codes = append(codes, c.(map[string]any)["secretCode"].(string))
	}
	return codes
}

func TestPossePontaAPonta(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w, box := newPosseWorld(t, e)
		ids, codes := coded(t, w, 2)
		id := ids[0]
		const ana, bia = "ana@cliente.example", "bia@cliente.example"
		tokA, tokB := customer(t, w, box, ana), customer(t, w, box, bia)
		mine := "/api/v1/my/items/" + id
		public := func() map[string]any {
			return w.c.call("GET", "/api/v1/public/verifications/"+id, "", nil).Obj(t)
		}
		owner := func() map[string]any { return public()["product"].(map[string]any)["ownership"].(map[string]any) }
		want := func(what string, r ctResp, status int, code string) {
			t.Helper()
			if r.Status != status || code != "" && r.ErrCode() != code {
				t.Errorf("%s = %d %s, quero %d %s", what, r.Status, r.Raw, status, code)
			}
		}

		if owner()["hasOwner"] != false {
			t.Error("item novo não tem dono")
		}
		panel := w.c.call("POST", "/api/v1/auth/panel/login", "", map[string]any{"email": ana, "password": custPass})
		want("cliente no painel", panel, 403, "customer_account")
		if panel.Header.Get("Set-Cookie") != "" {
			t.Error("o painel não pode abrir sessão para cliente")
		}
		claim := func(tok, code string) ctResp {
			return w.c.call("POST", "/api/v1/my/items", tok, map[string]any{"productId": id, "secretCode": code})
		}
		want("código de outro item", claim(tokA, codes[1]), 422, "invalid_code")
		w.c.call("POST", "/api/v1/products/"+id+"/events", w.oper, ctEvent(uuid.NewString(), "SOLD"))
		r := claim(tokA, codes[0])
		want("assumir", r, 201, "")
		wantKeys(t, "item do cliente", r.Obj(t), "productId", "name", "sku", "status", "collection", "companyName", "photoUrl", "serialNumber", "editionSize",
			"since", "notice", "noticeAt", "transferExpiresAt")
		want("segundo dono", claim(tokB, codes[0]), 409, "item_owned")
		want("código novo de item com dono", w.c.call("POST", "/api/v1/item-codes", w.oper, map[string]any{"productIds": []string{id}}), 409, "item_owned")
		want("item alheio", w.c.call("GET", mine, tokB, nil), 404, "not_found")

		own := w.c.call("GET", "/api/v1/products/"+id+"/ownership", w.aud, nil)
		wantKeys(t, "posse para a empresa", own.Obj(t), "hasOwner", "since", "notice", "noticeAt")
		want("posse para outra empresa", w.c.call("GET", "/api/v1/products/"+id+"/ownership", secondCompany(t, w), nil), 404, "not_found")

		inv := w.c.call("POST", mine+"/transfer", tokA, nil)
		want("convite", inv, 201, "")
		code := inv.Obj(t)["code"].(string)
		want("aviso", w.c.call("PUT", mine+"/notice", tokA, map[string]any{"notice": "STOLEN"}), 204, "")
		if o := owner(); o["notice"] != "STOLEN" || o["noticeAt"] == nil {
			t.Errorf("aviso na página pública = %v", o)
		}
		want("convite derrubado pelo aviso", w.c.call("POST", "/api/v1/transfers/accept", tokB, map[string]any{"code": code}), 422, "invalid_code")
		want("transferir com aviso", w.c.call("POST", mine+"/transfer", tokA, nil), 409, "item_notice")
		want("retirar aviso", w.c.call("DELETE", mine+"/notice", tokA, nil), 204, "")

		code = w.c.call("POST", mine+"/transfer", tokA, nil).Obj(t)["code"].(string)
		want("prévia", w.c.call("POST", "/api/v1/transfers/preview", tokB, map[string]any{"code": code}), 200, "")
		want("receber o próprio", w.c.call("POST", "/api/v1/transfers/accept", tokA, map[string]any{"code": code}), 409, "own_transfer")
		want("aceitar", w.c.call("POST", "/api/v1/transfers/accept", tokB, map[string]any{"code": code}), 200, "")
		if l := w.c.call("GET", "/api/v1/my/items", tokA, nil).List(t); len(l) != 0 {
			t.Errorf("Ana ainda tem %d itens", len(l))
		}
		if l := w.c.call("GET", "/api/v1/my/items", tokB, nil).List(t); len(l) != 1 {
			t.Errorf("Bia tem %d itens, quero 1", len(l))
		}

		// A corrente de provas continua inteira, a situação é a da equipe, e nada identifica as pessoas.
		w.c.call("POST", "/api/v1/products/"+id+"/events", w.oper, ctEvent(uuid.NewString(), "RETURNED"))
		rep := public()
		var stages []string
		for _, ev := range rep["events"].([]any) {
			ev := ev.(map[string]any)
			stages = append(stages, ev["status"].(string))
			if ev["localMatches"] != true {
				t.Errorf("prova local não confere: %v", ev)
			}
		}
		if got := strings.Join(stages, ","); got != "RETURNED,TRANSFERRED,CLAIMED,SOLD,CREATED" || rep["seal"] != "PENDING" {
			t.Errorf("linha do tempo = %s, selo %v", got, rep["seal"])
		}
		if _, err := w.app.proofs.RetryPending(context.Background(), 50); err != nil {
			t.Fatal(err)
		}
		if s := public()["seal"]; s != "INTACT" {
			t.Errorf("selo depois do registro = %v", s)
		}
		for where, raw := range map[string][]byte{
			"página pública": w.c.call("GET", "/api/v1/public/verifications/"+id, "", nil).Raw,
			"painel":         w.c.call("GET", "/api/v1/products/"+id+"/ownership", w.admin, nil).Raw,
			"eventos":        w.c.call("GET", "/api/v1/products/"+id+"/events", w.admin, nil).Raw,
		} {
			for _, leak := range []string{ana, bia, "userId"} {
				if strings.Contains(string(raw), leak) {
					t.Errorf("%s expõe %q: %s", where, leak, raw)
				}
			}
		}

		// Excluir a conta: o item fica sem dono, o token cai e o e-mail some do banco.
		want("excluir com senha errada", w.c.call("POST", "/api/v1/account/delete", tokB, map[string]any{"password": "errada-errada"}), 422, "wrong_password")
		want("excluir", w.c.call("POST", "/api/v1/account/delete", tokB, map[string]any{"password": custPass}), 204, "")
		want("token de conta excluída", w.c.call("GET", "/api/v1/my/items", tokB, nil), 401, "unauthorized")
		if owner()["hasOwner"] != false {
			t.Error("o item deveria ter ficado sem dono")
		}
		for _, q := range []string{"SELECT COUNT(*) FROM users WHERE email = '" + bia + "'", "SELECT COUNT(*) FROM email_codes WHERE email = '" + bia + "'"} {
			var n int
			if err := e.DB.QueryRow(q).Scan(&n); err != nil || n != 0 {
				t.Errorf("%s = %d, %v", q, n, err)
			}
		}
		if code := reissue(t, w, id)[0]; claim(tokA, code).Status != 201 {
			t.Error("com código novo, o item deveria aceitar outro dono")
		}
		want("devolver", w.c.call("POST", mine+"/release", tokA, nil), 204, "")
	})
}

func TestCorrentePartidaRecusaDonoNovo(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w, box := newPosseWorld(t, e)
		ids, codes := coded(t, w, 1)
		tok := customer(t, w, box, "ana@cliente.example")
		e.Exec(t, "DELETE FROM proofs WHERE event_id IN (SELECT id FROM events WHERE product_id = ?)", ids[0])
		r := w.c.call("POST", "/api/v1/my/items", tok, map[string]any{"productId": ids[0], "secretCode": codes[0]})
		if r.Status != 409 || r.ErrCode() != "proof_chain_broken" {
			t.Fatalf("assumir = %d %s", r.Status, r.Raw)
		}
		if l := w.c.call("GET", "/api/v1/my/items", tok, nil).List(t); len(l) != 0 {
			t.Error("a recusa não pode deixar dono gravado")
		}
	})
}

// Duas pessoas com o mesmo código ao mesmo tempo: uma assume, e a linha do tempo tem uma só posse.
func TestDisputaPeloMesmoItem(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w, box := newPosseWorld(t, e)
		ids, codes := coded(t, w, 4)
		toks := make([]string, 4)
		for i := range toks {
			toks[i] = customer(t, w, box, fmt.Sprintf("c%d@cliente.example", i))
		}
		for n, id := range ids {
			got := parallel(len(toks), func(i int) int {
				return w.c.call("POST", "/api/v1/my/items", toks[i], map[string]any{"productId": id, "secretCode": codes[n]}).Status
			})
			if got[201] != 1 || got[409] != len(toks)-1 {
				t.Errorf("respostas = %v, quero um 201 e o resto 409", got)
			}
			if c := count(t, e, "SELECT COUNT(*) FROM events WHERE status = 'CLAIMED' AND product_id = '"+id+"'"); c != 1 {
				t.Errorf("%d registros de posse", c)
			}
		}
	})
}

// O dono exclui a conta enquanto outra pessoa aceita o convite: nada trava, nada dá erro interno, e a linha do tempo diz
// "transferido" só se o item ficou mesmo com a outra pessoa.
func TestExcluirContaDuranteATransferencia(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w, box := newPosseWorld(t, e)
		ids, codes := coded(t, w, 6)
		tokB := customer(t, w, box, "bia@cliente.example")
		for n, id := range ids {
			tokA := customer(t, w, box, fmt.Sprintf("dono%d@cliente.example", n))
			w.c.call("POST", "/api/v1/my/items", tokA, map[string]any{"productId": id, "secretCode": codes[n]})
			code := w.c.call("POST", "/api/v1/my/items/"+id+"/transfer", tokA, nil).Obj(t)["code"].(string)
			status := make([]int, 2)
			parallel(2, func(i int) int {
				if i == 0 {
					status[0] = w.c.call("POST", "/api/v1/account/delete", tokA, map[string]any{"password": custPass}).Status
				} else {
					status[1] = w.c.call("POST", "/api/v1/transfers/accept", tokB, map[string]any{"code": code}).Status
				}
				return status[i]
			})
			owners := count(t, e, "SELECT COUNT(*) FROM item_owners WHERE product_id = '"+id+"'")
			moved := count(t, e, "SELECT COUNT(*) FROM events WHERE status = 'TRANSFERRED' AND product_id = '"+id+"'")
			ok := status[0] == 204 && (status[1] == 200 && owners == 1 && moved == 1 || status[1] == 422 && owners == 0 && moved == 0)
			if !ok {
				t.Errorf("respostas %v, donos %d, transferências %d", status, owners, moved)
			}
		}
	})
}

func parallel(n int, fn func(i int) int) map[int]int {
	var (
		wg  sync.WaitGroup
		mu  sync.Mutex
		out = map[int]int{}
	)
	for i := range n {
		wg.Go(func() {
			s := fn(i)
			mu.Lock()
			out[s]++
			mu.Unlock()
		})
	}
	wg.Wait()
	return out
}

func count(t *testing.T, e dbtest.Env, q string) (n int) {
	t.Helper()
	if err := e.DB.QueryRow(q).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Contra os bancos reais: a busca por e-mail distingue acentos, e a conta de um não responde pelo endereço do outro.
func TestContasComEmailParecido(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w, box := newPosseWorld(t, e)
		customer(t, w, box, "ana@cliente.example")
		const parecido = "ána@cliente.example"
		if r := w.c.call("POST", "/api/v1/auth/password-reset", "", map[string]any{"email": parecido}); r.Status != 204 || box.code(parecido) != "" {
			t.Errorf("troca de senha = %d, código=%q", r.Status, box.code(parecido))
		}
		customer(t, w, box, parecido)
	})
}

// Um código que ficou para trás (emitido pela versão anterior num rollback) não vale depois que o dono devolve o item.
func TestDevolverApagaOCodigo(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w, box := newPosseWorld(t, e)
		ids, codes := coded(t, w, 2)
		tok := customer(t, w, box, "ana@cliente.example")
		for i, id := range ids {
			if r := w.c.call("POST", "/api/v1/my/items", tok, map[string]any{"productId": id, "secretCode": codes[i]}); r.Status != 201 {
				t.Fatalf("assumir = %d %s", r.Status, r.Raw)
			}
			if _, err := e.DB.Exec("INSERT INTO item_codes (product_id, code_hash, issued_at) SELECT '" + id + "', 'velho', since FROM item_owners WHERE product_id = '" + id + "'"); err != nil {
				t.Fatal(err)
			}
		}
		w.c.call("POST", "/api/v1/my/items/"+ids[0]+"/release", tok, nil)
		w.c.call("POST", "/api/v1/account/delete", tok, map[string]any{"password": custPass})
		if n := count(t, e, "SELECT COUNT(*) FROM item_codes") + count(t, e, "SELECT COUNT(*) FROM item_owners"); n != 0 {
			t.Errorf("sobraram %d códigos ou posses", n)
		}
	})
}

// Uma origem não gasta todos os envios de outra pessoa; pedido recusado pelo intervalo não conta.
func TestLimiteDeEmailsDeCodigo(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w, _ := newPosseWorld(t, e)
		srv := httptest.NewServer(w.app.routes(routeOpts{RateLimit: true}))
		defer srv.Close()
		send := func(email string) int {
			r, err := http.Post(srv.URL+"/api/v1/auth/signup", "application/json", strings.NewReader(`{"email":"`+email+`"}`))
			if err != nil {
				t.Fatal(err)
			}
			_ = r.Body.Close()
			return r.StatusCode
		}
		for i := range codeSendsPerPair {
			if got := send("ana@cliente.example"); got != 204 {
				t.Fatalf("envio %d = %d", i+1, got)
			}
			if _, err := e.DB.Exec("DELETE FROM email_codes"); err != nil { // como se o intervalo tivesse passado
				t.Fatal(err)
			}
		}
		if got := send("ANA@cliente.example"); got != 429 {
			t.Errorf("acima do limite da origem = %d", got)
		}
		if got := send("bia@cliente.example"); got != 204 {
			t.Errorf("outro e-mail = %d", got)
		}
	})
}

// Pedidos ao mesmo tempo não passam do limite de tentativas de senha.
func TestSenhaErradaEmParalelo(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w, box := newPosseWorld(t, e)
		tok := customer(t, w, box, "ana@cliente.example")
		srv := httptest.NewServer(w.app.routes(routeOpts{RateLimit: true}))
		defer srv.Close()
		got := parallel(30, func(int) int {
			req, _ := http.NewRequest("POST", srv.URL+"/api/v1/account/delete", strings.NewReader(`{"password":"errada-errada"}`))
			req.Header.Set("Authorization", "Bearer "+tok)
			req.Header.Set("Content-Type", "application/json")
			r, err := http.DefaultClient.Do(req)
			if err != nil {
				return 0
			}
			_ = r.Body.Close()
			return r.StatusCode
		})
		if got[422] > loginFailuresPerEmail || got[429] < 30-loginFailuresPerEmail {
			t.Errorf("respostas = %v", got)
		}
	})
}

// Fila de envio cheia responde 503 e desfaz o pedido: a pessoa tenta de novo sem esperar o intervalo.
func TestFilaCheiaNaoGastaOEnvio(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w, box := newPosseWorld(t, e)
		box.full = true
		if r := w.c.call("POST", "/api/v1/auth/signup", "", map[string]any{"email": "ana@cliente.example"}); r.Status != 503 {
			t.Fatalf("com a fila cheia = %d", r.Status)
		}
		box.full = false
		customer(t, w, box, "ana@cliente.example")
	})
}
