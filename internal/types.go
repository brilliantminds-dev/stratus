package internal

import (
	"net/http"
)

type MiddleLayers []MiddleWare
type OtelIntegrationEnabled bool
type OtelTracerEnabled bool
type OtelFlusher bool
type MiddleWare func(http.Handler) http.Handler
type StratusOptions func(option *Stratus)

type StartStratus func(handler interface{})
