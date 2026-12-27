package main

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"net/http"
	"testing"

	"github.com/salessflavioo1/tracknode/backend/internal/company"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/files"
)

// A foto vai do painel à página pública sem mexer na prova (decisão foto-do-modelo).
func TestFotoPontaAPonta(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		w := newCTWorld(t, e)
		disk, err := files.NewDisk(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = disk.Close() })
		w.app.catalog.WithPhotos(catalogPhotos{disk})
		_, model, items := numbered(t, w, w.admin, 1)

		do := func(method, path, tok string, body []byte) (int, http.Header, []byte) {
			t.Helper()
			req, err := http.NewRequest(method, w.c.base+path, bytes.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			if tok != "" {
				req.Header.Set("Authorization", "Bearer "+tok)
			}
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = res.Body.Close() }()
			raw, _ := io.ReadAll(res.Body)
			return res.StatusCode, res.Header, raw
		}
		public := func() map[string]any {
			return w.c.call("GET", "/api/v1/public/verifications/"+items[0], "", nil).Obj(t)
		}

		before := public()
		p := before["product"].(map[string]any)
		if p["photoUrl"] != nil || p["collection"] != "Inverno" || p["serialNumber"].(float64) != 1 || p["editionSize"].(float64) != 50 || p["companyName"] != "Empresa inicial" {
			t.Errorf("produto público = %v", p)
		}
		if a := p["attributes"].([]any); len(a) != 1 || a[0].(map[string]any)["value"] != "M" {
			t.Errorf("características = %v", a)
		}

		var img bytes.Buffer
		if err := png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 10, 10))); err != nil {
			t.Fatal(err)
		}
		photo := "/api/v1/models/" + model + "/photo"
		if code, _, raw := do("PUT", photo, w.oper, img.Bytes()); code != 200 {
			t.Fatalf("enviar = %d %s", code, raw)
		}
		if code, _, _ := do("PUT", photo, w.oper, []byte("não é imagem")); code != 422 {
			t.Errorf("arquivo que não é imagem = %d, quero 422", code)
		}
		if code, _, _ := do("PUT", photo, w.oper, make([]byte, 1<<20+1)); code != 413 {
			t.Errorf("grande demais = %d, quero 413", code)
		}
		after := public()
		url, _ := after["product"].(map[string]any)["photoUrl"].(string)
		if url == "" || after["seal"] != before["seal"] {
			t.Fatalf("depois da foto: url %q, selo %v (antes %v)", url, after["seal"], before["seal"])
		}
		code, h, raw := do("GET", url, "", nil)
		if code != 200 || h.Get("Content-Type") != "image/jpeg" || !bytes.HasPrefix(raw, []byte{0xFF, 0xD8}) {
			t.Errorf("foto pública = %d %s", code, h.Get("Content-Type"))
		}
		other := secondCompany(t, w)
		for _, m := range []string{"PUT", "DELETE"} {
			if code, _, _ := do(m, photo, other, img.Bytes()); code != 404 {
				t.Errorf("%s pela outra empresa = %d, quero 404", m, code)
			}
		}
		if code, _, _ := do("DELETE", photo, w.oper, nil); code != 200 {
			t.Errorf("remover = %d", code)
		}
		if code, _, _ := do("GET", url, "", nil); code != 404 {
			t.Errorf("foto removida = %d, quero 404", code)
		}

		// Cadastro estragado direto no banco nunca pode esconder o selo.
		for _, tc := range []struct{ name, query, value, id, seal string }{
			{"atributos do modelo", `UPDATE product_models SET attributes = ? WHERE id = ?`, "{}", model, before["seal"].(string)},
			{"etapas da empresa", `UPDATE companies SET steps = ? WHERE id = ?`, "{}", company.InitialID, before["seal"].(string)},
			{"atributo do item sem valor", `UPDATE products SET attributes = ? WHERE id = ?`, `[{"name":"Cor"}]`, items[0], "TAMPERED"},
			{"atributo do item nulo", `UPDATE products SET attributes = ? WHERE id = ?`, `[null]`, items[0], "TAMPERED"},
		} {
			e.Exec(t, tc.query, tc.value, tc.id)
			r := w.c.call("GET", "/api/v1/public/verifications/"+items[0], "", nil)
			if r.Status != 200 || r.Obj(t)["seal"] != tc.seal {
				t.Errorf("%s = %d %s, quero 200 e %s", tc.name, r.Status, r.Raw, tc.seal)
				continue
			}
			for _, a := range r.Obj(t)["product"].(map[string]any)["attributes"].([]any) {
				if m, ok := a.(map[string]any); !ok || m["name"] == nil || m["value"] == nil {
					t.Errorf("%s: característica fora do contrato: %v", tc.name, a)
				}
			}
		}

		// Empresa trocada direto no banco: o modelo não é achado nela, e mesmo assim a página responde e acusa.
		e.Exec(t, `UPDATE products SET company_id = (SELECT id FROM companies WHERE name = ?) WHERE id = ?`, "Marca Dois", items[0])
		r := w.c.call("GET", "/api/v1/public/verifications/"+items[0], "", nil)
		if r.Status != 200 || r.Obj(t)["seal"] != "TAMPERED" {
			t.Errorf("item com a empresa trocada = %d %s, quero 200 e TAMPERED", r.Status, r.Raw)
		}
	})
}
