package main

import (
	"strings"
	"testing"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestLoadConfig(t *testing.T) {
	base := map[string]string{"DB_DRIVER": "mariadb", "DB_DSN": "u:p@tcp(h)/d", "AUTH_JWT_SECRET": "0123456789abcdef0123456789abcdef"}
	with := func(kv ...string) map[string]string {
		m := map[string]string{}
		for k, v := range base {
			m[k] = v
		}
		for i := 0; i < len(kv); i += 2 {
			m[kv[i]] = kv[i+1]
		}
		return m
	}
	tests := []struct {
		name    string
		env     map[string]string
		wantErr string
	}{
		{"mínimo válido", with(), ""},
		{"driver desconhecido", with("DB_DRIVER", "oracle"), "não suportado"},
		{"sem DSN", with("DB_DSN", ""), "DB_DSN"},
		{"chave JWT curta", with("AUTH_JWT_SECRET", "curta"), "AUTH_JWT_SECRET"},
		{"sem chave JWT", with("AUTH_JWT_SECRET", ""), "AUTH_JWT_SECRET"},
		{"TTL de acesso longo demais", with("AUTH_ACCESS_TTL", "24h"), "AUTH_ACCESS_TTL"},
		{"TTL de refresh curto demais", with("AUTH_REFRESH_TTL", "10m"), "AUTH_REFRESH_TTL"},
		{"proxy inválido", with("TRUSTED_PROXIES", "10.0.0.0/8, lixo"), "TRUSTED_PROXIES"},
		{"origem com curinga", with("CORS_ALLOWED_ORIGINS", "https://*.tracknode.example"), "CORS_ALLOWED_ORIGINS"},
		{"origem só '*'", with("CORS_ALLOWED_ORIGINS", "*"), "CORS_ALLOWED_ORIGINS"},
		{"origem com caminho", with("CORS_ALLOWED_ORIGINS", "https://a.example/app"), "CORS_ALLOWED_ORIGINS"},
		{"origem sem esquema", with("CORS_ALLOWED_ORIGINS", "a.example"), "CORS_ALLOWED_ORIGINS"},
		{"origem ftp", with("CORS_ALLOWED_ORIGINS", "ftp://a.example"), "CORS_ALLOWED_ORIGINS"},
		{"proxies e origens válidos", with("TRUSTED_PROXIES", "10.0.0.0/8, 192.168.1.5, ::1", "CORS_ALLOWED_ORIGINS", "https://A.example, http://localhost:5173/"), ""},
		{"impressão digital inválida", with("ANDROID_CERT_SHA256", "AB:CD"), "ANDROID_CERT_SHA256"},
		{"impressão digital válida", with("ANDROID_CERT_SHA256", strings.Repeat("AB:", 31)+"AB"), ""},
		{"intervalo ruim", with("PROOF_RETRY_INTERVAL", "0s"), "PROOF_RETRY_INTERVAL"},
		{"admin sem senha", with("ADMIN_EMAIL", "a@b.example"), "juntos"},
		{"e-mail sem remetente", with("SMTP_HOST", "smtp.example"), "MAIL_FROM"},
		{"e-mail com usuário sem senha", with("SMTP_HOST", "smtp.example", "MAIL_FROM", "a@b.example", "SMTP_USERNAME", "u"), "SMTP_PASSWORD"},
		{"porta de e-mail ruim", with("SMTP_HOST", "smtp.example", "MAIL_FROM", "a@b.example", "SMTP_PORT", "x"), "SMTP_PORT"},
		{"e-mail completo", with("SMTP_HOST", "smtp.example", "MAIL_FROM", "a@b.example", "SMTP_USERNAME", "u", "SMTP_PASSWORD", "p"), ""},
		{"blockchain sem chave", with("ETH_RPC_URL", "http://x", "ETH_CONTRACT_ADDRESS", "0x1"), "ETH_PRIVATE_KEY"},
		{"blockchain completa", with("ETH_RPC_URL", "http://x", "ETH_CONTRACT_ADDRESS", "0x1", "ETH_PRIVATE_KEY", "ab", "ETH_CHAIN_ID", "11155111"), ""},
		{"blockchain sem chain id não assume a mainnet", with("ETH_RPC_URL", "http://x", "ETH_CONTRACT_ADDRESS", "0x1", "ETH_PRIVATE_KEY", "ab"), "ETH_CHAIN_ID"},
		{"chain id ruim", with("ETH_RPC_URL", "http://x", "ETH_CONTRACT_ADDRESS", "0x1", "ETH_PRIVATE_KEY", "ab", "ETH_CHAIN_ID", "-1"), "ETH_CHAIN_ID"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := loadConfig(env(tc.env))
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("erro = %v, quero conter %q", err, tc.wantErr)
			}
		})
	}
	t.Run("padrões e dialeto", func(t *testing.T) {
		cfg, _ := loadConfig(env(with()))
		if cfg.Dialect != db.MySQL || cfg.HTTPAddr != ":8080" || !cfg.AutoMigrate || cfg.RetryInterval != 30*time.Second || cfg.Chain != nil || cfg.AccessTTL != 15*time.Minute || cfg.RefreshTTL != 720*time.Hour || !cfg.RateLimit || len(cfg.TrustedProxy) != 0 || len(cfg.CORSOrigins) != 0 {
			t.Fatalf("cfg=%+v", cfg)
		}
	})
}

func TestProxiesEOrigensNormalizados(t *testing.T) {
	cfg, err := loadConfig(env(map[string]string{"DB_DRIVER": "postgres", "DB_DSN": "x", "AUTH_JWT_SECRET": "0123456789abcdef0123456789abcdef",
		"TRUSTED_PROXIES": "10.1.2.3/8, 192.168.1.5, ::ffff:10.0.0.9", "CORS_ALLOWED_ORIGINS": "https://A.Example, http://localhost:5173/", "RATE_LIMIT": "false"}))
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, p := range cfg.TrustedProxy {
		got = append(got, p.String())
	}
	if len(got) != 3 || got[0] != "10.0.0.0/8" || got[1] != "192.168.1.5/32" || got[2] != "10.0.0.9/32" {
		t.Fatalf("proxies = %v (CIDR vira máscara; IP solto vira /32; IPv4 mapeado é normalizado)", got)
	}
	if len(cfg.CORSOrigins) != 2 || cfg.CORSOrigins[0] != "https://a.example" || cfg.CORSOrigins[1] != "http://localhost:5173" {
		t.Fatalf("origens = %v", cfg.CORSOrigins)
	}
	if cfg.RateLimit {
		t.Fatal("RATE_LIMIT=false deveria desligar")
	}
}
