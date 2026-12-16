package telemetry

import (
	"context"
	"strings"
	"sync"

	"github.com/WelcomerTeam/Welcomer/welcomer-core/database"
	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v4"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type tracingDBTX struct {
	database.DBTX
}

// InstrumentDBTX wraps PostgreSQL operations with spans without recording SQL text.
func InstrumentDBTX(db database.DBTX) database.DBTX {
	return tracingDBTX{DBTX: db}
}

func (db tracingDBTX) Exec(
	ctx context.Context,
	query string,
	args ...interface{},
) (pgconn.CommandTag, error) {
	ctx, span := startDatabaseSpan(ctx, query)
	defer span.End()

	tag, err := db.DBTX.Exec(ctx, query, args...)
	if err != nil {
		span.SetStatus(codes.Error, "database operation failed")
	}

	return tag, err
}

func (db tracingDBTX) Query(
	ctx context.Context,
	query string,
	args ...interface{},
) (pgx.Rows, error) {
	ctx, span := startDatabaseSpan(ctx, query)

	rows, err := db.DBTX.Query(ctx, query, args...)
	if err != nil {
		span.SetStatus(codes.Error, "database operation failed")
		span.End()

		return nil, err
	}

	return &tracingRows{Rows: rows, span: span}, nil
}

func (db tracingDBTX) QueryRow(
	ctx context.Context,
	query string,
	args ...interface{},
) pgx.Row {
	ctx, span := startDatabaseSpan(ctx, query)

	return tracingRow{
		Row:  db.DBTX.QueryRow(ctx, query, args...),
		span: span,
	}
}

func (db tracingDBTX) CopyFrom(
	ctx context.Context,
	tableName pgx.Identifier,
	columnNames []string,
	rowSrc pgx.CopyFromSource,
) (int64, error) {
	ctx, span := startDatabaseSpan(ctx, "COPY")
	defer span.End()

	count, err := db.DBTX.CopyFrom(ctx, tableName, columnNames, rowSrc)
	if err != nil {
		span.SetStatus(codes.Error, "database operation failed")
	}

	return count, err
}

type tracingRow struct {
	pgx.Row
	span trace.Span
}

func (r tracingRow) Scan(dest ...interface{}) error {
	err := r.Row.Scan(dest...)
	if err != nil {
		r.span.SetStatus(codes.Error, "database operation failed")
	}
	r.span.End()

	return err
}

type tracingRows struct {
	pgx.Rows
	span trace.Span
	once sync.Once
}

func (r *tracingRows) Close() {
	r.Rows.Close()
	r.finish()
}

func (r *tracingRows) Next() bool {
	hasNext := r.Rows.Next()
	if !hasNext {
		r.finish()
	}

	return hasNext
}

func (r *tracingRows) Scan(dest ...interface{}) error {
	err := r.Rows.Scan(dest...)
	if err != nil {
		r.span.SetStatus(codes.Error, "database operation failed")
	}

	return err
}

func (r *tracingRows) Values() ([]interface{}, error) {
	values, err := r.Rows.Values()
	if err != nil {
		r.span.SetStatus(codes.Error, "database operation failed")
	}

	return values, err
}

func (r *tracingRows) Err() error {
	err := r.Rows.Err()
	if err != nil {
		r.span.SetStatus(codes.Error, "database operation failed")
	}

	return err
}

func (r *tracingRows) finish() {
	r.once.Do(func() {
		if r.Rows.Err() != nil {
			r.span.SetStatus(codes.Error, "database operation failed")
		}
		r.span.End()
	})
}

func startDatabaseSpan(ctx context.Context, query string) (context.Context, trace.Span) {
	operation := databaseOperation(query)
	ctx, span := otel.Tracer("github.com/WelcomerTeam/Welcomer").Start(
		ctx,
		"postgres "+operation,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", operation),
		),
	)

	return ctx, span
}

func databaseOperation(query string) string {
	fields := strings.Fields(strings.TrimSpace(query))
	if len(fields) == 0 {
		return "query"
	}

	return strings.ToUpper(fields[0])
}
