package main

// Testes de CONTRATO da API: conferem, rota por rota, o que o docs/api.md promete (acesso por perfil,
// formato de erro, códigos, timestamps, forma das respostas, idempotência e limites de abuso).
// Complementam http_e2e_test.go (fluxo de ouro) sem repeti-lo: aqui o foco é "o backend entrega o que a
// documentação diz", em cada um dos SGBDs. Mudou o docs/api.md? Mude o teste na mesma alteração.

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	pdb "github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
	"github.com/salessflavioo1/tracknode/backend/internal/proof"
)

// ---------------------------------------------------------------------------------------------------------------
// Infra do teste de contrato

var (
	// "2026-12-05T14:32:10.123456Z": UTC, SEMPRE com 6 casas (mesmo quando os microssegundos são zero).
	reTimestamp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{6}Z$`)
	reHex64     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	// campos de data da API (docs/api.md, "Timestamps em UTC com microssegundos")
	timestampKeys = map[string]bool{
		"createdAt": true, "updatedAt": true, "accessExpiresAt": true, "refreshExpiresAt": true,
		"recordedAt": true, "checkedAt": true, "timestamp": true,
		"since": true, "noticeAt": true, "transferExpiresAt": true, "expiresAt": true,
	}
)

type ctResp struct {
	Status int
	Header http.Header
	Raw    []byte
	JSON   any // objeto, lista ou nil (corpo vazio)
}

func (r ctResp) Obj(t *testing.T) map[string]any {
	t.Helper()
	m, ok := r.JSON.(map[string]any)
	if !ok {
		t.Fatalf("esperava objeto JSON (status %d), veio %T: %s", r.Status, r.JSON, r.Raw)
	}
	return m
}

func (r ctResp) List(t *testing.T) []any {
	t.Helper()
	l, ok := r.JSON.([]any)
	if !ok {
		t.Fatalf("esperava lista JSON (status %d), veio %T: %s", r.Status, r.JSON, r.Raw)
	}
	return l
}

// ErrCode devolve error.code ("" se o corpo não for o envelope de erro).
func (r ctResp) ErrCode() string {
	m, _ := r.JSON.(map[string]any)
	e, _ := m["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

type ctClient struct {
	t    *testing.T
	base string
	// semEnvelope: caminhos que podem responder erro fora do formato JSON (ver o teste dedicado).
	semEnvelope map[string]bool
}

// call envia a requisição e já confere, em TODA resposta, as regras que valem para a API inteira:
// erro no envelope documentado e timestamps no formato documentado.
func (c ctClient) call(method, path, token string, body any, hdr ...string) ctResp {
	c.t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string: // corpo cru (JSON malformado etc.)
		rd = strings.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			c.t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, c.base+path, rd)
	if err != nil {
		c.t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	cl := &http.Client{Timeout: 15 * time.Second}
	res, err := cl.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := ctResp{Status: res.StatusCode, Header: res.Header, Raw: raw}
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &out.JSON); err != nil {
			if !(res.StatusCode >= 400 && c.semEnvelope[path]) {
				c.t.Fatalf("%s %s = %d: corpo não é JSON: %q", method, path, res.StatusCode, raw)
			}
			return out
		}
		if ct := res.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			c.t.Errorf("%s %s = %d: Content-Type %q, quero application/json", method, path, res.StatusCode, ct)
		}
	}
	if res.StatusCode >= 400 {
		c.checkEnvelope(method, path, out)
	}
	c.checkTimestamps(method+" "+path, out.JSON)
	return out
}

// checkEnvelope: erros são {"error":{"code":"...","message":"..."}} e nada mais.
func (c ctClient) checkEnvelope(method, path string, r ctResp) {
	c.t.Helper()
	m, ok := r.JSON.(map[string]any)
	if !ok || len(m) != 1 {
		c.t.Errorf("%s %s = %d: erro fora do envelope {\"error\":{...}}: %s", method, path, r.Status, r.Raw)
		return
	}
	e, ok := m["error"].(map[string]any)
	if !ok || len(e) != 2 {
		c.t.Errorf("%s %s = %d: error deve ter só code e message: %s", method, path, r.Status, r.Raw)
		return
	}
	for _, k := range []string{"code", "message"} {
		if s, _ := e[k].(string); s == "" {
			c.t.Errorf("%s %s = %d: error.%s vazio: %s", method, path, r.Status, k, r.Raw)
		}
	}
}

func (c ctClient) checkTimestamps(where string, v any) {
	c.t.Helper()
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			if s, ok := val.(string); ok && timestampKeys[k] && !reTimestamp.MatchString(s) {
				c.t.Errorf("%s: %s = %q fora do formato UTC com microssegundos (2006-01-02T15:04:05.000000Z)", where, k, s)
			}
			c.checkTimestamps(where, val)
		}
	case []any:
		for _, it := range x {
			c.checkTimestamps(where, it)
		}
	}
}

func keysOf(m map[string]any) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// wantKeys exige exatamente estas chaves (nem a mais, nem a menos). Chave opcional ausente é violação:
// campo opcional vem como null, não some (o app Android e o front dependem disso).
func wantKeys(t *testing.T, what string, m map[string]any, want ...string) {
	t.Helper()
	sort.Strings(want)
	if got := keysOf(m); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("%s: chaves = %v, quero %v", what, got, want)
	}
}

// ctWorld é o cenário comum: app real nos 4 SGBDs, rotas reais, sem rate limit.
type ctWorld struct {
	c                      ctClient
	app                    *app
	chain                  *memChain
	env                    dbtest.Env
	admin, oper, aud       string // access tokens
	platform               string // access token da conta da plataforma
	adminID                string
	pid, pid2              string // produtos criados
	lot                    string
	operPass, audPass, adm string
}

func newCTWorld(t *testing.T, e dbtest.Env) *ctWorld {
	t.Helper()
	ctx := context.Background()
	chain := &memChain{set: map[proof.Hash]bool{}}
	a := newTestApp(t, e, chain)
	a.verify.WithCacheTTL(0)
	w := &ctWorld{app: a, chain: chain, env: e, adm: "senha-do-admin-1234", operPass: "senha-operador-123", audPass: "senha-auditor-1234", lot: "L-CT-1"}
	if ok, err := a.bootstrapAdmin(ctx, "admin@tracknode.example", w.adm); !ok || err != nil {
		t.Fatalf("bootstrap: ok=%v err=%v", ok, err)
	}
	srv := httptest.NewServer(a.routes(routeOpts{}))
	t.Cleanup(srv.Close)
	w.c = ctClient{t: t, base: srv.URL, semEnvelope: map[string]bool{}}

	s := w.c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "admin@tracknode.example", "password": w.adm}).Obj(t)
	w.admin = s["accessToken"].(string)
	w.adminID = s["user"].(map[string]any)["id"].(string)
	w.c.call("POST", "/api/v1/users", w.admin, map[string]any{"email": "operador@tracknode.example", "password": w.operPass, "role": "OPERATOR"})
	w.c.call("POST", "/api/v1/users", w.admin, map[string]any{"email": "auditor@tracknode.example", "password": w.audPass, "role": "AUDITOR"})
	w.oper = w.c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "operador@tracknode.example", "password": w.operPass}).Obj(t)["accessToken"].(string)
	w.aud = w.c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "auditor@tracknode.example", "password": w.audPass}).Obj(t)["accessToken"].(string)

	if ok, err := a.bootstrapPlatform(ctx, "plataforma@tracknode.example", "senha-da-plataforma-1"); !ok || err != nil {
		t.Fatalf("plataforma: ok=%v err=%v", ok, err)
	}
	w.platform = w.c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "plataforma@tracknode.example", "password": "senha-da-plataforma-1"}).Obj(t)["accessToken"].(string)

	w.pid = w.c.call("POST", "/api/v1/products", w.oper, map[string]any{"name": "Café especial 250 g", "sku": "7891000100011", "lotCode": w.lot, "origin": "Patrocínio, MG"}).Obj(t)["id"].(string)
	w.pid2 = w.c.call("POST", "/api/v1/products", w.oper, map[string]any{"name": "Chá mate 100 g", "sku": "7891000100028", "lotCode": "L-CT-2"}).Obj(t)["id"].(string)
	return w
}

func ctEvent(clientID, status string) map[string]any {
	return map[string]any{"status": status, "location": "CD São Luís", "description": "Conferido", "latitude": -2.5307, "longitude": -44.3068,
		"accuracyMeters": 12.5, "clientEventId": clientID, "recordedAt": "2026-12-05T11:32:10.123456-03:00"}
}

// ---------------------------------------------------------------------------------------------------------------
// 1. Quem pode chamar o quê (tabela do api.md, coluna "Acesso")

func TestContratoAcessoPorPerfil(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w, box := newPosseWorld(t, e)
		cust := customer(t, w, box, "cliente@cliente.example")
		w.c.semEnvelope["/.well-known/assetlinks.json"] = true // ver TestContratoRotaInexistenteUsaEnvelope

		const (
			public   = "público"
			any_     = "qualquer perfil"
			write    = "ADMIN, OPERATOR"
			admin    = "ADMIN"
			platform = "PLATFORM"
			buyer    = "CUSTOMER"
		)
		noProduct := "00000000-0000-4000-a000-000000000000"
		cases := []struct {
			who          string
			method, path string
			body         any
		}{
			{public, "POST", "/api/v1/auth/login", map[string]any{"email": "x@y.example", "password": "qualquer-senha-12"}},
			{public, "POST", "/api/v1/auth/refresh", map[string]any{"refreshToken": "lixo"}},
			{public, "POST", "/api/v1/auth/logout", map[string]any{"refreshToken": "lixo"}},
			{public, "POST", "/api/v1/auth/panel/refresh", nil},
			{public, "POST", "/api/v1/auth/panel/logout", nil},
			{any_, "GET", "/api/v1/auth/me", nil},
			{admin, "GET", "/api/v1/users", nil},
			{admin, "POST", "/api/v1/users", map[string]any{}},
			{admin, "PATCH", "/api/v1/users/" + noProduct, map[string]any{}},
			{any_, "GET", "/api/v1/products", nil},
			{any_, "GET", "/api/v1/products/" + w.pid, nil},
			{any_, "GET", "/api/v1/lookup/sku/7891000100011", nil},
			{write, "POST", "/api/v1/products", map[string]any{"name": "", "sku": ""}},
			{any_, "GET", "/api/v1/products/" + w.pid + "/events", nil},
			{write, "POST", "/api/v1/products/" + noProduct + "/events", ctEvent(uuid.NewString(), "STORED")},
			{any_, "GET", "/api/v1/blockchain/status", nil},
			{any_, "GET", "/api/v1/company", nil},
			{admin, "PATCH", "/api/v1/company", map[string]any{}},
			{any_, "GET", "/api/v1/collections", nil},
			{any_, "GET", "/api/v1/collections/" + noProduct, nil},
			{write, "POST", "/api/v1/collections", map[string]any{}},
			{write, "PATCH", "/api/v1/collections/" + noProduct, map[string]any{}},
			{any_, "GET", "/api/v1/models", nil},
			{any_, "GET", "/api/v1/models/" + noProduct, nil},
			{write, "POST", "/api/v1/models", map[string]any{}},
			{write, "PATCH", "/api/v1/models/" + noProduct, map[string]any{}},
			{write, "POST", "/api/v1/models/" + noProduct + "/items", map[string]any{}},
			{write, "PUT", "/api/v1/models/" + noProduct + "/photo", nil},
			{write, "DELETE", "/api/v1/models/" + noProduct + "/photo", nil},
			{public, "GET", "/api/v1/public/photos/" + noProduct, nil},
			{write, "POST", "/api/v1/item-codes", map[string]any{}},
			{write, "POST", "/api/v1/events/batch", map[string]any{}},
			{any_, "GET", "/api/v1/products/summary", nil},
			{platform, "GET", "/api/v1/companies", nil},
			{platform, "POST", "/api/v1/companies", map[string]any{}},
			{platform, "PATCH", "/api/v1/companies/" + noProduct, map[string]any{}},
			{any_, "GET", "/api/v1/products/" + noProduct + "/ownership", nil},
			{public, "POST", "/api/v1/auth/signup", map[string]any{}},
			{public, "POST", "/api/v1/auth/signup/confirm", map[string]any{}},
			{public, "POST", "/api/v1/auth/password-reset", map[string]any{}},
			{public, "POST", "/api/v1/auth/password-reset/confirm", map[string]any{}},
			{buyer, "POST", "/api/v1/account/password", map[string]any{}},
			{buyer, "POST", "/api/v1/account/delete", map[string]any{}},
			{buyer, "GET", "/api/v1/my/items", nil},
			{buyer, "POST", "/api/v1/my/items", map[string]any{}},
			{buyer, "GET", "/api/v1/my/items/" + noProduct, nil},
			{buyer, "POST", "/api/v1/my/items/" + noProduct + "/release", nil},
			{buyer, "PUT", "/api/v1/my/items/" + noProduct + "/notice", map[string]any{}},
			{buyer, "DELETE", "/api/v1/my/items/" + noProduct + "/notice", nil},
			{buyer, "POST", "/api/v1/my/items/" + noProduct + "/transfer", nil},
			{buyer, "DELETE", "/api/v1/my/items/" + noProduct + "/transfer", nil},
			{buyer, "POST", "/api/v1/transfers/preview", map[string]any{}},
			{buyer, "POST", "/api/v1/transfers/accept", map[string]any{}},
			{public, "GET", "/.well-known/assetlinks.json", nil},
			{public, "GET", "/api/v1/public/verifications/" + w.pid, nil},
		}
		roles := []struct{ name, tok string }{{"anônimo", ""}, {"AUDITOR", w.aud}, {"OPERATOR", w.oper}, {"ADMIN", w.admin}, {"PLATFORM", w.platform}, {"CUSTOMER", cust}}

		for _, cs := range cases {
			for _, r := range roles {
				resp := w.c.call(cs.method, cs.path, r.tok, cs.body)
				var wantAllowed bool
				switch cs.who {
				case public:
					wantAllowed = true
				case any_:
					// plataforma e cliente não são de empresa nenhuma: aqui, só veem a si mesmos
					wantAllowed = r.tok != "" && (r.name != "PLATFORM" && r.name != "CUSTOMER" || cs.path == "/api/v1/auth/me")
				case write:
					wantAllowed = r.name == "OPERATOR" || r.name == "ADMIN"
				case admin:
					wantAllowed = r.name == "ADMIN"
				case platform:
					wantAllowed = r.name == "PLATFORM"
				case buyer:
					wantAllowed = r.name == "CUSTOMER"
				}
				code := resp.ErrCode()
				denied := resp.Status == 403 || (resp.Status == 401 && (code == "unauthorized" || code == "forbidden"))
				switch {
				case wantAllowed && denied:
					t.Errorf("%s %s como %s: deveria passar (%s), mas foi barrado: %d %s", cs.method, cs.path, r.name, cs.who, resp.Status, resp.Raw)
				case !wantAllowed && !denied:
					t.Errorf("%s %s como %s: deveria ser barrado (acesso: %s), mas respondeu %d %s", cs.method, cs.path, r.name, cs.who, resp.Status, resp.Raw)
				case !wantAllowed && r.name == "anônimo" && resp.Status != 401:
					t.Errorf("%s %s sem token = %d, quero 401", cs.method, cs.path, resp.Status)
				case !wantAllowed && r.name != "anônimo" && resp.Status != 403:
					t.Errorf("%s %s como %s = %d, quero 403 (autenticado sem permissão)", cs.method, cs.path, r.name, resp.Status)
				}
			}
		}
	})
}

// Token mal formado nunca vale, em qualquer esquema de cabeçalho.
func TestContratoAutorizacaoRecusaCabecalhosInvalidos(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		for _, h := range []string{"", "Bearer", "Bearer ", "Basic " + w.admin, "Token " + w.admin, w.admin, "Bearer " + w.admin + "x", "Bearer a.b.c"} {
			resp := w.c.call("GET", "/api/v1/auth/me", "", nil, "Authorization", h)
			if resp.Status != 401 {
				t.Errorf("Authorization %q = %d, quero 401", h, resp.Status)
			}
		}
	})
}

// ---------------------------------------------------------------------------------------------------------------
// 2. Erros: envelope e códigos documentados

func TestContratoCodigosDeErro(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		c := w.c
		cases := []struct {
			name         string
			method, path string
			tok          string
			body         any
			status       int
			code         string // vazio: só confere o envelope
		}{
			{"login com senha errada", "POST", "/api/v1/auth/login", "", map[string]any{"email": "admin@tracknode.example", "password": "errada-errada-12"}, 401, "invalid_credentials"},
			{"login com e-mail desconhecido", "POST", "/api/v1/auth/login", "", map[string]any{"email": "ninguem@tracknode.example", "password": "qualquer-senha-12"}, 401, "invalid_credentials"},
			{"refresh inválido", "POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": "nao-e-um-token"}, 401, "invalid_refresh_token"},
			{"refresh vazio", "POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": ""}, 401, "invalid_refresh_token"},
			{"e-mail repetido", "POST", "/api/v1/users", w.admin, map[string]any{"email": "operador@tracknode.example", "password": "senha-senha-0002", "role": "AUDITOR"}, 409, "email_conflict"},
			{"e-mail repetido em outra caixa", "POST", "/api/v1/users", w.admin, map[string]any{"email": "OPERADOR@Tracknode.Example", "password": "senha-senha-0002", "role": "AUDITOR"}, 409, "email_conflict"},
			{"senha curta (11)", "POST", "/api/v1/users", w.admin, map[string]any{"email": "curta@tracknode.example", "password": "onze-chars-", "role": "AUDITOR"}, 422, ""},
			{"senha maior que o limite do bcrypt (73)", "POST", "/api/v1/users", w.admin, map[string]any{"email": "longa@tracknode.example", "password": strings.Repeat("a", 73), "role": "AUDITOR"}, 422, ""},
			{"perfil inexistente", "POST", "/api/v1/users", w.admin, map[string]any{"email": "perfil@tracknode.example", "password": "senha-senha-0003", "role": "SUPERUSER"}, 422, ""},
			{"PATCH sem campo", "PATCH", "/api/v1/users/" + w.adminID, w.admin, map[string]any{}, 422, ""},
			{"SKU repetido", "POST", "/api/v1/products", w.oper, map[string]any{"name": "outro", "sku": "7891000100011"}, 409, "sku_conflict"},
			{"produto sem nome", "POST", "/api/v1/products", w.oper, map[string]any{"name": "", "sku": "123"}, 422, ""},
			{"produto inexistente", "GET", "/api/v1/products/nao-existe", w.aud, nil, 404, "not_found"},
			{"SKU inexistente", "GET", "/api/v1/lookup/sku/0000000000000", w.aud, nil, 404, "not_found"},
			{"verificação pública de produto inexistente", "GET", "/api/v1/public/verifications/00000000-0000-4000-a000-000000000000", "", nil, 404, "not_found"},
			{"verificação pública com lixo no id", "GET", "/api/v1/public/verifications/nao-e-uuid", "", nil, 404, "not_found"},
			{"evento em produto inexistente", "POST", "/api/v1/products/00000000-0000-4000-a000-000000000000/events", w.oper, ctEvent(uuid.NewString(), "STORED"), 404, "not_found"},
			{"evento com status inválido", "POST", "/api/v1/products/" + w.pid + "/events", w.oper, ctEvent(uuid.NewString(), "TELETRANSPORTADO"), 422, "invalid"},
			{"evento sem clientEventId", "POST", "/api/v1/products/" + w.pid + "/events", w.oper, ctEvent("", "STORED"), 422, "invalid"},
			{"evento com recordedAt fora de RFC 3339", "POST", "/api/v1/products/" + w.pid + "/events", w.oper, func() map[string]any {
				b := ctEvent(uuid.NewString(), "STORED")
				b["recordedAt"] = "05/12/2026"
				return b
			}(), 422, "invalid"},
			{"evento com latitude fora da faixa", "POST", "/api/v1/products/" + w.pid + "/events", w.oper, func() map[string]any { b := ctEvent(uuid.NewString(), "STORED"); b["latitude"] = 91.0; return b }(), 422, "invalid"},
			{"JSON malformado", "POST", "/api/v1/products", w.oper, "{nome:", 400, "bad_request"},
			{"campo desconhecido", "POST", "/api/v1/products", w.oper, map[string]any{"name": "x", "sku": "1", "preco": 10}, 400, "bad_request"},
			{"dois objetos no corpo", "POST", "/api/v1/products", w.oper, `{"name":"a","sku":"1"}{"name":"b","sku":"2"}`, 400, "bad_request"},
			{"corpo gigante", "POST", "/api/v1/products", w.oper, `{"name":"` + strings.Repeat("a", 20<<10) + `","sku":"1"}`, 400, "bad_request"},
			{"sem token", "GET", "/api/v1/products", "", nil, 401, "unauthorized"},
			{"perfil sem permissão", "POST", "/api/v1/products", w.aud, map[string]any{"name": "x", "sku": "1"}, 403, "forbidden"},
		}
		for _, cs := range cases {
			t.Run(cs.name, func(t *testing.T) {
				c.t = t
				r := c.call(cs.method, cs.path, cs.tok, cs.body)
				if r.Status != cs.status {
					t.Fatalf("%s %s = %d, quero %d: %s", cs.method, cs.path, r.Status, cs.status, r.Raw)
				}
				if cs.code != "" && r.ErrCode() != cs.code {
					t.Errorf("error.code = %q, quero %q", r.ErrCode(), cs.code)
				}
			})
		}
	})
}

// O api.md diz "Erros: {"error":{...}}". Rota inexistente e método errado também são erros da API.
func TestContratoRotaInexistenteUsaEnvelope(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		for _, r := range []struct {
			method, path string
			want         int
		}{
			{"GET", "/api/v1/nao-existe", 404},
			{"GET", "/api/v2/products", 404},
			{"DELETE", "/api/v1/products/" + w.pid, 405},
			{"PUT", "/api/v1/auth/login", 405},
		} {
			t.Run(r.method+" "+r.path, func(t *testing.T) {
				w.c.t = t
				w.c.semEnvelope = map[string]bool{r.path: true}
				resp := w.c.call(r.method, r.path, w.admin, nil)
				if resp.Status != r.want {
					t.Fatalf("status = %d, quero %d: %q", resp.Status, r.want, resp.Raw)
				}
				w.c.checkEnvelope(r.method, r.path, resp) // conferência explícita: sem a isenção
			})
		}
	})
}

// ---------------------------------------------------------------------------------------------------------------
// 3. Forma das respostas

func TestContratoFormaDasRespostas(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		c := w.c

		t.Run("sessão", func(t *testing.T) {
			c.t = t
			s := c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "admin@tracknode.example", "password": w.adm}).Obj(t)
			wantKeys(t, "sessão", s, "accessToken", "accessExpiresAt", "refreshToken", "refreshExpiresAt", "user")
			wantKeys(t, "sessão.user", s["user"].(map[string]any), "id", "email", "role", "active", "companyId")
			u := s["user"].(map[string]any)
			if u["role"] != "ADMIN" || u["active"] != true || u["email"] != "admin@tracknode.example" {
				t.Errorf("user = %v", u)
			}
			// decisão sessao-jwt-e-refresh: access de 15 min
			exp, err := time.Parse(time.RFC3339Nano, s["accessExpiresAt"].(string))
			if err != nil {
				t.Fatal(err)
			}
			if d := time.Until(exp); d < 14*time.Minute || d > 16*time.Minute {
				t.Errorf("accessExpiresAt daqui a %v, quero ~15 min (decisão sessao-jwt-e-refresh)", d)
			}
			// refresh: opaco, não é um JWT, e vale mais que o access
			if strings.Count(s["refreshToken"].(string), ".") == 2 {
				t.Error("refreshToken parece JWT; o contrato diz opaco (decisão sessao-jwt-e-refresh)")
			}
			rexp, _ := time.Parse(time.RFC3339Nano, s["refreshExpiresAt"].(string))
			if !rexp.After(exp) {
				t.Errorf("refreshExpiresAt (%v) deve ser depois de accessExpiresAt (%v)", rexp, exp)
			}
			if r := c.call("POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": s["refreshToken"]}).Obj(t); len(r) != 5 {
				t.Errorf("refresh deve devolver a mesma forma de sessão: %v", keysOf(r))
			}
		})

		t.Run("usuários: nunca expõem senha ou hash", func(t *testing.T) {
			c.t = t
			me := c.call("GET", "/api/v1/auth/me", w.aud, nil).Obj(t)
			wantKeys(t, "me", me, "id", "email", "role", "active", "companyId")
			for _, u := range c.call("GET", "/api/v1/users", w.admin, nil).List(t) {
				wantKeys(t, "item de /users", u.(map[string]any), "id", "email", "role", "active", "companyId")
			}
			created := c.call("POST", "/api/v1/users", w.admin, map[string]any{"email": "novo@tracknode.example", "password": "senha-senha-0004", "role": "AUDITOR"})
			if created.Status != 201 {
				t.Fatalf("POST /users = %d: %s", created.Status, created.Raw)
			}
			wantKeys(t, "POST /users", created.Obj(t), "id", "email", "role", "active", "companyId")
			id := created.Obj(t)["id"].(string)
			patched := c.call("PATCH", "/api/v1/users/"+id, w.admin, map[string]any{"role": "OPERATOR", "active": false})
			if patched.Status != 200 {
				t.Fatalf("PATCH /users = %d: %s", patched.Status, patched.Raw)
			}
			if p := patched.Obj(t); p["role"] != "OPERATOR" || p["active"] != false {
				t.Errorf("PATCH deve devolver o usuário já alterado: %v", p)
			}
			if strings.Contains(strings.ToLower(string(created.Raw)+string(patched.Raw)), "password") {
				t.Error("a resposta cita password/hash")
			}
		})

		t.Run("produto: opcionais vêm null, não somem", func(t *testing.T) {
			c.t = t
			minimal := c.call("POST", "/api/v1/products", w.oper, map[string]any{"name": "Mínimo", "sku": "0000000000017"})
			if minimal.Status != 201 {
				t.Fatalf("status %d: %s", minimal.Status, minimal.Raw)
			}
			p := minimal.Obj(t)
			wantKeys(t, "produto", p, "id", "name", "sku", "origin", "lotCode", "description", "currentStatus", "createdAt", "updatedAt",
				"modelId", "modelCode", "collection", "serialNumber", "editionSize", "attributes")
			if p["origin"] != nil || p["lotCode"] != nil || p["description"] != nil || p["currentStatus"] != "CREATED" {
				t.Errorf("produto = %v", p)
			}
			for _, path := range []string{"/api/v1/products/" + p["id"].(string), "/api/v1/lookup/sku/0000000000017"} {
				if got := c.call("GET", path, w.aud, nil).Obj(t); got["id"] != p["id"] {
					t.Errorf("GET %s = %v", path, got)
				}
			}
		})

		t.Run("listas vazias são [] e nunca null", func(t *testing.T) {
			c.t = t
			for _, path := range []string{"/api/v1/products?lot=NAO-EXISTE", "/api/v1/products/" + w.pid2 + "/events"} {
				r := c.call("GET", path, w.aud, nil)
				if r.Status != 200 || strings.TrimSpace(string(r.Raw)) != "[]" {
					t.Errorf("GET %s = %d %q, quero 200 []", path, r.Status, r.Raw)
				}
			}
		})

		t.Run("filtro ?lot= só devolve o lote pedido", func(t *testing.T) {
			c.t = t
			got := c.call("GET", "/api/v1/products?lot="+w.lot, w.aud, nil).List(t)
			if len(got) != 1 || got[0].(map[string]any)["id"] != w.pid {
				t.Errorf("?lot=%s = %v", w.lot, got)
			}
			if all := c.call("GET", "/api/v1/products", w.aud, nil).List(t); len(all) < 2 {
				t.Errorf("sem filtro devia listar todos: %v", all)
			}
		})

		t.Run("evento: campos documentados, prova e coordenadas", func(t *testing.T) {
			c.t = t
			r := c.call("POST", "/api/v1/products/"+w.pid+"/events", w.oper, ctEvent(uuid.NewString(), "ARRIVED_AT_HUB"))
			if r.Status != 201 {
				t.Fatalf("status %d: %s", r.Status, r.Raw)
			}
			ev := r.Obj(t)
			wantKeys(t, "evento", ev, "id", "productId", "status", "stage", "location", "description", "timestamp", "latitude", "longitude",
				"accuracyMeters", "clientEventId", "recordedAt", "transactionHash", "onChainTxHash")
			if ev["productId"] != w.pid || !reHex64.MatchString(ev["transactionHash"].(string)) {
				t.Errorf("evento = %v", ev)
			}
			if ev["onChainTxHash"] != nil {
				t.Errorf("onChainTxHash = %v, quero null (pendente) logo após criar", ev["onChainTxHash"])
			}
			if ev["latitude"].(float64) != -2.5307 || ev["longitude"].(float64) != -44.3068 || ev["accuracyMeters"].(float64) != 12.5 {
				t.Errorf("coordenadas devem voltar como enviadas: %v", ev)
			}
			bare := c.call("POST", "/api/v1/products/"+w.pid2+"/events", w.oper, map[string]any{"status": "STORED", "clientEventId": uuid.NewString(), "recordedAt": "2026-12-05T14:32:10Z"}).Obj(t)
			for _, k := range []string{"location", "description", "latitude", "longitude", "accuracyMeters"} {
				if v, present := bare[k]; !present || v != nil {
					t.Errorf("evento sem opcionais: %s = %v (presente=%v), quero null", k, v, present)
				}
			}
		})
	})
}

// ---------------------------------------------------------------------------------------------------------------
// 4. Timestamps: UTC com microssegundos, sempre

func TestContratoTimestampsEmUTCComMicrossegundos(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e) // call() já confere todo campo de data de toda resposta; aqui forçamos as bordas
		c := w.c
		cases := []struct{ in, wantRecorded string }{
			{"2026-12-05T14:32:10Z", "2026-12-05T14:32:10.000000Z"},             // zero microssegundos: ainda 6 casas
			{"2026-12-05T14:32:10.5Z", "2026-12-05T14:32:10.500000Z"},           // menos de 6 casas
			{"2026-12-05T11:32:10.123456-03:00", "2026-12-05T14:32:10.123456Z"}, // outro fuso vira UTC
			{"2026-12-05T16:02:10+01:30", "2026-12-05T14:32:10.000000Z"},        // fuso quebrado
			{"2026-12-05T14:32:10.1234567Z", "2026-12-05T14:32:10.123456Z"},     // nanossegundos truncam
		}
		for _, cs := range cases {
			t.Run(cs.in, func(t *testing.T) {
				c.t = t
				body := ctEvent(uuid.NewString(), "STORED")
				body["recordedAt"] = cs.in
				ev := c.call("POST", "/api/v1/products/"+w.pid+"/events", w.oper, body)
				if ev.Status != 201 {
					t.Fatalf("status %d: %s", ev.Status, ev.Raw)
				}
				if got := ev.Obj(t)["recordedAt"]; got != cs.wantRecorded {
					t.Errorf("recordedAt = %v, quero %s", got, cs.wantRecorded)
				}
				id := ev.Obj(t)["id"].(string)
				// o que o banco devolve na leitura é igual ao da criação (PostgreSQL, MySQL e MariaDB)
				for _, it := range c.call("GET", "/api/v1/products/"+w.pid+"/events", w.aud, nil).List(t) {
					if m := it.(map[string]any); m["id"] == id && m["recordedAt"] != cs.wantRecorded {
						t.Errorf("na listagem recordedAt = %v, quero %s", m["recordedAt"], cs.wantRecorded)
					}
				}
			})
		}
		t.Run("toda data da API passa pelo mesmo formato", func(t *testing.T) {
			c.t = t
			c.call("GET", "/api/v1/products", w.aud, nil)
			c.call("GET", "/api/v1/products/"+w.pid, w.aud, nil)
			c.call("GET", "/api/v1/public/verifications/"+w.pid, "", nil)
			c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "admin@tracknode.example", "password": w.adm})
		})
	})
}

// ---------------------------------------------------------------------------------------------------------------
// 5. Eventos: ordem, idempotência por clientEventId e prova pendente

func TestContratoEventos(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		c := w.c
		ev := func(path, cid, status string) ctResp {
			return c.call("POST", "/api/v1/products/"+path+"/events", w.oper, ctEvent(cid, status))
		}

		t.Run("lista: mais recente primeiro, com prova pendente (null)", func(t *testing.T) {
			c.t = t
			var ids []string
			for _, st := range []string{"ARRIVED_AT_HUB", "STORED", "OUT_FOR_DELIVERY"} {
				r := ev(w.pid, uuid.NewString(), st)
				if r.Status != 201 {
					t.Fatalf("%s: %d %s", st, r.Status, r.Raw)
				}
				ids = append(ids, r.Obj(t)["id"].(string))
				time.Sleep(3 * time.Millisecond) // occurred_at tem resolução de microssegundo; evita empate na ordenação
			}
			list := c.call("GET", "/api/v1/products/"+w.pid+"/events", w.aud, nil).List(t)
			if len(list) != 3 {
				t.Fatalf("lista = %d itens, quero 3", len(list))
			}
			for i, want := range []string{ids[2], ids[1], ids[0]} {
				m := list[i].(map[string]any)
				if m["id"] != want {
					t.Errorf("posição %d = %v, quero %s (mais recente primeiro)", i, m["id"], want)
				}
				if !reHex64.MatchString(m["transactionHash"].(string)) || m["onChainTxHash"] != nil {
					t.Errorf("posição %d: transactionHash/onChainTxHash = %v / %v", i, m["transactionHash"], m["onChainTxHash"])
				}
			}
			ts := func(i int) string { return list[i].(map[string]any)["timestamp"].(string) }
			if !(ts(0) >= ts(1) && ts(1) >= ts(2)) {
				t.Errorf("timestamp não decrescente: %s %s %s", ts(0), ts(1), ts(2))
			}
		})

		t.Run("onChainTxHash deixa de ser null quando o reenvio registra", func(t *testing.T) {
			c.t = t
			n, err := w.app.proofs.RetryPending(context.Background(), 50)
			if err != nil || n == 0 {
				t.Fatalf("RetryPending: n=%d err=%v", n, err)
			}
			for _, it := range c.call("GET", "/api/v1/products/"+w.pid+"/events", w.aud, nil).List(t) {
				if it.(map[string]any)["onChainTxHash"] == nil {
					t.Errorf("evento %v continua pendente depois do reenvio", it.(map[string]any)["id"])
				}
			}
		})

		t.Run("repetir o clientEventId devolve o mesmo evento, sem duplicar nem mover o produto de novo", func(t *testing.T) {
			c.t = t
			cid := uuid.NewString()
			first := ev(w.pid2, cid, "ARRIVED_AT_HUB")
			if first.Status != 201 {
				t.Fatalf("%d %s", first.Status, first.Raw)
			}
			// mesmo clientEventId com status diferente (o app reenvia a fila; o servidor não reinterpreta)
			again := ev(w.pid2, cid, "DELIVERED")
			if again.Status != 201 || again.Obj(t)["id"] != first.Obj(t)["id"] || again.Obj(t)["status"] != "ARRIVED_AT_HUB" {
				t.Fatalf("repetição = %d %s, quero o evento original", again.Status, again.Raw)
			}
			if n := len(c.call("GET", "/api/v1/products/"+w.pid2+"/events", w.aud, nil).List(t)); n != 1 {
				t.Errorf("eventos do produto = %d, quero 1", n)
			}
			if p := c.call("GET", "/api/v1/products/"+w.pid2, w.aud, nil).Obj(t); p["currentStatus"] != "IN_TRANSIT" {
				t.Errorf("a repetição não pode mover o produto: %v", p["currentStatus"])
			}
			// UUID é o mesmo em maiúsculas
			if up := ev(w.pid2, strings.ToUpper(cid), "ARRIVED_AT_HUB"); up.Status != 201 || up.Obj(t)["id"] != first.Obj(t)["id"] {
				t.Errorf("clientEventId em maiúsculas deveria ser a mesma chave: %d %s", up.Status, up.Raw)
			}
		})

		// TC-02: a chave de idempotência só devolve o evento existente no MESMO produto; em outro, 409.
		t.Run("o mesmo clientEventId em OUTRO produto nunca vira sucesso silencioso", func(t *testing.T) {
			c.t = t
			cid := uuid.NewString()
			if r := ev(w.pid, cid, "STORED"); r.Status != 201 {
				t.Fatalf("%d %s", r.Status, r.Raw)
			}
			before := len(c.call("GET", "/api/v1/products/"+w.pid2+"/events", w.aud, nil).List(t))
			statusBefore := c.call("GET", "/api/v1/products/"+w.pid2, w.aud, nil).Obj(t)["currentStatus"]

			other := ev(w.pid2, cid, "STORED")
			if other.Status != 409 {
				t.Fatalf("POST /products/%s/events com clientEventId já usado em OUTRO produto: status = %d, quero 409: %s",
					w.pid2, other.Status, other.Raw)
			}
			if code := other.Obj(t)["error"].(map[string]any)["code"]; code != "client_event_conflict" {
				t.Errorf("code = %v, quero client_event_conflict", code)
			}
			if after := len(c.call("GET", "/api/v1/products/"+w.pid2+"/events", w.aud, nil).List(t)); after != before {
				t.Errorf("eventos do produto = %d, quero %d (o conflito não grava nada)", after, before)
			}
			if st := c.call("GET", "/api/v1/products/"+w.pid2, w.aud, nil).Obj(t)["currentStatus"]; st != statusBefore {
				t.Errorf("o conflito não pode mover o produto: %v → %v", statusBefore, st)
			}
		})
	})
}

// ---------------------------------------------------------------------------------------------------------------
// 6. Sessão: refresh de uso único e logout idempotente

func TestContratoSessao(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		c := w.c
		login := func() map[string]any {
			return c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "operador@tracknode.example", "password": w.operPass}).Obj(t)
		}

		t.Run("logout é idempotente: 204 sempre, até com token que não existe", func(t *testing.T) {
			c.t = t
			s := login()
			body := map[string]any{"refreshToken": s["refreshToken"]}
			for i := 1; i <= 3; i++ {
				if r := c.call("POST", "/api/v1/auth/logout", "", body); r.Status != 204 || len(r.Raw) != 0 {
					t.Fatalf("logout %d = %d %q, quero 204 sem corpo", i, r.Status, r.Raw)
				}
			}
			for _, tok := range []string{"nunca-existiu", ""} {
				if r := c.call("POST", "/api/v1/auth/logout", "", map[string]any{"refreshToken": tok}); r.Status != 204 {
					t.Errorf("logout com token %q = %d, quero 204", tok, r.Status)
				}
			}
		})

		t.Run("refresh rotaciona: o novo funciona, o antigo não", func(t *testing.T) {
			c.t = t
			s1 := login()
			s2 := c.call("POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": s1["refreshToken"]})
			if s2.Status != 200 || s2.Obj(t)["refreshToken"] == s1["refreshToken"] {
				t.Fatalf("refresh = %d, o refresh token deveria mudar: %s", s2.Status, s2.Raw)
			}
			if r := c.call("GET", "/api/v1/auth/me", s2.Obj(t)["accessToken"].(string), nil); r.Status != 200 {
				t.Errorf("access token novo = %d", r.Status)
			}
			if r := c.call("POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": s1["refreshToken"]}); r.Status != 401 || r.ErrCode() != "invalid_refresh_token" {
				t.Errorf("reuso do refresh antigo = %d %s, quero 401 invalid_refresh_token", r.Status, r.ErrCode())
			}
		})

		t.Run("login não revela se o e-mail existe (mesma resposta)", func(t *testing.T) {
			c.t = t
			a := c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "operador@tracknode.example", "password": "errada-errada-12"})
			b := c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "fantasma@tracknode.example", "password": "errada-errada-12"})
			if a.Status != b.Status || string(a.Raw) != string(b.Raw) {
				t.Errorf("respostas diferentes permitem enumerar usuários:\n existente: %d %s\n inexistente: %d %s", a.Status, a.Raw, b.Status, b.Raw)
			}
		})
	})
}

// ---------------------------------------------------------------------------------------------------------------
// 7. Verificação pública e status da blockchain

func TestContratoVerificacaoPublica(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		c := w.c
		pub := func(id string) string { return "/api/v1/public/verifications/" + id }

		t.Run("produto sem eventos: selo NONE e lista vazia", func(t *testing.T) {
			c.t = t
			r := c.call("GET", pub(w.pid), "", nil).Obj(t)
			if r["seal"] != "NONE" {
				t.Errorf("seal = %v, quero NONE", r["seal"])
			}
			if evs, ok := r["events"].([]any); !ok || len(evs) != 0 {
				t.Errorf("events = %v, quero []", r["events"])
			}
		})

		t.Run("forma do relatório e dos eventos; nada de dados de usuário", func(t *testing.T) {
			c.t = t
			c.call("POST", "/api/v1/products/"+w.pid+"/events", w.oper, ctEvent(uuid.NewString(), "ARRIVED_AT_HUB"))
			r := c.call("GET", pub(w.pid), "", nil)
			rep := r.Obj(t)
			wantKeys(t, "relatório", rep, "product", "seal", "checkedAt", "chainId", "events")
			wantKeys(t, "relatório.product", rep["product"].(map[string]any), "id", "name", "sku", "origin", "lotCode", "description", "status",
				"collection", "serialNumber", "editionSize", "attributes", "companyName", "photoUrl", "ownership")
			evs := rep["events"].([]any)
			if len(evs) != 1 {
				t.Fatalf("events = %v", evs)
			}
			wantKeys(t, "relatório.events[0]", evs[0].(map[string]any), "id", "status", "stage", "location", "description", "timestamp",
				"latitude", "longitude", "proofHash", "onChainTxHash", "seal", "localMatches", "onChainChecked", "onChainMatches")
			if rep["seal"] != "PENDING" || evs[0].(map[string]any)["seal"] != "PENDING" || evs[0].(map[string]any)["localMatches"] != true {
				t.Errorf("recém-criado deve ser PENDING com prova local conferida: %s", r.Raw)
			}
			low := strings.ToLower(string(r.Raw))
			for _, leak := range []string{"email", "@", "passwordhash", "refresh", "userid", "operator", "auditor", "clienteventid", "recordedat"} {
				if strings.Contains(low, leak) {
					t.Errorf("a rota pública não pode expor %q: %s", leak, r.Raw)
				}
			}
		})

		t.Run("só os quatro selos documentados", func(t *testing.T) {
			c.t = t
			valid := map[string]bool{"INTACT": true, "PENDING": true, "TAMPERED": true, "NONE": true}
			for _, id := range []string{w.pid, w.pid2} {
				r := c.call("GET", pub(id), "", nil).Obj(t)
				if !valid[r["seal"].(string)] {
					t.Errorf("seal = %v fora de INTACT/PENDING/TAMPERED/NONE", r["seal"])
				}
			}
		})

		t.Run("íntegro só com registro on-chain conferido; adulterar vira TAMPERED; rede fora vira PENDING", func(t *testing.T) {
			c.t = t
			if _, err := w.app.proofs.RetryPending(context.Background(), 50); err != nil {
				t.Fatal(err)
			}
			if got := c.call("GET", pub(w.pid), "", nil).Obj(t)["seal"]; got != "INTACT" {
				t.Fatalf("depois do registro seal = %v, quero INTACT", got)
			}
			// prova v2 (decisão prova-v2-encadeada): os dados do produto entram no hash do evento
			var name string
			if err := e.DB.QueryRow(pdb.Rebind(e.Dialect, `SELECT name FROM products WHERE id = ?`), w.pid).Scan(&name); err != nil {
				t.Fatal(err)
			}
			e.Exec(t, `UPDATE products SET name = ? WHERE id = ?`, "Café adulterado", w.pid)
			if got := c.call("GET", pub(w.pid), "", nil).Obj(t)["seal"]; got != "TAMPERED" {
				t.Errorf("nome do produto editado direto no banco: seal = %v, quero TAMPERED", got)
			}
			e.Exec(t, `UPDATE products SET name = ? WHERE id = ?`, name, w.pid)
			if got := c.call("GET", pub(w.pid), "", nil).Obj(t)["seal"]; got != "INTACT" {
				t.Fatalf("nome restaurado: seal = %v, quero INTACT", got)
			}
			// Blockchain fora do ar nunca vira veredito falso: continua 200 e PENDING, não TAMPERED. Vem depois do
			// INTACT porque a falha abre o disjuntor de leitura por alguns segundos (selo pendente nesse tempo).
			w.chain.down = true
			r := c.call("GET", pub(w.pid), "", nil)
			w.chain.down = false
			if r.Status != 200 || r.Obj(t)["seal"] != "PENDING" {
				t.Errorf("rede fora: %d seal=%v, quero 200 PENDING", r.Status, r.Obj(t)["seal"])
			}
			e.Exec(t, `UPDATE events SET location = ? WHERE product_id = ?`, "Local falso", w.pid)
			if got := c.call("GET", pub(w.pid), "", nil).Obj(t)["seal"]; got != "TAMPERED" {
				t.Errorf("evento editado direto no banco: seal = %v, quero TAMPERED", got)
			}
		})

		t.Run("hash de prova ilegível no banco vira TAMPERED, não 500", func(t *testing.T) {
			c.t = t
			ev := func(status string) string {
				r := c.call("POST", "/api/v1/products/"+w.pid2+"/events", w.oper, ctEvent(uuid.NewString(), status))
				if r.Status != 201 {
					t.Fatalf("criar evento: %d %s", r.Status, r.Raw)
				}
				return r.Obj(t)["id"].(string)
			}
			primeiro, segundo := ev("ARRIVED_AT_HUB"), ev("STORED")
			estraga := func(id string) {
				e.Exec(t, `UPDATE proofs SET hash = ? WHERE event_id = ?`, strings.Repeat("z", 64), id)
			}

			estraga(primeiro)
			r := c.call("GET", pub(w.pid2), "", nil)
			if r.Status != 200 || r.Obj(t)["seal"] != "TAMPERED" {
				t.Fatalf("hash ilegível: %d %s, quero 200 TAMPERED", r.Status, r.Raw)
			}
			for _, x := range r.Obj(t)["events"].([]any) {
				if s := x.(map[string]any)["seal"]; s != "TAMPERED" {
					t.Errorf("evento %v: seal = %v; o dele e o seguinte (pela corrente) são TAMPERED", x.(map[string]any)["id"], s)
				}
			}
			if _, err := w.app.proofs.RetryPending(context.Background(), 50); err != nil {
				t.Errorf("o reenvio não pode parar por uma prova ilegível: %v", err)
			}

			// Com a prova do último evento ilegível, um evento novo não recomeça a corrente: é recusado.
			estraga(segundo)
			r = c.call("POST", "/api/v1/products/"+w.pid2+"/events", w.oper, ctEvent(uuid.NewString(), "IN_TRANSIT"))
			if r.Status != 409 || r.Obj(t)["error"].(map[string]any)["code"] != "proof_chain_broken" {
				t.Errorf("evento sobre corrente quebrada: %d %s, quero 409 proof_chain_broken sem gravar", r.Status, r.Raw)
			}
			if n := len(c.call("GET", pub(w.pid2), "", nil).Obj(t)["events"].([]any)); n != 2 {
				t.Errorf("eventos = %d, quero 2 (nada gravado)", n)
			}
		})
	})
}

func TestContratoStatusDaBlockchain(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		c := w.c
		status := func() map[string]any { return c.call("GET", "/api/v1/blockchain/status", w.aud, nil).Obj(t) }

		t.Run("chaves documentadas, tipos e rede no ar", func(t *testing.T) {
			c.t = t
			st := status()
			wantKeys(t, "status", st, "enabled", "reachable", "contractVerified", "currentBlock", "totalProofs", "registeredProofs", "pendingProofs", "registrationFailures", "chainId")
			if st["enabled"] != true || st["reachable"] != true || st["contractVerified"] != true || st["currentBlock"].(float64) != 42 {
				t.Errorf("status = %v", st)
			}
			for _, k := range []string{"totalProofs", "registeredProofs", "pendingProofs", "registrationFailures"} {
				if f := st[k].(float64); f != float64(int64(f)) || f < 0 {
					t.Errorf("%s = %v, quero inteiro >= 0", k, st[k])
				}
			}
		})

		t.Run("contagens fecham: total = registradas + pendentes", func(t *testing.T) {
			c.t = t
			for i := 0; i < 3; i++ {
				c.call("POST", "/api/v1/products/"+w.pid+"/events", w.oper, ctEvent(uuid.NewString(), "STORED"))
			}
			st := status()
			if st["totalProofs"].(float64) != 3 || st["pendingProofs"].(float64) != 3 || st["registeredProofs"].(float64) != 0 {
				t.Fatalf("antes do reenvio: %v", st)
			}
			if _, err := w.app.proofs.RetryPending(context.Background(), 2); err != nil { // reenvia só 2
				t.Fatal(err)
			}
			st = status()
			if st["registeredProofs"].(float64) != 2 || st["pendingProofs"].(float64) != 1 || st["totalProofs"].(float64) != 3 {
				t.Errorf("depois de reenviar 2 de 3: %v", st)
			}
		})

		t.Run("rede fora: continua 200, reachable=false, currentBlock=null, contagens do banco", func(t *testing.T) {
			c.t = t
			w.chain.down = true
			defer func() { w.chain.down = false }()
			r := c.call("GET", "/api/v1/blockchain/status", w.aud, nil)
			if r.Status != 200 {
				t.Fatalf("status = %d, quero 200 (o banco responde)", r.Status)
			}
			st := r.Obj(t)
			if st["reachable"] != false || st["currentBlock"] != nil || st["totalProofs"].(float64) != 3 {
				t.Errorf("status = %v", st)
			}
		})

		t.Run("registrationFailures conta uma por RODADA do reenvio com a rede fora", func(t *testing.T) {
			c.t = t
			// há 1 prova pendente (a terceira) e, com mais 1, a rodada tem 2 candidatas: o contador não pode contar por prova
			c.call("POST", "/api/v1/products/"+w.pid+"/events", w.oper, ctEvent(uuid.NewString(), "STORED"))
			before := status()["registrationFailures"].(float64)
			w.chain.down = true
			defer func() { w.chain.down = false }()
			for round := 1; round <= 2; round++ {
				_, _ = w.app.proofs.RetryPending(context.Background(), 50)
				if got := status()["registrationFailures"].(float64); got != before+float64(round) {
					t.Fatalf("depois da rodada %d registrationFailures = %v, quero %v (uma por rodada, não por prova)", round, got, before+float64(round))
				}
			}
		})
	})
}

// Limite de 3 s documentado para a consulta à rede. Só em um SGBD: o teste espera o prazo de verdade.
func TestContratoStatusDaBlockchainTemLimiteDe3s(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		if !strings.Contains(t.Name(), "postgres18") {
			t.Skip("espera o prazo real de 3 s; basta um SGBD")
		}
		chain := &hangingChain{memChain: &memChain{set: map[proof.Hash]bool{}}}
		a := newTestApp(t, e, chain)
		if _, err := a.bootstrapAdmin(context.Background(), "admin@tracknode.example", "senha-do-admin-1234"); err != nil {
			t.Fatal(err)
		}
		srv := httptest.NewServer(a.routes(routeOpts{}))
		defer srv.Close()
		c := ctClient{t: t, base: srv.URL}
		tok := c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "admin@tracknode.example", "password": "senha-do-admin-1234"}).Obj(t)["accessToken"].(string)

		start := time.Now()
		r := c.call("GET", "/api/v1/blockchain/status", tok, nil)
		took := time.Since(start)
		if r.Status != 200 {
			t.Fatalf("status = %d: %s", r.Status, r.Raw)
		}
		if took < 2*time.Second || took > 4500*time.Millisecond {
			t.Errorf("com a rede travada a resposta levou %v, quero ~3 s (limite documentado)", took)
		}
		if st := r.Obj(t); st["reachable"] != false || st["currentBlock"] != nil {
			t.Errorf("rede travada deve aparecer como inalcançável: %v", st)
		}
	})
}

// hangingChain: Inspect só volta quando o contexto acaba (rede que aceita a conexão e não responde).
type hangingChain struct{ *memChain }

func (h *hangingChain) Inspect(ctx context.Context) (proof.ChainInfo, error) {
	<-ctx.Done()
	return proof.ChainInfo{}, ctx.Err()
}

// ---------------------------------------------------------------------------------------------------------------
// 8. Limites de abuso: 429, Retry-After e códigos

func TestContrato429TemRetryAfterECodigo(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		srv := abuseServer(t, e, routeOpts{RateLimit: true})
		c := ctClient{t: t, base: srv.URL}

		check := func(what string, r ctResp) {
			t.Helper()
			if r.Status != http.StatusTooManyRequests || r.ErrCode() != "rate_limited" {
				t.Fatalf("%s = %d %s, quero 429 rate_limited", what, r.Status, r.Raw)
			}
			secs, err := strconv.Atoi(r.Header.Get("Retry-After"))
			if err != nil || secs < 1 {
				t.Errorf("%s: Retry-After = %q, quero inteiro de segundos >= 1", what, r.Header.Get("Retry-After"))
			}
		}

		for i := 0; i < loginPerIP; i++ {
			c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "admin@tracknode.example", "password": "senha-errada-1234"})
		}
		check("login acima de 10/min", c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "admin@tracknode.example", "password": "senha-do-admin-1234"}))

		for i := 0; i < refreshPerIP; i++ {
			if r := c.call("POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": "lixo"}); r.Status != 401 {
				t.Fatalf("refresh %d = %d, quero 401 até o limite", i+1, r.Status)
			}
		}
		check("refresh acima de 30/min", c.call("POST", "/api/v1/auth/refresh", "", map[string]any{"refreshToken": "lixo"}))

		for i := 0; i < publicPerIP; i++ {
			c.call("GET", "/api/v1/public/verifications/00000000-0000-4000-a000-000000000000", "", nil)
		}
		check("verificação pública acima de 60/min", c.call("GET", "/api/v1/public/verifications/00000000-0000-4000-a000-000000000000", "", nil))

		// logout é público e consulta o banco: divide o limite do refresh (já esgotado acima)
		check("logout acima de 30/min (limite do refresh)", c.call("POST", "/api/v1/auth/logout", "", map[string]any{"refreshToken": "x"}))
	})
}

func TestContratoLimiteDeLoginPorOrigemEEmail(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		// 10 senhas erradas por 15 min por par (origem, e-mail sem diferenciar maiúsculas). O proxy é confiável,
		// então o X-Forwarded-For diz a origem. Quem erra de outra origem não trava o dono da conta.
		trusted := abuseServer(t, e, routeOpts{RateLimit: true, TrustedProxies: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}})
		c := ctClient{t: t, base: trusted.URL}
		variants := []string{"admin@tracknode.example", "ADMIN@tracknode.example", "Admin@Tracknode.Example"}
		for i := 0; i < loginFailuresPerEmail; i++ {
			ip := "198.51.100." + strconv.Itoa(i+1)
			r := c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": variants[i%len(variants)], "password": "senha-errada-1234"}, "X-Forwarded-For", ip)
			if r.Status != 401 {
				t.Fatalf("tentativa %d (%s, %s) = %d, quero 401", i+1, variants[i%len(variants)], ip, r.Status)
			}
		}
		r := c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "aDmIn@tracknode.example", "password": "senha-do-admin-1234"}, "X-Forwarded-For", "198.51.100.99")
		if r.Status != 200 {
			t.Errorf("senhas erradas espalhadas por outras origens não podem travar o login certo: %d %s", r.Status, r.Raw)
		}
	})
}

func TestContratoProxyConfiavelSeparaClientesPeloXForwardedFor(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		srv := abuseServer(t, e, routeOpts{RateLimit: true, TrustedProxies: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}})
		c := ctClient{t: t, base: srv.URL}
		// cliente A esgota o próprio balde; o cliente B (outro XFF, vindo do mesmo proxy confiável) não é afetado
		for i := 0; i < loginPerIP; i++ {
			c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "a" + strconv.Itoa(i) + "@x.example", "password": "senha-errada-1234"}, "X-Forwarded-For", "203.0.113.10")
		}
		if r := c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "z@x.example", "password": "senha-errada-1234"}, "X-Forwarded-For", "203.0.113.10"); r.Status != 429 {
			t.Fatalf("cliente A depois do limite = %d, quero 429", r.Status)
		}
		if r := c.call("POST", "/api/v1/auth/login", "", map[string]any{"email": "b@x.example", "password": "senha-errada-1234"}, "X-Forwarded-For", "203.0.113.20"); r.Status != 401 {
			t.Errorf("cliente B (outro IP atrás do mesmo proxy) = %d, quero 401: o limite é por IP do cliente", r.Status)
		}
	})
}

// ---------------------------------------------------------------------------------------------------------------
// 9. CORS: desligado por padrão, origem exata, sem cookies

func TestContratoCORS(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		get := func(srv *httptest.Server, origin string) *http.Response {
			req, _ := http.NewRequest("GET", srv.URL+"/api/v1/public/verifications/00000000-0000-4000-a000-000000000000", nil)
			if origin != "" {
				req.Header.Set("Origin", origin)
			}
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = res.Body.Close()
			return res
		}

		t.Run("desligado por padrão: nenhum cabeçalho CORS", func(t *testing.T) {
			srv := abuseServer(t, e, routeOpts{})
			res := get(srv, "https://qualquer.example")
			for h := range res.Header {
				if strings.HasPrefix(strings.ToLower(h), "access-control-") {
					t.Errorf("CORS desligado, mas veio %s: %v", h, res.Header[h])
				}
			}
		})

		t.Run("liberado: origem exata, sem curinga e sem credenciais", func(t *testing.T) {
			const ok = "https://verificar.tracknode.example"
			srv := abuseServer(t, e, routeOpts{CORSOrigins: []string{ok}})
			res := get(srv, ok)
			if got := res.Header.Get("Access-Control-Allow-Origin"); got != ok {
				t.Errorf("Allow-Origin = %q, quero %q", got, ok)
			}
			if res.Header.Get("Access-Control-Allow-Credentials") != "" {
				t.Error("o contrato é sem cookies: Allow-Credentials não deve existir")
			}
			for _, bad := range []string{
				"https://verificar.tracknode.example.evil.example", // sufixo
				"https://evil.verificar.tracknode.example",         // subdomínio
				"http://verificar.tracknode.example",               // outro esquema
				"https://verificar.tracknode.example:8443",         // outra porta
				"null",
				"*",
			} {
				if got := get(srv, bad).Header.Get("Access-Control-Allow-Origin"); got != "" {
					t.Errorf("origem %q foi liberada (%q)", bad, got)
				}
			}
			if res.Header.Get("Vary") == "" || !strings.Contains(res.Header.Get("Vary"), "Origin") {
				t.Errorf("resposta que depende de Origin precisa de Vary: Origin; veio %q", res.Header.Get("Vary"))
			}
		})
	})
}
