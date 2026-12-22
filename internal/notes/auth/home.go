package auth

import (
	"net/http"
	"path/filepath"

	"github.com/joaquinrovira/notes/internal/notes/auth/token"
	httputil "github.com/joaquinrovira/notes/internal/util/http"
)

func SendHome(cypher *token.Cypher, notesEndpoint string) httputil.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			next := next
			defer func() { next.ServeHTTP(w, r) }()

			payload, ok := token.Extract(cypher, r)
			if !ok {
				return
			}

			t, ok := payload.(*token.TokenV1)
			if !ok {
				return
			}
			next = http.RedirectHandler(filepath.Join("/", notesEndpoint, t.Home), http.StatusSeeOther)
		})
	}
}
