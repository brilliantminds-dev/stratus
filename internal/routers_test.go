package internal

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStratus_Route_HappyPath(t *testing.T) {
	r := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	t.Run("Test Stratus Route", func(t *testing.T) {
		stratus := NewStratus()
		stratus.Route("GET", "/test", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(200)
		})
		stratus.httpHandler().ServeHTTP(w, r)
		if w.Code != 200 {
			t.Errorf("Expected status code 200, got %d", w.Code)
		}
	})

}

func TestStratus_Route_MethodNotAllowed(t *testing.T) {
	r := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()
	t.Run("Test Stratus Route", func(t *testing.T) {
		stratus := NewStratus()
		stratus.Route("POST", "/test", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(200)
		})
		stratus.httpHandler().ServeHTTP(w, r)
		if w.Code != 405 {
			t.Errorf("Expected status code 405, got %d", w.Code)
		}
	})

}
