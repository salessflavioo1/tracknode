package proof

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	"github.com/salessflavioo1/tracknode/backend/internal/platform/dbtest"
)

func newSQLRepo(e dbtest.Env) Repository {
	if e.Dialect == db.Postgres {
		return NewPGRepository(e.M)
	}
	return NewMySQLRepository(e.M)
}

func TestRepositoryContrato(t *testing.T) {
	dbtest.Each(t, func(t *testing.T, e dbtest.Env) {
		ctx := context.Background()
		repo := newSQLRepo(e)
		const pid = "aaaaaaaa-aaaa-4aaa-aaaa-aaaaaaaaaaaa"
		e.SeedProduct(t, pid, "SKU-P")
		ids := []string{"e1000000-0000-4000-a000-000000000001", "e2000000-0000-4000-a000-000000000002", "e3000000-0000-4000-a000-000000000003"}
		for _, id := range ids {
			e.SeedEvent(t, id, pid)
		}
		t0 := time.Date(2026, 12, 5, 14, 32, 10, 123456000, time.UTC)
		h, _ := ComputeHash(CanonicalV2, sampleEvent())

		for i, id := range ids {
			if err := repo.Save(ctx, Proof{EventID: id, Hash: h, CreatedAt: t0.Add(time.Duration(i) * time.Minute)}); err != nil {
				t.Fatalf("Save: %v", err)
			}
		}

		t.Run("ida e volta do hash e do tempo", func(t *testing.T) {
			got, err := repo.FindByEventID(ctx, ids[0])
			if err != nil || got.Hash != h || !got.CreatedAt.Equal(t0) || got.CreatedAt.Nanosecond() != 123456000 {
				t.Fatalf("got=%+v err=%v", got, err)
			}
			if got.OnChainTxHash != "" || got.OnChainAt != nil {
				t.Fatalf("prova nova deveria nascer pendente: %+v", got)
			}
		})
		t.Run("prova repetida para o mesmo evento", func(t *testing.T) {
			if err := repo.Save(ctx, Proof{EventID: ids[0], Hash: h, CreatedAt: t0}); !errors.Is(err, ErrConflict) {
				t.Fatalf("erro = %v, quero ErrConflict", err)
			}
		})
		t.Run("pendentes em ordem de criação e com limite", func(t *testing.T) {
			p, err := repo.ListPendingOnChain(ctx, time.Now().UTC(), 2)
			if err != nil || len(p) != 2 || p[0].EventID != ids[0] || p[1].EventID != ids[1] {
				t.Fatalf("p=%v err=%v", p, err)
			}
		})
		t.Run("registro on-chain sai da fila e não é sobrescrito", func(t *testing.T) {
			at := t0.Add(time.Hour)
			tx := "0xabcd"
			if err := repo.MarkOnChain(ctx, ids[0], tx, "0xc0ffee", at); err != nil {
				t.Fatal(err)
			}
			if err := repo.MarkOnChain(ctx, ids[0], "0xoutra", "0xoutro", at.Add(time.Hour)); err != nil {
				t.Fatalf("segunda marcação deveria ser ignorada sem erro: %v", err)
			}
			got, _ := repo.FindByEventID(ctx, ids[0])
			if got.OnChainTxHash != tx || got.OnChainAt == nil || !got.OnChainAt.Equal(at) {
				t.Fatalf("recibo mudou: %+v", got)
			}
			p, _ := repo.ListPendingOnChain(ctx, time.Now().UTC(), 10)
			if len(p) != 2 || p[0].EventID != ids[1] {
				t.Fatalf("pendentes = %v", p)
			}
			if got.OnChainContract != "0xc0ffee" {
				t.Fatalf("contrato do registro não foi gravado (ou foi sobrescrito): %+v", got)
			}
		})
		t.Run("prova adiada sai da fila até o prazo e conta a tentativa", func(t *testing.T) {
			now := time.Now().UTC()
			if err := repo.DeferRetry(ctx, ids[1], now.Add(time.Hour)); err != nil {
				t.Fatal(err)
			}
			if p, _ := repo.ListPendingOnChain(ctx, now, 10); len(p) != 1 || p[0].EventID != ids[2] {
				t.Fatalf("durante o adiamento só a outra pendente sai: %v", p)
			}
			p, _ := repo.ListPendingOnChain(ctx, now.Add(2*time.Hour), 10)
			if len(p) != 2 || p[0].EventID != ids[1] || p[0].OnChainAttempts != 1 {
				t.Fatalf("depois do prazo volta na ordem de criação com 1 tentativa: %+v", p)
			}
			if err := repo.DeferRetry(ctx, "nada", now); !errors.Is(err, ErrNotFound) {
				t.Fatalf("DeferRetry erro = %v", err)
			}
		})
		t.Run("busca em lote devolve só as existentes e atravessa vários lotes", func(t *testing.T) {
			many := make([]string, 0, 1203)
			for i := 0; i < 1200; i++ {
				many = append(many, fmt.Sprintf("inexistente-%04d", i))
			}
			many = append(many, ids[0], ids[1], ids[2]) // ficam no último lote
			got, err := repo.FindByEventIDs(ctx, many)
			if err != nil || len(got) != 3 {
				t.Fatalf("got=%d err=%v, quero 3", len(got), err)
			}
			if got[ids[0]].Hash != h || !got[ids[0]].CreatedAt.Equal(t0) || got[ids[0]].OnChainTxHash != "0xabcd" {
				t.Fatalf("campos: %+v", got[ids[0]])
			}
			if got[ids[1]].OnChainTxHash != "" || got[ids[1]].OnChainAt != nil {
				t.Fatalf("pendente deveria voltar sem recibo: %+v", got[ids[1]])
			}
			if empty, err := repo.FindByEventIDs(ctx, nil); err != nil || len(empty) != 0 {
				t.Fatalf("lista vazia: %v %v", empty, err)
			}
		})
		t.Run("contagem de provas e de recibos on-chain", func(t *testing.T) {
			total, onChain, err := repo.Count(ctx, "00000000-0000-4000-8000-000000000001")
			if err != nil || total != 3 || onChain != 1 { // só a ids[0] foi marcada acima
				t.Fatalf("total=%d onChain=%d err=%v, quero 3 e 1", total, onChain, err)
			}
			if err := repo.MarkOnChain(ctx, ids[1], "0xfeed", "0xc0ffee", t0); err != nil {
				t.Fatal(err)
			}
			if _, onChain, _ := repo.Count(ctx, "00000000-0000-4000-8000-000000000001"); onChain != 2 {
				t.Fatalf("depois de marcar mais uma: %d", onChain)
			}
		})
		t.Run("hash da prova anterior vai e volta; vazio é NULL", func(t *testing.T) {
			const id = "e4000000-0000-4000-a000-000000000004"
			e.SeedEvent(t, id, pid)
			if err := repo.Save(ctx, Proof{EventID: id, Hash: h, PrevHash: h, CreatedAt: t0, CanonicalVersion: CanonicalV2}); err != nil {
				t.Fatal(err)
			}
			got, err := repo.FindByEventID(ctx, id)
			if err != nil || got.PrevHash != h {
				t.Fatalf("FindByEventID: prev=%x err=%v", got.PrevHash, err)
			}
			lote, err := repo.FindByEventIDs(ctx, []string{id, ids[0]})
			if err != nil || lote[id].PrevHash != h || lote[ids[0]].PrevHash != (Hash{}) {
				t.Fatalf("FindByEventIDs: %+v err=%v", lote, err)
			}
			var nulos int
			if err := e.DB.QueryRow(db.Rebind(e.Dialect, `SELECT COUNT(*) FROM proofs WHERE prev_hash IS NULL AND event_id = ?`), ids[0]).Scan(&nulos); err != nil || nulos != 1 {
				t.Fatalf("prova sem anterior deveria gravar NULL: %d err=%v", nulos, err)
			}
			e.Exec(t, `DELETE FROM proofs WHERE event_id = ?`, id)
		})
		t.Run("hash ilegível no banco não é erro: volta marcado", func(t *testing.T) {
			e.Exec(t, `UPDATE proofs SET hash = ? WHERE event_id = ?`, strings.Repeat("z", 64), ids[2])
			got, err := repo.FindByEventID(ctx, ids[2])
			if err != nil || !got.HashUnreadable || got.Hash != (Hash{}) {
				t.Fatalf("FindByEventID: got=%+v err=%v", got, err)
			}
			lote, err := repo.FindByEventIDs(ctx, ids)
			if err != nil || len(lote) != 3 || !lote[ids[2]].HashUnreadable || lote[ids[0]].HashUnreadable {
				t.Fatalf("FindByEventIDs: %+v err=%v", lote, err)
			}
			pend, err := repo.ListPendingOnChain(ctx, time.Now().UTC(), 10)
			if err != nil || len(pend) != 1 || !pend[0].HashUnreadable {
				t.Fatalf("ListPendingOnChain: %+v err=%v", pend, err)
			}
		})
		t.Run("não encontrado", func(t *testing.T) {
			if _, err := repo.FindByEventID(ctx, "nada"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("erro = %v", err)
			}
			if err := repo.MarkOnChain(ctx, "nada", "0x1", "0xc0ffee", t0); !errors.Is(err, ErrNotFound) {
				t.Fatalf("MarkOnChain erro = %v", err)
			}
		})
	})
}
