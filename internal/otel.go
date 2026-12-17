package internal

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/uptrace/uptrace-go/uptrace"
	"go.opentelemetry.io/contrib/detectors/aws/lambda"
	"go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-lambda-go/otellambda"
	"go.opentelemetry.io/otel/sdk/trace"
)

func buildOtelInstrumentHandler(s *Stratus) []otellambda.Option {
	var otelOptions []otellambda.Option
	if s.OtelTracerEnabled {
		otelOptions = append(otelOptions, otellambda.WithTracerProvider(tracer()))
	}
	if s.OtelFlusher {
		otelOptions = append(otelOptions, otellambda.WithFlusher(tracer()))
	}
	return otelOptions
}

func tracer() *trace.TracerProvider {
	uptrace.ConfigureOpentelemetry(
		uptrace.WithServiceName(os.Getenv("OTEL_SERVICE_NAME")),
		uptrace.WithServiceVersion(os.Getenv("1.0.0")),
		uptrace.WithResourceDetectors(lambda.NewResourceDetector()),
	)
	return uptrace.TracerProvider()
}

func shutdownTelemetry() {
	// Use a fresh context: Start's ctx may already be canceled.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := uptrace.Shutdown(shutdownCtx); err != nil {
		log.Printf("shut down OpenTelemetry: %v", err)
	}
}
