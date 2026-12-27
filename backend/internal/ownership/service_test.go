package ownership

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"
)

const id1, id2 = "a1000000-0000-4000-a000-000000000001", "a2000000-0000-4000-a000-000000000002"

type fakeRepo struct{ saved map[string]string }

func (r *fakeRepo) Save(_ context.Context, id, hash string, _ time.Time) error {
	r.saved[id] = hash
	return nil
}

type fakeTx struct{}

func (fakeTx) WithinTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type fakeItems map[string]Item

func (f fakeItems) Find(_ context.Context, companyID, id string) (Item, error) {
	it, ok := f[id]
	if !ok || companyID != "emp-1" {
		return Item{}, ErrItemNotFound
	}
	return it, nil
}

func TestReissue(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepo{saved: map[string]string{}}
	s := NewService(repo, fakeTx{}, fakeItems{id1: {ID: id1, SKU: "A"}, id2: {ID: id2, SKU: "B"}})
	first, err := s.Reissue(ctx, "emp-1", []string{id2, id1})
	if err != nil || len(first) != 2 || first[0].Item.ID != id2 || first[0].Code == first[1].Code {
		t.Fatalf("out=%+v err=%v", first, err)
	}
	if !regexp.MustCompile(`^([A-HJ-NP-Z2-9]{4}-){2}[A-HJ-NP-Z2-9]{4}$`).MatchString(first[0].Code) {
		t.Fatalf("formato = %q", first[0].Code)
	}
	if repo.saved[id2] != HashCode(id2, first[0].Code) || repo.saved[id2] == first[0].Code {
		t.Fatal("o banco guarda só o hash do código")
	}
	if _, err := s.Reissue(ctx, "emp-1", []string{id2}); err != nil || repo.saved[id2] == HashCode(id2, first[0].Code) {
		t.Fatalf("o código anterior deveria deixar de valer: %v", err)
	}
}

func TestReissueRecusa(t *testing.T) {
	items := fakeItems{id1: {ID: id1, SKU: "A"}, id2: {ID: id2, SKU: "B", Cancelled: true}}
	for name, tc := range map[string]struct {
		company string
		ids     []string
		want    error
	}{
		"nenhum item":      {"emp-1", nil, ErrInvalid},
		"itens demais":     {"emp-1", make([]string, MaxCodes+1), ErrInvalid},
		"repetido":         {"emp-1", []string{id1, id1}, ErrInvalid},
		"não é UUID":       {"emp-1", []string{"x"}, ErrInvalid},
		"cancelado":        {"emp-1", []string{id1, id2}, ErrCancelled},
		"de outra empresa": {"emp-2", []string{id1}, ErrItemNotFound},
	} {
		repo := &fakeRepo{saved: map[string]string{}}
		if out, err := NewService(repo, fakeTx{}, items).Reissue(context.Background(), tc.company, tc.ids); !errors.Is(err, tc.want) || out != nil || len(repo.saved) != 0 {
			t.Errorf("%s: out=%v err=%v gravados=%d", name, out, err, len(repo.saved))
		}
	}
}

func TestHashCodeAceitaComoAPessoaDigita(t *testing.T) {
	want := HashCode(id1, "K7QF-2M9X-TR4B")
	for _, c := range []string{"k7qf2m9xtr4b", "K7QF 2M9X TR4B"} {
		if HashCode(id1, c) != want {
			t.Errorf("%q deveria valer", c)
		}
	}
	if HashCode(id2, "K7QF-2M9X-TR4B") == want {
		t.Error("o mesmo código em outro item não pode dar o mesmo hash")
	}
}
