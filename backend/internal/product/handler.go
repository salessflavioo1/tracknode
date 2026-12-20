package product

import (
	"context"
	"errors"
	"net/http"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

const maxBody = 16 << 10

// api é o que o handler consome do service (permite testar com fake).
type api interface {
	Create(ctx context.Context, in CreateInput) (Product, error)
	Get(ctx context.Context, id string) (Product, error)
	FindBySKU(ctx context.Context, sku string) (Product, error)
	List(ctx context.Context, lot string, p Page) ([]Product, *Cursor, error)
}

type Handler struct{ svc api }

func NewHandler(svc api) *Handler { return &Handler{svc: svc} }

// Register recebe as guardas de leitura e de escrita montadas em cmd/api.
func (h *Handler) Register(mux *http.ServeMux, read, write httpx.Middleware) {
	mux.Handle("POST /api/v1/products", write(http.HandlerFunc(h.create)))
	mux.Handle("GET /api/v1/products", read(http.HandlerFunc(h.list)))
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
}

func toJSON(p Product) productJSON {
	return productJSON{
		ID: p.ID, Name: p.Name, SKU: p.SKU, Origin: httpx.Ptr(p.Origin), LotCode: httpx.Ptr(p.LotCode), Description: httpx.Ptr(p.Description),
		CurrentStatus: p.CurrentStatus, CreatedAt: httpx.FormatTime(p.CreatedAt), UpdatedAt: httpx.FormatTime(p.UpdatedAt),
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
	p, err := h.svc.Create(r.Context(), CreateInput{Name: in.Name, SKU: in.SKU, Origin: in.Origin, LotCode: in.LotCode, Description: in.Description})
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
	ps, next, err := h.svc.List(r.Context(), r.URL.Query().Get("lot"), page)
	if err != nil {
		httpx.InternalError(w)
		return
	}
	if next != nil {
		httpx.SetNextCursor(w, next.At, next.ID)
	}
	out := make([]productJSON, len(ps))
	for i, p := range ps {
		out[i] = toJSON(p)
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	h.respondOne(w, func() (Product, error) { return h.svc.Get(r.Context(), r.PathValue("id")) })
}

func (h *Handler) getBySKU(w http.ResponseWriter, r *http.Request) {
	h.respondOne(w, func() (Product, error) { return h.svc.FindBySKU(r.Context(), r.PathValue("sku")) })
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
