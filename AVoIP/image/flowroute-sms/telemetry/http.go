package telemetry

import (
	"context"
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func HTTPHandler(handler http.Handler, provider trace.TracerProvider, operation string) http.Handler {
	return otelhttp.NewHandler(handler, operation,
		otelhttp.WithTracerProvider(provider),
		otelhttp.WithPropagators(Propagators()),
		otelhttp.WithFilter(func(r *http.Request) bool {
			return r.URL.Path != "/healthz" && r.URL.Path != "/readyz"
		}),
	)
}

func Client(client *http.Client, provider trace.TracerProvider) *http.Client {
	if client == nil {
		client = http.DefaultClient
	}
	transport := client.Transport
	if transport == nil {
		transport = http.DefaultTransport
	}
	copy := *client
	copy.Transport = otelhttp.NewTransport(transport,
		otelhttp.WithTracerProvider(provider),
		otelhttp.WithPropagators(Propagators()),
	)
	return &copy
}

type safeHTTPExporter struct{ sdktrace.SpanExporter }

func (e *safeHTTPExporter) ExportSpans(ctx context.Context, spans []sdktrace.ReadOnlySpan) error {
	sanitized := make([]sdktrace.ReadOnlySpan, len(spans))
	for i, span := range spans {
		sanitized[i] = span
		if span.InstrumentationScope().Name == "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp" {
			sanitized[i] = safeHTTPSpan{span}
		}
	}
	return e.SpanExporter.ExportSpans(ctx, sanitized)
}

type safeHTTPSpan struct{ sdktrace.ReadOnlySpan }

func (s safeHTTPSpan) Attributes() []attribute.KeyValue {
	var attrs []attribute.KeyValue
	for _, attr := range s.ReadOnlySpan.Attributes() {
		switch string(attr.Key) {
		case "http.request.method", "http.response.status_code", "network.protocol.name", "network.protocol.version", "url.scheme", "server.address", "server.port", "http.request.body.size", "http.response.body.size":
			attrs = append(attrs, attr)
		}
	}
	return attrs
}

func (s safeHTTPSpan) Status() sdktrace.Status {
	status := s.ReadOnlySpan.Status()
	if status.Code == codes.Error {
		status.Description = "HTTP request failed"
	}
	return status
}
