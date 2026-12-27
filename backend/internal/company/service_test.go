package company

import (
	"context"
	"errors"
	"testing"
)

type fakeRepo struct{ byID map[string]Company }

func (r *fakeRepo) Insert(_ context.Context, c Company) error { r.byID[c.ID] = c; return nil }
func (r *fakeRepo) Update(_ context.Context, c Company) error { r.byID[c.ID] = c; return nil }
func (r *fakeRepo) FindByID(_ context.Context, id string) (Company, error) {
	c, ok := r.byID[id]
	if !ok {
		return Company{}, ErrNotFound
	}
	return c, nil
}
func (r *fakeRepo) FindByIDForUpdate(ctx context.Context, id string) (Company, error) {
	return r.FindByID(ctx, id)
}
func (r *fakeRepo) List(context.Context) ([]Company, error) { return nil, nil }

type fakeTx struct{}

func (fakeTx) WithinTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type fakeAdmins struct{ got []string }

func (a *fakeAdmins) CreateFirstAdmin(_ context.Context, companyID, email, _ string) error {
	a.got = append(a.got, companyID+" "+email)
	return nil
}

func newSvc() (*Service, *fakeRepo, *fakeAdmins) {
	r, a := &fakeRepo{byID: map[string]Company{}}, &fakeAdmins{}
	return NewService(r, fakeTx{}, a, func(s string) bool { return s == "STORED" || s == "SOLD" }), r, a
}

func ptr[T any](v T) *T { return &v }

func TestCreate(t *testing.T) {
	s, _, admins := newSvc()
	c, err := s.Create(context.Background(), CreateInput{Name: "  Marca Um ", AdminEmail: "a@b.example"})
	if err != nil || c.Name != "Marca Um" || !c.Active || c.CollectionLabel == "" || c.ItemLabel == "" {
		t.Fatalf("c=%+v err=%v", c, err)
	}
	if len(admins.got) != 1 || admins.got[0] != c.ID+" a@b.example" {
		t.Fatalf("primeiro administrador: %v", admins.got)
	}
	if _, err := s.Create(context.Background(), CreateInput{Name: " "}); !errors.Is(err, ErrInvalid) || len(admins.got) != 1 {
		t.Fatalf("sem nome: %v", err)
	}
}

func TestUpdateSettings(t *testing.T) {
	ctx := context.Background()
	tests := map[string]struct {
		p    Settings
		want error
	}{
		"nomes do ramo":          {Settings{CollectionLabel: ptr("Safra"), ItemLabel: ptr("Garrafa")}, nil},
		"etapas com nome":        {Settings{Steps: &[]Step{{"STORED", "Na adega"}, {"SOLD", "Vendida"}}}, nil},
		"etapa desconhecida":     {Settings{Steps: &[]Step{{"VOANDO", "x"}}}, ErrInvalid},
		"etapa repetida":         {Settings{Steps: &[]Step{{"SOLD", "a"}, {"SOLD", "b"}}}, ErrInvalid},
		"etapa sem nome":         {Settings{Steps: &[]Step{{"SOLD", "  "}}}, ErrInvalid},
		"plurais":                {Settings{CollectionLabelPlural: ptr("Safras"), ItemLabelPlural: ptr("Garrafas")}, nil},
		"plural vazio":           {Settings{ItemLabelPlural: ptr("")}, ErrInvalid},
		"nome de exibição vazio": {Settings{ItemLabel: ptr(" ")}, ErrInvalid},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			s, r, _ := newSvc()
			c, _ := s.Create(ctx, CreateInput{Name: "Marca"})
			_, err := s.UpdateSettings(ctx, c.ID, tc.p)
			if !errors.Is(err, tc.want) {
				t.Fatalf("erro = %v, quero %v", err, tc.want)
			}
			if tc.want != nil && r.byID[c.ID].ItemLabel != "Item" {
				t.Fatal("ajuste recusado não pode gravar")
			}
		})
	}
}
