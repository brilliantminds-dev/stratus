// Package handlers contains the HTTP handlers for the Stratus example API.
//
// Every handler opens a child span and adds structured span events so you can
// see the full request lifecycle in your OTel viewer.  Spans are closed via
// defer, ensuring the trace is complete before the Lambda runtime recycles the
// execution environment.
package handlers

import (
	"encoding/json"
	"net/http"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "github.com/brilliantminds-dev/stratus/example/handlers"

// respond serialises v to JSON and writes it with status.
// On marshal failure it falls back to a 500 so the Lambda always returns a
// valid ALB response.
func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	b, err := json.Marshal(v)
	if err != nil {
		http.Error(w, `{"error":"internal server error"}`, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(status)
	_, _ = w.Write(b)
}

// spanErr marks the span as error and records the message.
func spanErr(span trace.Span, msg string) {
	span.SetStatus(codes.Error, msg)
	span.AddEvent("error", trace.WithAttributes(attribute.String("message", msg)))
}

// ----- GET /items ---------------------------------------------------------

// ListItems handles GET /items and returns a static list of items.
func ListItems(w http.ResponseWriter, r *http.Request) {
	ctx, span := otel.Tracer(tracerName).Start(r.Context(), "handler.ListItems")
	defer span.End()

	span.SetAttributes(
		attribute.String("http.method", r.Method),
		attribute.String("http.path", r.URL.Path),
	)
	span.AddEvent("list-items.start")

	_ = ctx // in a real service: pass ctx to DB / downstream calls

	items := []map[string]any{
		{"id": "1", "name": "Widget Alpha", "status": "active"},
		{"id": "2", "name": "Widget Beta", "status": "inactive"},
	}

	span.AddEvent("list-items.fetched",
		trace.WithAttributes(attribute.Int("result.count", len(items))),
	)
	span.AddEvent("list-items.responding")
	respond(w, http.StatusOK, map[string]any{"items": items})
}

// ----- GET /items/{id} ----------------------------------------------------

// GetItem handles GET /items/{id} and returns a single item by ID.
func GetItem(w http.ResponseWriter, r *http.Request) {
	ctx, span := otel.Tracer(tracerName).Start(r.Context(), "handler.GetItem")
	defer span.End()

	id := r.PathValue("id")
	span.SetAttributes(
		attribute.String("http.method", r.Method),
		attribute.String("http.path", r.URL.Path),
		attribute.String("item.id", id),
	)
	span.AddEvent("get-item.start", trace.WithAttributes(attribute.String("item.id", id)))

	_ = ctx

	if id == "" {
		spanErr(span, "missing path param: id")
		respond(w, http.StatusBadRequest, map[string]any{"error": "id is required"})
		return
	}

	span.AddEvent("get-item.found", trace.WithAttributes(attribute.String("item.id", id)))
	respond(w, http.StatusOK, map[string]any{
		"id":     id,
		"name":   "Widget " + id,
		"status": "active",
	})
}

// ----- POST /items --------------------------------------------------------

// CreateItem handles POST /items and simulates creating a new item.
func CreateItem(w http.ResponseWriter, r *http.Request) {
	ctx, span := otel.Tracer(tracerName).Start(r.Context(), "handler.CreateItem")
	defer span.End()

	span.SetAttributes(
		attribute.String("http.method", r.Method),
		attribute.String("http.path", r.URL.Path),
	)
	span.AddEvent("create-item.start")

	_ = ctx

	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		spanErr(span, "invalid request body: "+err.Error())
		respond(w, http.StatusBadRequest, map[string]any{"error": "invalid JSON body"})
		return
	}

	span.AddEvent("create-item.body-parsed",
		trace.WithAttributes(attribute.Int("body.field_count", len(body))),
	)

	body["id"] = "new-99"
	span.AddEvent("create-item.created", trace.WithAttributes(attribute.String("item.id", "new-99")))
	respond(w, http.StatusCreated, body)
}

// ----- PUT /items/{id} ----------------------------------------------------

// ReplaceItem handles PUT /items/{id} and simulates a full replacement.
func ReplaceItem(w http.ResponseWriter, r *http.Request) {
	ctx, span := otel.Tracer(tracerName).Start(r.Context(), "handler.ReplaceItem")
	defer span.End()

	id := r.PathValue("id")
	span.SetAttributes(
		attribute.String("http.method", r.Method),
		attribute.String("http.path", r.URL.Path),
		attribute.String("item.id", id),
	)
	span.AddEvent("replace-item.start", trace.WithAttributes(attribute.String("item.id", id)))

	_ = ctx

	var body map[string]any
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		spanErr(span, "invalid request body: "+err.Error())
		respond(w, http.StatusBadRequest, map[string]any{"error": "invalid JSON body"})
		return
	}

	body["id"] = id
	span.AddEvent("replace-item.replaced", trace.WithAttributes(attribute.String("item.id", id)))
	respond(w, http.StatusOK, body)
}

// ----- PATCH /items/{id} --------------------------------------------------

// UpdateItem handles PATCH /items/{id} and simulates a partial update.
func UpdateItem(w http.ResponseWriter, r *http.Request) {
	ctx, span := otel.Tracer(tracerName).Start(r.Context(), "handler.UpdateItem")
	defer span.End()

	id := r.PathValue("id")
	span.SetAttributes(
		attribute.String("http.method", r.Method),
		attribute.String("http.path", r.URL.Path),
		attribute.String("item.id", id),
	)
	span.AddEvent("update-item.start", trace.WithAttributes(attribute.String("item.id", id)))

	_ = ctx

	var patch map[string]any
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		spanErr(span, "invalid request body: "+err.Error())
		respond(w, http.StatusBadRequest, map[string]any{"error": "invalid JSON body"})
		return
	}

	patch["id"] = id
	span.AddEvent("update-item.patched",
		trace.WithAttributes(
			attribute.String("item.id", id),
			attribute.Int("patch.field_count", len(patch)),
		),
	)
	respond(w, http.StatusOK, patch)
}

// ----- DELETE /items/{id} -------------------------------------------------

// DeleteItem handles DELETE /items/{id} and simulates deletion.
func DeleteItem(w http.ResponseWriter, r *http.Request) {
	ctx, span := otel.Tracer(tracerName).Start(r.Context(), "handler.DeleteItem")
	defer span.End()

	id := r.PathValue("id")
	span.SetAttributes(
		attribute.String("http.method", r.Method),
		attribute.String("http.path", r.URL.Path),
		attribute.String("item.id", id),
	)
	span.AddEvent("delete-item.start", trace.WithAttributes(attribute.String("item.id", id)))

	_ = ctx

	span.AddEvent("delete-item.deleted", trace.WithAttributes(attribute.String("item.id", id)))
	respond(w, http.StatusNoContent, nil)
}
