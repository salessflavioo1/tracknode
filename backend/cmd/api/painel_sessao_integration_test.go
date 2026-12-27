package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
)

// A sessão do painel guarda o refresh num cookie que o JavaScript não lê (decisão sessao-do-painel).
func TestSessaoDoPainel(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		cookieOf := func(r ctResp) *http.Cookie {
			t.Helper()
			cs := (&http.Response{Header: r.Header}).Cookies()
			if len(cs) != 1 {
				t.Fatalf("cookies = %v", cs)
			}
			return cs[0]
		}
		creds := map[string]any{"email": "operador@tracknode.example", "password": w.operPass}
		in := w.c.call("POST", "/api/v1/auth/panel/login", "", creds)
		c := cookieOf(in)
		if in.Status != 200 || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/api/v1/auth/panel" {
			t.Fatalf("login = %d, cookie = %v", in.Status, c)
		}
		wantKeys(t, "sessão do painel", in.Obj(t), "accessToken", "accessExpiresAt", "user")
		if strings.Contains(string(in.Raw), c.Value) {
			t.Fatal("o refresh não pode ir no corpo")
		}

		send := func(route string, c *http.Cookie, hdr ...string) ctResp {
			return w.c.call("POST", "/api/v1/auth/panel/"+route, "", nil, append(hdr, "Cookie", c.Name+"="+c.Value)...)
		}
		for _, site := range []string{"cross-site", "same-site"} {
			if r := send("refresh", c, "Sec-Fetch-Site", site); r.ErrCode() != "cross_origin" {
				t.Errorf("refresh vindo de %s = %d %s", site, r.Status, r.Raw)
			}
		}
		next := send("refresh", c, "Sec-Fetch-Site", "same-origin")
		if next.Status != 200 || cookieOf(next).Value == c.Value {
			t.Fatalf("refresh = %d %s", next.Status, next.Raw)
		}
		c = cookieOf(next)
		if out := send("logout", c); out.Status != 204 || cookieOf(out).MaxAge >= 0 {
			t.Errorf("logout = %d, deveria apagar o cookie", out.Status)
		}
		if r := send("refresh", c); r.Status != 401 || cookieOf(r).MaxAge >= 0 {
			t.Errorf("refresh depois de sair = %d", r.Status)
		}
	})
}
