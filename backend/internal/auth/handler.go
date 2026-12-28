package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

const maxBody = 16 << 10

// Guards são as guardas que cmd/api monta com este mesmo módulo.
type Guards struct {
	Authenticated httpx.Middleware
	Write         httpx.Middleware // Authenticated + RequireActiveWrite (perfil conferido no banco)
	Admin         httpx.Middleware // Authenticated + RequireActiveAdmin (perfil conferido no banco)
	Read          httpx.Middleware // Authenticated + RequireCompany: leitura dos dados da própria empresa
	Platform      httpx.Middleware // Authenticated + RequirePlatform (perfil conferido no banco)
	Customer      httpx.Middleware // Authenticated + RequireCustomer (perfil conferido no banco)
}

// Handler traduz HTTP para o service. Não tem regra de negócio.
type Handler struct {
	svc          *Service
	loginGuard   httpx.Middleware
	refreshGuard httpx.Middleware
	codeGuard    httpx.Middleware
	codeSends    *CodeSends
	failures     FailureLimiter
	failureKey   func(*http.Request) string
}

// FailureLimiter conta tentativas que falharam: Blocked consulta sem consumir, Allow consome uma.
type FailureLimiter interface {
	Blocked(key string) (bool, time.Duration)
	Allow(key string) (bool, time.Duration)
}

// HandlerOption ajusta limites de abuso sem o handler conhecer a política (vem de cmd/api).
type HandlerOption func(*Handler)

// WithLoginGuard envolve a rota de login (ex.: limite por IP).
func WithLoginGuard(mw httpx.Middleware) HandlerOption { return func(h *Handler) { h.loginGuard = mw } }

// WithRefreshGuard envolve as rotas de renovação e de logout (públicas e que consultam o banco por token).
func WithRefreshGuard(mw httpx.Middleware) HandlerOption {
	return func(h *Handler) { h.refreshGuard = mw }
}

// WithLoginFailureLimiter limita as senhas erradas por par (origem, e-mail). Só a falha conta: login
// certo não gasta ficha, e quem está em outra origem não trava a conta alheia. origin dá a origem
// da requisição (ex.: IP do cliente, IPv6 agrupado por /64).
func WithLoginFailureLimiter(l FailureLimiter, origin func(*http.Request) string) HandlerOption {
	return func(h *Handler) { h.failures, h.failureKey = l, origin }
}

// WithCodeGuard envolve as rotas que mandam ou conferem código por e-mail (ex.: limite por IP).
func WithCodeGuard(mw httpx.Middleware) HandlerOption { return func(h *Handler) { h.codeGuard = mw } }

// WithCodeSends limita quantos códigos saem por e-mail.
func WithCodeSends(l CodeSends) HandlerOption { return func(h *Handler) { h.codeSends = &l } }

func NewHandler(svc *Service, opts ...HandlerOption) *Handler {
	identity := func(next http.Handler) http.Handler { return next }
	h := &Handler{svc: svc, loginGuard: identity, refreshGuard: identity, codeGuard: identity}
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
		Write:         func(next http.Handler) http.Handler { return authn(h.svc.RequireActiveWrite()(next)) },
		Admin:         func(next http.Handler) http.Handler { return authn(h.svc.RequireActiveAdmin()(next)) },
		Read:          func(next http.Handler) http.Handler { return authn(h.svc.RequireCompany()(next)) },
		Platform:      func(next http.Handler) http.Handler { return authn(h.svc.RequirePlatform()(next)) },
		Customer:      func(next http.Handler) http.Handler { return authn(h.svc.RequireCustomer()(next)) },
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	g := h.Guards()
	mux.Handle("POST /api/v1/auth/login", h.loginGuard(http.HandlerFunc(h.login)))
	mux.Handle("POST /api/v1/auth/refresh", h.refreshGuard(http.HandlerFunc(h.refresh)))
	mux.Handle("POST /api/v1/auth/logout", h.refreshGuard(http.HandlerFunc(h.logout)))
	h.registerPanel(mux)
	h.registerCustomer(mux, g.Customer)
	mux.Handle("GET /api/v1/auth/me", g.Authenticated(http.HandlerFunc(h.me)))

	mux.Handle("GET /api/v1/users", g.Admin(http.HandlerFunc(h.listUsers)))
	mux.Handle("POST /api/v1/users", g.Admin(http.HandlerFunc(h.createUser)))
	mux.Handle("PATCH /api/v1/users/{id}", g.Admin(http.HandlerFunc(h.updateUser)))
}

type userJSON struct {
	ID        string  `json:"id"`
	Email     string  `json:"email"`
	Role      Role    `json:"role"`
	Active    bool    `json:"active"`
	CompanyID *string `json:"companyId"` // null na plataforma e no cliente
}

func toUserJSON(u User) userJSON {
	return userJSON{ID: u.ID, Email: u.Email, Role: u.Role, Active: u.Active, CompanyID: httpx.Ptr(u.CompanyID)}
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
	if sess, ok := h.authenticate(w, r); ok {
		httpx.JSON(w, http.StatusOK, toSessionJSON(sess))
	}
}

// authenticate confere e-mail e senha do corpo, com o limite de falhas. Com false, já respondeu.
func (h *Handler) authenticate(w http.ResponseWriter, r *http.Request) (Session, bool) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return Session{}, false
	}
	key := ""
	if h.failures != nil {
		// o e-mail entra como SHA-256: o corpo aceita até 16 KiB, e a chave fica na memória do limitador
		sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(in.Email))))
		key = "login:" + h.failureKey(r) + "|" + hex.EncodeToString(sum[:])
		if blocked, retry := h.failures.Blocked(key); blocked {
			httpx.TooManyRequests(w, retry)
			return Session{}, false
		}
	}
	sess, err := h.svc.Login(r.Context(), in.Email, in.Password)
	if errors.Is(err, ErrInvalidCredentials) {
		if h.failures != nil {
			h.failures.Allow(key)
		}
		httpx.Error(w, http.StatusUnauthorized, "invalid_credentials", ErrInvalidCredentials.Error())
		return Session{}, false
	}
	if err != nil {
		httpx.InternalError(w)
		return Session{}, false
	}
	return sess, true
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
	me, _ := ClaimsFrom(r.Context())
	us, err := h.svc.List(r.Context(), me.CompanyID)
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
	me, _ := ClaimsFrom(r.Context())
	u, err := h.svc.CreateUserAs(r.Context(), me.UserID, in.Email, in.Password, in.Role)
	if h.userError(w, err) {
		return
	}
	httpx.JSON(w, http.StatusCreated, toUserJSON(u))
}

// updateUser aplica só os campos enviados (role, active, password), tudo ou nada; as regras
// (não rebaixar a si, último administrador) ficam no service.
func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Role     *Role   `json:"role"`
		Active   *bool   `json:"active"`
		Password *string `json:"password"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	me, _ := ClaimsFrom(r.Context())
	u, err := h.svc.UpdateUser(r.Context(), me.UserID, r.PathValue("id"), UserPatch{Role: in.Role, Active: in.Active, Password: in.Password})
	if h.userError(w, err) {
		return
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
	case errors.Is(err, ErrForbidden):
		httpx.Error(w, http.StatusForbidden, "forbidden", "Acesso negado")
	default:
		httpx.InternalError(w)
	}
	return true
}
