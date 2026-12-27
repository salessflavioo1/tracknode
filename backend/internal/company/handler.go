package company

import (
	"context"
	"errors"
	"net/http"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

const maxBody = 16 << 10

type api interface {
	Create(ctx context.Context, in CreateInput) (Company, error)
	Get(ctx context.Context, id string) (Company, error)
	List(ctx context.Context) ([]Company, error)
	UpdateSettings(ctx context.Context, id string, p Settings) (Company, error)
	UpdateByPlatform(ctx context.Context, id string, p PlatformPatch) (Company, error)
}

type Handler struct {
	svc       api
	companyOf func(context.Context) string
}

// NewHandler recebe companyOf, que dá a empresa de quem fez o pedido (vem de cmd/api).
func NewHandler(svc api, companyOf func(context.Context) string) *Handler {
	return &Handler{svc: svc, companyOf: companyOf}
}

// Register recebe as guardas de leitura da equipe, de administrador da empresa e da plataforma.
func (h *Handler) Register(mux *http.ServeMux, read, admin, platform httpx.Middleware) {
	mux.Handle("GET /api/v1/company", read(http.HandlerFunc(h.current)))
	mux.Handle("PATCH /api/v1/company", admin(http.HandlerFunc(h.updateSettings)))
	mux.Handle("GET /api/v1/companies", platform(http.HandlerFunc(h.list)))
	mux.Handle("POST /api/v1/companies", platform(http.HandlerFunc(h.create)))
	mux.Handle("PATCH /api/v1/companies/{id}", platform(http.HandlerFunc(h.updateByPlatform)))
}

type companyJSON struct {
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	Active                bool   `json:"active"`
	CollectionLabel       string `json:"collectionLabel"`
	ItemLabel             string `json:"itemLabel"`
	CollectionLabelPlural string `json:"collectionLabelPlural"`
	ItemLabelPlural       string `json:"itemLabelPlural"`
	Steps                 []Step `json:"steps"`
	CreatedAt             string `json:"createdAt"`
	UpdatedAt             string `json:"updatedAt"`
}

func toJSON(c Company) companyJSON {
	steps := c.Steps
	if steps == nil {
		steps = []Step{}
	}
	return companyJSON{ID: c.ID, Name: c.Name, Active: c.Active, CollectionLabel: c.CollectionLabel, ItemLabel: c.ItemLabel, CollectionLabelPlural: c.CollectionLabelPlural, ItemLabelPlural: c.ItemLabelPlural, Steps: steps,
		CreatedAt: httpx.FormatTime(c.CreatedAt), UpdatedAt: httpx.FormatTime(c.UpdatedAt)}
}

func (h *Handler) current(w http.ResponseWriter, r *http.Request) {
	c, err := h.svc.Get(r.Context(), h.companyOf(r.Context()))
	respond(w, http.StatusOK, c, err)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	cs, err := h.svc.List(r.Context())
	if err != nil {
		httpx.InternalError(w)
		return
	}
	out := make([]companyJSON, len(cs))
	for i, c := range cs {
		out[i] = toJSON(c)
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name          string `json:"name"`
		AdminEmail    string `json:"adminEmail"`
		AdminPassword string `json:"adminPassword"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	c, err := h.svc.Create(r.Context(), CreateInput{Name: in.Name, AdminEmail: in.AdminEmail, AdminPassword: in.AdminPassword})
	respond(w, http.StatusCreated, c, err)
}

func (h *Handler) updateSettings(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CollectionLabel       *string `json:"collectionLabel"`
		ItemLabel             *string `json:"itemLabel"`
		CollectionLabelPlural *string `json:"collectionLabelPlural"`
		ItemLabelPlural       *string `json:"itemLabelPlural"`
		Steps                 *[]Step `json:"steps"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	c, err := h.svc.UpdateSettings(r.Context(), h.companyOf(r.Context()), Settings{
		CollectionLabel: in.CollectionLabel, ItemLabel: in.ItemLabel, CollectionLabelPlural: in.CollectionLabelPlural, ItemLabelPlural: in.ItemLabelPlural, Steps: in.Steps,
	})
	respond(w, http.StatusOK, c, err)
}

func (h *Handler) updateByPlatform(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name   *string `json:"name"`
		Active *bool   `json:"active"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	c, err := h.svc.UpdateByPlatform(r.Context(), r.PathValue("id"), PlatformPatch{Name: in.Name, Active: in.Active})
	respond(w, http.StatusOK, c, err)
}

func respond(w http.ResponseWriter, status int, c Company, err error) {
	switch {
	case err == nil:
		httpx.JSON(w, status, toJSON(c))
	case errors.Is(err, ErrInvalid):
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", err.Error())
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", ErrNotFound.Error())
	case errors.Is(err, ErrNameConflict):
		httpx.Error(w, http.StatusConflict, "company_conflict", ErrNameConflict.Error())
	case errors.Is(err, ErrAdminEmailConflict):
		httpx.Error(w, http.StatusConflict, "email_conflict", ErrAdminEmailConflict.Error())
	default:
		httpx.InternalError(w)
	}
}
