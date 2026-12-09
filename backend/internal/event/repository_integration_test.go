package event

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

func i64(n int64) *int64 { return &n }

func TestRepositoryContrato(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		repo := newRepo(e)
		const pid = "aaaaaaaa-aaaa-4aaa-aaaa-aaaaaaaaaaaa"
		e.SeedProduct(t, pid, "SKU-E")
		t0 := time.Date(2026, 12, 5, 14, 32, 10, 123456000, time.UTC)

		withGPS := Event{
			ID: "e1000000-0000-4000-a000-000000000001", ProductID: pid, Status: "ARRIVED_AT_HUB", Stage: StageReceipt,
			Location: "CD São Luís", Description: "Conferido", OccurredAt: t0, RecordedAt: t0.Add(-time.Minute),
			LatitudeE5: i64(-253070), LongitudeE5: i64(-4430680), AccuracyCm: i64(1260),
			ClientEventID: "c1000000-0000-4000-a000-000000000001", CreatedAt: t0,
		}
		bare := Event{
			ID: "e2000000-0000-4000-a000-000000000002", ProductID: pid, Status: "STORED", Stage: StageReceipt,
			OccurredAt: t0.Add(time.Hour), RecordedAt: t0.Add(time.Hour),
			ClientEventID: "c2000000-0000-4000-a000-000000000002", CreatedAt: t0.Add(time.Hour),
		}
		for _, ev := range []Event{withGPS, bare} {
			if err := repo.Insert(ctx, ev); err != nil {
				t.Fatalf("Insert: %v", err)
			}
		}

		t.Run("ida e volta com GPS", func(t *testing.T) {
			got, err := repo.FindByID(ctx, withGPS.ID)
			if err != nil {
				t.Fatal(err)
			}
			if *got.LatitudeE5 != -253070 || *got.LongitudeE5 != -4430680 || *got.AccuracyCm != 1260 {
				t.Fatalf("coordenadas: %+v", got)
			}
			if got.Location != "CD São Luís" || !got.OccurredAt.Equal(t0) || got.OccurredAt.Nanosecond() != 123456000 {
				t.Fatalf("campos/µs: %+v", got)
			}
		})
		t.Run("sem GPS volta nil, não zero", func(t *testing.T) {
			got, err := repo.FindByClientEventID(ctx, bare.ClientEventID)
			if err != nil {
				t.Fatal(err)
			}
			if got.LatitudeE5 != nil || got.LongitudeE5 != nil || got.AccuracyCm != nil || got.Location != "" {
				t.Fatalf("got=%+v", got)
			}
		})
		t.Run("clientEventId duplicado", func(t *testing.T) {
			dup := bare
			dup.ID = "e3000000-0000-4000-a000-000000000003"
			if err := repo.Insert(ctx, dup); !errors.Is(err, ErrDuplicateClientEvent) {
				t.Fatalf("erro = %v, quero ErrDuplicateClientEvent", err)
			}
		})
		t.Run("produto inexistente", func(t *testing.T) {
			orphan := bare
			orphan.ID, orphan.ClientEventID, orphan.ProductID = "e4000000-0000-4000-a000-000000000004", "c4000000-0000-4000-a000-000000000004", "nao-existe"
			if err := repo.Insert(ctx, orphan); !errors.Is(err, ErrProductNotFound) {
				t.Fatalf("erro = %v, quero ErrProductNotFound", err)
			}
		})
		t.Run("linha do tempo, mais recente primeiro", func(t *testing.T) {
			list, err := repo.ListByProduct(ctx, pid)
			if err != nil || len(list) != 2 || list[0].ID != bare.ID || list[1].ID != withGPS.ID {
				t.Fatalf("list=%v err=%v", list, err)
			}
		})
		t.Run("não encontrado", func(t *testing.T) {
			if _, err := repo.FindByClientEventID(ctx, "nada"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("erro = %v", err)
			}
		})
	})
}
