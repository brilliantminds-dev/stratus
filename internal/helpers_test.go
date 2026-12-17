package internal

import (
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewStratus(t *testing.T) {
	newStratus := NewStratus()
	assert.True(t, newStratus != nil)
}

func TestNewStratusWithOptions(t *testing.T) {
	newStratusWithOptions := NewStratus(
		WithOtelTracerEnabled(true),
		WithOtelEnabled(true),
		UseOtelFlusher(true),
	)

	assert.True(t, newStratusWithOptions.OtelTracerEnabled == true)
	assert.True(t, newStratusWithOptions.OtelIntegrationEnabled == true)
	assert.True(t, newStratusWithOptions.OtelFlusher == true)
}

func TestNewStratusWithMiddleWare(t *testing.T) {

	r := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	stratusWithMiddleware := NewStratus()
	stratusWithMiddleware.Use(dummyLogMiddleWare)
	stratusWithMiddleware.Use(dummyTAuthMiddleWare)
	stratusWithMiddleware.Route("GET", "/test", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})

	stratusWithMiddleware.httpHandler().ServeHTTP(w, r)

	assert.True(t, len(stratusWithMiddleware.MiddleLayers) != 0)
	assert.True(t, w.Code == 401)
}

func dummyLogMiddleWare(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println("Dummy Middleware")
		next.ServeHTTP(w, r)
	})
}

func dummyTAuthMiddleWare(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer 12345" {
			log.Println("Rejected Request")
			w.WriteHeader(401)
			return
		}
		next.ServeHTTP(w, r)
	})
}
