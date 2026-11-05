package internal

import "net/http"

// Router defines the minimal routing behavior needed by Stratus.
// Any router used by Stratus must be able to register handlers
// using HandleFunc.
type Router interface {
	HandleFunc(string, func(http.ResponseWriter, *http.Request))
}

// Handler defines the standard HTTP handler behavior.
// This matches http.Handler and allows middleware and adapters
// to work with any compatible handler implementation.
type Handler interface {
	ServeHTTP(http.ResponseWriter, *http.Request)
}
