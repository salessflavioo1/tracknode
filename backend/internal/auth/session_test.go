package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type fakeSessions struct {
	byID      map[string]RefreshToken
	failMark  bool // simula outra requisição ter usado o token no mesmo instante
	revokeAll int
}

func newFakeSessions() *fakeSessions { return &fakeSessions{byID: map[string]RefreshToken{}} }

func (f *fakeSessions) InsertRefresh(_ context.Context, t RefreshToken) error {
	f.byID[t.ID] = t
	return nil
}
func (f *fakeSessions) FindRefreshByHash(_ context.Context, h string) (RefreshToken, error) {
	for _, t := range f.byID {
		if t.TokenHash == h {
			return t, nil
		}
	}
	return RefreshToken{}, ErrNotFound
}
func (f *fakeSessions) MarkRefreshUsed(_ context.Context, id string, at time.Time) (bool, error) {
	t := f.byID[id]
	if f.failMark || t.UsedAt != nil || t.RevokedAt != nil {
		return false, nil
	}
	t.UsedAt = &at
	f.byID[id] = t
	return true, nil
}
func (f *fakeSessions) RevokeFamily(_ context.Context, fam string, at time.Time) error {
	for id, t := range f.byID {
		if t.FamilyID == fam && t.RevokedAt == nil {
			t.RevokedAt = &at
			f.byID[id] = t
		}
	}
	return nil
}
func (f *fakeSessions) RevokeUserSessions(_ context.Context, uid string, at time.Time) error {
	f.revokeAll++
	for id, t := range f.byID {
		if t.UserID == uid && t.RevokedAt == nil {
			t.RevokedAt = &at
			f.byID[id] = t
		}
	}
	return nil
}

type fakeTx struct{}

func (fakeTx) WithinTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type fakeTokens struct{}

func (fakeTokens) Issue(c Claims, ttl time.Duration) (string, time.Time, error) {
	return "acc:" + c.UserID + ":" + string(c.Role), time.Time{}.Add(ttl), nil
}
func (fakeTokens) Parse(tok string) (Claims, error) {
	p := strings.Split(tok, ":")
	if len(p) != 3 || p[0] != "acc" {
		return Claims{}, errors.New("ruim")
	}
	return Claims{UserID: p[1], CompanyID: emp, Role: Role(p[2])}, nil
}

type sessFixture struct {
	svc      *Service
	repo     *fakeRepo
	sessions *fakeSessions
	user     User
	clock    time.Time
}

func newSessFixture(t *testing.T) *sessFixture {
	t.Helper()
	f := &sessFixture{repo: newFakeRepo(), sessions: newFakeSessions(), clock: time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)}
	svc, err := NewService(Deps{Companies: fakeCompanies{}, Users: f.repo, Sessions: f.sessions, Hasher: &fakeHasher{}, Tokens: fakeTokens{}, Tx: fakeTx{},
		AccessTTL: 15 * time.Minute, RefreshTTL: 30 * 24 * time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	svc.now = func() time.Time { return f.clock }
	f.svc = svc
	f.repo.semeiaAdmin()
	f.user, err = svc.CreateUser(context.Background(), emp, "op@b.example", goodPass, RoleOperator)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestLoginAbreSessao(t *testing.T) {
	f := newSessFixture(t)
	s, err := f.svc.Login(context.Background(), "op@b.example", goodPass)
	if err != nil {
		t.Fatal(err)
	}
	if s.AccessToken != "acc:"+f.user.ID+":OPERATOR" || s.RefreshToken == "" || !s.RefreshExpiresAt.Equal(f.clock.Add(30*24*time.Hour)) {
		t.Fatalf("sessão inesperada: %+v", s)
	}
	if len(s.RefreshToken) < 43 { // 32 bytes em base64url sem padding
		t.Fatalf("refresh curto demais: %d", len(s.RefreshToken))
	}
	for _, rt := range f.sessions.byID {
		if rt.TokenHash == s.RefreshToken || strings.Contains(rt.TokenHash, s.RefreshToken) {
			t.Fatal("o refresh token foi gravado em claro")
		}
	}
	if _, err := f.svc.Login(context.Background(), "op@b.example", "senha-errada-qualquer"); err != ErrInvalidCredentials {
		t.Fatalf("senha errada: %v", err)
	}
}

func TestRefreshRotaEReusoRevogaAFamilia(t *testing.T) {
	ctx := context.Background()
	f := newSessFixture(t)
	first, _ := f.svc.Login(ctx, "op@b.example", goodPass)

	second, err := f.svc.Refresh(ctx, first.RefreshToken)
	if err != nil || second.RefreshToken == first.RefreshToken {
		t.Fatalf("refresh deveria rotacionar: %+v err=%v", second, err)
	}
	// reapresentar o primeiro (já usado) = suspeita de roubo: recusa e derruba a família toda
	if _, err := f.svc.Refresh(ctx, first.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("reuso: erro = %v, quero ErrInvalidToken", err)
	}
	if _, err := f.svc.Refresh(ctx, second.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("o token novo da família comprometida deveria ter sido revogado: %v", err)
	}
}

func TestRefreshRecusas(t *testing.T) {
	ctx := context.Background()
	t.Run("token desconhecido", func(t *testing.T) {
		f := newSessFixture(t)
		if _, err := f.svc.Refresh(ctx, "nao-existe"); !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("erro = %v", err)
		}
	})
	t.Run("expirado", func(t *testing.T) {
		f := newSessFixture(t)
		s, _ := f.svc.Login(ctx, "op@b.example", goodPass)
		f.clock = f.clock.Add(30*24*time.Hour + time.Second)
		if _, err := f.svc.Refresh(ctx, s.RefreshToken); !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("erro = %v", err)
		}
	})
	t.Run("usuário desativado depois do login", func(t *testing.T) {
		f := newSessFixture(t)
		s, _ := f.svc.Login(ctx, "op@b.example", goodPass)
		u := f.repo.byID[f.user.ID]
		u.Active = false // desativação feita direto (sem passar por SetActive, que já revoga)
		f.repo.byID[u.ID] = u
		if _, err := f.svc.Refresh(ctx, s.RefreshToken); !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("erro = %v", err)
		}
	})
	t.Run("uso simultâneo: quem perde a corrida derruba a família", func(t *testing.T) {
		f := newSessFixture(t)
		s, _ := f.svc.Login(ctx, "op@b.example", goodPass)
		f.sessions.failMark = true
		if _, err := f.svc.Refresh(ctx, s.RefreshToken); !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("erro = %v", err)
		}
		for _, rt := range f.sessions.byID {
			if rt.RevokedAt == nil {
				t.Fatal("a família deveria estar revogada")
			}
		}
	})
}

func TestRefreshReleOPerfilDoBanco(t *testing.T) {
	ctx := context.Background()
	f := newSessFixture(t)
	s, _ := f.svc.Login(ctx, "op@b.example", goodPass)
	if _, err := f.svc.UpdateUser(ctx, "admin", f.user.ID, UserPatch{Role: ptr(RoleAuditor)}); err != nil {
		t.Fatal(err)
	}
	next, err := f.svc.Refresh(ctx, s.RefreshToken)
	if err != nil || next.AccessToken != "acc:"+f.user.ID+":AUDITOR" {
		t.Fatalf("o novo access token deveria refletir o perfil atual: %+v err=%v", next, err)
	}
}

func TestLogout(t *testing.T) {
	ctx := context.Background()
	f := newSessFixture(t)
	s, _ := f.svc.Login(ctx, "op@b.example", goodPass)
	if err := f.svc.Logout(ctx, s.RefreshToken); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Refresh(ctx, s.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("depois do logout o refresh deve falhar: %v", err)
	}
	if err := f.svc.Logout(ctx, "desconhecido"); err != nil {
		t.Fatalf("logout é idempotente: %v", err)
	}
}

func TestDesativarETrocarSenhaEncerramSessoes(t *testing.T) {
	ctx := context.Background()
	for name, act := range map[string]func(f *sessFixture) error{
		"desativar": func(f *sessFixture) error {
			_, err := f.svc.UpdateUser(ctx, "admin", f.user.ID, UserPatch{Active: ptr(false)})
			return err
		},
		"trocar senha": func(f *sessFixture) error {
			_, err := f.svc.UpdateUser(ctx, "admin", f.user.ID, UserPatch{Password: ptr("outra-senha-bem-longa")})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newSessFixture(t)
			s, _ := f.svc.Login(ctx, "op@b.example", goodPass)
			if err := act(f); err != nil {
				t.Fatal(err)
			}
			if _, err := f.svc.Refresh(ctx, s.RefreshToken); !errors.Is(err, ErrInvalidToken) {
				t.Fatalf("sessão deveria ter sido encerrada: %v", err)
			}
		})
	}
	t.Run("mudar só o perfil não encerra", func(t *testing.T) {
		f := newSessFixture(t)
		s, _ := f.svc.Login(ctx, "op@b.example", goodPass)
		_, _ = f.svc.UpdateUser(ctx, "admin", f.user.ID, UserPatch{Role: ptr(RoleAdmin)})
		if _, err := f.svc.Refresh(ctx, s.RefreshToken); err != nil {
			t.Fatalf("erro = %v", err)
		}
	})
}

func TestParseAccessExigePerfilValido(t *testing.T) {
	f := newSessFixture(t)
	if c, err := f.svc.ParseAccess("acc:u1:ADMIN"); err != nil || c.Role != RoleAdmin {
		t.Fatalf("c=%+v err=%v", c, err)
	}
	for _, bad := range []string{"acc:u1:ROOT", "acc::ADMIN", "lixo"} {
		if _, err := f.svc.ParseAccess(bad); !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("%q deveria ser recusado: %v", bad, err)
		}
	}
}
