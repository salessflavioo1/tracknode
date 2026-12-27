package catalog

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

const maxBody = 32 << 10

type api interface {
	CreateCollection(ctx context.Context, in CollectionInput) (Collection, error)
	Collection(ctx context.Context, companyID, id string) (Collection, error)
	Collections(ctx context.Context, companyID string) ([]Collection, error)
	UpdateCollection(ctx context.Context, companyID, id string, p CollectionPatch) (Collection, error)
	CreateModel(ctx context.Context, in ModelInput) (Model, error)
	Model(ctx context.Context, companyID, id string) (Model, error)
	Models(ctx context.Context, companyID, collectionID string) ([]Model, error)
	UpdateModel(ctx context.Context, companyID, id string, p ModelPatch) (Model, error)
	Generate(ctx context.Context, in GenerateInput) (Generated, error)
	SetPhoto(ctx context.Context, companyID, modelID string, raw []byte) (Model, error)
	RemovePhoto(ctx context.Context, companyID, modelID string) (Model, error)
	Photo(ctx context.Context, id string) (io.ReadSeekCloser, error)
}

type Handler struct {
	svc       api
	companyOf func(context.Context) string
}

// NewHandler recebe companyOf, que dá a empresa de quem fez o pedido (vem de cmd/api).
func NewHandler(svc api, companyOf func(context.Context) string) *Handler {
	return &Handler{svc: svc, companyOf: companyOf}
}

func (h *Handler) Register(mux *http.ServeMux, read, write httpx.Middleware) {
	mux.Handle("GET /api/v1/collections", read(http.HandlerFunc(h.listCollections)))
	mux.Handle("POST /api/v1/collections", write(http.HandlerFunc(h.createCollection)))
	mux.Handle("GET /api/v1/collections/{id}", read(http.HandlerFunc(h.getCollection)))
	mux.Handle("PATCH /api/v1/collections/{id}", write(http.HandlerFunc(h.updateCollection)))
	mux.Handle("GET /api/v1/models", read(http.HandlerFunc(h.listModels)))
	mux.Handle("POST /api/v1/models", write(http.HandlerFunc(h.createModel)))
	mux.Handle("GET /api/v1/models/{id}", read(http.HandlerFunc(h.getModel)))
	mux.Handle("PATCH /api/v1/models/{id}", write(http.HandlerFunc(h.updateModel)))
	mux.Handle("PUT /api/v1/models/{id}/photo", write(http.HandlerFunc(h.setPhoto)))
	mux.Handle("DELETE /api/v1/models/{id}/photo", write(http.HandlerFunc(h.removePhoto)))
	mux.Handle("POST /api/v1/models/{id}/items", write(http.HandlerFunc(h.generate)))
}

// RegisterPublic expõe a foto sem autenticação, com a guarda (limite por IP) que vem de cmd/api.
func (h *Handler) RegisterPublic(mux *http.ServeMux, guard httpx.Middleware) {
	mux.Handle("GET /api/v1/public/photos/{id}", guard(http.HandlerFunc(h.photo)))
}

// PhotoPath é o endereço público da foto; vazio sem foto.
func PhotoPath(id string) string {
	if id == "" {
		return ""
	}
	return "/api/v1/public/photos/" + id
}

type collectionJSON struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Archived    bool    `json:"archived"`
	CreatedAt   string  `json:"createdAt"`
	UpdatedAt   string  `json:"updatedAt"`
}

func collectionToJSON(c Collection) collectionJSON {
	return collectionJSON{ID: c.ID, Name: c.Name, Description: httpx.Ptr(c.Description), Archived: c.Archived,
		CreatedAt: httpx.FormatTime(c.CreatedAt), UpdatedAt: httpx.FormatTime(c.UpdatedAt)}
}

type modelJSON struct {
	ID             string      `json:"id"`
	CollectionID   string      `json:"collectionId"`
	Name           string      `json:"name"`
	Code           string      `json:"code"`
	Origin         *string     `json:"origin"`
	Description    *string     `json:"description"`
	EditionSize    *int        `json:"editionSize"` // null = sem limite
	Attributes     []Attribute `json:"attributes"`
	GeneratedCount int         `json:"generatedCount"` // acima de zero, o cadastro está travado
	PhotoURL       *string     `json:"photoUrl"`
	CreatedAt      string      `json:"createdAt"`
	UpdatedAt      string      `json:"updatedAt"`
}

func modelToJSON(m Model) modelJSON {
	j := modelJSON{ID: m.ID, CollectionID: m.CollectionID, Name: m.Name, Code: m.Code, Origin: httpx.Ptr(m.Origin), Description: httpx.Ptr(m.Description),
		Attributes: m.Attributes, GeneratedCount: m.Generated, PhotoURL: httpx.Ptr(PhotoPath(m.PhotoID)), CreatedAt: httpx.FormatTime(m.CreatedAt), UpdatedAt: httpx.FormatTime(m.UpdatedAt)}
	if m.EditionSize > 0 {
		j.EditionSize = &m.EditionSize
	}
	if j.Attributes == nil {
		j.Attributes = []Attribute{}
	}
	return j
}

func (h *Handler) listCollections(w http.ResponseWriter, r *http.Request) {
	cs, err := h.svc.Collections(r.Context(), h.companyOf(r.Context()))
	if failed(w, err) {
		return
	}
	out := make([]collectionJSON, len(cs))
	for i, c := range cs {
		out[i] = collectionToJSON(c)
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) createCollection(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	c, err := h.svc.CreateCollection(r.Context(), CollectionInput{CompanyID: h.companyOf(r.Context()), Name: in.Name, Description: in.Description})
	if failed(w, err) {
		return
	}
	httpx.JSON(w, http.StatusCreated, collectionToJSON(c))
}

func (h *Handler) getCollection(w http.ResponseWriter, r *http.Request) {
	c, err := h.svc.Collection(r.Context(), h.companyOf(r.Context()), r.PathValue("id"))
	if failed(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, collectionToJSON(c))
}

func (h *Handler) updateCollection(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		Archived    *bool   `json:"archived"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	c, err := h.svc.UpdateCollection(r.Context(), h.companyOf(r.Context()), r.PathValue("id"), CollectionPatch(in))
	if failed(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, collectionToJSON(c))
}

func (h *Handler) listModels(w http.ResponseWriter, r *http.Request) {
	ms, err := h.svc.Models(r.Context(), h.companyOf(r.Context()), r.URL.Query().Get("collection"))
	if failed(w, err) {
		return
	}
	out := make([]modelJSON, len(ms))
	for i, m := range ms {
		out[i] = modelToJSON(m)
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) createModel(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CollectionID string      `json:"collectionId"`
		Name         string      `json:"name"`
		Code         string      `json:"code"`
		Origin       string      `json:"origin"`
		Description  string      `json:"description"`
		EditionSize  int         `json:"editionSize"`
		Attributes   []Attribute `json:"attributes"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	m, err := h.svc.CreateModel(r.Context(), ModelInput{
		CompanyID: h.companyOf(r.Context()), CollectionID: in.CollectionID, Name: in.Name, Code: in.Code, Origin: in.Origin,
		Description: in.Description, EditionSize: in.EditionSize, Attributes: in.Attributes,
	})
	if failed(w, err) {
		return
	}
	httpx.JSON(w, http.StatusCreated, modelToJSON(m))
}

func (h *Handler) getModel(w http.ResponseWriter, r *http.Request) {
	m, err := h.svc.Model(r.Context(), h.companyOf(r.Context()), r.PathValue("id"))
	if failed(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, modelToJSON(m))
}

func (h *Handler) updateModel(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name        *string      `json:"name"`
		Code        *string      `json:"code"`
		Origin      *string      `json:"origin"`
		Description *string      `json:"description"`
		EditionSize *int         `json:"editionSize"`
		Attributes  *[]Attribute `json:"attributes"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	m, err := h.svc.UpdateModel(r.Context(), h.companyOf(r.Context()), r.PathValue("id"), ModelPatch(in))
	if failed(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, modelToJSON(m))
}

func (h *Handler) setPhoto(w http.ResponseWriter, r *http.Request) {
	httpx.LimitBody(w, r, maxPhotoBody)
	raw, err := io.ReadAll(r.Body)
	if httpx.IsBodyTooLarge(err) {
		httpx.Error(w, http.StatusRequestEntityTooLarge, "photo_too_large", "a foto passa de 1 MB")
		return
	}
	if err != nil {
		httpx.BadRequest(w, errors.New("não foi possível ler o corpo do pedido"))
		return
	}
	m, err := h.svc.SetPhoto(r.Context(), h.companyOf(r.Context()), r.PathValue("id"), raw)
	if failed(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, modelToJSON(m))
}

func (h *Handler) removePhoto(w http.ResponseWriter, r *http.Request) {
	m, err := h.svc.RemovePhoto(r.Context(), h.companyOf(r.Context()), r.PathValue("id"))
	if failed(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, modelToJSON(m))
}

func (h *Handler) photo(w http.ResponseWriter, r *http.Request) {
	f, err := h.svc.Photo(r.Context(), r.PathValue("id"))
	if failed(w, err) {
		return
	}
	defer func() { _ = f.Close() }()
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable") // foto nova tem outro endereço
	http.ServeContent(w, r, "", time.Time{}, f)
}

type itemJSON struct {
	ID           string  `json:"id"`
	SKU          string  `json:"sku"`
	SerialNumber int     `json:"serialNumber"`
	SecretCode   *string `json:"secretCode"` // null no pedido repetido
}

func (h *Handler) generate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Quantity      int         `json:"quantity"`
		Attributes    []Attribute `json:"attributes"`
		ClientBatchID string      `json:"clientBatchId"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	g, err := h.svc.Generate(r.Context(), GenerateInput{
		CompanyID: h.companyOf(r.Context()), ModelID: r.PathValue("id"), Quantity: in.Quantity, Attributes: in.Attributes, ClientBatchID: in.ClientBatchID,
	})
	if failed(w, err) {
		return
	}
	items := make([]itemJSON, len(g.Items))
	for i, it := range g.Items {
		items[i] = itemJSON{ID: it.ID, SKU: it.SKU, SerialNumber: it.Serial, SecretCode: httpx.Ptr(it.SecretCode)}
	}
	httpx.JSON(w, http.StatusCreated, struct {
		BatchID     string     `json:"batchId"`
		ModelID     string     `json:"modelId"`
		FirstSerial int        `json:"firstSerial"`
		Quantity    int        `json:"quantity"`
		CreatedAt   string     `json:"createdAt"`
		Items       []itemJSON `json:"items"`
	}{g.Batch.ID, g.Batch.ModelID, g.Batch.FirstSerial, g.Batch.Quantity, httpx.FormatTime(g.Batch.CreatedAt), items})
}

// failed traduz erros de domínio; devolve true se já respondeu.
func failed(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrInvalid) {
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", err.Error())
		return true
	}
	for _, m := range []struct {
		err    error
		status int
		code   string
	}{
		{ErrCollectionNotFound, http.StatusNotFound, "not_found"},
		{ErrModelNotFound, http.StatusNotFound, "not_found"},
		{ErrCollectionConflict, http.StatusConflict, "collection_conflict"},
		{ErrCodeConflict, http.StatusConflict, "model_code_conflict"},
		{ErrLocked, http.StatusConflict, "locked"},
		{ErrArchived, http.StatusConflict, "collection_archived"},
		{ErrEditionExceeded, http.StatusConflict, "edition_exceeded"},
		{ErrBatchConflict, http.StatusConflict, "client_batch_conflict"},
		{ErrItemCodeConflict, http.StatusConflict, "sku_conflict"},
		{ErrPhotoNotFound, http.StatusNotFound, "not_found"},
		{ErrPhotosUnavailable, http.StatusServiceUnavailable, "photos_unavailable"},
	} {
		if errors.Is(err, m.err) {
			httpx.Error(w, m.status, m.code, m.err.Error())
			return true
		}
	}
	httpx.InternalError(w)
	return true
}
