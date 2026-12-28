package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

func (h *Handler) registerCustomer(mux *http.ServeMux, customer httpx.Middleware) {
	mux.Handle("POST /api/v1/auth/signup", h.codeGuard(h.requestCode(h.svc.RequestSignup)))
	mux.Handle("POST /api/v1/auth/signup/confirm", h.codeGuard(http.HandlerFunc(h.confirmSignup)))
	mux.Handle("POST /api/v1/auth/password-reset", h.codeGuard(h.requestCode(h.svc.RequestPasswordReset)))
	mux.Handle("POST /api/v1/auth/password-reset/confirm", h.codeGuard(http.HandlerFunc(h.confirmReset)))
	mux.Handle("POST /api/v1/account/password", h.loginGuard(customer(http.HandlerFunc(h.changePassword))))
	mux.Handle("POST /api/v1/account/delete", h.loginGuard(customer(http.HandlerFunc(h.deleteAccount))))
}

// requestCode responde 204 exista ou não a conta.
func (h *Handler) requestCode(request func(context.Context, string) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Email string `json:"email"`
		}
		if err := httpx.Decode(w, r, &in, maxBody); err != nil {
			httpx.BadRequest(w, err)
			return
		}
		if h.codeSends.blocked(w, r, in.Email) || customerError(w, request(r.Context(), in.Email)) {
			return
		}
		h.codeSends.count(r, in.Email)
		w.WriteHeader(http.StatusNoContent)
	})
}

func (h *Handler) confirmSignup(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email           string `json:"email"`
		Code            string `json:"code"`
		Password        string `json:"password"`
		AcceptedPrivacy bool   `json:"acceptedPrivacy"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	sess, err := h.svc.ConfirmSignup(r.Context(), in.Email, in.Code, in.Password, in.AcceptedPrivacy)
	if customerError(w, err) {
		return
	}
	httpx.JSON(w, http.StatusCreated, toSessionJSON(sess))
}

func (h *Handler) confirmReset(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Code     string `json:"code"`
		Password string `json:"password"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	sess, err := h.svc.ConfirmPasswordReset(r.Context(), in.Email, in.Code, in.Password)
	if customerError(w, err) {
		return
	}
	httpx.JSON(w, http.StatusOK, toSessionJSON(sess))
}

func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	var sess Session
	if h.withPassword(w, r, func(userID string) (err error) {
		sess, err = h.svc.ChangePassword(r.Context(), userID, in.CurrentPassword, in.NewPassword)
		return err
	}) {
		httpx.JSON(w, http.StatusOK, toSessionJSON(sess))
	}
}

func (h *Handler) deleteAccount(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string `json:"password"`
	}
	if err := httpx.Decode(w, r, &in, maxBody); err != nil {
		httpx.BadRequest(w, err)
		return
	}
	if h.withPassword(w, r, func(userID string) error { return h.svc.DeleteAccount(r.Context(), userID, in.Password) }) {
		w.WriteHeader(http.StatusNoContent)
	}
}

// CodeSends limita os e-mails de código. Só o envio aceito conta.
type CodeSends struct {
	// PerPair é por origem e e-mail, menor que o limite do e-mail: uma origem só não gasta os envios de outra pessoa.
	PerPair, PerOrigin FailureLimiter
	// Total protege a cota do servidor de e-mail.
	Total    FailureLimiter
	OriginOf func(*http.Request) string
}

func (l *CodeSends) pair(r *http.Request, email string) string {
	return l.OriginOf(r) + "|" + strings.ToLower(strings.TrimSpace(email))
}

// blocked devolve true se já respondeu.
func (l *CodeSends) blocked(w http.ResponseWriter, r *http.Request, email string) bool {
	if l == nil {
		return false
	}
	if no, retry := l.PerPair.Blocked(l.pair(r, email)); no {
		httpx.TooManyRequests(w, retry)
		return true
	}
	if no, retry := l.PerOrigin.Blocked(l.OriginOf(r)); no {
		httpx.TooManyRequests(w, retry)
		return true
	}
	if no, _ := l.Total.Blocked(""); no {
		slog.Error("limite diário de e-mails de código atingido")
		return customerError(w, ErrMailUnavailable)
	}
	return false
}

func (l *CodeSends) count(r *http.Request, email string) {
	if l == nil {
		return
	}
	l.PerPair.Allow(l.pair(r, email))
	l.PerOrigin.Allow(l.OriginOf(r))
	l.Total.Allow("")
}

// withPassword limita as tentativas por conta, certas ou erradas: um token roubado não serve para adivinhar a senha, nem
// com pedidos ao mesmo tempo, e ninguém ocupa o servidor com o bcrypt. Com false, já respondeu.
func (h *Handler) withPassword(w http.ResponseWriter, r *http.Request, do func(userID string) error) bool {
	me, _ := ClaimsFrom(r.Context())
	key := "account:" + me.UserID
	if h.failures != nil {
		if ok, retry := h.failures.Allow(key); !ok {
			httpx.TooManyRequests(w, retry)
			return false
		}
	}
	return !customerError(w, do(me.UserID))
}

// customerError traduz erros de domínio; devolve true se já respondeu. Senha errada é 422, e não 401, porque a sessão
// continua boa.
func customerError(w http.ResponseWriter, err error) bool {
	var wait WaitError
	switch {
	case err == nil:
		return false
	case errors.As(err, &wait):
		httpx.TooManyRequests(w, wait.After)
	case errors.Is(err, ErrInvalid):
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid", err.Error())
	case errors.Is(err, ErrInvalidCode):
		httpx.Error(w, http.StatusUnprocessableEntity, "invalid_code", "Código incorreto ou vencido")
	case errors.Is(err, ErrWrongPassword):
		httpx.Error(w, http.StatusUnprocessableEntity, "wrong_password", "Senha incorreta")
	case errors.Is(err, ErrMailUnavailable):
		httpx.Error(w, http.StatusServiceUnavailable, "email_unavailable", "Não foi possível enviar o e-mail agora. Tente de novo mais tarde.")
	case errors.Is(err, ErrForbidden):
		httpx.Error(w, http.StatusForbidden, "forbidden", "Acesso negado")
	default:
		httpx.InternalError(w)
	}
	return true
}
