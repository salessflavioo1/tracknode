package ownership

import (
	"context"
	"errors"
	"net/http"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

const maxBody = 32 << 10 // 500 UUIDs

type api interface {
	Reissue(ctx context.Context, companyID string, ids []string) ([]Issued, error)
}

type Handler struct {
	svc       api
	companyOf func(context.Context) string
}

// NewHandler recebe companyOf, que dá a empresa de quem fez o pedido (vem de cmd/api).
func NewHandler(svc api, companyOf func(context.Context) string) *Handler {
	return &Handler{svc: svc, companyOf: companyOf}
}

func (h *Handler) Register(mux *http.ServeMux, write httpx.Middleware) {
	mux.Handle("POST /api/v1/item-codes", write(http.HandlerFunc(h.reissue)))
}

type codeJSON struct {
	ProductID  string `json:"productId"`
	SKU        string `json:"sku"`
	SecretCode string `json:"secretCode"`
}

// reissue devolve os códigos novos uma única vez: não há rota que os leia depois.
func (h *Handler) reissue(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ProductIDs []string `json:"productIds"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	issued, err := h.svc.Reissue(r.Context(), h.companyOf(r.Context()), in.ProductIDs)
	switch {
	case err == nil:
	case errors.Is(err, ErrInvalid):
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", err.Error())
		return
	case errors.Is(err, ErrItemNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", ErrItemNotFound.Error())
		return
	case errors.Is(err, ErrCancelled):
		httpx.Error(w, http.StatusConflict, "item_cancelled", err.Error())
		return
	default:
		httpx.InternalError(w)
		return
	}
	out := make([]codeJSON, len(issued))
	for i, is := range issued {
		out[i] = codeJSON{ProductID: is.Item.ID, SKU: is.Item.SKU, SecretCode: is.Code}
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"codes": out})
}
