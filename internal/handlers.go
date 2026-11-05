package internal

import (
	"net/http"
)

// Get registers a handler for a GET-style route.
// Note: http.ServeMux itself does not enforce HTTP methods here;
// this simply registers the path and handler.
func (s *Stratus) Get(path string, handler func(http.ResponseWriter, *http.Request)) {
	s.HandleFunc(path, handler)
}

// Post registers a handler for a POST-style route.
// Like Get, this currently registers only the path.
// Method filtering would need to happen inside middleware or handlers.
func (s *Stratus) Post(path string, handler func(http.ResponseWriter, *http.Request)) {
	s.HandleFunc(path, handler)
}

// Put registers a handler for a PUT-style route.
func (s *Stratus) Put(path string, handler func(http.ResponseWriter, *http.Request)) {
	s.HandleFunc(path, handler)
}

// Delete registers a handler for a DELETE-style route.
func (s *Stratus) Delete(path string, handler func(http.ResponseWriter, *http.Request)) {
	s.HandleFunc(path, handler)
}

// Patch registers a handler for a PATCH-style route.
func (s *Stratus) Patch(path string, handler func(http.ResponseWriter, *http.Request)) {
	s.HandleFunc(path, handler)
}

// Use adds middleware to the Stratus middleware stack.
// Middleware is stored in the order it is registered.
func (s *Stratus) Use(m MiddleWare) {
	s.MiddleLayers = append(s.MiddleLayers, m)
}
