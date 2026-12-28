package product

import (
	"context"
	"errors"
	"sort"
	"strings"
	"testing"
	"time"
)

// emp é a empresa dos produtos destes testes.
const emp = "emp-1"

type fakeRepo struct {
	bySKU    map[string]Product
	byID     map[string]Product
	lastPage Page
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{bySKU: map[string]Product{}, byID: map[string]Product{}}
}

func (r *fakeRepo) Insert(_ context.Context, p Product) error {
	if _, ok := r.bySKU[p.SKU]; ok {
		return ErrSKUConflict
	}
	r.bySKU[p.SKU], r.byID[p.ID] = p, p
	return nil
}
func (r *fakeRepo) FindByIDForUpdate(ctx context.Context, id string) (Product, error) {
	return r.FindByID(ctx, id)
}
func (r *fakeRepo) FindByID(_ context.Context, id string) (Product, error) {
	if p, ok := r.byID[id]; ok {
		return p, nil
	}
	return Product{}, ErrNotFound
}
func (r *fakeRepo) FindBySKU(_ context.Context, companyID, sku string) (Product, error) {
	if p, ok := r.bySKU[sku]; ok && p.CompanyID == companyID {
		return p, nil
	}
	return Product{}, ErrNotFound
}
func (r *fakeRepo) FindInCompany(ctx context.Context, companyID, id string) (Product, error) {
	p, err := r.FindByID(ctx, id)
	if err != nil || p.CompanyID != companyID {
		return Product{}, ErrNotFound
	}
	return p, nil
}
func (r *fakeRepo) ListBySerial(context.Context, string, string, int, int) ([]Product, error) {
	return nil, nil
}
func (r *fakeRepo) List(_ context.Context, companyID string, f Filter, pg Page) ([]Product, error) {
	r.lastPage = pg
	var out []Product
	for _, p := range r.byID {
		if p.CompanyID == companyID && (f.Lot == "" || p.LotCode == f.Lot) {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if len(out) > pg.Limit {
		out = out[:pg.Limit]
	}
	return out, nil
}
func (r *fakeRepo) CountByStatus(context.Context, string, Filter) (map[Status]int, error) {
	return map[Status]int{}, nil
}
func (r *fakeRepo) UpdateStatus(_ context.Context, companyID, id string, s Status, at time.Time) error {
	p, ok := r.byID[id]
	if !ok || p.CompanyID != companyID {
		return ErrNotFound
	}
	p.CurrentStatus, p.UpdatedAt = s, at
	r.byID[id] = p
	return nil
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name    string
		in      CreateInput
		wantErr error
	}{
		{"ok, com espaços sobrando", CreateInput{CompanyID: emp, Name: "  Café 250 g ", SKU: " 789 ", LotCode: " L1 "}, nil},
		{"sem nome", CreateInput{CompanyID: emp, SKU: "1"}, ErrInvalid},
		{"sem SKU", CreateInput{CompanyID: emp, Name: "x", SKU: "  "}, ErrInvalid},
		{"nome longo demais", CreateInput{CompanyID: emp, Name: strings.Repeat("a", 201), SKU: "1"}, ErrInvalid},
		{"SKU longo demais", CreateInput{CompanyID: emp, Name: "x", SKU: strings.Repeat("1", 65)}, ErrInvalid},
		{"lote longo demais", CreateInput{CompanyID: emp, Name: "x", SKU: "1", LotCode: strings.Repeat("L", 65)}, ErrInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := NewService(newFakeRepo())
			p, err := s.Create(context.Background(), tc.in)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("erro = %v, quero %v", err, tc.wantErr)
			}
			if err == nil && (p.Name != strings.TrimSpace(tc.in.Name) || p.SKU != strings.TrimSpace(tc.in.SKU) ||
				p.LotCode != strings.TrimSpace(tc.in.LotCode) || p.CurrentStatus != StatusCreated || p.ID == "" || p.CreatedAt.Nanosecond()%1000 != 0) {
				t.Fatalf("produto inesperado: %+v", p)
			}
		})
	}
}

func TestCreateSKUDuplicado(t *testing.T) {
	s := NewService(newFakeRepo())
	ctx := context.Background()
	if _, err := s.Create(ctx, CreateInput{CompanyID: emp, Name: "a", SKU: "1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, CreateInput{CompanyID: emp, Name: "b", SKU: " 1 "}); !errors.Is(err, ErrSKUConflict) {
		t.Fatalf("erro = %v, quero ErrSKUConflict (SKU é comparado sem espaços)", err)
	}
}

func TestApplyStatus(t *testing.T) {
	s := NewService(newFakeRepo())
	ctx := context.Background()
	p, _ := s.Create(ctx, CreateInput{CompanyID: emp, Name: "a", SKU: "1"})

	if err := s.ApplyStatus(ctx, emp, p.ID, StatusInTransit); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(ctx, emp, p.ID); got.CurrentStatus != StatusInTransit {
		t.Fatalf("status = %s", got.CurrentStatus)
	}
	if err := s.ApplyStatus(ctx, emp, p.ID, Status("VOANDO")); !errors.Is(err, ErrInvalid) {
		t.Fatalf("status inválido: %v", err)
	}
	if err := s.ApplyStatus(ctx, emp, "nada", StatusDelivered); !errors.Is(err, ErrNotFound) {
		t.Fatalf("produto inexistente: %v", err)
	}
}

func TestStatusValid(t *testing.T) {
	for _, s := range []Status{StatusCreated, StatusInProd, StatusInTransit, StatusInWarehouse, StatusDelivered, StatusReturned, StatusCancelled} {
		if !s.Valid() {
			t.Fatalf("%s deveria ser válido", s)
		}
	}
	if Status("").Valid() || Status("created").Valid() {
		t.Fatal("status vazio ou em minúsculas não é válido")
	}
}

func TestFiltroInvalido(t *testing.T) {
	s := NewService(&fakeRepo{})
	for name, f := range map[string]Filter{"status desconhecido": {Status: "VOANDO"}, "busca longa": {Text: strings.Repeat("a", 201)}} {
		if _, _, err := s.List(context.Background(), emp, f, Page{}); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s na lista: %v", name, err)
		}
		if _, err := s.Summary(context.Background(), emp, f); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s na contagem: %v", name, err)
		}
	}
}
