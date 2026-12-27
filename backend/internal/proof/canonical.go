package proof

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
)

// Versões da canonização. Toda prova grava a versão com que foi calculada, e a verificação usa a mesma.
// Mudar campo, nome ou ordem de uma versão existente muda todos os hashes dela: exige versão nova e decisão no knowledge-graph.
const (
	// CanonicalV1 cobre só os campos do evento (provas criadas antes da decisão prova-v2-encadeada).
	CanonicalV1 = 1
	// CanonicalV2 cobre também os dados do produto e o hash da prova do evento anterior do mesmo
	// produto, o que liga as provas numa corrente (decisão prova-v2-encadeada).
	CanonicalV2 = 2
	// CanonicalV3 acrescenta a empresa e os dados do item numerado (decisão prova-v3-itens).
	CanonicalV3 = 3
	// currentCanonical é a versão das provas novas.
	currentCanonical = CanonicalV3
)

// timestampLayout fixa UTC com microssegundos, igual ao invariante de timestamps do projeto.
const timestampLayout = "2006-01-02T15:04:05.000000Z"

// canonicalEventV1 define a ordem fixa dos campos da versão 1. Não mude.
type canonicalEventV1 struct {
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

// canonicalEventV2 define a ordem fixa dos campos da versão 2. Não mude.
type canonicalEventV2 struct {
	Version            int    `json:"v"`
	EventID            string `json:"eventId"`
	ProductID          string `json:"productId"`
	ProductName        string `json:"productName"`
	ProductSKU         string `json:"productSku"`
	ProductOrigin      string `json:"productOrigin"`
	ProductLotCode     string `json:"productLotCode"`
	ProductDescription string `json:"productDescription"`
	Status             string `json:"status"`
	Location           string `json:"location"`
	Description        string `json:"description"`
	OccurredAt         string `json:"occurredAt"`
	LatitudeE5         *int64 `json:"latitudeE5"`
	LongitudeE5        *int64 `json:"longitudeE5"`
	PrevHash           string `json:"prevHash"`
}

// canonicalEventV3 define a ordem fixa dos campos da versão 3. Não mude.
type canonicalEventV3 struct {
	Version            int    `json:"v"`
	EventID            string `json:"eventId"`
	CompanyID          string `json:"companyId"`
	ProductID          string `json:"productId"`
	ProductName        string `json:"productName"`
	ProductSKU         string `json:"productSku"`
	ProductOrigin      string `json:"productOrigin"`
	ProductLotCode     string `json:"productLotCode"`
	ProductDescription string `json:"productDescription"`
	ProductCollection  string `json:"productCollection"`
	ProductModelCode   string `json:"productModelCode"`
	ProductSerial      int    `json:"productSerial"`
	ProductEditionSize int    `json:"productEditionSize"`
	ProductAttributes  string `json:"productAttributes"`
	Status             string `json:"status"`
	Location           string `json:"location"`
	Description        string `json:"description"`
	OccurredAt         string `json:"occurredAt"`
	LatitudeE5         *int64 `json:"latitudeE5"`
	LongitudeE5        *int64 `json:"longitudeE5"`
	PrevHash           string `json:"prevHash"`
}

// Canonical devolve a serialização determinística (JSON compacto, UTF-8, sem escape de HTML) na versão pedida.
// O chamador entrega os textos já normalizados (aparados, vazio quando ausente): a mesma normalização vale para
// criar e para verificar. A partir da versão 2, PrevHash é o hash hexadecimal da prova do evento anterior do mesmo
// produto, ou vazio no primeiro evento.
func Canonical(version int, e EventData) ([]byte, error) {
	if strings.TrimSpace(e.EventID) == "" || strings.TrimSpace(e.ProductID) == "" || strings.TrimSpace(e.Status) == "" {
		return nil, fmt.Errorf("%w: eventId, productId e status são obrigatórios", ErrInvalidEvent)
	}
	if e.OccurredAt.IsZero() {
		return nil, fmt.Errorf("%w: occurredAt é obrigatório", ErrInvalidEvent)
	}
	if (e.LatitudeE5 == nil) != (e.LongitudeE5 == nil) {
		return nil, fmt.Errorf("%w: latitude e longitude vêm juntas", ErrInvalidEvent)
	}

	var doc any
	occurredAt := e.OccurredAt.UTC().Format(timestampLayout)
	switch version {
	case CanonicalV1:
		doc = canonicalEventV1{
			Version: CanonicalV1, EventID: e.EventID, ProductID: e.ProductID, Status: e.Status,
			Location: e.Location, Description: e.Description, OccurredAt: occurredAt,
			LatitudeE5: e.LatitudeE5, LongitudeE5: e.LongitudeE5,
		}
	case CanonicalV2:
		if err := checkProductAndPrev(e); err != nil {
			return nil, err
		}
		doc = canonicalEventV2{
			Version: CanonicalV2, EventID: e.EventID, ProductID: e.ProductID,
			ProductName: e.Product.Name, ProductSKU: e.Product.SKU, ProductOrigin: e.Product.Origin,
			ProductLotCode: e.Product.LotCode, ProductDescription: e.Product.Description,
			Status: e.Status, Location: e.Location, Description: e.Description, OccurredAt: occurredAt,
			LatitudeE5: e.LatitudeE5, LongitudeE5: e.LongitudeE5, PrevHash: strings.ToLower(e.PrevHash),
		}
	case CanonicalV3:
		if err := checkProductAndPrev(e); err != nil {
			return nil, err
		}
		if e.Product.CompanyID == "" {
			return nil, fmt.Errorf("%w: empresa do produto é obrigatória", ErrInvalidEvent)
		}
		doc = canonicalEventV3{
			Version: CanonicalV3, EventID: e.EventID, CompanyID: e.Product.CompanyID, ProductID: e.ProductID,
			ProductName: e.Product.Name, ProductSKU: e.Product.SKU, ProductOrigin: e.Product.Origin,
			ProductLotCode: e.Product.LotCode, ProductDescription: e.Product.Description,
			ProductCollection: e.Product.Collection, ProductModelCode: e.Product.ModelCode,
			ProductSerial: e.Product.Serial, ProductEditionSize: e.Product.EditionSize, ProductAttributes: e.Product.Attributes,
			Status: e.Status, Location: e.Location, Description: e.Description, OccurredAt: occurredAt,
			LatitudeE5: e.LatitudeE5, LongitudeE5: e.LongitudeE5, PrevHash: strings.ToLower(e.PrevHash),
		}
	default:
		return nil, fmt.Errorf("%w: versão de canonização %d desconhecida", ErrInvalidEvent, version)
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("serializar evento canônico: %w", err)
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

// checkProductAndPrev valida o que as versões 2 e 3 exigem do produto e do elo com a prova anterior.
func checkProductAndPrev(e EventData) error {
	if strings.TrimSpace(e.Product.Name) == "" || strings.TrimSpace(e.Product.SKU) == "" {
		return fmt.Errorf("%w: nome e SKU do produto são obrigatórios", ErrInvalidEvent)
	}
	if e.PrevHash != "" {
		if _, err := ParseHash(e.PrevHash); err != nil {
			return fmt.Errorf("%w: hash do evento anterior: %v", ErrInvalidEvent, err)
		}
	}
	return nil
}

// ComputeHash calcula o SHA-256 da forma canônica na versão pedida.
func ComputeHash(version int, e EventData) (Hash, error) {
	b, err := Canonical(version, e)
	if err != nil {
		return Hash{}, err
	}
	return sha256.Sum256(b), nil
}
