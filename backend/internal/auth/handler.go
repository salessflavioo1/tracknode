package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

const maxBody = 16 << 10

// Guards são as guardas que cmd/api monta com este mesmo módulo.
type Guards struct {
	Authenticated httpx.Middleware
	Admin         httpx.Middleware // Authenticated + RequireAdmin
}

// Handler traduz HTTP para o service. Não tem regra de negócio.
type Handler struct {
	svc          *Service
	loginGuard   httpx.Middleware
	refreshGuard httpx.Middleware
	emailLimiter httpx.KeyLimiter
}

// HandlerOption ajusta limites de abuso sem o handler conhecer a política (vem de cmd/api).
type HandlerOption func(*Handler)

// WithLoginGuard envolve a rota de login (ex.: limite por IP).
func WithLoginGuard(mw httpx.Middleware) HandlerOption { return func(h *Handler) { h.loginGuard = mw } }

// WithRefreshGuard envolve as rotas de renovação e de logout (públicas e que consultam o banco por token).
func WithRefreshGuard(mw httpx.Middleware) HandlerOption {
	return func(h *Handler) { h.refreshGuard = mw }
}

// WithEmailLimiter limita as tentativas de login por e-mail, contra senha adivinhada a partir de muitos IPs.
func WithEmailLimiter(l httpx.KeyLimiter) HandlerOption {
	return func(h *Handler) { h.emailLimiter = l }
}

func NewHandler(svc *Service, opts ...HandlerOption) *Handler {
	identity := func(next http.Handler) http.Handler { return next }
	h := &Handler{svc: svc, loginGuard: identity, refreshGuard: identity}
	for _, o := range opts {
		o(h)
	}
	return h
}

// Guards monta as guardas do módulo para os demais handlers e para as rotas de usuário.
func (h *Handler) Guards() Guards {
	authn := h.svc.Authenticated()
	return Guards{
		Authenticated: authn,
		Admin:         func(next http.Handler) http.Handler { return authn(RequireAdmin()(next)) },
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	g := h.Guards()
	mux.Handle("POST /api/v1/auth/login", h.loginGuard(http.HandlerFunc(h.login)))
	mux.Handle("POST /api/v1/auth/refresh", h.refreshGuard(http.HandlerFunc(h.refresh)))
	mux.Handle("POST /api/v1/auth/logout", h.refreshGuard(http.HandlerFunc(h.logout)))
	mux.Handle("GET /api/v1/auth/me", g.Authenticated(http.HandlerFunc(h.me)))

	mux.Handle("GET /api/v1/users", g.Admin(http.HandlerFunc(h.listUsers)))
	mux.Handle("POST /api/v1/users", g.Admin(http.HandlerFunc(h.createUser)))
	mux.Handle("PATCH /api/v1/users/{id}", g.Admin(http.HandlerFunc(h.updateUser)))
}

type userJSON struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Role   Role   `json:"role"`
	Active bool   `json:"active"`
}

func toUserJSON(u User) userJSON {
	return userJSON{ID: u.ID, Email: u.Email, Role: u.Role, Active: u.Active}
}

type sessionJSON struct {
	AccessToken      string   `json:"accessToken"`
	AccessExpiresAt  string   `json:"accessExpiresAt"`
	RefreshToken     string   `json:"refreshToken"`
	RefreshExpiresAt string   `json:"refreshExpiresAt"`
	User             userJSON `json:"user"`
}

func toSessionJSON(s Session) sessionJSON {
	return sessionJSON{
		AccessToken: s.AccessToken, AccessExpiresAt: httpx.FormatTime(s.AccessExpiresAt),
		RefreshToken: s.RefreshToken, RefreshExpiresAt: httpx.FormatTime(s.RefreshExpiresAt), User: toUserJSON(s.User),
	}
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	if h.emailLimiter != nil {
		if ok, retry := h.emailLimiter.Allow("login:" + strings.ToLower(strings.TrimSpace(in.Email))); !ok {
			httpx.TooManyRequests(w, retry)
			return
		}
	}
	sess, err := h.svc.Login(r.Context(), in.Email, in.Password)
	if errors.Is(err, ErrInvalidCredentials) {
		httpx.Error(w, http.StatusUnauthorized, "invalid_credentials", ErrInvalidCredentials.Error())
		return
	}
	if err != nil {
		httpx.InternalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, toSessionJSON(sess))
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	var in struct {
		RefreshToken string `json:"refreshToken"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	sess, err := h.svc.Refresh(r.Context(), in.RefreshToken)
	if errors.Is(err, ErrInvalidToken) {
		httpx.Error(w, http.StatusUnauthorized, "invalid_refresh_token", "Sessão expirada. Entre de novo.")
		return
	}
	if err != nil {
		httpx.InternalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, toSessionJSON(sess))
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	var in struct {
		RefreshToken string `json:"refreshToken"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	if err := h.svc.Logout(r.Context(), in.RefreshToken); err != nil {
		httpx.InternalError(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	c, _ := ClaimsFrom(r.Context())
	u, err := h.svc.Get(r.Context(), c.UserID)
	if errors.Is(err, ErrNotFound) {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized", "Sessão inválida ou expirada")
		return
	}
	if err != nil {
		httpx.InternalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, toUserJSON(u))
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	us, err := h.svc.List(r.Context())
	if err != nil {
		httpx.InternalError(w)
		return
	}
	out := make([]userJSON, len(us))
	for i, u := range us {
		out[i] = toUserJSON(u)
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     Role   `json:"role"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	u, err := h.svc.CreateUser(r.Context(), in.Email, in.Password, in.Role)
	if h.userError(w, err) {
		return
	}
	httpx.JSON(w, http.StatusCreated, toUserJSON(u))
}

// updateUser aplica só os campos enviados (role, active, password). O admin não pode
// desativar nem rebaixar a si mesmo: evita ficar sem nenhum administrador.
func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var in struct {
		Role     *Role   `json:"role"`
		Active   *bool   `json:"active"`
		Password *string `json:"password"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	if in.Role == nil && in.Active == nil && in.Password == nil {
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", "Informe role, active ou password")
		return
	}
	if me, _ := ClaimsFrom(r.Context()); me.UserID == id && (in.Active != nil && !*in.Active || in.Role != nil && *in.Role != RoleAdmin) {
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", "Você não pode desativar nem rebaixar a própria conta")
		return
	}
	var (
		u   User
		err error
	)
	if in.Role != nil {
		u, err = h.svc.SetRole(r.Context(), id, *in.Role)
		if h.userError(w, err) {
			return
		}
	}
	if in.Active != nil {
		u, err = h.svc.SetActive(r.Context(), id, *in.Active)
		if h.userError(w, err) {
			return
		}
	}
	if in.Password != nil {
		u, err = h.svc.SetPassword(r.Context(), id, *in.Password)
		if h.userError(w, err) {
			return
		}
	}
	httpx.JSON(w, http.StatusOK, toUserJSON(u))
}

// userError traduz erros de domínio; devolve true se já respondeu.
func (h *Handler) userError(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, ErrInvalid):
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", err.Error())
	case errors.Is(err, ErrEmailConflict):
		httpx.Error(w, http.StatusConflict, "email_conflict", ErrEmailConflict.Error())
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not_found", ErrNotFound.Error())
	default:
		httpx.InternalError(w)
	}
	return true
}
