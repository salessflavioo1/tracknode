package proof

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
)

const canonicalVersion = 1

// timestampLayout fixa UTC com microssegundos, igual ao invariante de timestamps do projeto.
const timestampLayout = "2006-01-02T15:04:05.000000Z"

// canonicalEvent define a ordem fixa dos campos. Mudar campo, nome ou ordem
// muda todos os hashes: exige nova canonicalVersion e ADR.
type canonicalEvent struct {
	Version     int    `json:"v"`
	EventID     string `json:"eventId"`
	ProductID   string `json:"productId"`
	Status      string `json:"status"`
	Location    string `json:"location"`
	Description string `json:"description"`
	OccurredAt  string `json:"occurredAt"`
	LatitudeE5  *int64 `json:"latitudeE5"`
	LongitudeE5 *int64 `json:"longitudeE5"`
}

// Canonical devolve a serialização determinística (JSON compacto, UTF-8, sem escape de HTML).
// O chamador deve entregar Location e Description já normalizados (aparados, vazio quando ausente):
// a mesma normalização vale para criar e para verificar.
func Canonical(e EventData) ([]byte, error) {
	if strings.TrimSpace(e.EventID) == "" || strings.TrimSpace(e.ProductID) == "" || strings.TrimSpace(e.Status) == "" {
		return nil, fmt.Errorf("%w: eventId, productId e status são obrigatórios", ErrInvalidEvent)
	}
	if e.OccurredAt.IsZero() {
		return nil, fmt.Errorf("%w: occurredAt é obrigatório", ErrInvalidEvent)
	}
	if (e.LatitudeE5 == nil) != (e.LongitudeE5 == nil) {
		return nil, fmt.Errorf("%w: latitude e longitude vêm juntas", ErrInvalidEvent)
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	err := enc.Encode(canonicalEvent{
		Version:     canonicalVersion,
		EventID:     e.EventID,
		ProductID:   e.ProductID,
		Status:      e.Status,
		Location:    e.Location,
		Description: e.Description,
		OccurredAt:  e.OccurredAt.UTC().Format(timestampLayout),
		LatitudeE5:  e.LatitudeE5,
		LongitudeE5: e.LongitudeE5,
	})
	if err != nil {
		return nil, fmt.Errorf("serializar evento canônico: %w", err)
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

func ComputeHash(e EventData) (Hash, error) {
	b, err := Canonical(e)
	if err != nil {
		return Hash{}, err
	}
	return sha256.Sum256(b), nil
}
