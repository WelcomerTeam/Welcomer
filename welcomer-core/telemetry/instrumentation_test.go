package telemetry

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgconn"
	"github.com/jackc/pgproto3/v2"
	"github.com/jackc/pgx/v4"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

type instrumentationTestDB struct {
	execErr error
}

func (db instrumentationTestDB) Exec(
	context.Context,
	string,
	...interface{},
) (pgconn.CommandTag, error) {
	return pgconn.CommandTag([]byte("INSERT 1")), db.execErr
}

func (instrumentationTestDB) Query(
	context.Context,
	string,
	...interface{},
) (pgx.Rows, error) {
	return &instrumentationTestRows{}, nil
}

func (instrumentationTestDB) QueryRow(context.Context, string, ...interface{}) pgx.Row {
	return instrumentationTestRow{}
}

func (instrumentationTestDB) CopyFrom(
	context.Context,
	pgx.Identifier,
	[]string,
	pgx.CopyFromSource,
) (int64, error) {
	return 1, nil
}

type instrumentationTestRow struct{}

func (instrumentationTestRow) Scan(...interface{}) error { return nil }

type instrumentationTestRows struct {
	next bool
}

func (*instrumentationTestRows) Close()     {}
func (*instrumentationTestRows) Err() error { return nil }
func (*instrumentationTestRows) CommandTag() pgconn.CommandTag {
	return pgconn.CommandTag([]byte("SELECT 1"))
}

func (*instrumentationTestRows) FieldDescriptions() []pgproto3.FieldDescription {
	return nil
}

func (rows *instrumentationTestRows) Next() bool {
	if rows.next {
		return false
	}
	rows.next = true
	return true
}
func (*instrumentationTestRows) Scan(...interface{}) error { return nil }
func (*instrumentationTestRows) Values() ([]interface{}, error) {
	return nil, nil
}
func (*instrumentationTestRows) RawValues() [][]byte { return nil }

func TestInstrumentDBTXCreatesSafeQuerySpans(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	oldProvider := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	defer otel.SetTracerProvider(oldProvider)

	db := InstrumentDBTX(instrumentationTestDB{})
	_, err := db.Exec(context.Background(), "INSERT INTO users VALUES ($1)", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(context.Background(), "SELECT secret FROM users").Scan(); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query(context.Background(), "SELECT secret FROM users")
	if err != nil {
		t.Fatal(err)
	}
	if rows.Next() {
		rows.Close()
	}
	if _, err := db.CopyFrom(context.Background(), pgx.Identifier{"users"}, nil, nil); err != nil {
		t.Fatal(err)
	}

	spans := exporter.GetSpans()
	if len(spans) != 4 {
		t.Fatalf("got %d spans, want 4", len(spans))
	}
	for _, span := range spans {
		if span.Status.Code != codes.Unset {
			t.Errorf("span %q has unexpected status: %v", span.Name, span.Status)
		}
		for _, attr := range span.Attributes {
			if attr.Key == attribute.Key("db.statement") ||
				attr.Value.Emit() == "secret" {
				t.Errorf("span %q includes SQL or a query value: %v", span.Name, attr)
			}
		}
	}
}

func TestInstrumentDBTXMarksOperationErrors(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	oldProvider := otel.GetTracerProvider()
	otel.SetTracerProvider(provider)
	defer otel.SetTracerProvider(oldProvider)

	_, err := InstrumentDBTX(instrumentationTestDB{execErr: errors.New("database failure")}).
		Exec(context.Background(), "UPDATE users SET name = $1", "secret")
	if err == nil {
		t.Fatal("expected query error")
	}

	spans := exporter.GetSpans()
	if len(spans) != 1 || spans[0].Status.Code != codes.Error {
		t.Fatalf("unexpected error spans: %v", spans)
	}
}

func TestTracingHTTPTransportCreatesSafeClientSpan(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	oldProvider, oldPropagator := otel.GetTracerProvider(), otel.GetTextMapPropagator()
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	defer otel.SetTracerProvider(oldProvider)
	defer otel.SetTextMapPropagator(oldPropagator)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("traceparent") == "" {
			t.Error("outbound request did not propagate trace context")
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := &http.Client{Transport: &tracingHTTPTransport{base: http.DefaultTransport}}
	response, err := client.Get(server.URL + "/resource?token=secret")
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()

	spans := exporter.GetSpans()
	if len(spans) != 1 {
		t.Fatalf("got %d spans, want 1", len(spans))
	}
	span := spans[0]
	if span.Name != "HTTP GET" || span.Status.Code != codes.Error {
		t.Fatalf("unexpected HTTP span: %v", span)
	}
	for _, attr := range span.Attributes {
		if attr.Key == attribute.Key("url.full") ||
			attr.Value.Emit() == "/resource?token=secret" ||
			attr.Value.Emit() == "secret" {
			t.Errorf("HTTP span includes URL/query data: %v", attr)
		}
	}
}
