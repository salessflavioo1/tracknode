package product

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
)

func newRepo(e dbtest.Env) Repository {
	if e.Dialect == db.Postgres {
		return NewPGRepository(e.M)
	}
	return NewMySQLRepository(e.M)
}

// empInicial é a empresa criada pela migration 0007.
const empInicial = "00000000-0000-4000-8000-000000000001"

func sample(id, sku, lot string, at time.Time) Product {
	return Product{ID: id, CompanyID: empInicial, Name: "Café " + sku, SKU: sku, LotCode: lot, CurrentStatus: StatusCreated, CreatedAt: at, UpdatedAt: at}
}

func TestRepositoryContrato(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		repo := newRepo(e)
		t0 := time.Date(2026, 12, 5, 14, 32, 10, 123456000, time.UTC)

		full := sample("11111111-1111-4111-a111-111111111111", "SKU-1", "L1", t0)
		full.Origin, full.Description = "Patrocínio, MG", "Arábica ☕ — torra média"
		if err := repo.Insert(ctx, full); err != nil {
			t.Fatalf("Insert: %v", err)
		}
		if err := repo.Insert(ctx, sample("22222222-2222-4222-a222-222222222222", "SKU-2", "L2", t0.Add(time.Hour))); err != nil {
			t.Fatal(err)
		}
		if err := repo.Insert(ctx, sample("33333333-3333-4333-a333-333333333333", "SKU-3", "", t0.Add(2*time.Hour))); err != nil {
			t.Fatal(err)
		}

		t.Run("ida e volta preserva campos, UTC e microssegundos", func(t *testing.T) {
			got, err := repo.FindByID(ctx, full.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got != full {
				t.Fatalf("diferente:\n got: %+v\nwant: %+v", got, full)
			}
			if got.CreatedAt.Location() != time.UTC || got.CreatedAt.Nanosecond() != 123456000 {
				t.Fatalf("tempo perdeu UTC/µs: %v", got.CreatedAt)
			}
		})
		t.Run("campos opcionais ausentes voltam vazios", func(t *testing.T) {
			got, err := repo.FindBySKU(ctx, empInicial, "SKU-3")
			if err != nil || got.LotCode != "" || got.Origin != "" || got.Description != "" {
				t.Fatalf("got=%+v err=%v", got, err)
			}
		})
		t.Run("SKU duplicado", func(t *testing.T) {
			err := repo.Insert(ctx, sample("44444444-4444-4444-a444-444444444444", "SKU-1", "L9", t0))
			if !errors.Is(err, ErrSKUConflict) {
				t.Fatalf("erro = %v, quero ErrSKUConflict", err)
			}
		})
		t.Run("lista do mais recente para o mais antigo", func(t *testing.T) {
			all, err := repo.List(ctx, empInicial, Filter{}, Page{Limit: 10})
			if err != nil || len(all) != 3 || all[0].SKU != "SKU-3" || all[2].SKU != "SKU-1" {
				t.Fatalf("all=%v err=%v", all, err)
			}
		})
		t.Run("pagina por cursor", func(t *testing.T) {
			first, err := repo.List(ctx, empInicial, Filter{}, Page{Limit: 2})
			if err != nil || len(first) != 2 || first[0].SKU != "SKU-3" || first[1].SKU != "SKU-2" {
				t.Fatalf("1ª página=%v err=%v", first, err)
			}
			rest, err := repo.List(ctx, empInicial, Filter{}, Page{Limit: 2, After: &Cursor{At: first[1].CreatedAt, ID: first[1].ID}})
			if err != nil || len(rest) != 1 || rest[0].SKU != "SKU-1" {
				t.Fatalf("2ª página=%v err=%v", rest, err)
			}
			byLot, err := repo.List(ctx, empInicial, Filter{Lot: "L2"}, Page{Limit: 1, After: &Cursor{At: first[1].CreatedAt, ID: first[1].ID}})
			if err != nil || len(byLot) != 0 {
				t.Fatalf("lote depois do cursor=%v err=%v", byLot, err)
			}
		})
		t.Run("filtra por lote", func(t *testing.T) {
			l2, err := repo.List(ctx, empInicial, Filter{Lot: "L2"}, Page{Limit: 10})
			if err != nil || len(l2) != 1 || l2[0].SKU != "SKU-2" {
				t.Fatalf("l2=%v err=%v", l2, err)
			}
		})
		t.Run("atualiza status e erra em produto inexistente", func(t *testing.T) {
			at := t0.Add(24 * time.Hour)
			if err := repo.UpdateStatus(ctx, empInicial, full.ID, StatusInTransit, at); err != nil {
				t.Fatal(err)
			}
			got, _ := repo.FindByID(ctx, full.ID)
			if got.CurrentStatus != StatusInTransit || !got.UpdatedAt.Equal(at) {
				t.Fatalf("got=%+v", got)
			}
			// mesmo valor de novo ainda conta como "encontrado" (ClientFoundRows no MySQL)
			if err := repo.UpdateStatus(ctx, empInicial, full.ID, StatusInTransit, at); err != nil {
				t.Fatalf("repetir o mesmo status falhou: %v", err)
			}
			if err := repo.UpdateStatus(ctx, empInicial, "inexistente", StatusInTransit, at); !errors.Is(err, ErrNotFound) {
				t.Fatalf("erro = %v, quero ErrNotFound", err)
			}
		})
		t.Run("não encontrado", func(t *testing.T) {
			if _, err := repo.FindByID(ctx, "nada"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("erro = %v", err)
			}
		})
		// Comparação binária nos quatro bancos (migration mysql/0004): antes, no MySQL/MariaDB, "sku-1" colidia
		// com "SKU-1" e o lote "l2" trazia o "L2", enquanto no PostgreSQL não.
		t.Run("SKU e lote diferenciam maiúsculas igual em todo banco", func(t *testing.T) {
			lower := sample("55555555-5555-4555-a555-555555555555", "sku-1", "l2", t0.Add(3*time.Hour))
			if err := repo.Insert(ctx, lower); err != nil {
				t.Fatalf("SKU que só difere na caixa não é duplicado: %v", err)
			}
			got, err := repo.FindBySKU(ctx, empInicial, "sku-1")
			if err != nil || got.ID != lower.ID {
				t.Fatalf("busca por SKU exata: got=%+v err=%v", got, err)
			}
			if l2, err := repo.List(ctx, empInicial, Filter{Lot: "l2"}, Page{Limit: 10}); err != nil || len(l2) != 1 || l2[0].ID != lower.ID {
				t.Fatalf("lote exato: l2=%v err=%v", l2, err)
			}
		})
	})
}
