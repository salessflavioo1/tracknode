package product

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

const maxBody = 16 << 10

// api é o que o handler consome do service (permite testar com fake).
type api interface {
	Create(ctx context.Context, in CreateInput) (Product, error)
	Get(ctx context.Context, companyID, id string) (Product, error)
	FindBySKU(ctx context.Context, companyID, sku string) (Product, error)
	List(ctx context.Context, companyID string, f Filter, p Page) ([]Product, *Cursor, error)
	LastEvents(ctx context.Context, ps []Product) (map[string]LastEvent, error)
	Summary(ctx context.Context, companyID string, f Filter) (map[Status]int, error)
}

type Handler struct {
	svc       api
	companyOf func(context.Context) string
}

// NewHandler recebe companyOf, que dá a empresa de quem fez o pedido (vem de cmd/api).
func NewHandler(svc api, companyOf func(context.Context) string) *Handler {
	return &Handler{svc: svc, companyOf: companyOf}
}

// Register recebe as guardas de leitura e de escrita montadas em cmd/api.
func (h *Handler) Register(mux *http.ServeMux, read, write httpx.Middleware) {
	mux.Handle("POST /api/v1/products", write(http.HandlerFunc(h.create)))
	mux.Handle("GET /api/v1/products", read(http.HandlerFunc(h.list)))
	mux.Handle("GET /api/v1/products/summary", read(http.HandlerFunc(h.summary)))
	mux.Handle("GET /api/v1/products/{id}", read(http.HandlerFunc(h.get)))
	mux.Handle("GET /api/v1/lookup/sku/{sku}", read(http.HandlerFunc(h.getBySKU)))
}

type productJSON struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	SKU           string  `json:"sku"`
	Origin        *string `json:"origin"`
	LotCode       *string `json:"lotCode"`
	Description   *string `json:"description"`
	CurrentStatus Status  `json:"currentStatus"`
	CreatedAt     string  `json:"createdAt"`
	UpdatedAt     string  `json:"updatedAt"`
	// Só nos itens numerados; null no produto avulso.
	ModelID      *string     `json:"modelId"`
	ModelCode    *string     `json:"modelCode"`
	Collection   *string     `json:"collection"`
	SerialNumber *int        `json:"serialNumber"`
	EditionSize  *int        `json:"editionSize"`
	Attributes   []attribute `json:"attributes"` // lista, vazia quando não há
}

type lastEventJSON struct {
	Status        string  `json:"status"`
	Location      *string `json:"location"`
	Timestamp     string  `json:"timestamp"`
	OnChainTxHash *string `json:"onChainTxHash"`
}

// listedJSON é o produto como sai na lista: com o registro mais recente (null quando não há evento).
type listedJSON struct {
	productJSON
	LastEvent *lastEventJSON `json:"lastEvent"`
}

func filterOf(r *http.Request) Filter {
	q := r.URL.Query()
	return Filter{Lot: q.Get("lot"), ModelID: q.Get("model"), Collection: q.Get("collection"), Status: Status(q.Get("status")), Text: q.Get("q")}
}

func positive(n int) *int {
	if n <= 0 {
		return nil
	}
	return &n
}

type attribute struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// attributes lê a lista gravada e devolve sempre a forma do contrato: um item estragado direto no banco não pode impedir o
// painel e o app de abrir a lista inteira.
func attributes(raw string) []attribute {
	var list []attribute
	if json.Unmarshal([]byte(raw), &list) != nil || list == nil {
		return []attribute{}
	}
	return list
}

func toJSON(p Product) productJSON {
	return productJSON{
		ID: p.ID, Name: p.Name, SKU: p.SKU, Origin: httpx.Ptr(p.Origin), LotCode: httpx.Ptr(p.LotCode), Description: httpx.Ptr(p.Description),
		CurrentStatus: p.CurrentStatus, CreatedAt: httpx.FormatTime(p.CreatedAt), UpdatedAt: httpx.FormatTime(p.UpdatedAt),
		ModelID: httpx.Ptr(p.ModelID), ModelCode: httpx.Ptr(p.ModelCode), Collection: httpx.Ptr(p.Collection),
		SerialNumber: positive(p.Serial), EditionSize: positive(p.EditionSize), Attributes: attributes(p.Attributes),
	}
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name        string `json:"name"`
		SKU         string `json:"sku"`
		Origin      string `json:"origin"`
		LotCode     string `json:"lotCode"`
		Description string `json:"description"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	p, err := h.svc.Create(r.Context(), CreateInput{CompanyID: h.companyOf(r.Context()), Name: in.Name, SKU: in.SKU, Origin: in.Origin, LotCode: in.LotCode, Description: in.Description})
	switch {
	case err == nil:
		httpx.JSON(w, http.StatusCreated, toJSON(p))
	case errors.Is(err, ErrInvalid):
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", err.Error())
	case errors.Is(err, ErrSKUConflict):
		httpx.Error(w, http.StatusConflict, "sku_conflict", ErrSKUConflict.Error())
	default:
		httpx.InternalError(w)
	}
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	pq, err := httpx.ParsePage(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	page := Page{Limit: pq.Limit}
	if pq.HasAfter {
		page.After = &Cursor{At: pq.AfterAt, ID: pq.AfterID}
	}
	ps, next, err := h.svc.List(r.Context(), h.companyOf(r.Context()), filterOf(r), page)
	if errors.Is(err, ErrInvalid) {
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", err.Error())
		return
	}
	if err != nil {
		httpx.InternalError(w)
		return
	}
	last, err := h.svc.LastEvents(r.Context(), ps)
	if err != nil {
		httpx.InternalError(w)
		return
	}
	if next != nil {
		httpx.SetNextCursor(w, next.At, next.ID)
	}
	out := make([]listedJSON, len(ps))
	for i, p := range ps {
		out[i].productJSON = toJSON(p)
		if e, ok := last[p.ID]; ok {
			out[i].LastEvent = &lastEventJSON{Status: e.Status, Location: httpx.Ptr(e.Location), Timestamp: httpx.FormatTime(e.At), OnChainTxHash: httpx.Ptr(e.OnChainTxHash)}
		}
	}
	httpx.JSON(w, http.StatusOK, out)
}

// summary conta os itens do filtro por status, para a barra do modelo e a seleção em lote.
func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	n, err := h.svc.Summary(r.Context(), h.companyOf(r.Context()), filterOf(r))
	if errors.Is(err, ErrInvalid) {
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", err.Error())
		return
	}
	if err != nil {
		httpx.InternalError(w)
		return
	}
	total := 0
	for _, v := range n {
		total += v
	}
	httpx.JSON(w, http.StatusOK, struct {
		Total    int            `json:"total"`
		ByStatus map[Status]int `json:"byStatus"`
	}{total, n})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	h.respondOne(w, func() (Product, error) { return h.svc.Get(r.Context(), h.companyOf(r.Context()), r.PathValue("id")) })
}

func (h *Handler) getBySKU(w http.ResponseWriter, r *http.Request) {
	h.respondOne(w, func() (Product, error) {
		return h.svc.FindBySKU(r.Context(), h.companyOf(r.Context()), r.PathValue("sku"))
	})
}

func (h *Handler) respondOne(w http.ResponseWriter, find func() (Product, error)) {
	p, err := find()
	switch {
	case err == nil:
		httpx.JSON(w, http.StatusOK, toJSON(p))
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", ErrNotFound.Error())
	default:
		httpx.InternalError(w)
	}
}
