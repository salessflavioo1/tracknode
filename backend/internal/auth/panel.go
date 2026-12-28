package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

// Sessão do painel web (decisão sessao-do-painel): o refresh vai num cookie que o JavaScript não lê, e o corpo traz só
// o access token, que a página guarda em memória. O app continua nas rotas /auth/login, /auth/refresh e /auth/logout.
const (
	panelCookie = "tracknode_painel"
	panelPath   = "/api/v1/auth/panel" // o cookie só acompanha estas rotas
)

func (h *Handler) registerPanel(mux *http.ServeMux) {
	// O navegador manda o cookie sozinho, então pedido vindo de outra origem é recusado (CSRF), além do SameSite.
	csrf := http.NewCrossOriginProtection()
	csrf.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		httpx.Error(w, http.StatusForbidden, "cross_origin", "Pedido de outra origem recusado")
	}))
	mux.Handle("POST "+panelPath+"/login", csrf.Handler(h.loginGuard(http.HandlerFunc(h.panelLogin))))
	mux.Handle("POST "+panelPath+"/refresh", csrf.Handler(h.refreshGuard(http.HandlerFunc(h.panelRefresh))))
	mux.Handle("POST "+panelPath+"/logout", csrf.Handler(h.refreshGuard(http.HandlerFunc(h.panelLogout))))
}

type panelSessionJSON struct {
	AccessToken     string   `json:"accessToken"`
	AccessExpiresAt string   `json:"accessExpiresAt"`
	User            userJSON `json:"user"`
}

func respondPanel(w http.ResponseWriter, s Session) {
	setPanelCookie(w, s.RefreshToken, s.RefreshExpiresAt)
	httpx.JSON(w, http.StatusOK, panelSessionJSON{AccessToken: s.AccessToken, AccessExpiresAt: httpx.FormatTime(s.AccessExpiresAt), User: toUserJSON(s.User)})
}

// setPanelCookie grava o refresh; valor vazio apaga o cookie. Secure vale também em http://localhost, que os
// navegadores tratam como origem segura.
func setPanelCookie(w http.ResponseWriter, value string, expires time.Time) {
	c := &http.Cookie{Name: panelCookie, Value: value, Path: panelPath, Expires: expires, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode}
	if value == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func (h *Handler) panelLogin(w http.ResponseWriter, r *http.Request) {
	sess, ok := h.authenticate(w, r)
	if !ok {
		return
	}
	if sess.User.Role == RoleCustomer { // o painel é da equipe; a sessão recém-aberta não fica valendo à toa
		if err := h.svc.Logout(r.Context(), sess.RefreshToken); err != nil {
			httpx.InternalError(w)
			return
		}
		httpx.Error(w, http.StatusForbidden, "customer_account", "Esta conta é de cliente. Entre com ela no aplicativo TrackNode.")
		return
	}
	respondPanel(w, sess)
}

func (h *Handler) panelRefresh(w http.ResponseWriter, r *http.Request) {
	token := ""
	if c, err := r.Cookie(panelCookie); err == nil {
		token = c.Value
	}
	sess, err := h.svc.Refresh(r.Context(), token)
	if errors.Is(err, ErrInvalidToken) {
		setPanelCookie(w, "", time.Time{})
		httpx.Error(w, http.StatusUnauthorized, "invalid_refresh_token", "Sessão expirada. Entre de novo.")
		return
	}
	if err != nil {
		httpx.InternalError(w)
		return
	}
	respondPanel(w, sess)
}

func (h *Handler) panelLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(panelCookie); err == nil {
		if err := h.svc.Logout(r.Context(), c.Value); err != nil {
			httpx.InternalError(w)
			return
		}
	}
	setPanelCookie(w, "", time.Time{})
	w.WriteHeader(http.StatusNoContent)
}
