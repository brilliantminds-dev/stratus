// Package main is the entry point for the Stratus example Lambda function.
//
// It wires up:
//   - OpenTelemetry (TracerProvider + MeterProvider) via example/internal/otel.go
//   - A Stratus router with five REST endpoints covering all HTTP verbs
//   - A middleware that injects a request-scoped logger header
//   - The Lambda runtime started via stratus.Start()
//
// When invoked locally via `sam local invoke -e ../../alb_event.json` the ALB
// event is converted by Stratus into a standard *http.Request so the handlers
// never know they are running inside Lambda.
package main

import (
	"context"
	"log"
	"net/http"

	stratus "github.com/brilliantminds-dev/stratus/internal"
	exampleotel "github.com/brilliantminds-dev/stratus/example/internal"
	"github.com/brilliantminds-dev/stratus/example/handlers"
)

func main() {
	// -------------------------------------------------------------------------
	// 1.  Bootstrap OpenTelemetry.
	//     The SDK reads OTEL_EXPORTER_OTLP_ENDPOINT and OTEL_SERVICE_NAME from
	//     the environment (set in template.yaml).  Locally those env vars are
	//     provided by the SAM local invoke command or docker-compose.yml.
	// -------------------------------------------------------------------------
	ctx := context.Background()

	otelShutdown, err := exampleotel.SetupOTelSDK(ctx)
	if err != nil {
		log.Fatalf("failed to initialise OpenTelemetry: %v", err)
	}
	defer func() {
		shutdownCtx := context.Background()
		if err := otelShutdown(shutdownCtx); err != nil {
			log.Printf("OTel shutdown error: %v", err)
		}
	}()

	// -------------------------------------------------------------------------
	// 2.  Create the Stratus instance.
	//     WithOtelEnabled wraps every incoming request in an otelhttp span.
	//     WithOtelTracerEnabled tells Stratus to also wrap the Lambda handler
	//     itself with otellambda so the cold-start invocation is traced.
	// -------------------------------------------------------------------------
	app := stratus.NewStratus(
		stratus.WithOtelEnabled(true),
		stratus.WithOtelTracerEnabled(true),
		stratus.UseOtelFlusher(true),
	)

	// -------------------------------------------------------------------------
	// 3.  Register middleware.
	//     Middleware is applied outermost-first; add more layers here as needed.
	// -------------------------------------------------------------------------
	app.Use(requestIDMiddleware)

	// -------------------------------------------------------------------------
	// 4.  Register routes.
	//
	//     Endpoint layout:
	//       GET    /items           → list all items
	//       POST   /items           → create an item
	//       GET    /items/{id}      → get a single item  (path param)
	//       PUT    /items/{id}      → replace an item    (path param)
	//       PATCH  /items/{id}      → partial update     (path param)
	//       DELETE /items/{id}      → delete an item     (path param)
	// -------------------------------------------------------------------------
	app.Route(http.MethodGet,    "/items",        handlers.ListItems)
	app.Route(http.MethodPost,   "/items",        handlers.CreateItem)
	app.Route(http.MethodGet,    "/items/{id}",   handlers.GetItem)
	app.Route(http.MethodPut,    "/items/{id}",   handlers.ReplaceItem)
	app.Route(http.MethodPatch,  "/items/{id}",   handlers.UpdateItem)
	app.Route(http.MethodDelete, "/items/{id}",   handlers.DeleteItem)

	// -------------------------------------------------------------------------
	// 5.  Start the Lambda runtime.
	//     Stratus adapts the ALB invocation event into a *http.Request,
	//     dispatches it through the middleware stack and router, then converts
	//     the net/http response back into the ALB response format expected by
	//     AWS.
	// -------------------------------------------------------------------------
	app.Start()
}

// requestIDMiddleware is a simple example middleware that stamps an
// X-Request-ID header on every response so callers can correlate logs.
// In production you would read (or generate) a trace/request ID here and
// inject it into the request context for downstream use.
func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get("X-Amzn-Trace-Id")
		if requestID == "" {
			requestID = "local-" + r.Method + "-" + r.URL.Path
		}
		w.Header().Set("X-Request-ID", requestID)
		next.ServeHTTP(w, r)
	})
}
