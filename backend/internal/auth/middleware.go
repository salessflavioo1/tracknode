package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/httpx"
)

type claimsKey struct{}

// ClaimsFrom devolve o usuário autenticado da requisição, se houver.
func ClaimsFrom(ctx context.Context) (Claims, bool) {
	c, ok := ctx.Value(claimsKey{}).(Claims)
	return c, ok
}

// Authenticated exige um access token válido no cabeçalho Authorization: Bearer.
func (s *Service) Authenticated() httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
				unauthorized(w)
				return
			}
			c, err := s.ParseAccess(strings.TrimSpace(token))
			if err != nil {
				unauthorized(w)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, c)))
		})
	}
}

// RequireWrite deixa passar só quem pode escrever (ADMIN e OPERATOR). Use depois de Authenticated.
func RequireWrite() httpx.Middleware {
	return requireRole(func(r Role) bool { return r.CanWrite() })
}

// RequireAdmin deixa passar só o ADMIN. Use depois de Authenticated.
func RequireAdmin() httpx.Middleware {
	return requireRole(func(r Role) bool { return r == RoleAdmin })
}

func requireRole(allowed func(Role) bool) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, ok := ClaimsFrom(r.Context())
			if !ok {
				unauthorized(w)
				return
			}
			if !allowed(c.Role) {
				httpx.Error(w, http.StatusForbidden, "forbidden", "Acesso negado")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="tracknode"`)
	httpx.Error(w, http.StatusUnauthorized, "unauthorized", "Sessão inválida ou expirada")
}
