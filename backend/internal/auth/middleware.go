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

// RequirePlatform deixa passar só a conta da plataforma, conferida no banco. Use depois de Authenticated.
func (s *Service) RequirePlatform() httpx.Middleware {
	return s.requireCurrentRole(func(r Role) bool { return r == RolePlatform })
}

// RequireCustomer deixa passar só conta de cliente, conferida no banco. Use depois de Authenticated.
func (s *Service) RequireCustomer() httpx.Middleware {
	return s.requireCurrentRole(func(r Role) bool { return r == RoleCustomer })
}

// RequireCompany barra quem não é da equipe de uma empresa (plataforma e cliente). Vale pelo token, como toda
// leitura. Use depois de Authenticated.
func (s *Service) RequireCompany() httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if c, ok := ClaimsFrom(r.Context()); !ok || c.CompanyID == "" {
				httpx.Error(w, http.StatusForbidden, "forbidden", "Acesso negado")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// requireCurrentRole relê o usuário no banco, porque o perfil do token pode estar até 15 min atrasado.
// Conta inexistente, inativa ou de empresa inativa dá 401; perfil não permitido, 403. As claims seguem com o perfil atual.
func (s *Service) requireCurrentRole(allowed func(Role) bool) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, ok := ClaimsFrom(r.Context())
			if !ok {
				unauthorized(w)
				return
			}
			u, err := s.repo.FindByID(r.Context(), c.UserID)
			if errors.Is(err, ErrNotFound) {
				unauthorized(w)
				return
			}
			enabled := false
			if err == nil {
				enabled, err = s.enabled(r.Context(), u)
			}
			if err != nil {
				httpx.InternalError(w)
				return
			}
			if !enabled {
				unauthorized(w)
				return
			}
			if !allowed(u.Role) {
				httpx.Error(w, http.StatusForbidden, "forbidden", "Acesso negado")
				return
			}
			c.Role, c.CompanyID = u.Role, u.CompanyID
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), claimsKey{}, c)))
		})
	}
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="tracknode"`)
	httpx.Error(w, http.StatusUnauthorized, "unauthorized", "Sessão inválida ou expirada")
}
