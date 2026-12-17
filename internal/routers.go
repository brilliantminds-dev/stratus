package internal

import (
	"fmt"
	"net/http"
	"strings"
)

// Route: Handle itself enforces the Http metho with pattern like guardails implmenting http.Handle()
// this simply registers the method, path and handler; will return 405 Method Not allowed if not match
func (s *Stratus) Route(method, path string, handler http.HandlerFunc) {
	s.router.Handle(fmt.Sprintf("%s %s", strings.ToUpper(method), path), handler)
}

// Use adds middleware to the Stratus middleware stack.
// Middleware is stored in the order it is registered.
func (s *Stratus) Use(m MiddleWare) {
		s.MiddleLayers = append(s.MiddleLayers, m)

}
