package internal

import (
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
	"go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-lambda-go/otellambda"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

/*
Documentation

For detailed information about Stratus, see [README.md](https://github.com/brilliantminds-dev/stratus/blob/main/README.md)

---

**Contributors**: @javarharris, @brilliantmindsdev
*/

/*
# Changelog

All notable changes to this project will be documented in this file.

## [v1.0.0] — 2024-12-29

**Initial stable release of Stratus**
Merged by @brilliantmindsdev · Initial stable release

### Changes
- Added quality control additions
- Setup checks and actions for CI/CD
- Added comprehensive test suite
- Refactored core framework architecture
- Integrated OpenTelemetry support
- Added AWS Lambda integration
- Support for ALB and API Gateway
- Implemented middleware system
- Added example Lambda function

---

### Installation
*/

// Stratus is the main framework struct.
//
// It embeds:
// - StratusInterface for HTTP routing behavior
// - MiddleLayers for middleware storage
// - OtelIntegrationEnabled for OpenTelemetry configuration
// - LambdaInterface for AWS Lambda startup behavior

type Stratus struct {
	router
	MiddleLayers
	OtelIntegrationEnabled
	OtelTracerEnabled
	OtelFlusher
}

// NewStratus creates and returns a new Stratus instance.
// By default, it uses the standard library http.ServeMux as the router.
// Using a Functional Options design pattern to add StratusOptions wrapped
// in a Singletion Instance design pattern to use same instnce each time and not net-new
// memory address should be the same
func NewStratus(opts ...StratusOptions) *Stratus {
	var (
		once sync.Once
		s    Stratus
	)
	once.Do(func() {
		s = withDefaultConfig()
		s.router = http.NewServeMux()

		for _, opt := range opts {
			opt(&s)
		}
	})
	return &s
}

// withDefaultConfig returns a new Stratus instance with the default configuration.
func withDefaultConfig() Stratus {
	return Stratus{
		OtelIntegrationEnabled: OtelIntegrationEnabled(false),
		OtelTracerEnabled:      OtelTracerEnabled(false),
		OtelFlusher:            OtelFlusher(false),
	}
}

// WithOtelEnabled returns a StratusOptions function that enables OpenTelemetry integration.
func WithOtelEnabled(opt bool) StratusOptions {
	return func(option *Stratus) {
		option.OtelIntegrationEnabled = OtelIntegrationEnabled(opt)
	}
}

// WithOtelTracerEnabled add otel tracer i.e, tracer.Start() in handler
func WithOtelTracerEnabled(opt bool) StratusOptions {
	return func(option *Stratus) {
		option.OtelTracerEnabled = OtelTracerEnabled(opt)
	}
}

func UseOtelFlusher(opt bool) StratusOptions {
	return func(option *Stratus) {
		option.OtelFlusher = OtelFlusher(opt)
	}
}

// buildHandler builds the final HTTP handler used by the Lambda.
// It starts with the base router, wraps it with registered middleware,
// and optionally wraps everything with OpenTelemetry instrumentation.
func (s *Stratus) buildHandler() handler {
	var h = s.router.(handler)

	// Apply middleware in reverse order.
	// This means middleware registered first becomes the outermost wrapper.
	// Example:
	//   Use(A)
	//   Use(B)
	// Final chain:
	//   A(B(router))
	for i := len(s.MiddleLayers) - 1; i >= 0; i-- {
		h = s.MiddleLayers[i](h)
	}

	// If OpenTelemetry integration is enabled, wrap the final handler
	// with otelhttp so incoming HTTP requests are traced.
	if s.OtelIntegrationEnabled {
		svc := os.Getenv("OTEL_SERVICE_NAME")

		// OTEL_SERVICE_NAME is required because OpenTelemetry uses it
		// to identify this service in traces.
		if svc == "" || &svc == nil {
			log.Fatal("OTEL_SERVICE_NAME env var is not set. please set export or set variable")
		}

		// Wrap the handler with OpenTelemetry HTTP instrumentation.
		h = otelhttp.NewHandler(h, svc)
	}

	return h
}

// StratusAdapter converts an HTTP handler into an AWS Lambda-compatible adapter.
// The adapter allows normal net/http handlers to run behind API Gateway
// or Lambda Function URLs.
func (s *Stratus) stratusAdapter(handler handler) *httpadapter.HandlerAdapter {
	adapter := httpadapter.New(handler)
	return adapter
}

func (s *Stratus) httpHandler() http.Handler {
	return s.buildHandler()
}

// Start builds the handler, adapts it for Lambda, and starts the Lambda runtime.
// If OpenTelemetry is enabled, the Lambda handler is wrapped with otellambda
// so Lambda invocations are also traced.
func (s *Stratus) Start() {
	h := s.buildHandler()

	adapter := s.stratusAdapter(h)
	//create otelHandler to build in buildOtelInstrumentHandler
	//if OtelIntegrationEnabled is true and tracer, meter and flusher
	//if options are enabled
	var otelHandler any

	if s.OtelIntegrationEnabled {
		otlOpts := buildOtelInstrumentHandler(s)
		defer shutdownTelemetry()

		log.Println("Starting Lambda with Otel Integration Enabled...")
		// Start Lambda using an OpenTelemetry-instrumented handler.

		// Even if otelOpts remains empty, this call is perfectly valid:
		otelHandler = otellambda.InstrumentHandler(adapter.Proxy, otlOpts...)

		// Start Lambda with OpenTelemetry instrumentation.
		lambda.Start(otelHandler)
		return
	}

	log.Println("Starting Lambda with Otel Integration Disabled...")
	// Start Lambda without OpenTelemetry instrumentation.
	lambda.Start(adapter.ProxyWithContext)
}
