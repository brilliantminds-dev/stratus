// Package internal wires up the OpenTelemetry SDK for the Stratus example.
//
// It configures:
//   - A TracerProvider that exports spans over OTLP/HTTP to the local
//     OpenTelemetry Collector (see docker-compose.yml).
//   - A MeterProvider that exports runtime metrics on the same pipeline.
//
// Both providers are registered as the global OTel providers so that
// any library that calls otel.GetTracerProvider() / otel.GetMeterProvider()
// picks them up automatically.
//
// Call [SetupOTelSDK] early in main (or in the Lambda cold-start path) and
// defer the returned shutdown function so resources are flushed before the
// process exits.
package internal

import (
	"context"
	"fmt"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

const (
	// InstrumentationName is the tracer/meter name used throughout the example.
	InstrumentationName = "github.com/brilliantminds-dev/stratus/example"
)

// SetupOTelSDK initialises the global TracerProvider and MeterProvider.
// It reads OTEL_EXPORTER_OTLP_ENDPOINT (defaults to http://localhost:4318)
// and OTEL_SERVICE_NAME (defaults to "stratus-example-api") from the
// environment so the Docker Compose setup works without extra flags.
//
// The returned shutdown func must be called (typically via defer) to flush
// and cleanly shut down both providers.
func SetupOTelSDK(ctx context.Context) (shutdown func(context.Context) error, err error) {
	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://localhost:4318"
	}

	serviceName := os.Getenv("OTEL_SERVICE_NAME")
	if serviceName == "" {
		serviceName = "stratus-example-api"
	}

	// --- shared resource ---------------------------------------------------
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion("1.0.0"),
			attribute.String("deployment.environment", "local"),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("build OTel resource: %w", err)
	}

	// --- trace provider ---------------------------------------------------
	traceExporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint(endpoint),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		return nil, fmt.Errorf("create trace exporter: %w", err)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traceExporter,
			sdktrace.WithBatchTimeout(5*time.Second),
		),
		sdktrace.WithResource(res),
		// Sample every request locally so you see every trace in the viewer.
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)
	otel.SetTracerProvider(tp)

	// --- metric provider --------------------------------------------------
	metricExporter, err := otlpmetrichttp.New(ctx,
		otlpmetrichttp.WithEndpoint(endpoint),
		otlpmetrichttp.WithInsecure(),
	)
	if err != nil {
		return nil, fmt.Errorf("create metric exporter: %w", err)
	}

	mp := metric.NewMeterProvider(
		metric.WithReader(
			metric.NewPeriodicReader(metricExporter,
				metric.WithInterval(10*time.Second),
			),
		),
		metric.WithResource(res),
	)
	otel.SetMeterProvider(mp)

	// --- combined shutdown ------------------------------------------------
	shutdown = func(ctx context.Context) error {
		var errs []error
		if err := tp.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("trace provider shutdown: %w", err))
		}
		if err := mp.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("metric provider shutdown: %w", err))
		}
		if len(errs) > 0 {
			return fmt.Errorf("OTel shutdown errors: %v", errs)
		}
		return nil
	}

	return shutdown, nil
}
