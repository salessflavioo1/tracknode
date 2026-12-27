// Código derivado de repository_pg.go por scripts/derive-mysql-repos.sh. Não edite à mão.

package proof

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	dbmysql "github.com/salessflavioo1/tracknode/backend/internal/platform/dbgen/mysql"
)

// MySQLRepository persiste provas no MySQL 8.0, MySQL LTS e MariaDB LTS (sqlc sobre database/sql).
type MySQLRepository struct{ m *db.Manager }

func NewMySQLRepository(m *db.Manager) *MySQLRepository { return &MySQLRepository{m: m} }

func (r *MySQLRepository) q(ctx context.Context) *dbmysql.Queries {
	return dbmysql.New(r.m.Executor(ctx))
}

func (r *MySQLRepository) Save(ctx context.Context, p Proof) error {
	err := r.q(ctx).InsertProof(ctx, dbmysql.InsertProofParams{
		EventID: p.EventID, Hash: p.Hash.Hex(), CreatedAt: p.CreatedAt, CanonicalVersion: int16(p.CanonicalVersion),
		PrevHash: prevHashColumn(p.PrevHash),
	})
	if db.IsUniqueViolation(err) {
		return ErrConflict
	}
	if err != nil {
		return fmt.Errorf("inserir prova: %w", err)
	}
	return nil
}

func (r *MySQLRepository) FindByEventID(ctx context.Context, eventID string) (Proof, error) {
	row, err := r.q(ctx).GetProof(ctx, eventID)
	if errors.Is(err, sql.ErrNoRows) {
		return Proof{}, ErrNotFound
	}
	if err != nil {
		return Proof{}, fmt.Errorf("ler prova: %w", err)
	}
	return toProofMySQL(row), nil
}

// FindByEventIDs busca várias provas de uma vez (em lotes). Eventos sem prova ficam fora do mapa.
// O IN tem tamanho variável, então o SQL é escrito aqui em vez de gerado pelo sqlc.
func (r *MySQLRepository) FindByEventIDs(ctx context.Context, ids []string) (map[string]Proof, error) {
	out := make(map[string]Proof, len(ids))
	for start := 0; start < len(ids); start += lookupChunk {
		chunk := ids[start:min(start+lookupChunk, len(ids))]
		query := db.Rebind(db.MySQL, `SELECT event_id, hash, created_at, on_chain_tx_hash, on_chain_at, on_chain_contract, on_chain_attempts, canonical_version, prev_hash FROM proofs WHERE event_id IN (`+
			strings.TrimSuffix(strings.Repeat("?,", len(chunk)), ",")+`)`)
		args := make([]any, len(chunk))
		for i, id := range chunk {
			args[i] = id
		}
		if err := r.scanProofs(ctx, query, args, out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *MySQLRepository) scanProofs(ctx context.Context, query string, args []any, out map[string]Proof) error {
	rows, err := r.m.Executor(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("buscar provas em lote: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var row dbmysql.Proof
		if err := rows.Scan(&row.EventID, &row.Hash, &row.CreatedAt, &row.OnChainTxHash, &row.OnChainAt, &row.OnChainContract, &row.OnChainAttempts, &row.CanonicalVersion, &row.PrevHash); err != nil {
			return fmt.Errorf("ler prova em lote: %w", err)
		}
		p := toProofMySQL(row)
		out[p.EventID] = p
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("percorrer provas em lote: %w", err)
	}
	return nil
}

func (r *MySQLRepository) ListPendingOnChain(ctx context.Context, now time.Time, limit int) ([]Proof, error) {
	rows, err := r.q(ctx).ListPendingProofs(ctx, dbmysql.ListPendingProofsParams{OnChainNextAt: db.NullTime(&now), Limit: int32(limit)})
	if err != nil {
		return nil, fmt.Errorf("listar provas pendentes: %w", err)
	}
	out := make([]Proof, 0, len(rows))
	for _, row := range rows {
		out = append(out, toProofMySQL(row))
	}
	return out, nil
}

func (r *MySQLRepository) Count(ctx context.Context, companyID string) (int64, int64, error) {
	row, err := r.q(ctx).CountProofs(ctx, companyID)
	if err != nil {
		return 0, 0, fmt.Errorf("contar provas: %w", err)
	}
	return row.Total, row.OnChain, nil
}

// MarkOnChain só grava se a prova ainda estiver pendente: um segundo reenvio não troca o recibo.
func (r *MySQLRepository) MarkOnChain(ctx context.Context, eventID, txHash, contract string, at time.Time) error {
	n, err := r.q(ctx).MarkProofOnChain(ctx, dbmysql.MarkProofOnChainParams{
		OnChainTxHash: db.NullString(txHash), OnChainContract: db.NullString(contract), OnChainAt: db.NullTime(&at), EventID: eventID,
	})
	if err != nil {
		return fmt.Errorf("marcar prova como registrada: %w", err)
	}
	if n == 0 {
		if _, err := r.FindByEventID(ctx, eventID); err != nil {
			return err // não existe
		}
	}
	return nil
}

// DeferRetry não faz nada se a prova já foi registrada nesse meio tempo; prova inexistente é ErrNotFound.
func (r *MySQLRepository) DeferRetry(ctx context.Context, eventID string, next time.Time) error {
	n, err := r.q(ctx).DeferProofRetry(ctx, dbmysql.DeferProofRetryParams{OnChainNextAt: db.NullTime(&next), EventID: eventID})
	if err != nil {
		return fmt.Errorf("adiar reenvio da prova: %w", err)
	}
	if n == 0 {
		if _, err := r.FindByEventID(ctx, eventID); err != nil {
			return err
		}
	}
	return nil
}

// A conversão não falha com hash ilegível: marca HashUnreadable, para a verificação dizer Adulterado em vez de erro.
func toProofMySQL(row dbmysql.Proof) Proof {
	h, err := ParseHash(row.Hash)
	// prev_hash ilegível fica zerado: o registro on-chain só deixa de marcar a anterior; a corrente da forma
	// canônica (que usa o hash do evento anterior lido da prova dele) é que acusa a adulteração.
	prev, _ := ParseHash(row.PrevHash.String)
	return Proof{
		EventID: row.EventID, Hash: h, HashUnreadable: err != nil, PrevHash: prev, CanonicalVersion: int(row.CanonicalVersion), CreatedAt: row.CreatedAt.UTC(),
		OnChainTxHash: row.OnChainTxHash.String, OnChainAt: db.TimePtr(row.OnChainAt),
		OnChainContract: row.OnChainContract.String, OnChainAttempts: int(row.OnChainAttempts),
	}
}
