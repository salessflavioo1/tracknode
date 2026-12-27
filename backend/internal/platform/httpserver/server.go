// Package httpserver monta o http.Server endurecido e os middlewares de plataforma
// (recuperação de pânico, cabeçalhos de segurança, teto de corpo). Os helpers de
// request/response (JSON, erro padrão, Decode, CORS, rate limit) continuam em httpx,
// que este pacote usa para responder no formato de erro da API.
//
// Respostas longas: hoje nenhuma rota exporta ou transmite, e o único upload (foto do modelo) tem até 1 MB, então o
// WriteTimeout global serve a todas. Se surgir uma, estenda o prazo só nela com
// http.NewResponseController(w).SetWriteDeadline em vez de afrouxar o padrão global.
package httpserver

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strconv"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

// Padrões do servidor; campo zero em Options usa estes valores.
const (
	DefaultReadHeaderTimeout = 5 * time.Second
	DefaultReadTimeout       = 15 * time.Second
	DefaultWriteTimeout      = 30 * time.Second
	DefaultIdleTimeout       = 60 * time.Second
	DefaultMaxHeaderBytes    = 64 << 10
)

// DefaultCSP é restritiva: a API só devolve JSON. Quem servir HTML (SPA) deve sobrescrever.
const DefaultCSP = "default-src 'self'; frame-ancestors 'none'"

// Options configura o servidor; campo zero usa o padrão.
type Options struct {
	Addr              string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	MaxHeaderBytes    int
}

// New devolve um http.Server com timeouts e limite de cabeçalho explícitos.
// O shutdown continua sendo responsabilidade do chamador (srv.Shutdown).
func New(h http.Handler, o Options) *http.Server {
	pick := func(v, def time.Duration) time.Duration {
		if v > 0 {
			return v
		}
		return def
	}
	maxHeader := o.MaxHeaderBytes
	if maxHeader <= 0 {
		maxHeader = DefaultMaxHeaderBytes
	}
	return &http.Server{
		Addr:              o.Addr,
		Handler:           h,
		ReadHeaderTimeout: pick(o.ReadHeaderTimeout, DefaultReadHeaderTimeout),
		ReadTimeout:       pick(o.ReadTimeout, DefaultReadTimeout),
		WriteTimeout:      pick(o.WriteTimeout, DefaultWriteTimeout),
		IdleTimeout:       pick(o.IdleTimeout, DefaultIdleTimeout),
		MaxHeaderBytes:    maxHeader,
	}
}

// trackingWriter lembra se a resposta já começou, para o Recovery não escrever status duas vezes.
type trackingWriter struct {
	http.ResponseWriter
	started bool
}

func (t *trackingWriter) WriteHeader(code int) {
	t.started = true
	t.ResponseWriter.WriteHeader(code)
}

func (t *trackingWriter) Write(b []byte) (int, error) {
	t.started = true
	return t.ResponseWriter.Write(b)
}

// Unwrap permite http.ResponseController alcançar o writer original (Flush, deadlines).
func (t *trackingWriter) Unwrap() http.ResponseWriter { return t.ResponseWriter }

// Recovery transforma pânico em 500 JSON sem vazar detalhes ao cliente; o valor e a pilha
// vão só para o log. http.ErrAbortHandler é repassado, pois é o aborto deliberado do net/http.
func Recovery(log *slog.Logger) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tw := &trackingWriter{ResponseWriter: w}
			defer func() {
				v := recover()
				if v == nil {
					return
				}
				if v == http.ErrAbortHandler {
					panic(v)
				}
				log.ErrorContext(r.Context(), "pânico em handler",
					"metodo", r.Method, "caminho", r.URL.Path, "valor", fmt.Sprint(v), "pilha", string(debug.Stack()))
				if !tw.started {
					httpx.InternalError(tw)
				}
			}()
			next.ServeHTTP(tw, r)
		})
	}
}

// SecurityOptions configura SecurityHeaders.
type SecurityOptions struct {
	// CSP substitui a Content-Security-Policy; vazio usa DefaultCSP.
	CSP string
	// HSTSMaxAge liga Strict-Transport-Security quando > 0. Deixe zero em dev (HTTP).
	HSTSMaxAge time.Duration
}

// SecurityHeaders define os cabeçalhos antes de chamar o próximo handler, então eles
// saem também em respostas de erro.
func SecurityHeaders(o SecurityOptions) httpx.Middleware {
	csp := o.CSP
	if csp == "" {
		csp = DefaultCSP
	}
	var hsts string
	if o.HSTSMaxAge > 0 {
		hsts = "max-age=" + strconv.FormatInt(int64(o.HSTSMaxAge/time.Second), 10) + "; includeSubDomains"
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
			h.Set("Content-Security-Policy", csp)
			if hsts != "" {
				h.Set("Strict-Transport-Security", hsts)
			}
			next.ServeHTTP(w, r)
		})
	}
}

// LimitBodyMiddleware é o teto global de corpo para rotas que não passam pelo httpx.Decode.
// O limite em si vive em httpx.LimitBody.
func LimitBodyMiddleware(max int64) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			httpx.LimitBody(w, r, max)
			next.ServeHTTP(w, r)
		})
	}
}
