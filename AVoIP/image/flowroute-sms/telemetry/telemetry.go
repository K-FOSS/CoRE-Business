// Package telemetry configures opt-in OTLP trace export using standard OTEL variables.
package telemetry

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

const defaultServiceName = "core-avoip-sms"

type Runtime struct {
	Tracer         trace.Tracer
	TracerProvider trace.TracerProvider
	shutdown       func(context.Context) error
}

func (r *Runtime) Shutdown(ctx context.Context) error {
	if r.shutdown == nil {
		return nil
	}
	return r.shutdown(ctx)
}

func signalEnabled() (bool, error) {
	switch os.Getenv("OTEL_TRACES_EXPORTER") {
	case "none":
		return false, nil
	case "otlp":
		return true, nil
	case "":
		return os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") != "" || os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT") != "", nil
	default:
		return false, fmt.Errorf("OTEL_TRACES_EXPORTER must be otlp or none")
	}
}

func sampler() (sdktrace.Sampler, error) {
	name := os.Getenv("OTEL_TRACES_SAMPLER")
	if name == "" || name == "parentbased_traceidratio" {
		ratio := 1.0
		if raw := os.Getenv("OTEL_TRACES_SAMPLER_ARG"); raw != "" {
			parsed, err := strconv.ParseFloat(raw, 64)
			if err != nil || parsed < 0 || parsed > 1 {
				return nil, errors.New("OTEL_TRACES_SAMPLER_ARG must be between 0 and 1")
			}
			ratio = parsed
		}
		return sdktrace.ParentBased(sdktrace.TraceIDRatioBased(ratio)), nil
	}
	if name == "always_on" {
		return sdktrace.AlwaysSample(), nil
	}
	if name == "always_off" {
		return sdktrace.NeverSample(), nil
	}
	return nil, fmt.Errorf("unsupported OTEL_TRACES_SAMPLER %q", name)
}

func Setup(ctx context.Context, serviceName string) (*Runtime, error) {
	provider := noop.NewTracerProvider()
	if serviceName == "" {
		serviceName = defaultServiceName
	}
	runtime := &Runtime{Tracer: provider.Tracer(serviceName), TracerProvider: provider}
	if disabled, _ := strconv.ParseBool(os.Getenv("OTEL_SDK_DISABLED")); disabled {
		return runtime, nil
	}
	enabled, err := signalEnabled()
	if err != nil || !enabled {
		return runtime, err
	}
	exporter, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, errors.New("cannot initialize OTLP trace exporter")
	}
	sampling, err := sampler()
	if err != nil {
		return nil, err
	}
	res, err := resource.New(ctx,
		resource.WithAttributes(attribute.String("service.name", serviceName)),
		resource.WithTelemetrySDK(), resource.WithFromEnv(),
	)
	if err != nil {
		return nil, errors.New("invalid OpenTelemetry resource configuration")
	}
	tracerProvider := sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sampling),
		sdktrace.WithBatcher(&safeHTTPExporter{exporter}),
	)
	runtime.TracerProvider = tracerProvider
	runtime.Tracer = tracerProvider.Tracer(serviceName)
	runtime.shutdown = tracerProvider.Shutdown
	return runtime, nil
}

func Propagators() propagation.TextMapPropagator {
	return propagation.TraceContext{}
}
