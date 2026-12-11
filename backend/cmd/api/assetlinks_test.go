package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpserver"
)

var fpA = strings.Repeat("AB:", 31) + "AB"
var fpB = strings.Repeat("0F:", 31) + "0F"

func TestParseAndroidLink(t *testing.T) {
	t.Run("sem impressões digitais desliga o recurso", func(t *testing.T) {
		for _, in := range []string{"", "  ", " , "} {
			l, err := parseAndroidLink("com.x", in)
			if l != nil || err != nil {
				t.Fatalf("%q -> %v %v", in, l, err)
			}
		}
	})
	t.Run("aceita várias, normaliza caixa e usa o pacote padrão", func(t *testing.T) {
		l, err := parseAndroidLink("", strings.ToLower(fpA)+" , "+fpB)
		if err != nil || l == nil || l.Package != "com.tracknode.app" || len(l.Fingerprints) != 2 || l.Fingerprints[0] != fpA {
			t.Fatalf("l=%+v err=%v", l, err)
		}
	})
	t.Run("recusa o que não é SHA-256 no formato do Android", func(t *testing.T) {
		for _, bad := range []string{"AB:CD", strings.Repeat("AB", 32), strings.Repeat("AB:", 32) + "AB", strings.Repeat("ZZ:", 31) + "ZZ", fpA + "," + "lixo"} {
			if _, err := parseAndroidLink("", bad); err == nil || !strings.Contains(err.Error(), "ANDROID_CERT_SHA256") {
				t.Fatalf("%q deveria ser recusado: %v", bad, err)
			}
		}
	})
}

func TestAssetlinksHandler(t *testing.T) {
	t.Run("desligado responde 404", func(t *testing.T) {
		w := httptest.NewRecorder()
		assetlinksHandler(nil).ServeHTTP(w, httptest.NewRequest("GET", "/.well-known/assetlinks.json", nil))
		if w.Code != http.StatusNotFound {
			t.Fatalf("status %d", w.Code)
		}
	})
	t.Run("formato que o Android exige", func(t *testing.T) {
		rec := httptest.NewRecorder()
		assetlinksHandler(&AndroidLink{Package: "com.tracknode.app", Fingerprints: []string{fpA, fpB}}).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		w := rec.Result() // o que foi de fato enviado (Header() do gravador é o mapa vivo e esconde cabeçalho tardio)
		defer w.Body.Close()
		if w.StatusCode != 200 || !strings.HasPrefix(w.Header.Get("Content-Type"), "application/json") {
			t.Fatalf("status %d tipo %q", w.StatusCode, w.Header.Get("Content-Type"))
		}
		if cc := w.Header.Get("Cache-Control"); cc != "public, max-age=3600" {
			t.Fatalf("Cache-Control = %q", cc)
		}
		var got []struct {
			Relation []string `json:"relation"`
			Target   struct {
				Namespace    string   `json:"namespace"`
				PackageName  string   `json:"package_name"`
				Fingerprints []string `json:"sha256_cert_fingerprints"`
			} `json:"target"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got) != 1 {
			t.Fatalf("corpo: %s (%v)", rec.Body, err)
		}
		g := got[0]
		if g.Relation[0] != "delegate_permission/common.handle_all_urls" || g.Target.Namespace != "android_app" || g.Target.PackageName != "com.tracknode.app" || len(g.Target.Fingerprints) != 2 {
			t.Fatalf("conteúdo: %+v", g)
		}
	})
}

func TestAssetlinksNaRotaReal(t *testing.T) {
	a := &app{}
	// Os cabeçalhos de segurança vêm da composição de main.go, não de routes().
	routes := a.routes(nilLogger(), routeOpts{AndroidLink: &AndroidLink{Package: "com.tracknode.app", Fingerprints: []string{fpA}}})
	srv := httptest.NewServer(httpserver.SecurityHeaders(httpserver.SecurityOptions{})(routes))
	defer srv.Close()
	res, err := http.Get(srv.URL + "/.well-known/assetlinks.json")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("status %d", res.StatusCode)
	}
	if cc := res.Header.Get("Cache-Control"); cc != "public, max-age=3600" {
		t.Fatalf("Cache-Control NA REDE = %q", cc)
	}
	if res.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("deveria passar pelos cabeçalhos de segurança como as demais rotas")
	}
}

func nilLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }
