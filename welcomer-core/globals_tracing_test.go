package welcomer

import (
	"context"
	"net"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func TestSetupGRPCConnectionCreatesClientSpans(t *testing.T) {
	t.Setenv("OTEL_SDK_DISABLED", "false")
	t.Setenv("OTEL_TRACES_EXPORTER", "otlp")

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := grpc.NewServer()
	healthpb.RegisterHealthServer(server, health.NewServer())
	go func() { _ = server.Serve(listener) }()
	defer server.Stop()

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	oldProvider, oldPropagator, oldConnection := otel.GetTracerProvider(),
		otel.GetTextMapPropagator(), GRPCConnection
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	defer func() {
		otel.SetTracerProvider(oldProvider)
		otel.SetTextMapPropagator(oldPropagator)
	}()

	SetupGRPCConnection(
		listener.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	conn := GRPCConnection
	defer func() {
		_ = conn.Close()
		GRPCConnection = oldConnection
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ctx, parent := otel.Tracer("test").Start(ctx, "request")
	if _, err := healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{}); err != nil {
		t.Fatal(err)
	}
	parent.End()

	for _, span := range exporter.GetSpans() {
		if span.Name == "grpc.health.v1.Health/Check" {
			if span.Parent.SpanID() != parent.SpanContext().SpanID() {
				t.Fatalf("gRPC span parent = %s, want %s",
					span.Parent.SpanID(), parent.SpanContext().SpanID())
			}

			return
		}
	}

	t.Fatalf("gRPC client span was not recorded; spans: %v", exporter.GetSpans())
}
