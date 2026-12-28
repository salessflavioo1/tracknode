package ownership

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

const (
	maxBody     = 32 << 10 // 500 UUIDs
	maxCodeBody = 1 << 10
)

type Handler struct {
	svc       *Service
	companyOf func(context.Context) string
	userOf    func(context.Context) string
	limits    Limits
}

// FailureLimiter conta códigos errados: Blocked consulta sem consumir, Allow consome uma ficha.
type FailureLimiter interface {
	Blocked(key string) (bool, time.Duration)
	Allow(key string) (bool, time.Duration)
}

// Limits são os limites de códigos errados por conta, origem (IP) e item. O zero value não limita.
type Limits struct {
	Account, Origin, Item FailureLimiter
	OriginOf              func(*http.Request) string
}

// NewHandler recebe companyOf e userOf, que dão a empresa e a conta de quem fez o pedido (vêm de cmd/api).
func NewHandler(svc *Service, companyOf, userOf func(context.Context) string, l Limits) *Handler {
	return &Handler{svc: svc, companyOf: companyOf, userOf: userOf, limits: l}
}

func (h *Handler) Register(mux *http.ServeMux, read, write, customer httpx.Middleware) {
	mux.Handle("POST /api/v1/item-codes", write(http.HandlerFunc(h.reissue)))
	mux.Handle("GET /api/v1/products/{id}/ownership", read(http.HandlerFunc(h.forCompany)))

	mux.Handle("GET /api/v1/my/items", customer(http.HandlerFunc(h.list)))
	mux.Handle("POST /api/v1/my/items", customer(http.HandlerFunc(h.claim)))
	mux.Handle("GET /api/v1/my/items/{id}", customer(http.HandlerFunc(h.mine)))
	mux.Handle("POST /api/v1/my/items/{id}/release", customer(h.noContent(h.svc.Release)))
	mux.Handle("PUT /api/v1/my/items/{id}/notice", customer(http.HandlerFunc(h.setNotice)))
	mux.Handle("DELETE /api/v1/my/items/{id}/notice", customer(h.noContent(h.svc.ClearNotice)))
	mux.Handle("POST /api/v1/my/items/{id}/transfer", customer(http.HandlerFunc(h.startTransfer)))
	mux.Handle("DELETE /api/v1/my/items/{id}/transfer", customer(h.noContent(h.svc.CancelTransfer)))
	mux.Handle("POST /api/v1/transfers/preview", customer(http.HandlerFunc(h.preview)))
	mux.Handle("POST /api/v1/transfers/accept", customer(http.HandlerFunc(h.accept)))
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
	if fail(w, err) {
		return
	}
	out := make([]codeJSON, len(issued))
	for i, is := range issued {
		out[i] = codeJSON{ProductID: is.Item.ID, SKU: is.Item.SKU, SecretCode: is.Code}
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"codes": out})
}

type detailsJSON struct {
	ProductID    string  `json:"productId"`
	Name         string  `json:"name"`
	SKU          string  `json:"sku"`
	Status       string  `json:"status"`
	Collection   *string `json:"collection"`
	CompanyName  *string `json:"companyName"`
	PhotoURL     *string `json:"photoUrl"`
	SerialNumber *int    `json:"serialNumber"`
	EditionSize  *int    `json:"editionSize"`
}

func toDetailsJSON(d Details) detailsJSON {
	return detailsJSON{
		ProductID: d.ID, Name: d.Name, SKU: d.SKU, Status: d.Status, Collection: httpx.Ptr(d.Collection), CompanyName: httpx.Ptr(d.CompanyName),
		PhotoURL: httpx.Ptr(d.PhotoURL), SerialNumber: positive(d.Serial), EditionSize: positive(d.EditionSize),
	}
}

type ownedJSON struct {
	detailsJSON
	Since             string  `json:"since"`
	Notice            *string `json:"notice"`
	NoticeAt          *string `json:"noticeAt"`
	TransferExpiresAt *string `json:"transferExpiresAt"`
}

func toOwnedJSON(o Owned) ownedJSON {
	return ownedJSON{
		detailsJSON: toDetailsJSON(o.Details), Since: httpx.FormatTime(o.Since), Notice: httpx.Ptr(string(o.Notice)),
		NoticeAt: timePtr(o.NoticeAt), TransferExpiresAt: timePtr(o.TransferExpiresAt),
	}
}

func positive(n int) *int {
	if n <= 0 {
		return nil
	}
	return &n
}

func timePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := httpx.FormatTime(*t)
	return &s
}

func (h *Handler) forCompany(w http.ResponseWriter, r *http.Request) {
	p, err := h.svc.ForCompany(r.Context(), h.companyOf(r.Context()), r.PathValue("id"))
	if fail(w, err) {
		return
	}
	out := struct {
		HasOwner bool    `json:"hasOwner"`
		Since    *string `json:"since"`
		Notice   *string `json:"notice"`
		NoticeAt *string `json:"noticeAt"`
	}{}
	if p != nil {
		out.HasOwner, out.Since, out.Notice, out.NoticeAt = true, timePtr(&p.Since), httpx.Ptr(string(p.Notice)), timePtr(p.NoticeAt)
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.List(r.Context(), h.userOf(r.Context()))
	if fail(w, err) {
		return
	}
	out := make([]ownedJSON, len(items))
	for i, o := range items {
		out[i] = toOwnedJSON(o)
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) mine(w http.ResponseWriter, r *http.Request) {
	o, err := h.svc.Mine(r.Context(), h.userOf(r.Context()), r.PathValue("id"))
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, toOwnedJSON(o))
}

func (h *Handler) claim(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ProductID  string `json:"productId"`
		SecretCode string `json:"secretCode"`
	}
	if err := httpx.Decode(w, r, &in, maxCodeBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	id, err := canonicalID(in.ProductID) // a chave do limite não pode variar com a grafia
	if fail(w, err) {
		return
	}
	var o Owned
	if h.tryCode(w, r, id, func(userID string) (err error) {
		o, err = h.svc.Claim(r.Context(), userID, id, in.SecretCode)
		return err
	}) {
		httpx.JSON(w, http.StatusCreated, toOwnedJSON(o))
	}
}

// noContent atende as ações do dono que não devolvem nada.
func (h *Handler) noContent(do func(ctx context.Context, userID, productID string) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if fail(w, do(r.Context(), h.userOf(r.Context()), r.PathValue("id"))) {
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func (h *Handler) setNotice(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Notice Notice `json:"notice"`
	}
	if err := httpx.Decode(w, r, &in, maxCodeBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	if fail(w, h.svc.SetNotice(r.Context(), h.userOf(r.Context()), r.PathValue("id"), in.Notice)) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) startTransfer(w http.ResponseWriter, r *http.Request) {
	inv, err := h.svc.StartTransfer(r.Context(), h.userOf(r.Context()), r.PathValue("id"))
	if fail(w, err) {
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]string{"code": inv.Code, "expiresAt": httpx.FormatTime(inv.ExpiresAt)})
}

func (h *Handler) preview(w http.ResponseWriter, r *http.Request) {
	h.withInvite(w, r, func(userID, code string) (any, error) {
		d, err := h.svc.PreviewTransfer(r.Context(), userID, code)
		return toDetailsJSON(d), err
	})
}

func (h *Handler) accept(w http.ResponseWriter, r *http.Request) {
	h.withInvite(w, r, func(userID, code string) (any, error) {
		o, err := h.svc.AcceptTransfer(r.Context(), userID, code)
		return toOwnedJSON(o), err
	})
}

func (h *Handler) withInvite(w http.ResponseWriter, r *http.Request, do func(userID, code string) (any, error)) {
	var in struct {
		Code string `json:"code"`
	}
	if err := httpx.Decode(w, r, &in, maxCodeBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	var out any
	if h.tryCode(w, r, "", func(userID string) (err error) {
		out, err = do(userID, in.Code)
		return err
	}) {
		httpx.JSON(w, http.StatusOK, out)
	}
}

// tryCode limita os códigos errados por conta, origem e, no código secreto, por item. Só o erro conta. Com false, já
// respondeu.
func (h *Handler) tryCode(w http.ResponseWriter, r *http.Request, productID string, do func(userID string) error) bool {
	userID := h.userOf(r.Context())
	type limit struct {
		l   FailureLimiter
		key string
	}
	var limits []limit
	if h.limits.Account != nil {
		limits = append(limits, limit{h.limits.Account, "account:" + userID}, limit{h.limits.Origin, "origin:" + h.limits.OriginOf(r)})
		if productID != "" {
			limits = append(limits, limit{h.limits.Item, "item:" + productID})
		}
	}
	for _, l := range limits {
		if blocked, retry := l.l.Blocked(l.key); blocked {
			httpx.TooManyRequests(w, retry)
			return false
		}
	}
	err := do(userID)
	if errors.Is(err, ErrInvalidCode) {
		for _, l := range limits {
			l.l.Allow(l.key)
		}
	}
	return !fail(w, err)
}

// fail traduz erros de domínio; devolve true se já respondeu.
func fail(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, ErrInvalid):
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", err.Error())
	case errors.Is(err, ErrInvalidCode):
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid_code", "Código incorreto ou que já não vale")
	case errors.Is(err, ErrItemNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", ErrItemNotFound.Error())
	case errors.Is(err, ErrCancelled):
		httpx.Error(w, http.StatusConflict, "item_cancelled", err.Error())
	case errors.Is(err, ErrOwned):
		httpx.Error(w, http.StatusConflict, "item_owned", err.Error())
	case errors.Is(err, ErrOwnTransfer):
		httpx.Error(w, http.StatusConflict, "own_transfer", ErrOwnTransfer.Error())
	case errors.Is(err, ErrNotice):
		httpx.Error(w, http.StatusConflict, "item_notice", ErrNotice.Error())
	case errors.Is(err, ErrBrokenChain):
		httpx.Error(w, http.StatusConflict, "proof_chain_broken", ErrBrokenChain.Error())
	case errors.Is(err, ErrAccount):
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "Sessão inválida ou expirada")
	default:
		httpx.InternalError(w)
	}
	return true
}
