package main

import (
	"net/http"
	"net/netip"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/auth"
	"github.com/salessflavioo1/tracknode/backend/internal/catalog"
	"github.com/salessflavioo1/tracknode/backend/internal/company"
	"github.com/salessflavioo1/tracknode/backend/internal/event"
	"github.com/salessflavioo1/tracknode/backend/internal/ownership"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
	"github.com/salessflavioo1/tracknode/backend/internal/product"
	"github.com/salessflavioo1/tracknode/backend/internal/proof"
	"github.com/salessflavioo1/tracknode/backend/internal/verification"
)

// routeOpts reúne a política de abuso e de origem; o zero value é "sem limite, sem CORS".
type routeOpts struct {
	RateLimit      bool
	TrustedProxies []netip.Prefix // proxies reversos cujo X-Forwarded-For é confiável
	CORSOrigins    []string
	AndroidLink    *AndroidLink
	ChainID        int64 // ETH_CHAIN_ID; 0 com a blockchain desligada
}

// Limites por janela. Login é o mais apertado: tentativa de senha é o ataque mais barato.
const (
	loginPerIP = 10 // por minuto
	// senhas erradas por 15 minutos, por par (IP ou bloco IPv6 /64, e-mail); só a falha conta, então
	// ninguém trava o login de outra pessoa a partir de outra origem
	loginFailuresPerEmail = 10
	refreshPerIP          = 30  // por minuto
	publicPerIP           = 60  // por minuto
	photosPerIP           = 120 // por minuto; à parte, para a foto não gastar o limite da verificação
	emailCodesPerIP       = 10  // por minuto: pedir e conferir código de e-mail
	// e-mails de código por dia (o balde se refaz aos poucos). O total cabe no plano grátis do Brevo (300); reveja ao trocar de plano.
	codeSendsPerPair = 5
	codeSendsPerIP   = 30
	codeSendsTotal   = 200
	// códigos secretos e convites errados por 15 minutos. O do item é folgado: o id é público, e um limite curto
	// deixaria qualquer um impedir o dono de assumir. Com 60 bits por código, nenhum deles precisa ser justo.
	wrongCodesPerAccount = 10
	wrongCodesPerIP      = 20
	wrongCodesPerItem    = 50
)

// routes monta o roteador. Leitura exige login na equipe de uma empresa; escrita exige ADMIN ou OPERATOR; a posse,
// conta de cliente; só a verificação pública, o cadastro de cliente e as rotas de sessão dispensam token.
func (a *app) routes(opts routeOpts) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.Handle("GET /.well-known/assetlinks.json", assetlinksHandler(opts.AndroidLink))

	var authOpts []auth.HandlerOption
	publicGuard := func(next http.Handler) http.Handler { return next }
	photoGuard := publicGuard
	var codeLimits ownership.Limits
	if opts.RateLimit {
		ip := httpx.ByIP(opts.TrustedProxies)
		authOpts = append(authOpts,
			auth.WithLoginGuard(httpx.RateLimit(httpx.NewRateLimiter(loginPerIP, time.Minute), ip)),
			auth.WithRefreshGuard(httpx.RateLimit(httpx.NewRateLimiter(refreshPerIP, time.Minute), ip)),
			auth.WithCodeGuard(httpx.RateLimit(httpx.NewRateLimiter(emailCodesPerIP, time.Minute), ip)),
			auth.WithCodeSends(auth.CodeSends{
				PerPair: httpx.NewRateLimiter(codeSendsPerPair, 24*time.Hour), PerOrigin: httpx.NewRateLimiter(codeSendsPerIP, 24*time.Hour),
				Total: httpx.NewRateLimiter(codeSendsTotal, 24*time.Hour), OriginOf: ip,
			}),
			auth.WithLoginFailureLimiter(httpx.NewRateLimiter(loginFailuresPerEmail, 15*time.Minute), ip),
		)
		publicGuard = httpx.RateLimit(httpx.NewRateLimiter(publicPerIP, time.Minute), ip)
		photoGuard = httpx.RateLimit(httpx.NewRateLimiter(photosPerIP, time.Minute), ip)
		codeLimits = ownership.Limits{
			Account: httpx.NewRateLimiter(wrongCodesPerAccount, 15*time.Minute), Origin: httpx.NewRateLimiter(wrongCodesPerIP, 15*time.Minute),
			Item: httpx.NewRateLimiter(wrongCodesPerItem, 15*time.Minute), OriginOf: ip,
		}
	}

	authHandler := auth.NewHandler(a.users, authOpts...)
	authHandler.Register(mux)
	guards := authHandler.Guards()
	read := guards.Read   // só a equipe, e só os dados da própria empresa (decisão empresas-isoladas)
	write := guards.Write // perfil conferido no banco a cada gravação (decisão perfil-conferido-no-banco)

	company.NewHandler(a.companies, companyOf).Register(mux, read, guards.Admin, guards.Platform)
	catalogHandler := catalog.NewHandler(a.catalog, companyOf)
	catalogHandler.Register(mux, read, write)
	catalogHandler.RegisterPublic(mux, photoGuard)
	product.NewHandler(a.products, companyOf).Register(mux, read, write)
	event.NewHandler(a.events, companyOf).Register(mux, read, write)
	ownership.NewHandler(a.ownership, companyOf, userOf, codeLimits).Register(mux, read, write, guards.Customer)
	proof.NewHandler(a.proofs, opts.ChainID, companyOf).Register(mux, read)
	verification.NewHandler(a.verify, opts.ChainID).Register(mux, publicGuard)

	// Recuperação de pânico e cabeçalhos de segurança são aplicados por fora, em main.go (httpserver).
	// 404/405 do mux saem no envelope JSON da API, como todo erro (docs/api.md).
	return httpx.CORS(opts.CORSOrigins)(httpx.RouteErrorsAsJSON(mux))
}
