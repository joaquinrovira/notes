package auth

import (
	"log/slog"
	"net/http"
	"path/filepath"
	"time"

	"github.com/joaquinrovira/notes/internal/config"
	"github.com/joaquinrovira/notes/internal/notes/auth/token"
)

func Login(log *slog.Logger, cfg config.Config, t *token.Cypher, status func(status int, msg string) http.Handler) http.Handler {
	Missing := status(http.StatusBadRequest, "Missing authorization request token.")
	Invalid := status(http.StatusBadRequest, "The received authorization token is not valid.")
	Expired := status(http.StatusGone, "Oops! This link has expired.")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract Token
		raw := r.URL.Query().Get("token")
		if raw == "" {
			Missing.ServeHTTP(w, r)
			return
		}

		// Decrypt Payload
		payload, err := t.Decrypt(raw)
		if err != nil {
			log.Debug("token verification failed", slog.String("err", err.Error()))
			Invalid.ServeHTTP(w, r)
			return
		}

		// Handle login (token version dependent)
		switch token := payload.(type) {
		case *token.TokenV1:
			serveHTTPTokenV1(log, cfg, t, status, token, Expired).ServeHTTP(w, r)
			return
		}
	})
}

func serveHTTPTokenV1(
	log *slog.Logger,
	cfg config.Config,
	t *token.Cypher,
	status func(status int, msg string) http.Handler,
	v *token.TokenV1,
	Expired http.Handler,
) http.Handler {
	if v.NotAfter != nil {
		if time.Now().After(*v.NotAfter) {
			return Expired
		}
	}

	next := *v
	next.Verified = true
	next.NotAfter = nil

	payload, err := t.Encrypt(&next)
	if err != nil {
		log.Error("failed to encrypt token", slog.String("err", err.Error()))
		return status(http.StatusInternalServerError, "")
	}

	cookie := &http.Cookie{
		Name:     token.AuthCookie,
		Value:    payload,
		Path:     "/",
		HttpOnly: true,
		Secure:   cfg.Production,
		SameSite: http.SameSiteStrictMode,
	}

	if v.Expiration != nil {
		cookie.Expires = *v.Expiration
	}

	// Set cookie and redirect to home URL
	location := filepath.Join("/", v.Home)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, cookie)
		http.Redirect(w, r, location, http.StatusSeeOther)
	})
}
