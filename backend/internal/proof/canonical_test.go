package proof

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Vetor fixo da v1: se este teste quebrar, todos os hashes v1 já gravados e on-chain deixam de conferir.
// Mudar a canonização exige versão nova e decisão no knowledge-graph, não edição deste vetor.
func TestCanonicalVetorFixo(t *testing.T) {
	lat, lon := int64(-253070), int64(-4430680)
	e := EventData{
		EventID: "11111111-1111-4111-a111-111111111111", ProductID: "22222222-2222-4222-a222-222222222222",
		Status: "ARRIVED_AT_HUB", Location: "CD São Luís <doca 2> & cia", Description: "",
		OccurredAt: time.Date(2026, 12, 5, 11, 32, 10, 123456000, time.FixedZone("BRT", -3*3600)),
		LatitudeE5: &lat, LongitudeE5: &lon,
		// Na v1, produto e PrevHash não entram: preenchê-los não pode mudar nada.
		Product:  ProductData{Name: "ignorado", SKU: "ignorado"},
		PrevHash: strings.Repeat("ab", 32),
	}
	wantJSON := `{"v":1,"eventId":"11111111-1111-4111-a111-111111111111","productId":"22222222-2222-4222-a222-222222222222","status":"ARRIVED_AT_HUB","location":"CD São Luís <doca 2> & cia","description":"","occurredAt":"2026-12-05T14:32:10.123456Z","latitudeE5":-253070,"longitudeE5":-4430680}`
	got, err := Canonical(CanonicalV1, e)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != wantJSON {
		t.Fatalf("canônico mudou:\n got: %s\nwant: %s", got, wantJSON)
	}
	h, err := ComputeHash(CanonicalV1, e)
	if err != nil {
		t.Fatal(err)
	}
	const wantHash = "bc225660374d0d4dc982788ff1d823b609c8b32c86a43da5f333b29b26c2fe2b" // conferido com sha256sum
	if h.Hex() != wantHash {
		t.Fatalf("hash = %s", h.Hex())
	}
}

// Vetor fixo da v2 (decisão prova-v2-encadeada): mesmas regras do vetor da v1.
func TestCanonicalV2VetorFixo(t *testing.T) {
	lat, lon := int64(-253070), int64(-4430680)
	e := EventData{
		EventID: "11111111-1111-4111-a111-111111111111", ProductID: "22222222-2222-4222-a222-222222222222",
		Status: "ARRIVED_AT_HUB", Location: "CD São Luís <doca 2> & cia", Description: "",
		OccurredAt: time.Date(2026, 12, 5, 11, 32, 10, 123456000, time.FixedZone("BRT", -3*3600)),
		LatitudeE5: &lat, LongitudeE5: &lon,
		Product:  ProductData{Name: "Café Especial", SKU: "CAF-001", Origin: "Cerrado Mineiro", LotCode: "L-2026-12"},
		PrevHash: "BC225660374D0D4DC982788FF1D823B609C8B32C86A43DA5F333B29B26C2FE2B", // maiúsculas viram minúsculas
	}
	wantJSON := `{"v":2,"eventId":"11111111-1111-4111-a111-111111111111","productId":"22222222-2222-4222-a222-222222222222","productName":"Café Especial","productSku":"CAF-001","productOrigin":"Cerrado Mineiro","productLotCode":"L-2026-12","productDescription":"","status":"ARRIVED_AT_HUB","location":"CD São Luís <doca 2> & cia","description":"","occurredAt":"2026-12-05T14:32:10.123456Z","latitudeE5":-253070,"longitudeE5":-4430680,"prevHash":"bc225660374d0d4dc982788ff1d823b609c8b32c86a43da5f333b29b26c2fe2b"}`
	got, err := Canonical(CanonicalV2, e)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != wantJSON {
		t.Fatalf("canônico mudou:\n got: %s\nwant: %s", got, wantJSON)
	}
	h, err := ComputeHash(CanonicalV2, e)
	if err != nil {
		t.Fatal(err)
	}
	const wantHash = "d981fc46dd8a9cf481bb8a04c13d8aff149f2ca0c1d1652e4c4e569e2c9bca32" // conferido com sha256sum
	if h.Hex() != wantHash {
		t.Fatalf("hash = %s", h.Hex())
	}
}

// Na v2, cada campo do produto e o elo anterior mudam o hash.
func TestCanonicalV2CobreProdutoEElo(t *testing.T) {
	base, err := ComputeHash(CanonicalV2, sampleEvent())
	if err != nil {
		t.Fatal(err)
	}
	muda := map[string]func(e *EventData){
		"nome":       func(e *EventData) { e.Product.Name = "Café Comum" },
		"sku":        func(e *EventData) { e.Product.SKU = "CAF-002" },
		"origem":     func(e *EventData) { e.Product.Origin = "Sul de Minas" },
		"lote":       func(e *EventData) { e.Product.LotCode = "L-2026-11" },
		"descrição":  func(e *EventData) { e.Product.Description = "outra" },
		"elo":        func(e *EventData) { e.PrevHash = strings.Repeat("0", 64) },
		"sem elo":    func(e *EventData) { e.PrevHash = "" },
		"status":     func(e *EventData) { e.Status = "STORED" },
		"localidade": func(e *EventData) { e.Location = "Outra" },
	}
	for name, mut := range muda {
		t.Run(name, func(t *testing.T) {
			e := sampleEvent()
			e.PrevHash = strings.Repeat("ab", 32)
			if name == "sem elo" {
				base2, _ := ComputeHash(CanonicalV2, e)
				mut(&e)
				if h, _ := ComputeHash(CanonicalV2, e); h == base2 {
					t.Fatal("tirar o elo não mudou o hash")
				}
				return
			}
			mut(&e)
			if h, _ := ComputeHash(CanonicalV2, e); h == base {
				t.Fatalf("mudar %s não mudou o hash", name)
			}
		})
	}
}

func TestCanonicalIgnoraFusoDoInstante(t *testing.T) {
	for _, v := range []int{CanonicalV1, CanonicalV2, CanonicalV3} {
		a := sampleEvent()
		b := sampleEvent()
		b.OccurredAt = a.OccurredAt.In(time.FixedZone("BRT", -3*3600))
		ha, _ := ComputeHash(v, a)
		hb, _ := ComputeHash(v, b)
		if ha != hb {
			t.Fatalf("v%d: mesmo instante em fusos diferentes gerou hashes diferentes", v)
		}
	}
}

func TestCanonicalRejeitaEntradaInvalida(t *testing.T) {
	lat := int64(1)
	tests := map[string]struct {
		version int
		mut     func(e *EventData)
	}{
		"sem eventId":         {CanonicalV2, func(e *EventData) { e.EventID = "" }},
		"sem status":          {CanonicalV2, func(e *EventData) { e.Status = " " }},
		"sem data":            {CanonicalV2, func(e *EventData) { e.OccurredAt = time.Time{} }},
		"latitude sem longit": {CanonicalV2, func(e *EventData) { e.LatitudeE5 = &lat }},
		"v1 sem eventId":      {CanonicalV1, func(e *EventData) { e.EventID = "" }},
		"v2 sem nome":         {CanonicalV2, func(e *EventData) { e.Product.Name = "" }},
		"v2 sem sku":          {CanonicalV2, func(e *EventData) { e.Product.SKU = " " }},
		"v2 elo malformado":   {CanonicalV2, func(e *EventData) { e.PrevHash = "xyz" }},
		"v3 sem empresa":      {CanonicalV3, func(e *EventData) { e.Product.CompanyID = "" }},
		"v3 elo malformado":   {CanonicalV3, func(e *EventData) { e.PrevHash = "xyz" }},
		"versão desconhecida": {99, func(*EventData) {}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			e := sampleEvent()
			tc.mut(&e)
			if _, err := Canonical(tc.version, e); !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf("erro = %v, quero ErrInvalidEvent", err)
			}
		})
	}
}

func TestParseHashRoundTrip(t *testing.T) {
	h, _ := ComputeHash(CanonicalV2, sampleEvent())
	back, err := ParseHash(h.Hex())
	if err != nil || back != h {
		t.Fatalf("round-trip falhou: %v", err)
	}
	if _, err := ParseHash("abc"); err == nil {
		t.Fatal("hash curto deveria falhar")
	}
}

// Vetor fixo da v3 (decisão prova-v3-itens): mesmas regras dos vetores anteriores.
func TestCanonicalV3VetorFixo(t *testing.T) {
	lat, lon := int64(-253070), int64(-4430680)
	e := EventData{
		EventID: "11111111-1111-4111-a111-111111111111", ProductID: "22222222-2222-4222-a222-222222222222",
		Status: "STORED", Location: "Ateliê <1> & cia", OccurredAt: time.Date(2026, 12, 5, 14, 32, 10, 123456000, time.UTC),
		LatitudeE5: &lat, LongitudeE5: &lon,
		Product: ProductData{
			Name: "Jaqueta X", SKU: "JAQX-0007", Origin: "São Paulo, SP", Description: "Sarja",
			CompanyID: "33333333-3333-4333-a333-333333333333", Collection: "Inverno", ModelCode: "JAQX", Serial: 7, EditionSize: 50,
			Attributes: `[{"name":"Tamanho","value":"M"}]`,
		},
		PrevHash: "BC225660374D0D4DC982788FF1D823B609C8B32C86A43DA5F333B29B26C2FE2B",
	}
	const wantJSON = `{"v":3,"eventId":"11111111-1111-4111-a111-111111111111","companyId":"33333333-3333-4333-a333-333333333333","productId":"22222222-2222-4222-a222-222222222222","productName":"Jaqueta X","productSku":"JAQX-0007","productOrigin":"São Paulo, SP","productLotCode":"","productDescription":"Sarja","productCollection":"Inverno","productModelCode":"JAQX","productSerial":7,"productEditionSize":50,"productAttributes":"[{\"name\":\"Tamanho\",\"value\":\"M\"}]","status":"STORED","location":"Ateliê <1> & cia","description":"","occurredAt":"2026-12-05T14:32:10.123456Z","latitudeE5":-253070,"longitudeE5":-4430680,"prevHash":"bc225660374d0d4dc982788ff1d823b609c8b32c86a43da5f333b29b26c2fe2b"}`
	got, err := Canonical(CanonicalV3, e)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != wantJSON {
		t.Fatalf("canônico mudou:\n got: %s\nwant: %s", got, wantJSON)
	}
	h, err := ComputeHash(CanonicalV3, e)
	if err != nil {
		t.Fatal(err)
	}
	const wantHash = "385ee76c0f93596117e7ae2fedf3f6814f3c37ba4739ccce7b5bd42bb4f5711e" // conferido com sha256sum
	if h.Hex() != wantHash {
		t.Fatalf("hash = %s", h.Hex())
	}
}

func TestCanonicalV3CobreEmpresaEItem(t *testing.T) {
	base, err := ComputeHash(CanonicalV3, sampleEvent())
	if err != nil {
		t.Fatal(err)
	}
	for name, mut := range map[string]func(p *ProductData){
		"empresa":   func(p *ProductData) { p.CompanyID = "emp-2" },
		"nome":      func(p *ProductData) { p.Name = "x" },
		"código":    func(p *ProductData) { p.SKU = "x" },
		"origem":    func(p *ProductData) { p.Origin = "x" },
		"lote":      func(p *ProductData) { p.LotCode = "x" },
		"descrição": func(p *ProductData) { p.Description = "x" },
		"coleção":   func(p *ProductData) { p.Collection = "x" },
		"modelo":    func(p *ProductData) { p.ModelCode = "x" },
		"número":    func(p *ProductData) { p.Serial = 9 },
		"tiragem":   func(p *ProductData) { p.EditionSize = 9 },
		"atributos": func(p *ProductData) { p.Attributes = "[]" },
	} {
		e := sampleEvent()
		mut(&e.Product)
		if h, _ := ComputeHash(CanonicalV3, e); h == base {
			t.Errorf("mudar %s não mudou o hash", name)
		}
	}
}
