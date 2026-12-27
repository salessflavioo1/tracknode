package product

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestListPagina(t *testing.T) {
	repo := newFakeRepo()
	for i := range 3 {
		p := Product{CompanyID: emp, ID: fmt.Sprintf("p%d", i), SKU: fmt.Sprintf("S%d", i), CreatedAt: time.Date(2026, 12, 5, 14, i, 0, 0, time.UTC)}
		repo.byID[p.ID], repo.bySKU[p.SKU] = p, p
	}
	svc := NewService(repo)

	ps, next, err := svc.List(context.Background(), emp, Filter{}, Page{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 2 || next == nil || next.ID != ps[1].ID || !next.At.Equal(ps[1].CreatedAt) {
		t.Fatalf("página = %v, cursor = %+v", ps, next)
	}
	if repo.lastPage.Limit != 3 {
		t.Fatalf("o service pede um a mais para saber se há próxima página; pediu %d", repo.lastPage.Limit)
	}

	ps, next, _ = svc.List(context.Background(), emp, Filter{}, Page{Limit: 3})
	if len(ps) != 3 || next != nil {
		t.Fatalf("última página: %d itens, cursor %+v", len(ps), next)
	}

	_, _, _ = svc.List(context.Background(), emp, Filter{}, Page{})
	if repo.lastPage.Limit != DefaultPageLimit+1 {
		t.Fatalf("sem limite: pediu %d, quero o padrão %d (+1)", repo.lastPage.Limit, DefaultPageLimit)
	}
	_, _, _ = svc.List(context.Background(), emp, Filter{}, Page{Limit: 1_000_000})
	if repo.lastPage.Limit != MaxPageLimit+1 {
		t.Fatalf("acima do teto: pediu %d, quero %d (+1)", repo.lastPage.Limit, MaxPageLimit)
	}
}
