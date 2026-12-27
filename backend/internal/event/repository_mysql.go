// Código derivado de repository_pg.go por scripts/derive-mysql-repos.sh. Não edite à mão.

package event

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/salessflavioo1/tracknode/backend/internal/platform/db"
	dbmysql "github.com/salessflavioo1/tracknode/backend/internal/platform/dbgen/mysql"
)

// MySQLRepository persiste eventos no MySQL 8.0, MySQL LTS e MariaDB LTS (sqlc sobre database/sql).
type MySQLRepository struct{ m *db.Manager }

func NewMySQLRepository(m *db.Manager) *MySQLRepository { return &MySQLRepository{m: m} }

func (r *MySQLRepository) q(ctx context.Context) *dbmysql.Queries {
	return dbmysql.New(r.m.Executor(ctx))
}

func (r *MySQLRepository) Insert(ctx context.Context, e Event) error {
	err := r.q(ctx).InsertEvent(ctx, dbmysql.InsertEventParams{
		ID: e.ID, ProductID: e.ProductID, Status: string(e.Status), Stage: string(e.Stage),
		Location: db.NullString(e.Location), Description: db.NullString(e.Description),
		OccurredAt: e.OccurredAt, RecordedAt: e.RecordedAt,
		LatitudeE5: db.NullInt64(e.LatitudeE5), LongitudeE5: db.NullInt64(e.LongitudeE5), AccuracyCm: db.NullInt64(e.AccuracyCm),
		ClientEventID: e.ClientEventID, CreatedAt: e.CreatedAt,
	})
	if db.IsUniqueViolation(err) {
		return ErrDuplicateClientEvent
	}
	if db.IsForeignKeyViolation(err) {
		return ErrProductNotFound
	}
	if err != nil {
		return fmt.Errorf("inserir evento: %w", err)
	}
	return nil
}

func (r *MySQLRepository) FindByClientEventID(ctx context.Context, clientEventID string) (Event, error) {
	row, err := r.q(ctx).GetEventByClientEventID(ctx, clientEventID)
	return fromMySQL(row, err)
}

func (r *MySQLRepository) FindByID(ctx context.Context, id string) (Event, error) {
	row, err := r.q(ctx).GetEvent(ctx, id)
	return fromMySQL(row, err)
}

func (r *MySQLRepository) ListByProduct(ctx context.Context, productID string) ([]Event, error) {
	rows, err := r.q(ctx).ListEventsByProduct(ctx, productID)
	if err != nil {
		return nil, fmt.Errorf("listar eventos do produto: %w", err)
	}
	out := make([]Event, len(rows))
	for i, row := range rows {
		out[i] = toEventMySQL(row)
	}
	return out, nil
}

func (r *MySQLRepository) ListByProductPage(ctx context.Context, productID string, p Page) ([]Event, error) {
	var (
		rows []dbmysql.Event
		err  error
	)
	if p.After == nil {
		rows, err = r.q(ctx).ListEventsByProductFirst(ctx, dbmysql.ListEventsByProductFirstParams{ProductID: productID, Limit: int32(p.Limit)})
	} else {
		rows, err = r.q(ctx).ListEventsByProductAfter(ctx, dbmysql.ListEventsByProductAfterParams{
			ProductID: productID, AfterAt: p.After.At, AfterID: p.After.ID, Limit: int32(p.Limit),
		})
	}
	if err != nil {
		return nil, fmt.Errorf("listar página de eventos do produto: %w", err)
	}
	out := make([]Event, len(rows))
	for i, row := range rows {
		out[i] = toEventMySQL(row)
	}
	return out, nil
}

// latestChunk mantém a lista do IN pequena; a página da lista de produtos vai até 500.
func (r *MySQLRepository) LatestByProducts(ctx context.Context, productIDs []string) ([]Event, error) {
	out := make([]Event, 0, len(productIDs))
	for start := 0; start < len(productIDs); start += latestChunk {
		chunk := productIDs[start:min(start+latestChunk, len(productIDs))]
		args := make([]any, len(chunk))
		for i, id := range chunk {
			args[i] = id
		}
		// O sqlc não tem lista variável que gere o mesmo código nos dois dialetos.
		query := db.Rebind(db.MySQL, `SELECT id, product_id, status, stage, location, occurred_at FROM (
			SELECT id, product_id, status, stage, location, occurred_at, ROW_NUMBER() OVER (PARTITION BY product_id ORDER BY occurred_at DESC, id DESC) AS pos
			FROM events WHERE product_id IN (`+strings.TrimSuffix(strings.Repeat("?,", len(chunk)), ",")+`)) latest WHERE pos = 1`)
		if err := r.scanLatest(ctx, query, args, &out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *MySQLRepository) scanLatest(ctx context.Context, query string, args []any, out *[]Event) error {
	rows, err := r.m.Executor(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("buscar últimos eventos: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var (
			e        Event
			location sql.NullString
		)
		if err := rows.Scan(&e.ID, &e.ProductID, &e.Status, &e.Stage, &location, &e.OccurredAt); err != nil {
			return fmt.Errorf("ler último evento: %w", err)
		}
		e.Location, e.OccurredAt = location.String, e.OccurredAt.UTC()
		*out = append(*out, e)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("ler últimos eventos: %w", err)
	}
	return nil
}

func (r *MySQLRepository) LatestByProductForUpdate(ctx context.Context, productID string) (Event, error) {
	row, err := r.q(ctx).LatestEventByProductForUpdate(ctx, productID)
	return fromMySQL(row, err)
}

func fromMySQL(row dbmysql.Event, err error) (Event, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return Event{}, ErrNotFound
	}
	if err != nil {
		return Event{}, fmt.Errorf("ler evento: %w", err)
	}
	return toEventMySQL(row), nil
}

func toEventMySQL(row dbmysql.Event) Event {
	return Event{
		ID: row.ID, ProductID: row.ProductID, Status: Status(row.Status), Stage: Stage(row.Stage),
		Location: row.Location.String, Description: row.Description.String,
		OccurredAt: row.OccurredAt.UTC(), RecordedAt: row.RecordedAt.UTC(),
		LatitudeE5: db.Int64Ptr(row.LatitudeE5), LongitudeE5: db.Int64Ptr(row.LongitudeE5), AccuracyCm: db.Int64Ptr(row.AccuracyCm),
		ClientEventID: row.ClientEventID, CreatedAt: row.CreatedAt.UTC(),
	}
}
