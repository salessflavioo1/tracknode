package proof

import (
	"errors"
	"testing"
	"time"
)

// Vetor fixo: se este teste quebrar, todos os hashes já gravados e on-chain deixam de conferir.
// Mudar a canonização exige nova canonicalVersion e ADR, não edição deste vetor.
func TestCanonicalVetorFixo(t *testing.T) {
	lat, lon := int64(-253070), int64(-4430680)
	e := EventData{
		EventID: "11111111-1111-4111-a111-111111111111", ProductID: "22222222-2222-4222-a222-222222222222",
		Status: "ARRIVED_AT_HUB", Location: "CD São Luís <doca 2> & cia", Description: "",
		OccurredAt: time.Date(2026, 12, 5, 11, 32, 10, 123456000, time.FixedZone("BRT", -3*3600)),
		LatitudeE5: &lat, LongitudeE5: &lon,
	}
	wantJSON := `{"v":1,"eventId":"11111111-1111-4111-a111-111111111111","productId":"22222222-2222-4222-a222-222222222222","status":"ARRIVED_AT_HUB","location":"CD São Luís <doca 2> & cia","description":"","occurredAt":"2026-12-05T14:32:10.123456Z","latitudeE5":-253070,"longitudeE5":-4430680}`
	got, err := Canonical(e)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != wantJSON {
		t.Fatalf("canônico mudou:\n got: %s\nwant: %s", got, wantJSON)
	}
	h, err := ComputeHash(e)
	if err != nil {
		t.Fatal(err)
	}
	const wantHash = "bc225660374d0d4dc982788ff1d823b609c8b32c86a43da5f333b29b26c2fe2b" // conferido com sha256sum
	if h.Hex() != wantHash {
		t.Fatalf("hash = %s", h.Hex())
	}
}

func TestCanonicalIgnoraFusoDoInstante(t *testing.T) {
	a := sampleEvent()
	b := sampleEvent()
	b.OccurredAt = a.OccurredAt.In(time.FixedZone("BRT", -3*3600))
	ha, _ := ComputeHash(a)
	hb, _ := ComputeHash(b)
	if ha != hb {
		t.Fatal("mesmo instante em fusos diferentes gerou hashes diferentes")
	}
}

func TestCanonicalRejeitaEntradaInvalida(t *testing.T) {
	lat := int64(1)
	tests := map[string]func(e *EventData){
		"sem eventId":         func(e *EventData) { e.EventID = "" },
		"sem status":          func(e *EventData) { e.Status = " " },
		"sem data":            func(e *EventData) { e.OccurredAt = time.Time{} },
		"latitude sem longit": func(e *EventData) { e.LatitudeE5 = &lat },
	}
	for name, mut := range tests {
		t.Run(name, func(t *testing.T) {
			e := sampleEvent()
			mut(&e)
			if _, err := Canonical(e); !errors.Is(err, ErrInvalidEvent) {
				t.Fatalf("erro = %v, quero ErrInvalidEvent", err)
			}
		})
	}
}

func TestParseHashRoundTrip(t *testing.T) {
	h, _ := ComputeHash(sampleEvent())
	back, err := ParseHash(h.Hex())
	if err != nil || back != h {
		t.Fatalf("round-trip falhou: %v", err)
	}
	if _, err := ParseHash("abc"); err == nil {
		t.Fatal("hash curto deveria falhar")
	}
}
