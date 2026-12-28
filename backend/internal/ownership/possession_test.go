package ownership

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

type world struct {
	s        *Service
	repo     *fakeRepo
	timeline *fakeTimeline
	items    fakeItems
	code     string
	now      time.Time
}

// newWorld tem o item id1 com código emitido e o id2 cancelado.
func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{repo: newFakeRepo(), timeline: &fakeTimeline{}, now: time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC),
		items: fakeItems{id1: {ID: id1, SKU: "A"}, id2: {ID: id2, SKU: "B", Cancelled: true}}}
	w.s = NewService(w.repo, fakeTx{}, w.items, fakeAccounts{gone: map[string]bool{"apagada": true}}, w.timeline)
	w.s.now = func() time.Time { return w.now }
	out, err := w.s.Issue(context.Background(), []Item{{ID: id1}, {ID: id2}})
	if err != nil {
		t.Fatal(err)
	}
	w.code = out[0].Code
	return w
}

func (w *world) claim(t *testing.T) {
	t.Helper()
	if _, err := w.s.Claim(context.Background(), "ana", id1, w.code); err != nil {
		t.Fatal(err)
	}
}

func TestClaim(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	for name, tc := range map[string]struct {
		user, id, code string
		want           error
	}{
		"código errado":    {"ana", id1, "AAAA-AAAA-AAAA", ErrInvalidCode},
		"item inexistente": {"ana", "a3000000-0000-4000-a000-000000000003", w.code, ErrItemNotFound},
		"id não é UUID":    {"ana", "x", w.code, ErrItemNotFound},
		"cancelado":        {"ana", id2, w.code, ErrCancelled},
		"conta apagada":    {"apagada", id1, w.code, ErrAccount},
	} {
		if _, err := w.s.Claim(ctx, tc.user, tc.id, tc.code); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, quero %v", name, err, tc.want)
		}
	}
	if len(w.repo.owners) != 0 || len(w.timeline.got) != 0 {
		t.Fatal("recusa não pode gravar nada")
	}

	o, err := w.s.Claim(ctx, "ana", strings.ToUpper(id1), strings.ToLower(w.code))
	if err != nil || o.UserID != "ana" || o.SKU != "A" {
		t.Fatalf("assumir = %+v, %v", o, err)
	}
	if _, ok := w.repo.saved[id1]; ok {
		t.Error("o código é de uso único")
	}
	if _, err := w.s.Claim(ctx, "bia", id1, w.code); !errors.Is(err, ErrOwned) {
		t.Errorf("segundo dono = %v", err)
	}
	if _, err := w.s.Claim(ctx, "ana", id1, w.code); err != nil {
		t.Errorf("repetir depois de assumir = %v, quero o item de novo", err)
	}
	if !slices.Equal(w.timeline.got, []Change{Claimed}) {
		t.Errorf("linha do tempo = %v", w.timeline.got)
	}
}

func TestReissueRecusaItemComDono(t *testing.T) {
	w := newWorld(t)
	w.claim(t)
	if _, err := w.s.Reissue(context.Background(), "emp-1", []string{id1}); !errors.Is(err, ErrOwned) {
		t.Fatalf("err = %v, quero ErrOwned", err)
	}
	if err := w.s.Release(context.Background(), "ana", id1); err != nil {
		t.Fatal(err)
	}
	if out, err := w.s.Reissue(context.Background(), "emp-1", []string{id1}); err != nil || len(out) != 1 {
		t.Fatalf("depois de devolvido = %v, %v", out, err)
	}
}

func TestTransfer(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	w.claim(t)
	old, err := w.s.StartTransfer(ctx, "ana", id1)
	if err != nil {
		t.Fatal(err)
	}
	inv, err := w.s.StartTransfer(ctx, "ana", id1)
	if err != nil || !inv.ExpiresAt.Equal(w.now.Add(48*time.Hour)) {
		t.Fatalf("convite = %+v, %v", inv, err)
	}
	if _, err := w.s.PreviewTransfer(ctx, "bia", old.Code); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("convite trocado ainda vale: %v", err)
	}
	if d, err := w.s.PreviewTransfer(ctx, "bia", inv.Code); err != nil || d.SKU != "A" {
		t.Errorf("prévia = %+v, %v", d, err)
	}
	if _, err := w.s.AcceptTransfer(ctx, "ana", inv.Code); !errors.Is(err, ErrOwnTransfer) {
		t.Errorf("receber o próprio item = %v", err)
	}
	if o, err := w.s.AcceptTransfer(ctx, "bia", inv.Code); err != nil || o.UserID != "bia" || o.TransferExpiresAt != nil {
		t.Fatalf("aceitar = %+v, %v", o, err)
	}
	if _, err := w.s.AcceptTransfer(ctx, "caio", inv.Code); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("convite usado duas vezes: %v", err)
	}
	if _, err := w.s.Mine(ctx, "ana", id1); !errors.Is(err, ErrItemNotFound) {
		t.Errorf("a dona anterior ainda vê o item: %v", err)
	}
	if !slices.Equal(w.timeline.got, []Change{Claimed, Transferred}) {
		t.Errorf("linha do tempo = %v", w.timeline.got)
	}
}

func TestConviteVencidoOuCancelado(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	w.claim(t)
	inv, _ := w.s.StartTransfer(ctx, "ana", id1)
	w.now = w.now.Add(TransferTTL)
	if _, err := w.s.AcceptTransfer(ctx, "bia", inv.Code); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("convite vencido = %v", err)
	}
	if o, _ := w.s.Mine(ctx, "ana", id1); o.TransferExpiresAt != nil {
		t.Error("convite vencido não aparece como aberto")
	}
	inv, _ = w.s.StartTransfer(ctx, "ana", id1)
	if err := w.s.CancelTransfer(ctx, "ana", id1); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.AcceptTransfer(ctx, "bia", inv.Code); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("convite cancelado = %v", err)
	}
}

func TestAvisoImpedeATransferencia(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	w.claim(t)
	inv, _ := w.s.StartTransfer(ctx, "ana", id1)
	if err := w.s.SetNotice(ctx, "ana", id1, "OUTRO"); !errors.Is(err, ErrInvalid) {
		t.Errorf("aviso desconhecido = %v", err)
	}
	if err := w.s.SetNotice(ctx, "ana", id1, NoticeStolen); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.AcceptTransfer(ctx, "bia", inv.Code); !errors.Is(err, ErrInvalidCode) {
		t.Errorf("o convite aberto deveria cair com o aviso: %v", err)
	}
	if _, err := w.s.StartTransfer(ctx, "ana", id1); !errors.Is(err, ErrNotice) {
		t.Errorf("transferir com aviso = %v", err)
	}
	p, err := w.s.Public(ctx, id1)
	if err != nil || p.Notice != NoticeStolen || p.UserID != "" {
		t.Errorf("página pública = %+v, %v (nunca com o dono)", p, err)
	}
	if err := w.s.ClearNotice(ctx, "ana", id1); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.StartTransfer(ctx, "ana", id1); err != nil {
		t.Errorf("sem o aviso = %v", err)
	}
}

func TestSoODonoMexe(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	w.claim(t)
	for name, err := range map[string]error{
		"devolver":  w.s.Release(ctx, "bia", id1),
		"avisar":    w.s.SetNotice(ctx, "bia", id1, NoticeLost),
		"desavisar": w.s.ClearNotice(ctx, "bia", id1),
		"cancelar":  w.s.CancelTransfer(ctx, "bia", id1),
	} {
		if !errors.Is(err, ErrItemNotFound) {
			t.Errorf("%s = %v, quero ErrItemNotFound", name, err)
		}
	}
	if _, err := w.s.StartTransfer(ctx, "bia", id1); !errors.Is(err, ErrItemNotFound) {
		t.Errorf("transferir = %v", err)
	}
}

type countLimiter struct{ n, max int }

func (l *countLimiter) Blocked(string) (bool, time.Duration) { return l.n >= l.max, time.Second }
func (l *countLimiter) Allow(string) (bool, time.Duration)   { l.n++; return true, 0 }

func TestLimiteDeCodigosErrados(t *testing.T) {
	w := newWorld(t)
	big := func() *countLimiter { return &countLimiter{max: 1000} }
	h := NewHandler(w.s, func(context.Context) string { return "" }, func(context.Context) string { return "ana" },
		Limits{Account: &countLimiter{max: 2}, Origin: big(), Item: big(), OriginOf: func(*http.Request) string { return "ip" }})
	mux := http.NewServeMux()
	same := func(next http.Handler) http.Handler { return next }
	h.Register(mux, same, same, same)
	post := func(code string) int {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/v1/my/items", strings.NewReader(`{"productId":"`+id1+`","secretCode":"`+code+`"}`)))
		return rec.Code
	}
	if a, b, c := post("X"), post("X"), post(w.code); a != 422 || b != 422 || c != 429 {
		t.Errorf("respostas = %d %d %d, quero 422 422 429 (nem o código certo passa depois do limite)", a, b, c)
	}
}
