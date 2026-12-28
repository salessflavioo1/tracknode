package ownership

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"
)

const id1, id2 = "a1000000-0000-4000-a000-000000000001", "a2000000-0000-4000-a000-000000000002"

// fakeRepo guarda tudo em memória; saved são os hashes dos códigos secretos por item.
type fakeRepo struct {
	saved     map[string]string
	owners    map[string]Possession
	transfers map[string]Transfer // por item
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{saved: map[string]string{}, owners: map[string]Possession{}, transfers: map[string]Transfer{}}
}

func (r *fakeRepo) Save(_ context.Context, id, hash string, _ time.Time) error {
	r.saved[id] = hash
	return nil
}
func (r *fakeRepo) CodeHash(_ context.Context, id string) (string, error) {
	h, ok := r.saved[id]
	if !ok {
		return "", ErrNotFound
	}
	return h, nil
}
func (r *fakeRepo) DeleteCode(_ context.Context, id string) error { delete(r.saved, id); return nil }
func (r *fakeRepo) Find(_ context.Context, id string) (Possession, error) {
	p, ok := r.owners[id]
	if !ok {
		return Possession{}, ErrNotFound
	}
	if t, ok := r.transfers[id]; ok {
		p.TransferExpiresAt = &t.ExpiresAt
	}
	return p, nil
}
func (r *fakeRepo) ListByUser(ctx context.Context, userID string) ([]Possession, error) {
	var out []Possession
	for id, p := range r.owners {
		if p.UserID == userID {
			p, _ := r.Find(ctx, id)
			out = append(out, p)
		}
	}
	return out, nil
}
func (r *fakeRepo) Insert(_ context.Context, id, userID string, at time.Time) error {
	r.owners[id] = Possession{ProductID: id, UserID: userID, Since: at}
	return nil
}
func (r *fakeRepo) Move(ctx context.Context, id, userID string, at time.Time) (bool, error) {
	if _, ok := r.owners[id]; !ok {
		return false, nil
	}
	return true, r.Insert(ctx, id, userID, at)
}
func (r *fakeRepo) SetNotice(_ context.Context, id string, n Notice, at *time.Time) error {
	p := r.owners[id]
	p.Notice, p.NoticeAt = n, at
	r.owners[id] = p
	return nil
}
func (r *fakeRepo) Delete(_ context.Context, id string) error {
	delete(r.owners, id)
	delete(r.transfers, id)
	return nil
}
func (r *fakeRepo) DeleteByUser(ctx context.Context, userID string) error {
	for id, p := range r.owners {
		if p.UserID == userID {
			_ = r.Delete(ctx, id)
		}
	}
	return nil
}
func (r *fakeRepo) SaveTransfer(_ context.Context, t Transfer) error {
	r.transfers[t.ProductID] = t
	return nil
}
func (r *fakeRepo) FindTransfer(_ context.Context, hash string) (Transfer, error) {
	for _, t := range r.transfers {
		if t.CodeHash == hash {
			return t, nil
		}
	}
	return Transfer{}, ErrNotFound
}
func (r *fakeRepo) DeleteTransfer(_ context.Context, id string) error {
	delete(r.transfers, id)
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

func (f fakeItems) Lock(_ context.Context, id string) (Item, error) {
	it, ok := f[id]
	if !ok {
		return Item{}, ErrItemNotFound
	}
	return it, nil
}

func (f fakeItems) Details(ctx context.Context, id string) (Details, error) {
	it, err := f.Lock(ctx, id)
	return Details{ID: it.ID, SKU: it.SKU}, err
}

type fakeAccounts struct{ gone map[string]bool }

func (a fakeAccounts) Lock(_ context.Context, userID string) error {
	if a.gone[userID] {
		return ErrAccount
	}
	return nil
}

type fakeTimeline struct{ got []Change }

func (f *fakeTimeline) Record(_ context.Context, _ string, c Change) error {
	f.got = append(f.got, c)
	return nil
}

func newSvc(repo *fakeRepo, items fakeItems) *Service {
	return NewService(repo, fakeTx{}, items, fakeAccounts{}, &fakeTimeline{})
}

func TestReissue(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	s := newSvc(repo, fakeItems{id1: {ID: id1, SKU: "A"}, id2: {ID: id2, SKU: "B"}})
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
		repo := newFakeRepo()
		if out, err := newSvc(repo, items).Reissue(context.Background(), tc.company, tc.ids); !errors.Is(err, tc.want) || out != nil || len(repo.saved) != 0 {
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
