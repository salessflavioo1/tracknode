package event

import (
	"context"
	"errors"
	"math"
	"net/http"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

const (
	maxBody      = 16 << 10
	maxBatchBody = 32 << 10 // 100 itens com dois UUIDs cada
)

type api interface {
	Create(ctx context.Context, in CreateInput) (Event, error)
	CreateMany(ctx context.Context, in []CreateInput) ([]BatchResult, error)
	ListByProductPage(ctx context.Context, companyID, productID string, p Page) ([]Event, *Cursor, error)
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
	mux.Handle("POST /api/v1/products/{id}/events", write(http.HandlerFunc(h.create)))
	mux.Handle("POST /api/v1/events/batch", write(http.HandlerFunc(h.createMany)))
	mux.Handle("GET /api/v1/products/{id}/events", read(http.HandlerFunc(h.list)))
}

type eventJSON struct {
	ID              string   `json:"id"`
	ProductID       string   `json:"productId"`
	Status          Status   `json:"status"`
	Stage           Stage    `json:"stage"`
	Location        *string  `json:"location"`
	Description     *string  `json:"description"`
	Timestamp       string   `json:"timestamp"`
	Latitude        *float64 `json:"latitude"`
	Longitude       *float64 `json:"longitude"`
	AccuracyMeters  *float64 `json:"accuracyMeters"`
	ClientEventID   string   `json:"clientEventId"`
	RecordedAt      string   `json:"recordedAt"`
	TransactionHash *string  `json:"transactionHash"`
	OnChainTxHash   *string  `json:"onChainTxHash"`
}

func toJSON(e Event) eventJSON {
	j := eventJSON{
		ID: e.ID, ProductID: e.ProductID, Status: e.Status, Stage: e.Stage,
		Location: httpx.Ptr(e.Location), Description: httpx.Ptr(e.Description),
		Timestamp: httpx.FormatTime(e.OccurredAt), RecordedAt: httpx.FormatTime(e.RecordedAt), ClientEventID: e.ClientEventID,
	}
	if e.LatitudeE5 != nil && e.LongitudeE5 != nil {
		lat, lon := float64(*e.LatitudeE5)/1e5, float64(*e.LongitudeE5)/1e5
		j.Latitude, j.Longitude = &lat, &lon
	}
	if e.AccuracyCm != nil {
		m := float64(*e.AccuracyCm) / 100
		j.AccuracyMeters = &m
	}
	if e.Proof != nil {
		hash := e.Proof.Hash
		j.TransactionHash = &hash
		j.OnChainTxHash = httpx.Ptr(e.Proof.OnChainTxHash)
	}
	return j
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status         Status   `json:"status"`
		Location       string   `json:"location"`
		Description    string   `json:"description"`
		Latitude       *float64 `json:"latitude"`
		Longitude      *float64 `json:"longitude"`
		AccuracyMeters *float64 `json:"accuracyMeters"`
		ClientEventID  string   `json:"clientEventId"`
		RecordedAt     string   `json:"recordedAt"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	recordedAt, err := time.Parse(time.RFC3339Nano, in.RecordedAt)
	if err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", "recordedAt deve estar em RFC 3339")
		return
	}
	lat, lon, acc, ok := toFixed(in.Latitude, in.Longitude, in.AccuracyMeters)
	if !ok {
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", "coordenadas ou precisão inválidas")
		return
	}
	e, err := h.svc.Create(r.Context(), CreateInput{
		CompanyID: h.companyOf(r.Context()), ProductID: r.PathValue("id"), Status: in.Status, Location: in.Location, Description: in.Description,
		LatitudeE5: lat, LongitudeE5: lon, AccuracyCm: acc, ClientEventID: in.ClientEventID, RecordedAt: recordedAt,
	})
	if err != nil {
		status, code, msg := problem(err)
		httpx.Error(w, status, code, msg)
		return
	}
	httpx.JSON(w, http.StatusCreated, toJSON(e))
}

// problem traduz o erro de um registro para status, código e mensagem da API.
func problem(err error) (int, string, string) {
	switch {
	case errors.Is(err, ErrInvalid):
		return http.StatusUnprocessableEntity, "invalid", err.Error()
	case errors.Is(err, ErrProductNotFound):
		return http.StatusNotFound, "not_found", ErrProductNotFound.Error()
	case errors.Is(err, ErrClientEventConflict):
		return http.StatusConflict, "client_event_conflict", ErrClientEventConflict.Error()
	case errors.Is(err, ErrOutOfOrder):
		// 409 e não 5xx: no app, o item da fila fica visível como não enviado.
		return http.StatusConflict, "event_out_of_order", ErrOutOfOrder.Error() + ": o item já foi entregue, vendido ou cancelado"
	case errors.Is(err, ErrBrokenChain):
		// 4xx, não 5xx: a recusa é permanente, e o app trata 5xx como falha passageira e para a fila inteira.
		return http.StatusConflict, "proof_chain_broken", ErrBrokenChain.Error()
	}
	return http.StatusInternalServerError, "internal", "erro interno"
}

// createMany registra a mesma etapa em vários itens. Responde 200 com o resultado de cada um, na ordem do pedido.
func (h *Handler) createMany(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status      Status `json:"status"`
		Location    string `json:"location"`
		Description string `json:"description"`
		RecordedAt  string `json:"recordedAt"`
		Items       []struct {
			ProductID     string `json:"productId"`
			ClientEventID string `json:"clientEventId"`
		} `json:"items"`
	}
	if err := httpx.Decode(w, r, &in, maxBatchBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	recordedAt, err := time.Parse(time.RFC3339Nano, in.RecordedAt)
	if err != nil {
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", "recordedAt deve estar em RFC 3339")
		return
	}
	company := h.companyOf(r.Context())
	many := make([]CreateInput, len(in.Items))
	for i, it := range in.Items {
		many[i] = CreateInput{CompanyID: company, ProductID: it.ProductID, Status: in.Status, Location: in.Location, Description: in.Description,
			ClientEventID: it.ClientEventID, RecordedAt: recordedAt}
	}
	results, err := h.svc.CreateMany(r.Context(), many)
	if err != nil {
		status, code, msg := problem(err)
		httpx.Error(w, status, code, msg)
		return
	}
	type itemError struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	type result struct {
		ProductID string     `json:"productId"`
		Event     *eventJSON `json:"event"`
		Error     *itemError `json:"error"`
	}
	out := make([]result, len(results))
	for i, res := range results {
		out[i].ProductID = res.ProductID
		if res.Err != nil {
			_, code, msg := problem(res.Err)
			out[i].Error = &itemError{Code: code, Message: msg}
			continue
		}
		e := toJSON(res.Event)
		out[i].Event = &e
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"results": out})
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
	events, next, err := h.svc.ListByProductPage(r.Context(), h.companyOf(r.Context()), r.PathValue("id"), page)
	if errors.Is(err, ErrProductNotFound) {
		httpx.Error(w, http.StatusNotFound, "not_found", ErrProductNotFound.Error())
		return
	}
	if err != nil {
		httpx.InternalError(w)
		return
	}
	if next != nil {
		httpx.SetNextCursor(w, next.At, next.ID)
	}
	out := make([]eventJSON, len(events))
	for i, e := range events {
		out[i] = toJSON(e)
	}
	httpx.JSON(w, http.StatusOK, out)
}

// toFixed converte graus e metros (JSON) para os inteiros do domínio (graus×1e5 e centímetros).
// Recusa NaN/Inf, que o JSON não representa mas um cliente malfeito pode tentar mandar por outro caminho.
func toFixed(lat, lon, acc *float64) (latE5, lonE5, accCm *int64, ok bool) {
	conv := func(v *float64, scale float64) (*int64, bool) {
		if v == nil {
			return nil, true
		}
		if math.IsNaN(*v) || math.IsInf(*v, 0) || math.Abs(*v*scale) > math.MaxInt32 {
			return nil, false
		}
		n := int64(math.Round(*v * scale))
		return &n, true
	}
	var ok1, ok2, ok3 bool
	latE5, ok1 = conv(lat, 1e5)
	lonE5, ok2 = conv(lon, 1e5)
	accCm, ok3 = conv(acc, 100)
	return latE5, lonE5, accCm, ok1 && ok2 && ok3
}
