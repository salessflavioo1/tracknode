package verification

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

type api interface {
	Verify(ctx context.Context, productID string) (Report, error)
}

type Handler struct {
	svc     api
	chainID *int64
}

// NewHandler recebe o chain id da rede das provas (ETH_CHAIN_ID; 0 com a blockchain desligada), que vai no
// relatório para a página levar à transação num explorador da Ethereum, fora do nosso servidor.
func NewHandler(svc api, chainID int64) *Handler {
	h := &Handler{svc: svc}
	if chainID > 0 {
		h.chainID = &chainID
	}
	return h
}

// Register expõe a rota pública (sem autenticação): somente leitura, sem dados de usuários.
// A guarda (ex.: limite por IP) vem de cmd/api.
func (h *Handler) Register(mux *http.ServeMux, guard httpx.Middleware) {
	mux.Handle("GET /api/v1/public/verifications/{productId}", guard(http.HandlerFunc(h.get)))
}

type reportJSON struct {
	Product   productJSON   `json:"product"`
	Seal      Seal          `json:"seal"`
	CheckedAt string        `json:"checkedAt"`
	ChainID   *int64        `json:"chainId"`
	Events    []eventReport `json:"events"`
}

type productJSON struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	SKU         string  `json:"sku"`
	Origin      *string `json:"origin"`
	LotCode     *string `json:"lotCode"`
	Description *string `json:"description"`
	Status      string  `json:"status"`
	// Do item numerado; null (e lista vazia) no produto avulso.
	Collection   *string     `json:"collection"`
	SerialNumber *int        `json:"serialNumber"`
	EditionSize  *int        `json:"editionSize"`
	Attributes   []attribute `json:"attributes"`
	CompanyName  *string     `json:"companyName"`
	PhotoURL     *string     `json:"photoUrl"`
	// null quando a consulta da posse falhou: a página não afirma que o item está sem dono.
	Ownership *ownershipJSON `json:"ownership"`
}

type ownershipJSON struct {
	HasOwner bool    `json:"hasOwner"`
	Notice   *string `json:"notice"`
	NoticeAt *string `json:"noticeAt"`
}

func ownership(o *Ownership) *ownershipJSON {
	if o == nil {
		return nil
	}
	out := &ownershipJSON{HasOwner: o.HasOwner, Notice: httpx.Ptr(o.Notice)}
	if o.NoticeAt != nil {
		out.NoticeAt = httpx.Ptr(httpx.FormatTime(*o.NoticeAt))
	}
	return out
}

type attribute struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// attributes lê o JSON gravado e devolve sempre a forma do contrato. Se alguém o estragou no banco, quem acusa é a prova:
// a resposta não pode ficar ilegível e esconder o selo.
func attributes(raw string) []attribute {
	var list []attribute
	if json.Unmarshal([]byte(raw), &list) != nil || list == nil {
		return []attribute{}
	}
	return list
}

func positive(n int) *int {
	if n <= 0 {
		return nil
	}
	return &n
}

type eventReport struct {
	ID             string   `json:"id"`
	Status         string   `json:"status"`
	Stage          string   `json:"stage"`
	Location       *string  `json:"location"`
	Description    *string  `json:"description"`
	Timestamp      string   `json:"timestamp"`
	Latitude       *float64 `json:"latitude"`
	Longitude      *float64 `json:"longitude"`
	ProofHash      string   `json:"proofHash"`
	OnChainTxHash  *string  `json:"onChainTxHash"`
	Seal           Seal     `json:"seal"`
	LocalMatches   bool     `json:"localMatches"`
	OnChainChecked bool     `json:"onChainChecked"`
	OnChainMatches bool     `json:"onChainMatches"`
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("productId")
	if _, err := uuid.Parse(id); err != nil { // evita consulta ao banco com lixo vindo de QR adulterado
		httpx.Error(w, http.StatusNotFound, "not_found", ErrProductNotFound.Error())
		return
	}
	rep, err := h.svc.Verify(r.Context(), id)
	if errors.Is(err, ErrProductNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", ErrProductNotFound.Error())
		return
	}
	if err != nil {
		httpx.InternalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, toJSON(rep, h.chainID))
}

func toJSON(r Report, chainID *int64) reportJSON {
	out := reportJSON{
		Product: productJSON{
			ID: r.Product.ID, Name: r.Product.Name, SKU: r.Product.SKU, Origin: httpx.Ptr(r.Product.Origin),
			LotCode: httpx.Ptr(r.Product.LotCode), Description: httpx.Ptr(r.Product.Description), Status: r.Product.Status,
			Collection: httpx.Ptr(r.Product.Collection), SerialNumber: positive(r.Product.Serial), EditionSize: positive(r.Product.EditionSize),
			Attributes: attributes(r.Product.Attributes), CompanyName: httpx.Ptr(r.Product.CompanyName), PhotoURL: httpx.Ptr(r.Product.PhotoURL),
			Ownership: ownership(r.Product.Ownership),
		},
		Seal: r.Seal, CheckedAt: httpx.FormatTime(r.CheckedAt), ChainID: chainID, Events: make([]eventReport, len(r.Events)),
	}
	for i, er := range r.Events {
		e := er.Event
		j := eventReport{
			ID: e.ID, Status: e.Status, Stage: e.Stage, Location: httpx.Ptr(e.Location), Description: httpx.Ptr(e.Description),
			Timestamp: httpx.FormatTime(e.OccurredAt), ProofHash: e.ProofHash, OnChainTxHash: httpx.Ptr(e.OnChainTxHash),
			Seal: er.Check.Seal, LocalMatches: er.Check.LocalMatches, OnChainChecked: er.Check.OnChainChecked, OnChainMatches: er.Check.OnChainMatches,
		}
		if e.LatitudeE5 != nil && e.LongitudeE5 != nil {
			lat, lon := float64(*e.LatitudeE5)/1e5, float64(*e.LongitudeE5)/1e5
			j.Latitude, j.Longitude = &lat, &lon
		}
		out.Events[i] = j
	}
	return out
}
