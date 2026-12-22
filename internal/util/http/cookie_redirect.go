package httputil

import (
	"encoding/base64"
	"net/http"

	"github.com/joaquinrovira/notes/internal/util/http/cookie"
)

func NewCookieRedirect(name string, fallback http.Handler) (set Middleware, redirect http.Handler) {
	name = cookie.ToValidCookieName(name)
	set = Middleware(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.SetCookie(w, &http.Cookie{
				Name:     name,
				Value:    base64.RawStdEncoding.EncodeToString([]byte(r.RequestURI)),
				Path:     "/",
				MaxAge:   60 * 60,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			})
			next.ServeHTTP(w, r)
		})
	})

	clear := &http.Cookie{
		Name:     name,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	redirect = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler := fallback
		defer func() { handler.ServeHTTP(w, r) }()

		c, err := r.Cookie(name)
		if err != nil {
			return
		}
		if c == nil {
			return
		}

		http.SetCookie(w, clear)
		loc, err := base64.RawStdEncoding.DecodeString(c.Value)
		if err != nil {
			return
		}
		handler = http.RedirectHandler(string(loc), http.StatusSeeOther)
	})
	return set, redirect
}
