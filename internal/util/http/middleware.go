package httputil

import (
	"net/http"
)

type Middleware = func(next http.Handler) http.Handler

// Applies a set of middlewares to an [http.Handler].
// They will execute in the same order they are provided.
func With(handler http.Handler, middlewares ...Middleware) http.Handler {
	end := len(middlewares) - 1
	for i := range middlewares {
		mw := middlewares[end-i]
		handler = mw(handler)
	}
	return handler
}
