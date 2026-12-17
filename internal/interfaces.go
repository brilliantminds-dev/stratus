package internal

import "net/http"

// Router defines the minimal routing behavior needed by Stratus.
// Any router used by Stratus must be able to register handlers
// using HandleFunc.
type router interface {
	Handle(string, http.Handler)
}

// Handler defines the standard HTTP handler behavior.
// This matches http.Handler and allows middleware and adapters
// to work with any compatible handler implementation.
type handler interface {
	ServeHTTP(http.ResponseWriter, *http.Request)
}
