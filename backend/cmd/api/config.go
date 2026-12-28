package main

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/mailer"
)

// Config vem só de variáveis de ambiente; segredos nunca ficam no repositório.
type Config struct {
	HTTPAddr      string
	Dialect       db.Dialect
	DSN           string
	AutoMigrate   bool
	AdminEmail    string // semeia o primeiro ADMIN quando não há usuários
	AdminPassword string
	// conta que cadastra as empresas; opcional, criada na partida se o e-mail ainda não existe
	PlatformEmail    string
	PlatformPassword string
	Chain            *ChainConfig // nil = integração com a blockchain desligada
	RetryInterval    time.Duration
	JWTSecret        []byte
	AccessTTL        time.Duration
	RefreshTTL       time.Duration
	RateLimit        bool
	TrustedProxy     []netip.Prefix
	CORSOrigins      []string
	HSTSMaxAge       time.Duration  // 0 = Strict-Transport-Security desligado (dev em HTTP)
	PhotosDir        string         // pasta das fotos dos modelos; vazia = fotos desligadas
	Mail             *mailer.Config // nil = cadastro de cliente e troca de senha por e-mail desligados
	AndroidLink      *AndroidLink   // nil = /.well-known/assetlinks.json responde 404
}

type ChainConfig struct {
	RPCURL          string
	ContractAddress string
	PrivateKeyHex   string
	ChainID         int64
	// LegacyContracts: contratos anteriores (mesma rede), só leitura, para provas antigas seguirem verificáveis.
	LegacyContracts []string
}

func loadConfig(getenv func(string) string) (Config, error) {
	def := func(k, d string) string {
		if v := getenv(k); v != "" {
			return v
		}
		return d
	}
	cfg := Config{HTTPAddr: def("HTTP_ADDR", ":8080"), AutoMigrate: def("AUTO_MIGRATE", "true") == "true",
		AdminEmail: getenv("ADMIN_EMAIL"), AdminPassword: getenv("ADMIN_PASSWORD"),
		PlatformEmail: getenv("PLATFORM_EMAIL"), PlatformPassword: getenv("PLATFORM_PASSWORD"),
		PhotosDir: getenv("PHOTOS_DIR")}

	d, err := db.ParseDriver(getenv("DB_DRIVER"))
	if err != nil {
		return Config{}, err
	}
	cfg.Dialect = d
	if cfg.DSN = getenv("DB_DSN"); cfg.DSN == "" {
		return Config{}, errors.New("DB_DSN é obrigatório")
	}

	if cfg.RetryInterval, err = time.ParseDuration(def("PROOF_RETRY_INTERVAL", "30s")); err != nil || cfg.RetryInterval < time.Second {
		return Config{}, fmt.Errorf("PROOF_RETRY_INTERVAL inválido (mínimo 1s): %q", getenv("PROOF_RETRY_INTERVAL"))
	}
	if cfg.JWTSecret = []byte(getenv("AUTH_JWT_SECRET")); len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("AUTH_JWT_SECRET é obrigatório e precisa ter pelo menos 32 bytes")
	}
	if cfg.AccessTTL, err = time.ParseDuration(def("AUTH_ACCESS_TTL", "15m")); err != nil || cfg.AccessTTL < time.Minute || cfg.AccessTTL > time.Hour {
		return Config{}, fmt.Errorf("AUTH_ACCESS_TTL inválido (entre 1m e 1h): %q", getenv("AUTH_ACCESS_TTL"))
	}
	if cfg.RefreshTTL, err = time.ParseDuration(def("AUTH_REFRESH_TTL", "720h")); err != nil || cfg.RefreshTTL < time.Hour {
		return Config{}, fmt.Errorf("AUTH_REFRESH_TTL inválido (mínimo 1h): %q", getenv("AUTH_REFRESH_TTL"))
	}
	cfg.RateLimit = def("RATE_LIMIT", "true") != "false"
	if cfg.TrustedProxy, err = parseProxies(getenv("TRUSTED_PROXIES")); err != nil {
		return Config{}, err
	}
	if cfg.CORSOrigins, err = parseOrigins(getenv("CORS_ALLOWED_ORIGINS")); err != nil {
		return Config{}, err
	}
	if cfg.HSTSMaxAge, err = time.ParseDuration(def("HSTS_MAX_AGE", "0")); err != nil || cfg.HSTSMaxAge < 0 {
		return Config{}, fmt.Errorf("HSTS_MAX_AGE inválido (duração >= 0): %q", getenv("HSTS_MAX_AGE"))
	}
	if cfg.AndroidLink, err = parseAndroidLink(getenv("ANDROID_APP_PACKAGE"), getenv("ANDROID_CERT_SHA256")); err != nil {
		return Config{}, err
	}
	if cfg.Mail, err = parseMail(getenv); err != nil {
		return Config{}, err
	}
	if (cfg.PlatformEmail == "") != (cfg.PlatformPassword == "") {
		return Config{}, errors.New("PLATFORM_EMAIL e PLATFORM_PASSWORD devem ser definidos juntos")
	}
	if (cfg.AdminEmail == "") != (cfg.AdminPassword == "") {
		return Config{}, errors.New("ADMIN_EMAIL e ADMIN_PASSWORD devem ser definidos juntos")
	}

	if rpc := getenv("ETH_RPC_URL"); rpc != "" {
		c := &ChainConfig{RPCURL: rpc, ContractAddress: getenv("ETH_CONTRACT_ADDRESS"), PrivateKeyHex: getenv("ETH_PRIVATE_KEY")}
		if c.ContractAddress == "" || c.PrivateKeyHex == "" {
			return Config{}, errors.New("ETH_RPC_URL exige ETH_CONTRACT_ADDRESS e ETH_PRIVATE_KEY")
		}
		// Sem padrão de propósito: a rede decide onde a carteira gasta gás (decisão redes-ethereum-por-ambiente: 11155111 Sepolia, 1 mainnet).
		raw := getenv("ETH_CHAIN_ID")
		if raw == "" {
			return Config{}, errors.New("ETH_RPC_URL exige ETH_CHAIN_ID explícito (ex.: 11155111 para Sepolia, 1 para mainnet)")
		}
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return Config{}, fmt.Errorf("ETH_CHAIN_ID inválido: %q", raw)
		}
		c.ChainID = id
		for _, part := range strings.Split(getenv("ETH_LEGACY_CONTRACTS"), ",") {
			if part = strings.TrimSpace(part); part != "" {
				c.LegacyContracts = append(c.LegacyContracts, part)
			}
		}
		cfg.Chain = c
	}
	return cfg, nil
}

// parseMail lê o servidor de saída. Sem SMTP_HOST, o envio fica desligado; pela metade, a partida falha.
func parseMail(getenv func(string) string) (*mailer.Config, error) {
	c := mailer.Config{Host: getenv("SMTP_HOST"), Port: 587, Username: getenv("SMTP_USERNAME"), Password: getenv("SMTP_PASSWORD"), From: getenv("MAIL_FROM")}
	if c.Host == "" {
		return nil, nil
	}
	if c.From == "" || (c.Username == "") != (c.Password == "") {
		return nil, errors.New("SMTP_HOST exige MAIL_FROM, e SMTP_USERNAME e SMTP_PASSWORD devem ser definidos juntos")
	}
	if raw := getenv("SMTP_PORT"); raw != "" {
		port, err := strconv.Atoi(raw)
		if err != nil || port < 1 || port > 65535 {
			return nil, fmt.Errorf("SMTP_PORT inválido: %q", raw)
		}
		c.Port = port
	}
	return &c, nil
}

// parseProxies aceita CIDRs ou IPs soltos separados por vírgula (ex.: "10.0.0.0/8, 192.168.1.5").
func parseProxies(raw string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if p, err := netip.ParsePrefix(part); err == nil {
			out = append(out, p.Masked())
			continue
		}
		a, err := netip.ParseAddr(part)
		if err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES: %q não é IP nem CIDR", part)
		}
		out = append(out, netip.PrefixFrom(a.Unmap(), a.Unmap().BitLen()))
	}
	return out, nil
}

// parseOrigins aceita só origens exatas (esquema://host[:porta]); curinga não é permitido.
func parseOrigins(raw string) ([]string, error) {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		u, err := url.Parse(part)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil ||
			(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || strings.Contains(u.Host, "*") {
			return nil, fmt.Errorf("CORS_ALLOWED_ORIGINS: %q não é uma origem válida (use esquema://host[:porta], sem curinga)", part)
		}
		out = append(out, strings.ToLower(u.Scheme+"://"+u.Host))
	}
	return out, nil
}
