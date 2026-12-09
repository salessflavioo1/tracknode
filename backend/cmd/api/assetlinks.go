package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// AndroidLink autoriza o app Android a abrir os links do QR (https://host/v/{id}) sem perguntar ao usuário.
// O Android baixa /.well-known/assetlinks.json do domínio e confere o pacote e a impressão digital do certificado.
type AndroidLink struct {
	Package      string
	Fingerprints []string // SHA-256 do certificado de assinatura, "AA:BB:...", 32 pares
}

var sha256Fingerprint = regexp.MustCompile(`^([0-9A-F]{2}:){31}[0-9A-F]{2}$`)

// parseAndroidLink lê ANDROID_APP_PACKAGE e ANDROID_CERT_SHA256 (vírgula separa várias, ex.: upload e Play App Signing).
// Sem impressões digitais devolve nil: o endereço responde 404 e o app abre pelo seletor do sistema.
func parseAndroidLink(pkg, fingerprints string) (*AndroidLink, error) {
	var fps []string
	for _, part := range strings.Split(fingerprints, ",") {
		fp := strings.ToUpper(strings.TrimSpace(part))
		if fp == "" {
			continue
		}
		if !sha256Fingerprint.MatchString(fp) {
			return nil, fmt.Errorf("ANDROID_CERT_SHA256: %q não é um SHA-256 no formato AA:BB:... (32 pares)", part)
		}
		fps = append(fps, fp)
	}
	if len(fps) == 0 {
		return nil, nil
	}
	if pkg = strings.TrimSpace(pkg); pkg == "" {
		pkg = "com.tracknode.app"
	}
	return &AndroidLink{Package: pkg, Fingerprints: fps}, nil
}

type assetLink struct {
	Relation []string `json:"relation"`
	Target   struct {
		Namespace    string   `json:"namespace"`
		PackageName  string   `json:"package_name"`
		Fingerprints []string `json:"sha256_cert_fingerprints"`
	} `json:"target"`
}

func assetlinksHandler(l *AndroidLink) http.Handler {
	if l == nil {
		return http.NotFoundHandler()
	}
	var doc assetLink
	doc.Relation = []string{"delegate_permission/common.handle_all_urls"}
	doc.Target.Namespace, doc.Target.PackageName, doc.Target.Fingerprints = "android_app", l.Package, l.Fingerprints
	// Serializa uma vez e escreve direto: o httpx.JSON força "no-store" (certo para a API), e aqui o Android
	// precisa poder guardar em cache a verificação do domínio. Os cabeçalhos têm de vir ANTES de escrever.
	body, err := json.Marshal([]assetLink{doc})
	if err != nil {
		panic(err) // estrutura fixa: não falha
	}
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(body)
	})
}
