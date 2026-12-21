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

// RequireActiveWrite deixa passar só quem pode escrever (ADMIN e OPERATOR) agora, conferido no banco
// a cada pedido: um usuário desativado ou rebaixado a AUDITOR não grava produto nem evento com o token
// antigo (decisão perfil-conferido-no-banco). Use depois de Authenticated.
func (s *Service) RequireActiveWrite() httpx.Middleware {
	return s.requireCurrentRole(func(r Role) bool { return r.CanWrite() })
}

// RequireActiveAdmin deixa passar só quem é ADMIN ativo agora, conferido no banco a cada pedido: um
// ADMIN desativado ou rebaixado não gere usuários com o token antigo (decisão perfil-conferido-no-banco). Use depois de
// Authenticated.
func (s *Service) RequireActiveAdmin() httpx.Middleware {
	return s.requireCurrentRole(func(r Role) bool { return r == RoleAdmin })
}

// requireCurrentRole relê o usuário no banco, porque o perfil do token pode estar até 15 min atrasado.
// Conta inativa ou inexistente dá 401; perfil não permitido, 403. As claims seguem com o perfil atual.
func (s *Service) requireCurrentRole(allowed func(Role) bool) httpx.Middleware {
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
			if !allowed(u.Role) {
				httpx.Error(w, http.StatusForbidden, "forbidden", "Acesso negado")
				return
			}
			c.Role = u.Role
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, c)))
		})
	}
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="tracknode"`)
	httpx.Error(w, http.StatusUnauthorized, "unauthorized", "Sessão inválida ou expirada")
}
