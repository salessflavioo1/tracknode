package product

import (
	"context"
	"errors"
	"sort"
	"strings"
	"testing"
	"time"
)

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
func (r *fakeRepo) FindByID(_ context.Context, id string) (Product, error) {
	if p, ok := r.byID[id]; ok {
		return p, nil
	}
	return Product{}, ErrNotFound
}
func (r *fakeRepo) FindBySKU(_ context.Context, sku string) (Product, error) {
	if p, ok := r.bySKU[sku]; ok {
		return p, nil
	}
	return Product{}, ErrNotFound
}
func (r *fakeRepo) List(_ context.Context, lot string, pg Page) ([]Product, error) {
	r.lastPage = pg
	var out []Product
	for _, p := range r.byID {
		if lot == "" || p.LotCode == lot {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if len(out) > pg.Limit {
		out = out[:pg.Limit]
	}
	return out, nil
}
func (r *fakeRepo) UpdateStatus(_ context.Context, id string, s Status, at time.Time) error {
	p, ok := r.byID[id]
	if !ok {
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
		{"ok, com espaços sobrando", CreateInput{Name: "  Café 250 g ", SKU: " 789 ", LotCode: " L1 "}, nil},
		{"sem nome", CreateInput{SKU: "1"}, ErrInvalid},
		{"sem SKU", CreateInput{Name: "x", SKU: "  "}, ErrInvalid},
		{"nome longo demais", CreateInput{Name: strings.Repeat("a", 201), SKU: "1"}, ErrInvalid},
		{"SKU longo demais", CreateInput{Name: "x", SKU: strings.Repeat("1", 65)}, ErrInvalid},
		{"lote longo demais", CreateInput{Name: "x", SKU: "1", LotCode: strings.Repeat("L", 65)}, ErrInvalid},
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
	if _, err := s.Create(ctx, CreateInput{Name: "a", SKU: "1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, CreateInput{Name: "b", SKU: " 1 "}); !errors.Is(err, ErrSKUConflict) {
		t.Fatalf("erro = %v, quero ErrSKUConflict (SKU é comparado sem espaços)", err)
	}
}

func TestApplyStatus(t *testing.T) {
	s := NewService(newFakeRepo())
	ctx := context.Background()
	p, _ := s.Create(ctx, CreateInput{Name: "a", SKU: "1"})

	if err := s.ApplyStatus(ctx, p.ID, StatusInTransit); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get(ctx, p.ID); got.CurrentStatus != StatusInTransit {
		t.Fatalf("status = %s", got.CurrentStatus)
	}
	if err := s.ApplyStatus(ctx, p.ID, Status("VOANDO")); !errors.Is(err, ErrInvalid) {
		t.Fatalf("status inválido: %v", err)
	}
	if err := s.ApplyStatus(ctx, "nada", StatusDelivered); !errors.Is(err, ErrNotFound) {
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
