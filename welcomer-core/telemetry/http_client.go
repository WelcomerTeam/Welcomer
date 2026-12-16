package telemetry

import (
	"net/http"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

var defaultHTTPTransportOnce sync.Once

// InstrumentDefaultHTTPTransport adds safe client spans to default HTTP clients.
func InstrumentDefaultHTTPTransport() {
	defaultHTTPTransportOnce.Do(func() {
		http.DefaultTransport = &tracingHTTPTransport{base: http.DefaultTransport}
	})
}

type tracingHTTPTransport struct {
	base http.RoundTripper
}

func (t *tracingHTTPTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx, span := otel.Tracer("github.com/WelcomerTeam/Welcomer").Start(
		req.Context(),
		"HTTP "+req.Method,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			attribute.String("http.request.method", req.Method),
			attribute.String("server.address", req.URL.Hostname()),
		),
	)
	request := req.Clone(ctx)
	request.Header = req.Header.Clone()
	if request.Header == nil {
		request.Header = make(http.Header)
	}
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(request.Header))

	response, err := t.base.RoundTrip(request)
	if err != nil {
		span.SetStatus(codes.Error, "HTTP request failed")
		span.End()

		return response, err
	}

	if response != nil {
		span.SetAttributes(attribute.Int("http.response.status_code", response.StatusCode))
		if response.StatusCode >= http.StatusInternalServerError {
			span.SetStatus(codes.Error, "HTTP request failed")
		}
	}
	span.End()

	return response, nil
}
