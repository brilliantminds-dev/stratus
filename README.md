# Stratus

> **A serverless-only Go web framework for AWS Lambda — born out of a real need to evolve enterprise APIs from legacy containers to modern, cost-efficient serverless architecture.**

---

## The Origin Story

While working at **Capital One**, I saw how difficult it was for engineering teams to build, deploy, and maintain RESTful APIs on traditional servers and containers. Every service required:

- Provisioning and configuring EC2 instances or ECS clusters
- Monthly patching cycles for AMIs, OS packages, and container base images
- Over-allocated compute that sat idle between traffic bursts — but we still paid for every hour
- On-call rotations just to keep infrastructure alive

Teams spent as much time on infrastructure maintenance as on actual product development. I wanted a path forward: evolve our services from **legacy server/container deployments → modern, fully serverless APIs** where developers write handlers and business logic, not `Dockerfile` and `nginx.conf`.

**Stratus** is the result of that idea.

---

## What Is Stratus?

Stratus is a minimal, production-ready Go web framework designed **exclusively for AWS Lambda**. It bridges the gap between standard `net/http` idioms and the event-driven Lambda runtime by adapting ALB and API Gateway invocation events into ordinary `*http.Request` values — so your handlers look and feel exactly like any other Go HTTP server, but run completely serverless.

```
┌─────────────────────────────────────────────────────────────────────────┐
│                        AWS Infrastructure                               │
│                                                                         │
│   Browser / Client                                                      │
│        │                                                                │
│        ▼                                                                │
│  ┌──────────────┐     HTTP Request     ┌──────────────────────────────┐ │
│  │     ALB      │ ─────────────────►   │      AWS Lambda Function     │ │
│  │  (or APIGW)  │  invocation event    │                              │ │
│  └──────────────┘                      │  ┌────────────────────────┐  │ │
│                                        │  │      Stratus           │  │ │
│                                        │  │                        │  │ │
│                                        │  │  ┌──────────────────┐  │  │ │
│                                        │  │  │  Event Adapter   │  │  │ │
│                                        │  │  │                  │  │  │ │
│                                        │  │  │  ALB Event JSON  │  │  │ │
│                                        │  │  │       ▼          │  │  │ │
│                                        │  │  │  *http.Request   │  │  │ │
│                                        │  │  └────────┬─────────┘  │  │ │
│                                        │  │           │            │  │ │
│                                        │  │  ┌────────▼─────────┐  │  │ │
│                                        │  │  │ Middleware Stack  │  │  │ │
│                                        │  │  │                  │  │  │ │
│                                        │  │  │  app.Use(mw1)    │  │  │ │
│                                        │  │  │  app.Use(mw2)    │  │  │ │
│                                        │  │  │  app.Use(otel)   │  │  │ │
│                                        │  │  └────────┬─────────┘  │  │ │
│                                        │  │           │            │  │ │
│                                        │  │  ┌────────▼─────────┐  │  │ │
│                                        │  │  │   HTTP Router    │  │  │ │
│                                        │  │  │                  │  │  │ │
│                                        │  │  │  GET  /items     │  │  │ │
│                                        │  │  │  POST /items     │  │  │ │
│                                        │  │  │  GET  /items/{id}│  │  │ │
│                                        │  │  │  PUT  /items/{id}│  │  │ │
│                                        │  │  │  PATCH/items/{id}│  │  │ │
│                                        │  │  │  DELETE /{id}    │  │  │ │
│                                        │  │  └────────┬─────────┘  │  │ │
│                                        │  │           │            │  │ │
│                                        │  │  ┌────────▼─────────┐  │  │ │
│                                        │  │  │    Handlers      │  │  │ │
│                                        │  │  │  (net/http std)  │  │  │ │
│                                        │  │  └────────┬─────────┘  │  │ │
│                                        │  │           │            │  │ │
│                                        │  │  ┌────────▼─────────┐  │  │ │
│                                        │  │  │  Response        │  │  │ │
│                                        │  │  │  Adapter         │  │  │ │
│                                        │  │  │  http.Response   │  │  │ │
│                                        │  │  │       ▼          │  │  │ │
│                                        │  │  │  ALB Response    │  │  │ │
│                                        │  │  └──────────────────┘  │  │ │
│                                        │  └────────────────────────┘  │ │
│                                        └──────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────────────┘
```

The adapter layer is powered by [`aws-lambda-go-api-proxy`](https://github.com/awslabs/aws-lambda-go-api-proxy). Your handlers never interact with Lambda event JSON directly.

---

## OpenTelemetry Integration

Stratus has first-class OTel support built in. When you enable it, two things happen automatically:

1. Every **HTTP request** is wrapped in an `otelhttp` span — so each route call appears as a trace with method, path, status code, and duration.
2. The **Lambda invocation itself** is wrapped via `otellambda` — so cold starts, warm invocations, and billed duration are all visible in your trace viewer.

```
Lambda Invocation (otellambda span)
  └── HTTP Request (otelhttp span)
        └── handler.GetItem  (custom span, added by your handler)
              ├── Event: get-item.start      { item.id: "42" }
              ├── Event: get-item.found      { item.id: "42" }
              └── Event: get-item.responding
```

```go
app := stratus.NewStratus(
    stratus.WithOtelEnabled(true),       // wrap every HTTP request
    stratus.WithOtelTracerEnabled(true), // wrap the Lambda invocation
    stratus.UseOtelFlusher(true),        // flush spans before Lambda freezes
)
```

---

## Why Serverless for REST APIs?

### The economics

Traditional REST APIs run on servers or containers you provision in advance. You pay for that compute **24 hours a day, 7 days a week** — even at 3 AM when traffic is zero. You allocate extra capacity so you can handle peak load, which means you are permanently paying for headroom you only use occasionally.

Lambda charges you **only for the milliseconds your code actually runs**. No traffic, no cost. A service handling 1 million requests per month on Lambda costs roughly the same as a few dollars in compute time — the equivalent EC2 or ECS capacity would cost tens to hundreds of dollars monthly.

> Imagine paying your electricity bill only for the exact seconds your lights were on — not for the full month because you *might* turn them on.

### Key benefits at a glance

- **Pay-per-invocation billing** — idle time costs $0. Your AWS bill scales with actual usage, not with capacity you pre-allocate and mostly don't use.
- **No AMI management** — you never patch a machine image, rotate an AMI, or worry about an unpatched kernel CVE reaching your runtime. AWS owns the host.
- **No AMI rehydration delays** — there is no instance warm-up cycle. Lambda cold starts measure in milliseconds; there is no 60-90 second AMI boot wait.
- **Smaller attack surface** — no persistent host, no SSH, no open ports between deployments. Each invocation runs in an isolated micro-VM (Firecracker). The blast radius of a compromise is a single function execution, not a long-running server.
- **Zero infrastructure maintenance** — no monthly patching cycles, no OS upgrades, no container CVE triage. Teams reclaim that engineering time for product work.
- **Automatic scaling** — Lambda scales from 0 to thousands of concurrent executions in seconds with no scaling policies to write or tune.
- **Built-in high availability** — Lambda runs across multiple availability zones by default. You do not configure this.
- **Reduced operational overhead** — no Terraform for ASGs, no PodDisruptionBudgets, no container health checks to maintain. The operational surface shrinks dramatically.
- **Security by default** — Stratus runs with IAM execution roles (least privilege), no open inbound ports, and no persistent process to exploit between invocations.

---

## Features

### Routing

```go
app.Route(http.MethodGet,    "/items",        handlers.ListItems)
app.Route(http.MethodPost,   "/items",        handlers.CreateItem)
app.Route(http.MethodGet,    "/items/{id}",   handlers.GetItem)
app.Route(http.MethodPut,    "/items/{id}",   handlers.ReplaceItem)
app.Route(http.MethodPatch,  "/items/{id}",   handlers.UpdateItem)
app.Route(http.MethodDelete, "/items/{id}",   handlers.DeleteItem)
```

Path parameters are extracted with Go 1.22+ `r.PathValue("id")`. Method enforcement is handled by the router — wrong method returns `405 Method Not Allowed` automatically.

### Middleware

```go
// Middleware is applied outermost-first.
app.Use(loggingMiddleware)
app.Use(authMiddleware)
app.Use(rateLimitMiddleware)
```

Any `func(http.Handler) http.Handler` is a valid middleware. The chain composes cleanly with the OTel HTTP wrapper when OTel is enabled.

### OpenTelemetry

```go
// In your handler:
ctx, span := otel.Tracer("my-service").Start(r.Context(), "handler.GetItem")
defer span.End()

span.SetAttributes(attribute.String("item.id", id))
span.AddEvent("item.fetched", trace.WithAttributes(attribute.Bool("cache.hit", true)))
```

The global `TracerProvider` and `MeterProvider` are configured by `example/internal/otel.go` using OTLP/HTTP export. Swap the exporter endpoint to point at any OTel-compatible backend (Jaeger, Grafana Tempo, Honeycomb, Datadog, AWS X-Ray via ADOT).

---

## Try It Locally

The `example/` directory contains a complete working API you can run on your machine in minutes. It includes:

- A SAM `template.yaml` with an ALB event source
- A realistic `alb_event.json` you can invoke against
- Handlers for all five HTTP verbs with full OTel instrumentation
- A `docker-compose.yml` that starts the OTel Collector and Desktop Viewer so you can visualise traces in your browser

### Prerequisites

| Tool | Purpose |
|------|---------|
| [Docker Desktop](https://www.docker.com/products/docker-desktop/) | Required by `sam local invoke --use-container` |
| [AWS SAM CLI](https://docs.aws.amazon.com/serverless-application-model/latest/developerguide/install-sam-cli.html) | Builds and invokes the Lambda locally |
| [Task](https://taskfile.dev) | Task runner (optional but recommended) |

The `local-api:invoke` task checks for Docker and SAM CLI and installs SAM via Homebrew if it is missing. Docker must be running before you invoke.

### Step 1 — Start the OTel stack

```bash
task local-api:otel-up
```

This starts two containers:

| Container | Port | Purpose |
|-----------|------|---------|
| `stratus-otel-collector` | 4318 (HTTP), 4317 (gRPC) | Receives OTLP data from the Lambda |
| `stratus-otel-desktop-viewer` | 8000 (UI), 7777 (ingest) | Displays traces in the browser |

Open **http://localhost:8000** in your browser — the Desktop Viewer will be waiting for traces.

### Step 2 — Invoke the Lambda

```bash
task local-api:invoke
```

This task:

1. Checks that Docker is installed and running — exits with a helpful message if not.
2. Checks that SAM CLI is installed — installs it via `brew install aws-sam-cli` if not.
3. Runs `sam build --use-container` inside `example/` to compile the Go binary in the correct Lambda environment.
4. Runs `sam local invoke StratusExampleFunction --event alb_event.json` with the OTel endpoint set to `host.docker.internal:4318` so traces reach your local collector.

The default `alb_event.json` fires a `GET /items/42` request. Edit it to test other verbs and paths.

### Step 3 — View the trace

Refresh **http://localhost:8000** in your browser. You should see a trace for the invocation with spans for:

```
Lambda Invocation
  └── HTTP GET /items/42  (otelhttp)
        └── handler.GetItem
              ├── get-item.start   { item.id: "42" }
              └── get-item.found   { item.id: "42" }
```

### Step 4 — Stop the OTel stack

```bash
task local-api:otel-down
```

---

## Project Structure

```
stratus/
├── internal/               # Stratus framework core
│   ├── helpers.go          # NewStratus, Start, buildHandler, middleware chain
│   ├── routers.go          # Route() and Use() registration
│   ├── types.go            # Type aliases and option types
│   ├── interfaces.go       # router and handler interfaces
│   └── otel.go             # Uptrace/OTel tracer provider wiring
│
├── example/                # Working example — ALB-backed CRUD API
│   ├── cmd/api/
│   │   └── main.go         # Lambda entry point, route registration
│   ├── handlers/
│   │   └── items.go        # GET/POST/PUT/PATCH/DELETE handlers with OTel spans
│   ├── internal/
│   │   └── otel.go         # TracerProvider + MeterProvider setup (OTLP/HTTP)
│   ├── template.yaml       # SAM template — Lambda + ALB event source
│   ├── alb_event.json      # Sample ALB invocation event for local testing
│   ├── otel-collector-config.yaml
│   └── docker-compose.yml  # OTel Collector + Desktop Viewer
│
├── Taskfile.yml            # Task runner — fmt, check, local-api:invoke, …
└── README.md
```

---

## Roadmap

- [ ] Built-in structured logging middleware with trace-ID correlation
- [ ] API Gateway v1 / v2 event support alongside ALB
- [ ] Request validation middleware
- [ ] Rate limiting middleware
- [ ] JWT / OIDC authentication middleware
- [ ] `stratus gen` scaffold command for new Lambda handlers

---

## License

[MIT](LICENSE)
