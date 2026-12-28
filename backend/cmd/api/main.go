package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	backenddb "github.com/salessflavioo1/tracknode/backend/db"
	"github.com/salessflavioo1/tracknode/backend/internal/auth"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/files"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpserver"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/mailer"
	"github.com/salessflavioo1/tracknode/backend/internal/proof"
)

// maxRequestBody é o teto global; cada handler aplica seu limite menor via httpx.Decode.
const maxRequestBody = 1 << 20

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("encerrando com erro", "erro", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	conn, err := db.Open(ctx, cfg.Dialect, cfg.DSN)
	if err != nil {
		return err
	}
	defer conn.Close()
	if cfg.AutoMigrate {
		if err := db.Migrate(ctx, conn, cfg.Dialect, backenddb.Migrations); err != nil {
			return err
		}
	}

	var chain proof.ChainRegistry
	if cfg.Chain != nil {
		var closeChain func()
		if chain, closeChain, err = newChain(ctx, *cfg.Chain); err != nil {
			return err
		}
		defer closeChain()
	} else {
		log.Warn("ETH_RPC_URL ausente: integração com a blockchain desligada, provas ficam pendentes")
	}

	tokens, err := auth.NewJWTAccessTokens(cfg.JWTSecret)
	if err != nil {
		return err
	}
	a, err := newApp(cfg.Dialect, db.NewManager(conn), chain, authOpts{
		Hasher: auth.NewBcryptHasher(), Tokens: tokens, AccessTTL: cfg.AccessTTL, RefreshTTL: cfg.RefreshTTL, CodeKey: cfg.JWTSecret,
	})
	if err != nil {
		return err
	}
	// Pasta com defeito desliga só as fotos: não pode derrubar a página pública nem a operação das empresas.
	if cfg.PhotosDir == "" {
		log.Warn("PHOTOS_DIR ausente: fotos dos modelos desligadas")
	} else if disk, err := files.NewDisk(cfg.PhotosDir); err != nil {
		log.Error("fotos dos modelos desligadas: pasta sem acesso", "erro", err)
	} else {
		defer func() { _ = disk.Close() }()
		a.catalog.WithPhotos(catalogPhotos{disk})
	}

	if cfg.Mail == nil {
		log.Warn("SMTP_HOST ausente: cadastro de cliente e troca de senha por e-mail desligados")
	} else {
		sender, err := mailer.NewSMTP(*cfg.Mail)
		if err != nil {
			return err
		}
		queue := mailer.NewQueue(sender, log)
		go queue.Run(ctx)
		a.users.WithMailer(authMailer{queue})
	}

	if created, err := a.bootstrapAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		return err
	} else if created {
		log.Info("administrador inicial criado", "email", cfg.AdminEmail)
	}

	if created, err := a.bootstrapPlatform(ctx, cfg.PlatformEmail, cfg.PlatformPassword); errors.Is(err, auth.ErrEmailConflict) {
		// Erro de configuração que não pode derrubar a página pública nem a operação das empresas.
		log.Error("conta da plataforma não criada: PLATFORM_EMAIL já é de uma conta de empresa; use outro e-mail")
	} else if err != nil {
		return err
	} else if created {
		log.Info("conta da plataforma criada")
	}

	go a.retryProofs(ctx, log, cfg.RetryInterval)
	go a.purgeCodes(ctx, log)

	var chainID int64 // a página pública leva ao explorador da rede das provas
	if cfg.Chain != nil {
		chainID = cfg.Chain.ChainID
	}

	// De fora para dentro: Recovery → SecurityHeaders → teto de corpo → roteador (CORS, limite de
	// taxa e autenticação por rota). Recovery e cabeçalhos por fora cobrem qualquer resposta de erro.
	handler := httpx.Chain(
		a.routes(routeOpts{RateLimit: cfg.RateLimit, TrustedProxies: cfg.TrustedProxy, CORSOrigins: cfg.CORSOrigins, AndroidLink: cfg.AndroidLink, ChainID: chainID}),
		httpserver.Recovery(log),
		httpserver.SecurityHeaders(httpserver.SecurityOptions{HSTSMaxAge: cfg.HSTSMaxAge}),
		httpserver.LimitBodyMiddleware(maxRequestBody),
	)
	srv := httpserver.New(handler, httpserver.Options{Addr: cfg.HTTPAddr})

	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	log.Info("API no ar", "addr", cfg.HTTPAddr, "dialeto", cfg.Dialect, "blockchain", cfg.Chain != nil, "limiteDeTaxa", cfg.RateLimit, "proxiesConfiaveis", len(cfg.TrustedProxy), "origensCORS", len(cfg.CORSOrigins))

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// purgeCodes apaga de hora em hora os códigos de e-mail vencidos, com o endereço de quem não terminou o cadastro.
func (a *app) purgeCodes(ctx context.Context, log *slog.Logger) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := a.users.PurgeCodes(ctx); err != nil {
				log.Warn("códigos de e-mail vencidos não apagados", "erro", err)
			}
		}
	}
}

// retryProofs reenvia periodicamente as provas pendentes. Falha da blockchain só gera aviso.
func (a *app) retryProofs(ctx context.Context, log *slog.Logger, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			n, err := a.proofs.RetryPending(ctx, 50)
			if err != nil {
				log.Warn("reenvio de provas interrompido", "registradas", n, "erro", err)
			} else if n > 0 {
				log.Info("provas registradas on-chain", "quantidade", n)
			}
		}
	}
}
