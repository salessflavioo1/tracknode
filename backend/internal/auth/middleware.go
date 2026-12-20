package auth

import (
	"context"
	"errors"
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

// RequireActiveAdmin deixa passar só quem é ADMIN ativo agora, conferido no banco a cada pedido: o
// perfil do token pode estar até 15 min atrasado, e um ADMIN desativado ou rebaixado não pode, nesse
// intervalo, gerir usuários. Conta inativa ou inexistente dá 401; perfil diferente de ADMIN, 403.
// As claims seguem com o perfil atual. Use depois de Authenticated.
func (s *Service) RequireActiveAdmin() httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, ok := ClaimsFrom(r.Context())
			if !ok {
				unauthorized(w)
				return
			}
			u, err := s.repo.FindByID(r.Context(), c.UserID)
			if errors.Is(err, ErrNotFound) || err == nil && !u.Active {
				unauthorized(w)
				return
			}
			if err != nil {
				httpx.InternalError(w)
				return
			}
			if u.Role != RoleAdmin {
				httpx.Error(w, http.StatusForbidden, "forbidden", "Acesso negado")
				return
			}
			c.Role = u.Role
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, c)))
		})
	}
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
