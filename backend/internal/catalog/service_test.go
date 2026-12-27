package catalog

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

const (
	emp = "emp-1"
	b1  = "b1000000-0000-4000-a000-000000000001"
	b2  = "b2000000-0000-4000-a000-000000000002"
)

type fakeRepo struct {
	cols    map[string]Collection
	models  map[string]Model
	batches map[string]Batch
}

func (r *fakeRepo) InsertCollection(_ context.Context, c Collection) error {
	r.cols[c.ID] = c
	return nil
}
func (r *fakeRepo) UpdateCollection(_ context.Context, c Collection) error {
	r.cols[c.ID] = c
	return nil
}
func (r *fakeRepo) FindCollection(_ context.Context, companyID, id string) (Collection, error) {
	if c, ok := r.cols[id]; ok && c.CompanyID == companyID {
		return c, nil
	}
	return Collection{}, ErrCollectionNotFound
}
func (r *fakeRepo) FindCollectionForUpdate(ctx context.Context, companyID, id string) (Collection, error) {
	return r.FindCollection(ctx, companyID, id)
}
func (r *fakeRepo) ListCollections(context.Context, string) ([]Collection, error) { return nil, nil }
func (r *fakeRepo) CollectionHasItems(_ context.Context, id string) (bool, error) {
	for _, m := range r.models {
		if m.CollectionID == id && m.Generated > 0 {
			return true, nil
		}
	}
	return false, nil
}
func (r *fakeRepo) InsertModel(_ context.Context, m Model) error   { r.models[m.ID] = m; return nil }
func (r *fakeRepo) UpdateModel(_ context.Context, m Model) error   { r.models[m.ID] = m; return nil }
func (r *fakeRepo) SetModelPhoto(_ context.Context, m Model) error { r.models[m.ID] = m; return nil }
func (r *fakeRepo) FindModel(_ context.Context, companyID, id string) (Model, error) {
	if m, ok := r.models[id]; ok && m.CompanyID == companyID {
		return m, nil
	}
	return Model{}, ErrModelNotFound
}
func (r *fakeRepo) FindModelForUpdate(ctx context.Context, companyID, id string) (Model, error) {
	return r.FindModel(ctx, companyID, id)
}
func (r *fakeRepo) ListModels(context.Context, string, string) ([]Model, error) { return nil, nil }
func (r *fakeRepo) InsertBatch(_ context.Context, b Batch) error                { r.batches[b.ID] = b; return nil }
func (r *fakeRepo) FindBatch(_ context.Context, id string) (Batch, bool, error) {
	b, ok := r.batches[id]
	return b, ok, nil
}

type fakeTx struct{}

func (fakeTx) WithinTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type fakeItems struct{ all []NewItem }

func (f *fakeItems) Create(_ context.Context, in []NewItem) ([]Item, error) {
	f.all = append(f.all, in...)
	out := make([]Item, len(in))
	for i, it := range in {
		out[i] = Item{ID: "i-" + it.SKU, SKU: it.SKU, Serial: it.Serial}
	}
	return out, nil
}
func (f *fakeItems) BySerial(_ context.Context, _, _ string, first, last int) ([]Item, error) {
	var out []Item
	for _, it := range f.all {
		if it.Serial >= first && it.Serial <= last {
			out = append(out, Item{ID: "i-" + it.SKU, SKU: it.SKU, Serial: it.Serial})
		}
	}
	return out, nil
}

type fixture struct {
	svc   *Service
	repo  *fakeRepo
	items *fakeItems
	col   Collection
	model Model
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	ctx := context.Background()
	f := fixture{repo: &fakeRepo{map[string]Collection{}, map[string]Model{}, map[string]Batch{}}, items: &fakeItems{}}
	f.svc = NewService(f.repo, fakeTx{}, f.items)
	var err error
	if f.col, err = f.svc.CreateCollection(ctx, CollectionInput{CompanyID: emp, Name: "Inverno"}); err != nil {
		t.Fatal(err)
	}
	if f.model, err = f.svc.CreateModel(ctx, ModelInput{CompanyID: emp, CollectionID: f.col.ID, Name: "Jaqueta X", Code: "JAQX", EditionSize: 50,
		Attributes: []Attribute{{"Tecido", "Sarja"}}}); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f fixture) gen(q int, batch string, as ...Attribute) (Generated, error) {
	return f.svc.Generate(context.Background(), GenerateInput{CompanyID: emp, ModelID: f.model.ID, Quantity: q, ClientBatchID: batch, Attributes: as})
}

func TestGenerateNumeraEmSequencia(t *testing.T) {
	f := newFixture(t)
	g, err := f.gen(20, b1, Attribute{" Tamanho ", "M"})
	if err != nil || len(g.Items) != 20 || g.Items[0].SKU != "JAQX-0001" || g.Items[19].Serial != 20 {
		t.Fatalf("g=%+v err=%v", g, err)
	}
	first := f.items.all[0]
	if first.Collection != "Inverno" || first.EditionSize != 50 || first.Attributes != `[{"name":"Tecido","value":"Sarja"},{"name":"Tamanho","value":"M"}]` {
		t.Fatalf("item = %+v", first)
	}
	g, err = f.gen(30, b2)
	if err != nil || g.Batch.FirstSerial != 21 || g.Items[29].Serial != 50 {
		t.Fatalf("a segunda geração continua a numeração: %+v %v", g.Batch, err)
	}
	if _, err := f.gen(1, "b3000000-0000-4000-a000-000000000003"); !errors.Is(err, ErrEditionExceeded) {
		t.Fatalf("a 51ª de 50 = %v", err)
	}
}

func TestGenerateRepetidoNaoDuplica(t *testing.T) {
	f := newFixture(t)
	a, _ := f.gen(3, b1)
	b, err := f.gen(3, strings.ToUpper(b1))
	if err != nil || len(f.items.all) != 3 || fmt.Sprint(a.Items) != fmt.Sprint(b.Items) {
		t.Fatalf("repetir: %v itens=%d", err, len(f.items.all))
	}
	if _, err := f.gen(4, b1); !errors.Is(err, ErrBatchConflict) {
		t.Fatalf("mesma chave, outra quantidade = %v", err)
	}
	if _, err := f.gen(3, b1, Attribute{"Tamanho", "G"}); !errors.Is(err, ErrBatchConflict) {
		t.Fatalf("mesma chave, outros atributos = %v", err)
	}
}

func TestGenerateRecusa(t *testing.T) {
	for name, tc := range map[string]struct {
		q     int
		batch string
		attrs []Attribute
		want  error
	}{
		"zero":                        {0, b1, nil, ErrInvalid},
		"acima do máximo":             {MaxBatch + 1, b1, nil, ErrInvalid},
		"chave que não é UUID":        {1, "x", nil, ErrInvalid},
		"atributo repetido do modelo": {1, b1, []Attribute{{"TECIDO", "Lã"}}, ErrInvalid},
		"atributo sem valor":          {1, b1, []Attribute{{"Tamanho", ""}}, ErrInvalid},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			if _, err := f.gen(tc.q, tc.batch, tc.attrs...); !errors.Is(err, tc.want) || len(f.items.all) != 0 {
				t.Fatalf("erro = %v, itens = %d", err, len(f.items.all))
			}
		})
	}
	f := newFixture(t)
	if _, err := f.svc.Generate(context.Background(), GenerateInput{CompanyID: "emp-2", ModelID: f.model.ID, Quantity: 1, ClientBatchID: b1}); !errors.Is(err, ErrModelNotFound) {
		t.Fatalf("modelo de outra empresa = %v", err)
	}
}

func TestCadastroTravaDepoisDeGerar(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	name, desc, yes := "Outro", "nova", true
	if _, err := f.svc.UpdateModel(ctx, emp, f.model.ID, ModelPatch{Name: &name}); err != nil {
		t.Fatalf("antes de gerar, muda: %v", err)
	}
	if _, err := f.gen(1, b1); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.UpdateModel(ctx, emp, f.model.ID, ModelPatch{Description: &desc}); !errors.Is(err, ErrLocked) {
		t.Fatalf("modelo = %v", err)
	}
	if _, err := f.svc.UpdateCollection(ctx, emp, f.col.ID, CollectionPatch{Name: &name}); !errors.Is(err, ErrLocked) {
		t.Fatalf("nome da coleção = %v", err)
	}
	if _, err := f.svc.UpdateCollection(ctx, emp, f.col.ID, CollectionPatch{Description: &desc, Archived: &yes}); err != nil {
		t.Fatalf("descrição e arquivamento não entram na prova: %v", err)
	}
	if _, err := f.gen(1, b2); !errors.Is(err, ErrArchived) {
		t.Fatalf("gerar em coleção arquivada = %v", err)
	}
}

func TestCreateModelValida(t *testing.T) {
	f := newFixture(t)
	many := make([]Attribute, MaxAttributes+1)
	for i := range many {
		many[i] = Attribute{fmt.Sprint(i), "v"}
	}
	for name, mut := range map[string]func(*ModelInput){
		"sem nome":          func(m *ModelInput) { m.Name = " " },
		"código com espaço": func(m *ModelInput) { m.Code = "JAQ X" },
		"código com acento": func(m *ModelInput) { m.Code = "CALÇA" },
		"tiragem negativa":  func(m *ModelInput) { m.EditionSize = -1 },
		"atributos demais":  func(m *ModelInput) { m.Attributes = many },
	} {
		in := ModelInput{CompanyID: emp, CollectionID: f.col.ID, Name: "Calça", Code: "CAL"}
		mut(&in)
		if _, err := f.svc.CreateModel(context.Background(), in); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := f.svc.CreateModel(context.Background(), ModelInput{CompanyID: "emp-2", CollectionID: f.col.ID, Name: "x", Code: "X"}); !errors.Is(err, ErrCollectionNotFound) {
		t.Fatalf("coleção de outra empresa = %v", err)
	}
}
