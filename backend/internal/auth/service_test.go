package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// emp é a empresa das contas destes testes.
const emp = "emp-1"

// fakeCompanies: toda empresa está ativa, menos as listadas.
type fakeCompanies struct{ inactive map[string]bool }

func (c fakeCompanies) Active(_ context.Context, id string) (bool, error) {
	return !c.inactive[id], nil
}

type fakeRepo struct{ byID map[string]User }

func newFakeRepo() *fakeRepo { return &fakeRepo{byID: map[string]User{}} }

func (r *fakeRepo) Insert(_ context.Context, u User) error {
	for _, o := range r.byID {
		if o.Email == u.Email {
			return ErrEmailConflict
		}
	}
	r.byID[u.ID] = u
	return nil
}
func (r *fakeRepo) FindByID(_ context.Context, id string) (User, error) {
	u, ok := r.byID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}
func (r *fakeRepo) FindByEmail(_ context.Context, email string) (User, error) {
	for _, u := range r.byID {
		if u.Email == email {
			return u, nil
		}
	}
	return User{}, ErrNotFound
}
func (r *fakeRepo) List(_ context.Context, companyID string) ([]User, error) {
	var out []User
	for _, u := range r.byID {
		if u.CompanyID == companyID {
			out = append(out, u)
		}
	}
	return out, nil
}
func (r *fakeRepo) FindByIDForUpdate(ctx context.Context, id string) (User, error) {
	return r.FindByID(ctx, id)
}
func (r *fakeRepo) Delete(_ context.Context, id string) error {
	delete(r.byID, id)
	return nil
}
func (r *fakeRepo) LockActiveAdmins(_ context.Context, companyID string) ([]string, error) {
	var ids []string
	for _, u := range r.byID {
		if u.CompanyID == companyID && u.Role == RoleAdmin && u.Active {
			ids = append(ids, u.ID)
		}
	}
	return ids, nil
}

func ptr[T any](v T) *T { return &v }

// semeiaAdmin grava o ator "admin" como ADMIN ativo: o UpdateUser só aceita ator assim (N1).
func (r *fakeRepo) semeiaAdmin() {
	r.byID["admin"] = User{ID: "admin", CompanyID: emp, Email: "root@b.example", Role: RoleAdmin, Active: true}
}
func (r *fakeRepo) Update(_ context.Context, u User) error {
	if _, ok := r.byID[u.ID]; !ok {
		return ErrNotFound
	}
	r.byID[u.ID] = u
	return nil
}

// fakeHasher evita o custo do bcrypt nos testes unitários.
type fakeHasher struct{ verifyCalls int }

func (h *fakeHasher) Hash(p string) (string, error) { return "h:" + p, nil }
func (h *fakeHasher) Verify(hash, p string) error {
	h.verifyCalls++
	if hash != "h:"+p {
		return errors.New("senha não confere")
	}
	return nil
}

func newSvc(t *testing.T) (*Service, *fakeRepo, *fakeHasher) {
	t.Helper()
	repo, h := newFakeRepo(), &fakeHasher{}
	s, err := NewService(Deps{Companies: fakeCompanies{}, Users: repo, Sessions: newFakeSessions(), Hasher: h, Tokens: &fakeTokens{}, Tx: fakeTx{}})
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC) }
	return s, repo, h
}

const goodPass = "uma-senha-longa-1"

func TestCreateUserValidacoes(t *testing.T) {
	tests := []struct {
		name, email, pass string
		role              Role
		wantErr           error
	}{
		{"ok", "Operador@Tracknode.example ", goodPass, RoleOperator, nil},
		{"senha curta (11)", "a@b.example", strings.Repeat("x", 11), RoleOperator, ErrInvalid},
		{"senha no mínimo (12)", "a@b.example", strings.Repeat("x", 12), RoleOperator, nil},
		{"senha acima de 72 bytes", "a@b.example", strings.Repeat("x", 73), RoleOperator, ErrInvalid},
		{"e-mail inválido", "sem-arroba", goodPass, RoleOperator, ErrInvalid},
		{"e-mail com nome de exibição", "Fulano <a@b.example>", goodPass, RoleOperator, ErrInvalid},
		{"perfil desconhecido", "a@b.example", goodPass, Role("ROOT"), ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, _, _ := newSvc(t)
			u, err := s.CreateUser(context.Background(), emp, tc.email, tc.pass, tc.role)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("erro = %v, quero %v", err, tc.wantErr)
			}
			if err == nil && (u.Email != strings.ToLower(strings.TrimSpace(tc.email)) || !u.Active || u.PasswordHash == tc.pass) {
				t.Fatalf("usuário inesperado: %+v", u)
			}
		})
	}
}

func TestCreateUserEmailDuplicado(t *testing.T) {
	s, _, _ := newSvc(t)
	ctx := context.Background()
	if _, err := s.CreateUser(ctx, emp, "a@b.example", goodPass, RoleAdmin); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateUser(ctx, emp, "A@B.example", goodPass, RoleAdmin); !errors.Is(err, ErrEmailConflict) {
		t.Fatalf("erro = %v, quero ErrEmailConflict", err)
	}
}

func TestAuthenticate(t *testing.T) {
	ctx := context.Background()
	s, repo, h := newSvc(t)
	repo.semeiaAdmin()
	u, _ := s.CreateUser(ctx, emp, "op@b.example", goodPass, RoleOperator)

	t.Run("credenciais certas", func(t *testing.T) {
		got, err := s.Authenticate(ctx, " OP@b.example", goodPass)
		if err != nil || got.ID != u.ID {
			t.Fatalf("got=%+v err=%v", got, err)
		}
	})
	t.Run("senha errada, e-mail inexistente e usuário inativo dão o mesmo erro", func(t *testing.T) {
		if _, err := s.UpdateUser(ctx, "admin", u.ID, UserPatch{Active: ptr(false)}); err != nil {
			t.Fatal(err)
		}
		for name, c := range map[string][2]string{
			"inativo":      {"op@b.example", goodPass},
			"senha errada": {"op@b.example", "outra-senha-qualquer"},
			"inexistente":  {"nao@existe.example", goodPass},
		} {
			if _, err := s.Authenticate(ctx, c[0], c[1]); err != ErrInvalidCredentials {
				t.Fatalf("%s: erro = %v, quero ErrInvalidCredentials exato", name, err)
			}
		}
	})
	t.Run("e-mail inexistente ainda gasta uma verificação de hash", func(t *testing.T) {
		before := h.verifyCalls
		_, _ = s.Authenticate(ctx, "ninguem@b.example", goodPass)
		if h.verifyCalls != before+1 {
			t.Fatalf("verificações: %d -> %d, quero +1 (anti enumeração por tempo)", before, h.verifyCalls)
		}
	})
}

func TestAtualizacoes(t *testing.T) {
	ctx := context.Background()
	s, repo, _ := newSvc(t)
	u, _ := s.CreateUser(ctx, emp, "a@b.example", goodPass, RoleOperator)
	adm, _ := s.CreateUser(ctx, emp, "adm@b.example", goodPass, RoleAdmin)

	actor := adm.ID
	if got, err := s.UpdateUser(ctx, actor, u.ID, UserPatch{Role: ptr(RoleAuditor)}); err != nil || got.Role != RoleAuditor {
		t.Fatalf("mudar perfil got=%+v err=%v", got, err)
	}
	if _, err := s.UpdateUser(ctx, actor, u.ID, UserPatch{Role: ptr(Role("ROOT"))}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("perfil inválido: %v", err)
	}
	if _, err := s.UpdateUser(ctx, actor, u.ID, UserPatch{Password: ptr("curta")}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("senha curta: %v", err)
	}
	if _, err := s.UpdateUser(ctx, actor, u.ID, UserPatch{Password: ptr("nova-senha-bem-longa")}); err != nil {
		t.Fatal(err)
	}
	if repo.byID[u.ID].PasswordHash != "h:nova-senha-bem-longa" {
		t.Fatal("hash novo não foi gravado")
	}
	if _, err := s.UpdateUser(ctx, actor, "nao-existe", UserPatch{Active: ptr(false)}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("usuário inexistente: %v", err)
	}
	if _, err := s.UpdateUser(ctx, actor, u.ID, UserPatch{}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("patch vazio: %v", err)
	}
}

func TestUpdateUserTudoOuNada(t *testing.T) {
	ctx := context.Background()
	s, repo, _ := newSvc(t)
	u, _ := s.CreateUser(ctx, emp, "a@b.example", goodPass, RoleOperator)
	adm, _ := s.CreateUser(ctx, emp, "adm@b.example", goodPass, RoleAdmin)
	// perfil válido + senha recusada: nada grava (antes, o perfil mudava e a resposta era erro)
	if _, err := s.UpdateUser(ctx, adm.ID, u.ID, UserPatch{Role: ptr(RoleAuditor), Password: ptr("curta")}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("senha curta: %v", err)
	}
	if got := repo.byID[u.ID]; got.Role != RoleOperator || got.PasswordHash != "h:"+goodPass {
		t.Fatalf("nada deveria ter mudado: %+v", got)
	}
	// os três campos juntos gravam de uma vez
	got, err := s.UpdateUser(ctx, adm.ID, u.ID, UserPatch{Role: ptr(RoleAuditor), Active: ptr(false), Password: ptr("nova-senha-bem-longa")})
	if err != nil || got.Role != RoleAuditor || got.Active || got.PasswordHash != "h:nova-senha-bem-longa" || repo.byID[u.ID] != got {
		t.Fatalf("got=%+v err=%v", got, err)
	}
}

func TestUpdateUserProtegeOsAdministradores(t *testing.T) {
	ctx := context.Background()
	s, repo, _ := newSvc(t)
	a, _ := s.CreateUser(ctx, emp, "a@b.example", goodPass, RoleAdmin)
	b, _ := s.CreateUser(ctx, emp, "b@b.example", goodPass, RoleAdmin)

	for name, p := range map[string]UserPatch{"desativar": {Active: ptr(false)}, "rebaixar": {Role: ptr(RoleOperator)}} {
		if _, err := s.UpdateUser(ctx, a.ID, a.ID, p); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s a si mesmo: %v, quero ErrInvalid", name, err)
		}
	}
	if _, err := s.UpdateUser(ctx, a.ID, a.ID, UserPatch{Password: ptr("nova-senha-bem-longa")}); err != nil {
		t.Fatalf("trocar a própria senha é permitido: %v", err)
	}
	// a rebaixa b: sobra um administrador
	if _, err := s.UpdateUser(ctx, a.ID, b.ID, UserPatch{Role: ptr(RoleOperator)}); err != nil {
		t.Fatal(err)
	}
	// b (já sem perfil de admin, com token antigo) tenta desativar a, o último: recusado
	for name, p := range map[string]UserPatch{"desativar": {Active: ptr(false)}, "rebaixar": {Role: ptr(RoleAuditor)}} {
		if _, err := s.UpdateUser(ctx, b.ID, a.ID, p); !errors.Is(err, ErrForbidden) {
			t.Errorf("%s o último administrador: %v, quero ErrForbidden", name, err)
		}
	}
	if got := repo.byID[a.ID]; got.Role != RoleAdmin || !got.Active {
		t.Fatalf("o último administrador mudou: %+v", got)
	}
	// manter o perfil ADMIN explicitamente não conta como rebaixar
	if _, err := s.UpdateUser(ctx, a.ID, a.ID, UserPatch{Role: ptr(RoleAdmin), Active: ptr(true)}); err != nil {
		t.Fatalf("reafirmar ADMIN ativo: %v", err)
	}
}

// N1: o perfil do token pode estar até 15 min atrasado. Um ADMIN desativado ou rebaixado nesse
// intervalo não reativa nem promove a si mesmo, nem promove outra pessoa.
func TestUpdateUserExigeAdministradorAtivoNoBanco(t *testing.T) {
	ctx := context.Background()
	casos := []struct {
		nome   string
		estado func(u *User)
	}{
		{"desativado", func(u *User) { u.Active = false }},
		{"rebaixado", func(u *User) { u.Role = RoleOperator }},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			s, repo, _ := newSvc(t)
			a, _ := s.CreateUser(ctx, emp, "a@b.example", goodPass, RoleAdmin)
			x, _ := s.CreateUser(ctx, emp, "x@b.example", goodPass, RoleAdmin)
			op, _ := s.CreateUser(ctx, emp, "op@b.example", goodPass, RoleOperator)
			u := repo.byID[x.ID]
			c.estado(&u)
			repo.byID[x.ID] = u

			for nome, alvo := range map[string]struct {
				id string
				p  UserPatch
			}{
				"reativar/promover a si": {x.ID, UserPatch{Role: ptr(RoleAdmin), Active: ptr(true)}},
				"promover outro":         {op.ID, UserPatch{Role: ptr(RoleAdmin)}},
				"desativar um admin":     {a.ID, UserPatch{Active: ptr(false)}},
			} {
				if _, err := s.UpdateUser(ctx, x.ID, alvo.id, alvo.p); !errors.Is(err, ErrForbidden) {
					t.Errorf("%s: %v, quero ErrForbidden", nome, err)
				}
			}
			if repo.byID[x.ID] != u || repo.byID[op.ID].Role != RoleOperator || !repo.byID[a.ID].Active {
				t.Fatal("nada deveria ter mudado")
			}
		})
	}
}

// decisão perfil-conferido-no-banco: criar usuário a pedido de alguém confere, dentro da transação, que quem pede é ADMIN ativo.
func TestCreateUserAsExigeAdministradorAtivoNoBanco(t *testing.T) {
	ctx := context.Background()
	casos := []struct {
		nome   string
		estado func(u *User)
		quero  error
	}{
		{"admin ativo cria", func(*User) {}, nil},
		{"desativado não cria", func(u *User) { u.Active = false }, ErrForbidden},
		{"rebaixado não cria", func(u *User) { u.Role = RoleOperator }, ErrForbidden},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			s, repo, _ := newSvc(t)
			x, _ := s.CreateUser(ctx, emp, "x@b.example", goodPass, RoleAdmin)
			u := repo.byID[x.ID]
			c.estado(&u)
			repo.byID[x.ID] = u
			novo, err := s.CreateUserAs(ctx, x.ID, "novo@b.example", goodPass, RoleAdmin)
			if !errors.Is(err, c.quero) || c.quero == nil && err != nil {
				t.Fatalf("err=%v, quero %v", err, c.quero)
			}
			_, gravou := repo.byID[novo.ID]
			if gravou != (c.quero == nil) {
				t.Fatalf("gravou=%v, quero %v", gravou, c.quero == nil)
			}
		})
	}
	t.Run("ator inexistente não cria", func(t *testing.T) {
		s, _, _ := newSvc(t)
		if _, err := s.CreateUserAs(ctx, "nao-existe", "novo@b.example", goodPass, RoleOperator); !errors.Is(err, ErrForbidden) {
			t.Fatalf("err=%v, quero ErrForbidden", err)
		}
	})
	t.Run("validação vem antes da transação", func(t *testing.T) {
		s, _, _ := newSvc(t)
		x, _ := s.CreateUser(ctx, emp, "x@b.example", goodPass, RoleAdmin)
		if _, err := s.CreateUserAs(ctx, x.ID, "novo@b.example", "curta", RoleOperator); !errors.Is(err, ErrInvalid) {
			t.Fatalf("senha curta: %v", err)
		}
		if _, err := s.CreateUserAs(ctx, x.ID, "x@b.example", goodPass, RoleOperator); !errors.Is(err, ErrEmailConflict) {
			t.Fatalf("e-mail repetido: %v", err)
		}
	})
}

func TestPermissaoDeEscrita(t *testing.T) {
	for role, want := range map[Role]bool{RoleAdmin: true, RoleOperator: true, RoleAuditor: false} {
		if role.CanWrite() != want {
			t.Fatalf("%s.CanWrite() = %v", role, !want)
		}
	}
}
