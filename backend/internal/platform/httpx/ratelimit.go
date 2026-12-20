package httpx

import (
	"math"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"
)

// KeyLimiter decide se uma chave (IP, e-mail...) pode fazer mais uma requisição agora.
type KeyLimiter interface {
	// Allow consome uma permissão. Se negar, devolve em quanto tempo haverá outra.
	Allow(key string) (ok bool, retryAfter time.Duration)
}

// RateLimiter é um balde de fichas por chave, em memória (uma instância da API).
// Cada chave começa com `burst` fichas e recupera `burst` fichas a cada `per`.
type RateLimiter struct {
	mu      sync.Mutex
	burst   float64
	rate    float64 // fichas por segundo
	per     time.Duration
	now     func() time.Time
	buckets map[string]*bucket
	maxKeys int
}

type bucket struct {
	tokens float64
	last   time.Time
}

const defaultMaxKeys = 100_000

func NewRateLimiter(burst int, per time.Duration) *RateLimiter {
	return &RateLimiter{
		burst: float64(burst), rate: float64(burst) / per.Seconds(), per: per,
		now: time.Now, buckets: map[string]*bucket{}, maxKeys: defaultMaxKeys,
	}
}

func (l *RateLimiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	b, ok := l.buckets[key]
	if !ok {
		l.makeRoom(now)
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
		b.tokens = math.Min(l.burst, b.tokens+elapsed*l.rate)
		b.last = now
	}
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	return false, time.Duration((1 - b.tokens) / l.rate * float64(time.Second))
}

// makeRoom mantém a memória limitada: descarta baldes ociosos (já cheios de novo) e, se o
// mapa continuar cheio, esvazia tudo. Quem controla 100 mil IPs distintos já passa de limite por IP.
func (l *RateLimiter) makeRoom(now time.Time) {
	if len(l.buckets) < l.maxKeys {
		return
	}
	for k, b := range l.buckets {
		if now.Sub(b.last) >= l.per {
			delete(l.buckets, k)
		}
	}
	if len(l.buckets) >= l.maxKeys {
		l.buckets = map[string]*bucket{}
	}
}

// ClientIP devolve o IP do cliente. X-Forwarded-For só vale quando a conexão direta vem de um
// proxy confiável (trusted); nesse caso usa o último endereço da cadeia que NÃO seja proxy
// confiável. Sem proxies declarados, o cabeçalho é ignorado (qualquer um poderia forjá-lo).
func ClientIP(r *http.Request, trusted []netip.Prefix) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	peer = peer.Unmap()
	if !inPrefixes(peer, trusted) {
		return peer.String()
	}
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(hops) - 1; i >= 0; i-- {
		addr, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			continue
		}
		if addr = addr.Unmap(); !inPrefixes(addr, trusted) {
			return addr.String()
		}
	}
	return peer.String()
}

func inPrefixes(a netip.Addr, ps []netip.Prefix) bool {
	for _, p := range ps {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// RateLimit recusa com 429 e Retry-After quando a chave estourou o limite.
func RateLimit(l KeyLimiter, key func(*http.Request) string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ok, retry := l.Allow(key(r)); !ok {
				TooManyRequests(w, retry)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func TooManyRequests(w http.ResponseWriter, retry time.Duration) {
	secs := int(math.Ceil(retry.Seconds()))
	if secs < 1 {
		secs = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	Error(w, http.StatusTooManyRequests, "rate_limited", "Muitas tentativas. Aguarde um pouco e tente de novo.")
}

// ByIP devolve a função de chave de limite: o IP do cliente (com a regra de proxies confiáveis),
// com IPv6 agrupado por /64.
func ByIP(trusted []netip.Prefix) func(*http.Request) string {
	return func(r *http.Request) string { return LimitKey(ClientIP(r, trusted)) }
}

// LimitKey agrupa IPv6 pelo prefixo /64: quem recebe um bloco /64 (comum em qualquer VPS) troca de
// endereço a cada pedido, então o endereço inteiro não serviria de chave. IPv4 fica como está.
func LimitKey(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil || !a.Is6() || a.Is4In6() {
		return ip
	}
	p, err := a.WithZone("").Prefix(64)
	if err != nil {
		return ip
	}
	return p.String()
}

// Blocked diz se a chave está sem fichas agora, sem consumir nenhuma. Junto com Allow, permite contar
// só as tentativas que falharam (Allow depois da falha) e barrar antes de tentar (Blocked).
func (l *RateLimiter) Blocked(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[key]
	if !ok {
		return false, 0
	}
	tokens := b.tokens
	if elapsed := l.now().Sub(b.last).Seconds(); elapsed > 0 {
		tokens = math.Min(l.burst, tokens+elapsed*l.rate)
	}
	if tokens >= 1 {
		return false, 0
	}
	return true, time.Duration((1 - tokens) / l.rate * float64(time.Second))
}
