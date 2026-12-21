package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
	"github.com/salessflavioo1/tracknode/backend/internal/proof"
)

type client struct {
	t   *testing.T
	srv *httptest.Server
}

// do envia a requisição e devolve status e o JSON (objeto ou lista) decodificado.
func (c client) do(method, path, token string, body any) (int, any) {
	c.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.srv.URL+path, rd)
	if err != nil {
		c.t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	var out any
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			c.t.Fatalf("resposta não é JSON (%d): %s", res.StatusCode, raw)
		}
	}
	return res.StatusCode, out
}

func obj(t *testing.T, v any) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("esperava objeto JSON, veio %T: %v", v, v)
	}
	return m
}

func (c client) expect(want int, method, path, token string, body any) map[string]any {
	c.t.Helper()
	status, out := c.do(method, path, token, body)
	if status != want {
		c.t.Fatalf("%s %s = %d, quero %d: %v", method, path, status, want, out)
	}
	if m, ok := out.(map[string]any); ok {
		return m
	}
	return nil
}

func (c client) login(email, pass string) map[string]any {
	c.t.Helper()
	return c.expect(http.StatusOK, "POST", "/api/v1/auth/login", "", map[string]any{"email": email, "password": pass})
}

func TestAPIPontaAPonta(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		chain := &memChain{set: map[proof.Hash]bool{}}
		a := newTestApp(t, e, chain)
		a.verify.WithCacheTTL(0)
		if ok, err := a.bootstrapAdmin(ctx, "admin@tracknode.example", "senha-do-admin-1234"); !ok || err != nil {
			t.Fatalf("bootstrap: ok=%v err=%v", ok, err)
		}
		srv := httptest.NewServer(a.routes(routeOpts{}))
		defer srv.Close()
		c := client{t, srv}

		t.Run("sem token, tudo protegido responde 401", func(t *testing.T) {
			for _, r := range [][2]string{{"GET", "/api/v1/products"}, {"POST", "/api/v1/products"}, {"GET", "/api/v1/users"}, {"GET", "/api/v1/auth/me"}} {
				if status, _ := c.do(r[0], r[1], "", nil); status != http.StatusUnauthorized {
					t.Fatalf("%s %s = %d, quero 401", r[0], r[1], status)
				}
			}
			if status, _ := c.do("GET", "/api/v1/products", "token-qualquer", nil); status != http.StatusUnauthorized {
				t.Fatalf("token lixo = %d, quero 401", status)
			}
		})

		admin := c.login("admin@tracknode.example", "senha-do-admin-1234")
		adminTok := admin["accessToken"].(string)

		t.Run("login recusa credencial errada sem dizer qual", func(t *testing.T) {
			for _, cred := range [][2]string{{"admin@tracknode.example", "errada-errada-12"}, {"naoexiste@x.example", "senha-do-admin-1234"}} {
				m := c.expect(http.StatusUnauthorized, "POST", "/api/v1/auth/login", "", map[string]any{"email": cred[0], "password": cred[1]})
				if obj(t, m["error"])["code"] != "invalid_credentials" {
					t.Fatalf("m=%v", m)
				}
			}
		})

		c.expect(http.StatusCreated, "POST", "/api/v1/users", adminTok, map[string]any{"email": "operador@tracknode.example", "password": "senha-operador-123", "role": "OPERATOR"})
		c.expect(http.StatusCreated, "POST", "/api/v1/users", adminTok, map[string]any{"email": "auditor@tracknode.example", "password": "senha-auditor-1234", "role": "AUDITOR"})
		opTok := c.login("operador@tracknode.example", "senha-operador-123")["accessToken"].(string)
		auTok := c.login("auditor@tracknode.example", "senha-auditor-1234")["accessToken"].(string)

		t.Run("perfis: só ADMIN gerencia usuários, AUDITOR só lê", func(t *testing.T) {
			c.expect(http.StatusForbidden, "GET", "/api/v1/users", opTok, nil)
			c.expect(http.StatusForbidden, "POST", "/api/v1/products", auTok, map[string]any{"name": "x", "sku": "1"})
			c.expect(http.StatusOK, "GET", "/api/v1/products", auTok, nil)
			me := c.expect(http.StatusOK, "GET", "/api/v1/auth/me", auTok, nil)
			if me["role"] != "AUDITOR" || me["email"] != "auditor@tracknode.example" {
				t.Fatalf("me=%v", me)
			}
			if _, leaked := me["passwordHash"]; leaked {
				t.Fatal("o hash da senha não pode sair na API")
			}
		})
		t.Run("admin não desativa a si mesmo", func(t *testing.T) {
			c.expect(http.StatusUnprocessableEntity, "PATCH", "/api/v1/users/"+admin["user"].(map[string]any)["id"].(string), adminTok, map[string]any{"active": false})
		})

		prod := c.expect(http.StatusCreated, "POST", "/api/v1/products", opTok, map[string]any{"name": "Café especial 250 g", "sku": "7891000100011", "lotCode": "L1", "origin": "Patrocínio, MG"})
		pid := prod["id"].(string)
		t.Run("produto: criação, conflito, validação e busca", func(t *testing.T) {
			if prod["currentStatus"] != "CREATED" || prod["description"] != nil {
				t.Fatalf("prod=%v", prod)
			}
			c.expect(http.StatusConflict, "POST", "/api/v1/products", opTok, map[string]any{"name": "outro", "sku": "7891000100011"})
			c.expect(http.StatusUnprocessableEntity, "POST", "/api/v1/products", opTok, map[string]any{"name": "", "sku": "9"})
			c.expect(http.StatusBadRequest, "POST", "/api/v1/products", opTok, map[string]any{"nome": "campo desconhecido"})
			c.expect(http.StatusNotFound, "GET", "/api/v1/products/nao-existe", opTok, nil)
			if got := c.expect(http.StatusOK, "GET", "/api/v1/lookup/sku/7891000100011", opTok, nil); got["id"] != pid {
				t.Fatalf("by-sku=%v", got)
			}
		})

		evBody := func(clientID, status string) map[string]any {
			return map[string]any{"status": status, "location": "CD São Luís", "description": "Conferido <ok> & liberado", "latitude": -2.5307, "longitude": -44.3068,
				"accuracyMeters": 12.6, "clientEventId": clientID, "recordedAt": "2026-12-05T11:32:10.123456-03:00"}
		}
		const cid = "c1000000-0000-4000-a000-000000000001"
		var eventID string
		t.Run("evento: cria, é idempotente e move o produto", func(t *testing.T) {
			ev := c.expect(http.StatusCreated, "POST", "/api/v1/products/"+pid+"/events", opTok, evBody(cid, "ARRIVED_AT_HUB"))
			eventID = ev["id"].(string)
			if ev["stage"] != "RECEIPT" || ev["latitude"].(float64) != -2.5307 || ev["accuracyMeters"].(float64) != 12.6 {
				t.Fatalf("ev=%v", ev)
			}
			if !strings.HasSuffix(ev["recordedAt"].(string), "Z") || len(ev["transactionHash"].(string)) != 64 || ev["onChainTxHash"] != nil {
				t.Fatalf("recordedAt/prova: %v", ev)
			}
			again := c.expect(http.StatusCreated, "POST", "/api/v1/products/"+pid+"/events", opTok, evBody(cid, "ARRIVED_AT_HUB"))
			if again["id"] != eventID {
				t.Fatalf("repetir o clientEventId deveria devolver o mesmo evento: %v", again)
			}
			if p := c.expect(http.StatusOK, "GET", "/api/v1/products/"+pid, opTok, nil); p["currentStatus"] != "IN_TRANSIT" {
				t.Fatalf("produto = %v", p)
			}
			status, list := c.do("GET", "/api/v1/products/"+pid+"/events", opTok, nil)
			if status != 200 || len(list.([]any)) != 1 {
				t.Fatalf("lista=%v", list)
			}
		})
		t.Run("evento: permissões e validações", func(t *testing.T) {
			c.expect(http.StatusForbidden, "POST", "/api/v1/products/"+pid+"/events", auTok, evBody("c2000000-0000-4000-a000-000000000002", "STORED"))
			c.expect(http.StatusUnprocessableEntity, "POST", "/api/v1/products/"+pid+"/events", opTok, evBody("c3000000-0000-4000-a000-000000000003", "TELETRANSPORTADO"))
			c.expect(http.StatusUnprocessableEntity, "POST", "/api/v1/products/"+pid+"/events", opTok, evBody("não-é-uuid", "STORED"))
			bad := evBody("c4000000-0000-4000-a000-000000000004", "STORED")
			bad["recordedAt"] = "ontem"
			c.expect(http.StatusUnprocessableEntity, "POST", "/api/v1/products/"+pid+"/events", opTok, bad)
			c.expect(http.StatusNotFound, "POST", "/api/v1/products/00000000-0000-4000-a000-000000000000/events", opTok, evBody("c5000000-0000-4000-a000-000000000005", "STORED"))
		})

		pub := "/api/v1/public/verifications/" + pid
		t.Run("verificação pública: pendente, íntegro e adulterado (sem token)", func(t *testing.T) {
			r := c.expect(http.StatusOK, "GET", pub, "", nil)
			if r["seal"] != "PENDING" {
				t.Fatalf("antes do reenvio: %v", r["seal"])
			}
			if _, leaked := r["users"]; leaked || strings.Contains(strings.ToLower(toStr(r)), "email") {
				t.Fatal("a rota pública não pode expor dados de usuários")
			}
			if n, err := a.proofs.RetryPending(ctx, 10); err != nil || n != 1 {
				t.Fatalf("n=%d err=%v", n, err)
			}
			r = c.expect(http.StatusOK, "GET", pub, "", nil)
			evs := r["events"].([]any)
			if r["seal"] != "INTACT" || evs[0].(map[string]any)["onChainChecked"] != true || evs[0].(map[string]any)["onChainTxHash"] == nil {
				t.Fatalf("depois do reenvio: %v", r)
			}
			e.Exec(t, `UPDATE events SET description = ? WHERE id = ?`, "editado direto no banco", eventID)
			r = c.expect(http.StatusOK, "GET", pub, "", nil)
			if r["seal"] != "TAMPERED" || r["events"].([]any)[0].(map[string]any)["localMatches"] != false {
				t.Fatalf("depois da adulteração: %v", r)
			}
		})
		t.Run("status da blockchain exige login e reflete o banco e a rede", func(t *testing.T) {
			if status, _ := c.do("GET", "/api/v1/blockchain/status", "", nil); status != http.StatusUnauthorized {
				t.Fatalf("sem token = %d, quero 401", status)
			}
			st := c.expect(http.StatusOK, "GET", "/api/v1/blockchain/status", auTok, nil) // o auditor também lê
			if st["enabled"] != true || st["reachable"] != true || st["contractVerified"] != true || st["currentBlock"].(float64) != 42 {
				t.Fatalf("rede no ar: %v", st)
			}
			if st["totalProofs"].(float64) != 1 || st["registeredProofs"].(float64) != 1 || st["pendingProofs"].(float64) != 0 {
				t.Fatalf("contagens: %v", st)
			}
			chain.down = true
			defer func() { chain.down = false }()
			st = c.expect(http.StatusOK, "GET", "/api/v1/blockchain/status", opTok, nil)
			if st["reachable"] != false || st["currentBlock"] != nil || st["totalProofs"].(float64) != 1 {
				t.Fatalf("rede fora do ar deve continuar respondendo com o que o banco sabe: %v", st)
			}
		})
		t.Run("verificação pública: id desconhecido ou lixo dá 404", func(t *testing.T) {
			c.expect(http.StatusNotFound, "GET", "/api/v1/public/verifications/00000000-0000-4000-a000-000000000000", "", nil)
			c.expect(http.StatusNotFound, "GET", "/api/v1/public/verifications/'%20OR%201=1--", "", nil)
		})

		t.Run("sessão: refresh rotaciona, reuso derruba a família, logout encerra", func(t *testing.T) {
			s1 := c.login("operador@tracknode.example", "senha-operador-123")
			r1 := s1["refreshToken"].(string)
			s2 := c.expect(http.StatusOK, "POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": r1})
			r2 := s2["refreshToken"].(string)
			if r2 == r1 {
				t.Fatal("o refresh deveria rotacionar")
			}
			c.expect(http.StatusUnauthorized, "POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": r1})
			c.expect(http.StatusUnauthorized, "POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": r2})

			s3 := c.login("operador@tracknode.example", "senha-operador-123")
			c.expect(http.StatusNoContent, "POST", "/api/v1/auth/logout", "", map[string]any{"refreshToken": s3["refreshToken"]})
			c.expect(http.StatusUnauthorized, "POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": s3["refreshToken"]})
		})
		t.Run("desativar usuário bloqueia o próximo refresh", func(t *testing.T) {
			s := c.login("auditor@tracknode.example", "senha-auditor-1234")
			users := c.listUsers(adminTok)
			c.expect(http.StatusOK, "PATCH", "/api/v1/users/"+users["auditor@tracknode.example"], adminTok, map[string]any{"active": false})
			c.expect(http.StatusUnauthorized, "POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": s["refreshToken"]})
			c.expect(http.StatusUnauthorized, "POST", "/api/v1/auth/login", "", map[string]any{"email": "auditor@tracknode.example", "password": "senha-auditor-1234"})
		})
	})
}

func (c client) listUsers(token string) map[string]string {
	c.t.Helper()
	status, out := c.do("GET", "/api/v1/users", token, nil)
	if status != 200 {
		c.t.Fatalf("GET /users = %d", status)
	}
	ids := map[string]string{}
	for _, u := range out.([]any) {
		m := u.(map[string]any)
		ids[m["email"].(string)] = m["id"].(string)
	}
	return ids
}

func toStr(v any) string { b, _ := json.Marshal(v); return string(b) }

// decisão perfil-conferido-no-banco: um OPERATOR rebaixado a AUDITOR ou desativado não grava produto nem evento com o token
// antigo; ler continua valendo enquanto o token durar.
func TestOperadorRebaixadoOuDesativadoNaoGravaComTokenAntigo(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		a := newTestApp(t, e, &memChain{set: map[proof.Hash]bool{}})
		if ok, err := a.bootstrapAdmin(ctx, "admin@tracknode.example", "senha-do-admin-1234"); !ok || err != nil {
			t.Fatalf("bootstrap: ok=%v err=%v", ok, err)
		}
		srv := httptest.NewServer(a.routes(routeOpts{}))
		defer srv.Close()
		c := client{t, srv}
		root := c.login("admin@tracknode.example", "senha-do-admin-1234")["accessToken"].(string)
		pid := c.expect(http.StatusCreated, "POST", "/api/v1/products", root, map[string]any{"name": "Café 250 g", "sku": "7891000100011"})["id"].(string)
		evento := func(cid string) map[string]any {
			return map[string]any{"status": "STORED", "clientEventId": cid, "recordedAt": "2026-12-05T11:32:10.123456Z"}
		}

		casos := []struct {
			nome, email string
			patch       map[string]any
			quero       int
		}{
			{"rebaixado a auditor", "rebaixado@tracknode.example", map[string]any{"role": "AUDITOR"}, http.StatusForbidden},
			{"desativado", "desativado@tracknode.example", map[string]any{"active": false}, http.StatusUnauthorized},
		}
		for i, cs := range casos {
			t.Run(cs.nome, func(t *testing.T) {
				u := c.expect(http.StatusCreated, "POST", "/api/v1/users", root, map[string]any{"email": cs.email, "password": "senha-do-admin-1234", "role": "OPERATOR"})
				tok := c.login(cs.email, "senha-do-admin-1234")["accessToken"].(string)
				c.expect(http.StatusOK, "PATCH", "/api/v1/users/"+u["id"].(string), root, cs.patch)
				c.expect(cs.quero, "POST", "/api/v1/products", tok, map[string]any{"name": "Falso", "sku": "789100010002" + string(rune('0'+i))})
				c.expect(cs.quero, "POST", "/api/v1/products/"+pid+"/events", tok, evento("c2000000-0000-4000-a000-00000000000"+string(rune('1'+i))))
			})
		}
		_, lista := c.do("GET", "/api/v1/products/"+pid+"/events", root, nil)
		if n := len(lista.([]any)); n != 0 { // o cadastro do produto não grava evento
			t.Fatalf("eventos gravados com token antigo: %d eventos, quero 0", n)
		}
	})
}

// N1: o access token guarda o perfil por até 15 min. Um ADMIN desativado ou rebaixado nesse
// intervalo não pode, com o token antigo, reativar ou promover a si mesmo nem criar outro ADMIN.
func TestAdminDesativadoOuRebaixadoNaoUsaTokenAntigo(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		a := newTestApp(t, e, &memChain{set: map[proof.Hash]bool{}})
		if ok, err := a.bootstrapAdmin(ctx, "admin@tracknode.example", "senha-do-admin-1234"); !ok || err != nil {
			t.Fatalf("bootstrap: ok=%v err=%v", ok, err)
		}
		srv := httptest.NewServer(a.routes(routeOpts{}))
		defer srv.Close()
		c := client{t, srv}
		root := c.login("admin@tracknode.example", "senha-do-admin-1234")["accessToken"].(string)

		novoAdmin := func(email string) (id, tok string) {
			u := c.expect(http.StatusCreated, "POST", "/api/v1/users", root, map[string]any{"email": email, "password": "senha-do-admin-1234", "role": "ADMIN"})
			return u["id"].(string), c.login(email, "senha-do-admin-1234")["accessToken"].(string)
		}

		t.Run("desativado", func(t *testing.T) {
			id, tok := novoAdmin("desativado@tracknode.example")
			c.expect(http.StatusOK, "PATCH", "/api/v1/users/"+id, root, map[string]any{"active": false})
			c.expect(http.StatusUnauthorized, "PATCH", "/api/v1/users/"+id, tok, map[string]any{"active": true})
			c.expect(http.StatusUnauthorized, "POST", "/api/v1/users", tok, map[string]any{"email": "cumplice1@tracknode.example", "password": "senha-do-admin-1234", "role": "ADMIN"})
		})
		t.Run("rebaixado", func(t *testing.T) {
			id, tok := novoAdmin("rebaixado@tracknode.example")
			c.expect(http.StatusOK, "PATCH", "/api/v1/users/"+id, root, map[string]any{"role": "OPERATOR"})
			c.expect(http.StatusForbidden, "PATCH", "/api/v1/users/"+id, tok, map[string]any{"role": "ADMIN"})
			c.expect(http.StatusForbidden, "POST", "/api/v1/users", tok, map[string]any{"email": "cumplice2@tracknode.example", "password": "senha-do-admin-1234", "role": "ADMIN"})
			c.expect(http.StatusForbidden, "GET", "/api/v1/users", tok, nil)
		})

		_, lista := c.do("GET", "/api/v1/users", root, nil)
		for _, v := range lista.([]any) {
			u := obj(t, v)
			if strings.HasPrefix(u["email"].(string), "cumplice") {
				t.Fatalf("usuário criado com token antigo: %v", u)
			}
			if u["email"] == "desativado@tracknode.example" && u["active"] != false || u["email"] == "rebaixado@tracknode.example" && u["role"] != "OPERATOR" {
				t.Fatalf("estado mudou com token antigo: %v", u)
			}
		}
	})
}
