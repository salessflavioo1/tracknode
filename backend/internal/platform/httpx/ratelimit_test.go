package httpx

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func fixedClock(l *RateLimiter, start time.Time) *time.Time {
	now := start
	l.now = func() time.Time { return now }
	return &now
}

func TestRateLimiterBaldeDeFichas(t *testing.T) {
	l := NewRateLimiter(3, time.Minute) // 3 fichas, recupera 1 a cada 20 s
	now := fixedClock(l, time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC))

	for i := 0; i < 3; i++ {
		if ok, _ := l.Allow("a"); !ok {
			t.Fatalf("tentativa %d deveria passar (rajada de 3)", i+1)
		}
	}
	ok, retry := l.Allow("a")
	if ok || retry < 19*time.Second || retry > 21*time.Second {
		t.Fatalf("4ª deveria ser negada com ~20s de espera: ok=%v retry=%v", ok, retry)
	}
	if ok, _ := l.Allow("b"); !ok {
		t.Fatal("outra chave tem balde próprio")
	}
	*now = now.Add(21 * time.Second)
	if ok, _ := l.Allow("a"); !ok {
		t.Fatal("depois de ~20s uma ficha volta")
	}
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("só uma ficha voltou")
	}
	*now = now.Add(time.Hour) // recuperar muito não passa do teto da rajada
	for i := 0; i < 3; i++ {
		if ok, _ := l.Allow("a"); !ok {
			t.Fatalf("depois de muito tempo a rajada completa volta (%d)", i+1)
		}
	}
	if ok, _ := l.Allow("a"); ok {
		t.Fatal("o teto da rajada é 3")
	}
}

func TestRateLimiterBlockedNaoConsome(t *testing.T) {
	l := NewRateLimiter(2, time.Minute) // recupera 1 ficha a cada 30 s
	now := fixedClock(l, time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC))
	for i := 0; i < 10; i++ {
		if blocked, _ := l.Blocked("a"); blocked {
			t.Fatal("consultar não pode gastar ficha")
		}
	}
	l.Allow("a")
	l.Allow("a")
	blocked, retry := l.Blocked("a")
	if !blocked || retry < 29*time.Second || retry > 31*time.Second {
		t.Fatalf("sem fichas: blocked=%v retry=%v, quero true e ~30s", blocked, retry)
	}
	*now = now.Add(31 * time.Second)
	if blocked, _ := l.Blocked("a"); blocked {
		t.Fatal("a ficha recuperada deveria liberar")
	}
}

func TestLimitKeyAgrupaIPv6Por64(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"203.0.113.7", "203.0.113.7"},
		{"2001:db8:1:2:aaaa::1", "2001:db8:1:2::/64"},
		{"2001:db8:1:2:ffff:ffff:ffff:ffff", "2001:db8:1:2::/64"},
		{"2001:db8:1:3::1", "2001:db8:1:3::/64"},
		{"nao-e-ip", "nao-e-ip"},
	} {
		if got := LimitKey(tc.in); got != tc.want {
			t.Errorf("LimitKey(%q) = %q, quero %q", tc.in, got, tc.want)
		}
	}
	// o limite por IP segura quem troca de endereço dentro do mesmo /64
	l := NewRateLimiter(1, time.Minute)
	h := RateLimit(l, ByIP(nil))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	do := func(addr string) int {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = "[" + addr + "]:1"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if do("2001:db8::1") != 204 || do("2001:db8::2") != 429 {
		t.Fatal("endereços do mesmo /64 deveriam dividir o balde")
	}
	if do("2001:db8:0:1::1") != 204 {
		t.Fatal("outro /64 tem balde próprio")
	}
}

func TestRateLimiterMemoriaLimitada(t *testing.T) {
	l := NewRateLimiter(1, time.Minute)
	l.maxKeys = 50
	now := fixedClock(l, time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC))
	for i := 0; i < 500; i++ {
		l.Allow(strings.Repeat("k", i%7) + time.Duration(i).String())
		if len(l.buckets) > l.maxKeys {
			t.Fatalf("mapa com %d chaves, limite %d", len(l.buckets), l.maxKeys)
		}
	}
	*now = now.Add(2 * time.Minute) // todos ociosos: o próximo descarte os remove
	l.Allow("novo")
	if len(l.buckets) > 2 {
		t.Fatalf("baldes ociosos deveriam ter saído: %d", len(l.buckets))
	}
}

func TestClientIP(t *testing.T) {
	trusted := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("::1/128")}
	tests := []struct {
		name, remote, xff string
		trusted           []netip.Prefix
		want              string
	}{
		{"direto, sem proxy declarado, ignora cabeçalho forjado", "203.0.113.9:5555", "1.2.3.4", nil, "203.0.113.9"},
		{"direto de IP não confiável ignora cabeçalho", "203.0.113.9:5555", "1.2.3.4", trusted, "203.0.113.9"},
		{"proxy confiável: usa o cliente do cabeçalho", "10.1.1.1:443", "198.51.100.7", trusted, "198.51.100.7"},
		{"cadeia: ignora o que o cliente forjou à esquerda", "10.1.1.1:443", "6.6.6.6, 198.51.100.7", trusted, "198.51.100.7"},
		{"cadeia com dois proxies confiáveis", "10.1.1.1:443", "198.51.100.7, 10.2.2.2", trusted, "198.51.100.7"},
		{"proxy sem cabeçalho cai no próprio proxy", "10.1.1.1:443", "", trusted, "10.1.1.1"},
		{"cabeçalho com lixo", "10.1.1.1:443", "lixo, ???", trusted, "10.1.1.1"},
		{"IPv6 loopback confiável", "[::1]:8080", "2001:db8::5", trusted, "2001:db8::5"},
		{"IPv4 mapeado em IPv6 é normalizado", "[::ffff:10.1.1.1]:443", "198.51.100.7", trusted, "198.51.100.7"},
		{"RemoteAddr sem porta", "203.0.113.9", "", nil, "203.0.113.9"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = tc.remote
			if tc.xff != "" {
				r.Header.Set("X-Forwarded-For", tc.xff)
			}
			if got := ClientIP(r, tc.trusted); got != tc.want {
				t.Fatalf("ClientIP = %s, quero %s", got, tc.want)
			}
		})
	}
}

func TestMiddlewareRateLimitResponde429(t *testing.T) {
	l := NewRateLimiter(2, time.Minute)
	h := RateLimit(l, ByIP(nil))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	do := func(ip string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = ip + ":1"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	do("1.1.1.1")
	do("1.1.1.1")
	w := do("1.1.1.1")
	if w.Code != 429 || w.Header().Get("Retry-After") == "" || !strings.Contains(w.Body.String(), `"code":"rate_limited"`) {
		t.Fatalf("code=%d retry=%q body=%s", w.Code, w.Header().Get("Retry-After"), w.Body)
	}
	if do("2.2.2.2").Code != 204 {
		t.Fatal("outro IP não deve ser afetado")
	}
}

func TestCORS(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	h := CORS([]string{"https://verificar.tracknode.example"})(next)
	do := func(method, origin, reqMethod string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/", nil)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if reqMethod != "" {
			r.Header.Set("Access-Control-Request-Method", reqMethod)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	t.Run("origem liberada recebe o cabeçalho", func(t *testing.T) {
		w := do("GET", "https://verificar.tracknode.example", "")
		if w.Header().Get("Access-Control-Allow-Origin") != "https://verificar.tracknode.example" || w.Code != 200 {
			t.Fatalf("%v", w.Header())
		}
		if w.Header().Get("Access-Control-Allow-Credentials") != "" {
			t.Fatal("sem cookies, não deve haver Allow-Credentials")
		}
		if !strings.Contains(w.Header().Get("Access-Control-Expose-Headers"), NextCursorHeader) {
			t.Fatalf("o cursor da próxima página precisa ser legível pelo navegador: %v", w.Header())
		}
	})
	t.Run("preflight é respondido sem chegar ao handler", func(t *testing.T) {
		w := do("OPTIONS", "https://verificar.tracknode.example", "POST")
		if w.Code != 204 || !strings.Contains(w.Header().Get("Access-Control-Allow-Headers"), "Authorization") || w.Header().Get("Access-Control-Max-Age") == "" {
			t.Fatalf("code=%d %v", w.Code, w.Header())
		}
	})
	t.Run("origem desconhecida não recebe nada", func(t *testing.T) {
		for _, o := range []string{"https://evil.example", "https://verificar.tracknode.example.evil.example", "null"} {
			w := do("GET", o, "")
			if w.Header().Get("Access-Control-Allow-Origin") != "" {
				t.Fatalf("%s foi liberada", o)
			}
		}
		if w := do("OPTIONS", "https://evil.example", "POST"); w.Header().Get("Access-Control-Allow-Origin") != "" || w.Code == 204 {
			t.Fatalf("preflight de origem desconhecida: %d %v", w.Code, w.Header())
		}
	})
	t.Run("sem Origin (app nativo) passa direto", func(t *testing.T) {
		if w := do("GET", "", ""); w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatalf("%d %v", w.Code, w.Header())
		}
	})
	t.Run("lista vazia desliga", func(t *testing.T) {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Origin", "https://verificar.tracknode.example")
		CORS(nil)(next).ServeHTTP(w, r)
		if w.Header().Get("Access-Control-Allow-Origin") != "" || w.Header().Get("Vary") != "" {
			t.Fatalf("%v", w.Header())
		}
	})
}
