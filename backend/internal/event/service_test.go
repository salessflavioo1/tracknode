package event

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
	byClient map[string]Event
	byID     map[string]Event
	inserts  int
	// beforeInsert permite simular a corrida com outra requisição.
	beforeInsert func(r *fakeRepo, e Event) error
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{byClient: map[string]Event{}, byID: map[string]Event{}}
}

func (r *fakeRepo) Insert(_ context.Context, e Event) error {
	if r.beforeInsert != nil {
		if err := r.beforeInsert(r, e); err != nil {
			return err
		}
	}
	r.inserts++
	r.byClient[e.ClientEventID], r.byID[e.ID] = e, e
	return nil
}
func (r *fakeRepo) FindByClientEventID(_ context.Context, id string) (Event, error) {
	if e, ok := r.byClient[id]; ok {
		return e, nil
	}
	return Event{}, ErrNotFound
}
func (r *fakeRepo) FindByID(_ context.Context, id string) (Event, error) {
	if e, ok := r.byID[id]; ok {
		return e, nil
	}
	return Event{}, ErrNotFound
}
func (r *fakeRepo) LatestByProducts(context.Context, []string) ([]Event, error) { return nil, nil }
func (r *fakeRepo) ListByProduct(_ context.Context, pid string) ([]Event, error) {
	var out []Event
	for _, e := range r.byID {
		if e.ProductID == pid {
			out = append(out, e)
		}
	}
	// Mesma ordem do banco: OccurredAt e ID decrescentes.
	sort.Slice(out, func(i, j int) bool {
		if !out[i].OccurredAt.Equal(out[j].OccurredAt) {
			return out[i].OccurredAt.After(out[j].OccurredAt)
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}
func (r *fakeRepo) ListByProductPage(ctx context.Context, pid string, p Page) ([]Event, error) {
	all, _ := r.ListByProduct(ctx, pid)
	var out []Event
	for _, e := range all {
		if p.After != nil && !(e.OccurredAt.Before(p.After.At) || (e.OccurredAt.Equal(p.After.At) && e.ID < p.After.ID)) {
			continue
		}
		out = append(out, e)
		if len(out) == p.Limit {
			break
		}
	}
	return out, nil
}
func (r *fakeRepo) LatestByProductForUpdate(ctx context.Context, pid string) (Event, error) {
	all, _ := r.ListByProduct(ctx, pid)
	if len(all) == 0 {
		return Event{}, ErrNotFound
	}
	return all[0], nil
}

type fakeTx struct{ calls int }

func (t *fakeTx) WithinTx(ctx context.Context, fn func(context.Context) error) error {
	t.calls++
	return fn(ctx)
}

type fakeProducts struct {
	err    error
	called []string
}

var snapshot = ProductSnapshot{Name: "Café Especial", SKU: "CAF-001", Origin: "Cerrado Mineiro", LotCode: "L-2026-12"}

func (p *fakeProducts) ApplyStatus(_ context.Context, _, id, status string) (ProductSnapshot, error) {
	p.called = append(p.called, id+"="+status)
	if p.err != nil {
		return ProductSnapshot{}, p.err
	}
	return snapshot, nil
}

func (p *fakeProducts) Lock(_ context.Context, id string) (ProductSnapshot, error) {
	p.called = append(p.called, "lock:"+id)
	return snapshot, p.err
}

func (p *fakeProducts) CheckOwned(_ context.Context, companyID, _ string) error {
	if companyID != emp {
		return ErrProductNotFound
	}
	return nil
}

type fakeProofs struct {
	err       error
	lookupErr error
	recorded  []ProofInput
	known     map[string]ProofInfo
}

func (p *fakeProofs) Record(_ context.Context, in ProofInput) error {
	if p.err != nil {
		return p.err
	}
	p.recorded = append(p.recorded, in)
	return nil
}
func (p *fakeProofs) Lookup(context.Context, []string) (map[string]ProofInfo, error) {
	return p.known, p.lookupErr
}

type fixture struct {
	svc      *Service
	repo     *fakeRepo
	tx       *fakeTx
	products *fakeProducts
	proofs   *fakeProofs
}

func newFixture() fixture {
	f := fixture{repo: newFakeRepo(), tx: &fakeTx{}, products: &fakeProducts{}, proofs: &fakeProofs{}}
	f.svc = NewService(f.repo, f.tx, f.products, f.proofs)
	f.svc.now = func() time.Time { return time.Date(2026, 12, 5, 14, 32, 10, 123456000, time.UTC) }
	return f
}

const (
	pid = "aaaaaaaa-aaaa-4aaa-aaaa-aaaaaaaaaaaa"
	cid = "c1000000-0000-4000-a000-000000000001"
)

func input() CreateInput {
	return CreateInput{CompanyID: emp, ProductID: pid, Status: "ARRIVED_AT_HUB", Location: "  CD São Luís ", ClientEventID: cid,
		RecordedAt: time.Date(2026, 12, 5, 11, 31, 0, 0, time.FixedZone("BRT", -3*3600))}
}

func TestStatusDoEventoDefineEtapaEStatusDoProduto(t *testing.T) {
	want := map[Status][2]string{
		"CREATED": {"ORIGIN", "CREATED"}, "MANUFACTURED": {"ORIGIN", "IN_PRODUCTION"},
		"PICKED_UP": {"TRANSPORT", "IN_TRANSIT"}, "IN_TRANSIT": {"TRANSPORT", "IN_TRANSIT"}, "OUT_FOR_DELIVERY": {"TRANSPORT", "IN_TRANSIT"},
		"ARRIVED_AT_HUB": {"RECEIPT", "IN_TRANSIT"}, "STORED": {"RECEIPT", "IN_WAREHOUSE"},
		"DELIVERED": {"DELIVERY", "DELIVERED"}, "SOLD": {"DELIVERY", "SOLD"}, "RETURNED": {"EXCEPTION", "RETURNED"}, "CANCELLED": {"EXCEPTION", "CANCELLED"},
	}
	if len(transitions) != len(want) {
		t.Fatalf("tabela tem %d status, esperados %d", len(transitions), len(want))
	}
	for status, w := range want {
		t.Run(string(status), func(t *testing.T) {
			f := newFixture()
			in := input()
			in.Status = status
			in.ClientEventID = "c9000000-0000-4000-a000-000000000009"
			e, err := f.svc.Create(context.Background(), in)
			if err != nil {
				t.Fatal(err)
			}
			if string(e.Stage) != w[0] || f.products.called[0] != pid+"="+w[1] {
				t.Fatalf("stage=%s produto=%v, quero %v", e.Stage, f.products.called, w)
			}
		})
	}
}

func TestCreateGravaEventoProdutoEProvaNaMesmaTransacao(t *testing.T) {
	f := newFixture()
	e, err := f.svc.Create(context.Background(), input())
	if err != nil {
		t.Fatal(err)
	}
	if f.tx.calls != 1 || f.repo.inserts != 1 || len(f.proofs.recorded) != 1 || len(f.products.called) != 1 {
		t.Fatalf("tx=%d inserts=%d provas=%d produtos=%d, quero 1 de cada", f.tx.calls, f.repo.inserts, len(f.proofs.recorded), len(f.products.called))
	}
	if e.Location != "CD São Luís" || e.OccurredAt.Nanosecond() != 123456000 || e.RecordedAt.Location() != time.UTC {
		t.Fatalf("normalização: %+v", e)
	}
	p := f.proofs.recorded[0]
	if p.EventID != e.ID || p.Location != "CD São Luís" || !p.OccurredAt.Equal(e.OccurredAt) {
		t.Fatalf("a prova deve usar exatamente o que foi gravado: %+v", p)
	}
}

func TestCreateEhIdempotentePorClientEventID(t *testing.T) {
	f := newFixture()
	first, err := f.svc.Create(context.Background(), input())
	if err != nil {
		t.Fatal(err)
	}
	second, err := f.svc.Create(context.Background(), input())
	if err != nil || second.ID != first.ID {
		t.Fatalf("segundo = %+v err=%v, quero o mesmo evento", second, err)
	}
	if f.repo.inserts != 1 || len(f.proofs.recorded) != 1 || len(f.products.called) != 1 {
		t.Fatalf("repetir não pode duplicar efeitos: inserts=%d provas=%d produtos=%d", f.repo.inserts, len(f.proofs.recorded), len(f.products.called))
	}
}

// TC-02 (achado dos testes de contrato, corrigido em 2026-12-14): a chave de idempotência repetida em outro produto não pode
// devolver o evento alheio como sucesso nem gravar nada no produto pedido.
func TestCreateClientEventIDDeOutroProdutoEhConflito(t *testing.T) {
	f := newFixture()
	if _, err := f.svc.Create(context.Background(), input()); err != nil {
		t.Fatal(err)
	}
	other := input()
	other.ProductID = "bbbbbbbb-bbbb-4bbb-bbbb-bbbbbbbbbbbb"
	got, err := f.svc.Create(context.Background(), other)
	if !errors.Is(err, ErrClientEventConflict) {
		t.Fatalf("got=%+v err=%v, quero ErrClientEventConflict", got, err)
	}
	if f.repo.inserts != 1 || len(f.proofs.recorded) != 1 || len(f.products.called) != 1 {
		t.Fatalf("o conflito não pode gravar nada: inserts=%d provas=%d produtos=%d", f.repo.inserts, len(f.proofs.recorded), len(f.products.called))
	}
}

func TestCreateCorridaDeClientEventIDEmOutroProdutoEhConflito(t *testing.T) {
	f := newFixture()
	f.repo.beforeInsert = func(r *fakeRepo, _ Event) error {
		r.byClient[cid] = Event{ID: "vencedor", ProductID: "bbbbbbbb-bbbb-4bbb-bbbb-bbbbbbbbbbbb", ClientEventID: cid}
		return ErrDuplicateClientEvent
	}
	got, err := f.svc.Create(context.Background(), input())
	if !errors.Is(err, ErrClientEventConflict) {
		t.Fatalf("got=%+v err=%v, quero ErrClientEventConflict", got, err)
	}
}

func TestCreateNormalizaUUIDsParaQueOMesmoIdValhaIgualEmTodoBanco(t *testing.T) {
	f := newFixture()
	first, err := f.svc.Create(context.Background(), input())
	if err != nil {
		t.Fatal(err)
	}
	upper := input()
	upper.ClientEventID = strings.ToUpper(cid)
	upper.ProductID = strings.ToUpper(pid)
	second, err := f.svc.Create(context.Background(), upper)
	if err != nil || second.ID != first.ID || f.repo.inserts != 1 {
		t.Fatalf("o mesmo clientEventId em maiúsculas não pode duplicar: %+v err=%v inserts=%d", second, err, f.repo.inserts)
	}
	if first.ProductID != pid || first.ClientEventID != cid {
		t.Fatalf("ids gravados na forma canônica: %+v", first)
	}
}

func TestCreateCorridaDeClientEventIDDevolveOVencedor(t *testing.T) {
	f := newFixture()
	winner := Event{ID: "vencedor", ProductID: pid, ClientEventID: cid}
	f.repo.beforeInsert = func(r *fakeRepo, _ Event) error {
		r.byClient[cid] = winner // a outra requisição gravou entre a conferência e o insert
		return ErrDuplicateClientEvent
	}
	got, err := f.svc.Create(context.Background(), input())
	if err != nil || got.ID != "vencedor" {
		t.Fatalf("got=%+v err=%v, quero o evento vencedor", got, err)
	}
}

func TestCreateFalhasPropagam(t *testing.T) {
	t.Run("produto inexistente", func(t *testing.T) {
		f := newFixture()
		f.products.err = ErrProductNotFound
		if _, err := f.svc.Create(context.Background(), input()); !errors.Is(err, ErrProductNotFound) {
			t.Fatalf("erro = %v", err)
		}
		if f.repo.inserts != 0 || len(f.proofs.recorded) != 0 {
			t.Fatal("nada deveria ser gravado")
		}
	})
	t.Run("falha ao gravar a prova faz o Create falhar (a transação desfaz o resto)", func(t *testing.T) {
		f := newFixture()
		boom := errors.New("disco cheio")
		f.proofs.err = boom
		if _, err := f.svc.Create(context.Background(), input()); !errors.Is(err, boom) {
			t.Fatalf("erro = %v", err)
		}
	})
}

func TestCreateValidacoes(t *testing.T) {
	i64 := func(n int64) *int64 { return &n }
	tests := map[string]func(in *CreateInput){
		"status desconhecido":     func(in *CreateInput) { in.Status = "TELETRANSPORTADO" },
		"sem produto":             func(in *CreateInput) { in.ProductID = " " },
		"clientEventId não UUID":  func(in *CreateInput) { in.ClientEventID = "123" },
		"sem recordedAt":          func(in *CreateInput) { in.RecordedAt = time.Time{} },
		"latitude sem longitude":  func(in *CreateInput) { in.LatitudeE5 = i64(1) },
		"latitude fora de faixa":  func(in *CreateInput) { in.LatitudeE5, in.LongitudeE5 = i64(90_00001), i64(0) },
		"longitude fora de faixa": func(in *CreateInput) { in.LatitudeE5, in.LongitudeE5 = i64(0), i64(-180_00001) },
		"precisão negativa":       func(in *CreateInput) { in.AccuracyCm = i64(-1) },
		"local longo demais":      func(in *CreateInput) { in.Location = strings.Repeat("a", 201) },
		"descrição longa demais":  func(in *CreateInput) { in.Description = strings.Repeat("a", 2001) },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			f := newFixture()
			in := input()
			mutate(&in)
			if _, err := f.svc.Create(context.Background(), in); !errors.Is(err, ErrInvalid) {
				t.Fatalf("erro = %v, quero ErrInvalid", err)
			}
			if f.tx.calls != 0 {
				t.Fatal("entrada inválida não deveria abrir transação")
			}
		})
	}
	t.Run("coordenadas nos limites passam", func(t *testing.T) {
		f := newFixture()
		in := input()
		in.LatitudeE5, in.LongitudeE5 = i64(-90_00000), i64(180_00000)
		if _, err := f.svc.Create(context.Background(), in); err != nil {
			t.Fatalf("limites deveriam ser aceitos: %v", err)
		}
	})
}

func TestListByProductAnexaProvaQuandoExiste(t *testing.T) {
	f := newFixture()
	f.repo.byID["e1"] = Event{ID: "e1", ProductID: pid}
	f.repo.byID["e2"] = Event{ID: "e2", ProductID: pid}
	f.proofs.known = map[string]ProofInfo{"e1": {Hash: "abc", OnChainTxHash: "0x1"}}

	list, err := f.svc.ListByProduct(context.Background(), pid)
	if err != nil || len(list) != 2 {
		t.Fatalf("list=%v err=%v", list, err)
	}
	for _, e := range list {
		switch e.ID {
		case "e1":
			if e.Proof == nil || e.Proof.Hash != "abc" {
				t.Fatalf("e1 sem prova: %+v", e)
			}
		case "e2":
			if e.Proof != nil {
				t.Fatalf("e2 não tem prova, veio %+v", e.Proof)
			}
		}
	}
}

func TestCreateDevolveOEventoComAProva(t *testing.T) {
	f := newFixture()
	// a prova só existe depois que o Record roda: proofRecorder devolve o que foi "gravado"
	f.svc.proofs = proofRecorder{f.proofs}

	e, err := f.svc.Create(context.Background(), input())
	if err != nil {
		t.Fatal(err)
	}
	if e.Proof == nil || e.Proof.Hash != "hash-de-"+e.ID {
		t.Fatalf("o evento criado deveria trazer a prova: %+v", e.Proof)
	}
	again, err := f.svc.Create(context.Background(), input())
	if err != nil || again.Proof == nil || again.ID != e.ID {
		t.Fatalf("o retry idempotente também deveria trazer a prova: %+v err=%v", again, err)
	}
}

func TestCreateNaoFalhaSeALeituraDaProvaFalhar(t *testing.T) {
	f := newFixture()
	f.proofs.lookupErr = errors.New("banco lento")
	e, err := f.svc.Create(context.Background(), input())
	if err != nil || e.Proof != nil || f.repo.inserts != 1 {
		t.Fatalf("o evento já está gravado: e=%+v err=%v inserts=%d", e, err, f.repo.inserts)
	}
}

// proofRecorder lembra o que foi gravado para o Lookup devolver, como o repositório real faria.
type proofRecorder struct{ *fakeProofs }

func (p proofRecorder) Lookup(_ context.Context, ids []string) (map[string]ProofInfo, error) {
	out := map[string]ProofInfo{}
	for _, r := range p.recorded {
		for _, id := range ids {
			if r.EventID == id {
				out[id] = ProofInfo{Hash: "hash-de-" + id}
			}
		}
	}
	return out, nil
}

// decisão ordem-das-etapas
func TestOrdemDasEtapas(t *testing.T) {
	tests := []struct {
		prev, next Status
		ok         bool
	}{
		{"CREATED", "STORED", true},
		{"STORED", "MANUFACTURED", true}, // o percurso real nem sempre é linear
		{"DELIVERED", "RETURNED", true},
		{"DELIVERED", "CANCELLED", true},
		{"DELIVERED", "IN_TRANSIT", false},
		{"DELIVERED", "DELIVERED", false},
		{"DELIVERED", "SOLD", true}, // o lojista recebe e depois vende
		{"SOLD", "RETURNED", true},
		{"SOLD", "PICKED_UP", true}, // loja virtual: vende e depois envia
		{"SOLD", "IN_TRANSIT", true},
		{"SOLD", "ARRIVED_AT_HUB", true},
		{"SOLD", "OUT_FOR_DELIVERY", true},
		{"SOLD", "DELIVERED", true},
		{"SOLD", "SOLD", false},
		{"SOLD", "MANUFACTURED", false},
		{"SOLD", "STORED", false},
		{"RETURNED", "IN_TRANSIT", true},
		{"RETURNED", "SOLD", true},
		{"CANCELLED", "RETURNED", false},
		{"CANCELLED", "CREATED", false},
	}
	for _, tc := range tests {
		t.Run(string(tc.prev)+"→"+string(tc.next), func(t *testing.T) {
			repo, proofs := newFakeRepo(), &fakeProofs{known: map[string]ProofInfo{"e0": {Hash: strings.Repeat("ab", 32)}}}
			repo.byID["e0"] = Event{ID: "e0", ProductID: "p1", Status: tc.prev, OccurredAt: time.Now().Add(-time.Hour)}
			svc := NewService(repo, &fakeTx{}, &fakeProducts{}, proofs)
			_, err := svc.Create(context.Background(), CreateInput{CompanyID: emp, ProductID: "p1", Status: tc.next,
				ClientEventID: "c1000000-0000-4000-a000-000000000001", RecordedAt: time.Now()})
			if tc.ok && err != nil || !tc.ok && !errors.Is(err, ErrOutOfOrder) {
				t.Fatalf("erro = %v, permitido = %v", err, tc.ok)
			}
			if !tc.ok && (repo.inserts != 0 || len(proofs.recorded) != 0) {
				t.Fatal("etapa recusada não pode gravar nada")
			}
		})
	}
}

func TestProdutoDeOutraEmpresaNaoExiste(t *testing.T) {
	repo := newFakeRepo()
	const cid = "c1000000-0000-4000-a000-000000000001"
	repo.byClient[cid] = Event{ID: "e0", ProductID: "p1", ClientEventID: cid}
	svc := NewService(repo, &fakeTx{}, &fakeProducts{}, &fakeProofs{})
	// Nem repetindo o clientEventId certo a outra empresa recebe o evento.
	_, err := svc.Create(context.Background(), CreateInput{CompanyID: "emp-2", ProductID: "p1", Status: "STORED", ClientEventID: cid, RecordedAt: time.Now()})
	if !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("Create = %v", err)
	}
	if _, _, err := svc.ListByProductPage(context.Background(), "emp-2", "p1", Page{}); !errors.Is(err, ErrProductNotFound) {
		t.Fatalf("lista = %v", err)
	}
}

func TestCreateManyRecusaSoOItemQueNaoCabe(t *testing.T) {
	const (
		p1, p2 = "a1000000-0000-4000-a000-000000000001", "a2000000-0000-4000-a000-000000000002"
		k1, k2 = "c1000000-0000-4000-a000-000000000001", "c2000000-0000-4000-a000-000000000002"
	)
	in := func(p, k string) CreateInput {
		return CreateInput{CompanyID: emp, ProductID: p, Status: "IN_TRANSIT", ClientEventID: k, RecordedAt: time.Now()}
	}
	newSvc := func() (*Service, *fakeRepo) {
		repo := newFakeRepo()
		repo.byID["e0"] = Event{ID: "e0", ProductID: p1, Status: "CANCELLED", OccurredAt: time.Now().Add(-time.Hour)}
		return NewService(repo, &fakeTx{}, &fakeProducts{}, &fakeProofs{known: map[string]ProofInfo{"e0": {Hash: strings.Repeat("ab", 32)}}}), repo
	}
	svc, repo := newSvc()
	res, err := svc.CreateMany(context.Background(), []CreateInput{in(p1, k1), in(p2, k2)})
	if err != nil || !errors.Is(res[0].Err, ErrOutOfOrder) || res[1].Err != nil || res[1].Event.ProductID != p2 || repo.inserts != 1 {
		t.Fatalf("res=%+v err=%v gravados=%d", res, err, repo.inserts)
	}
	many := make([]CreateInput, MaxBatch+1)
	bad := in(p2, "x")
	for name, req := range map[string][]CreateInput{"vazio": nil, "acima do máximo": many, "item repetido": {in(p2, k1), in(p2, k2)}, "chave que não é UUID": {in(p1, k1), bad}} {
		svc, repo := newSvc()
		if _, err := svc.CreateMany(context.Background(), req); !errors.Is(err, ErrInvalid) || repo.inserts != 0 {
			t.Errorf("%s: err=%v gravados=%d", name, err, repo.inserts)
		}
	}
}

// Mudança de dono não é etapa: não muda a situação do produto, não é barrada pela ordem nem a atrapalha.
func TestRecordOwnership(t *testing.T) {
	ctx := context.Background()
	repo, products, proofs := newFakeRepo(), &fakeProducts{}, &fakeProofs{known: map[string]ProofInfo{}}
	s := NewService(repo, &fakeTx{}, products, proofs)
	at := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	repo.byID["venda"] = Event{ID: "venda", ProductID: "p", Status: "SOLD", Stage: StageDelivery, OccurredAt: at}
	proofs.known["venda"] = ProofInfo{Hash: "abc"}
	s.now = func() time.Time { return at } // relógio parado: o evento novo ainda fica depois
	if err := s.RecordOwnership(ctx, "p", "SOLD"); !errors.Is(err, ErrInvalid) {
		t.Errorf("status de etapa = %v", err)
	}
	if err := s.RecordOwnership(ctx, "p", StatusClaimed); err != nil {
		t.Fatal(err)
	}
	last, _ := repo.LatestByProductForUpdate(ctx, "p")
	if last.Status != StatusClaimed || last.Stage != StageOwnership || last.Description != "" || proofs.recorded[0].PrevHash != "abc" {
		t.Fatalf("evento = %+v, prova = %+v", last, proofs.recorded)
	}
	if len(products.called) != 1 || products.called[0] != "lock:p" {
		t.Errorf("a situação do produto não muda: %v", products.called)
	}
	proofs.known[last.ID] = ProofInfo{Hash: "def"}
	in := CreateInput{CompanyID: emp, ProductID: "p", RecordedAt: at, ClientEventID: "c1000000-0000-4000-a000-000000000001"}
	in.Status = "MANUFACTURED"
	if _, err := s.Create(ctx, in); !errors.Is(err, ErrOutOfOrder) {
		t.Errorf("fabricar depois de vendido = %v, quero a mesma recusa de antes de ter dono", err)
	}
	in.Status = "RETURNED"
	if _, err := s.Create(ctx, in); err != nil {
		t.Errorf("devolução de item com dono = %v", err)
	}
	if ValidStatus("CLAIMED") {
		t.Error("a equipe não registra posse")
	}
}
