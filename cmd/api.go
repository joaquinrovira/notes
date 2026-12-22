package main

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/joaquinrovira/notes/web"
	"github.com/petaki/inertia-go"

	"github.com/joaquinrovira/notes/internal"
	"github.com/joaquinrovira/notes/internal/config"
	"github.com/joaquinrovira/notes/internal/notes/admin/files"
	"github.com/joaquinrovira/notes/internal/notes/admin/link"
	"github.com/joaquinrovira/notes/internal/notes/auth"
	"github.com/joaquinrovira/notes/internal/notes/auth/admin"
	"github.com/joaquinrovira/notes/internal/notes/auth/token"
	"github.com/joaquinrovira/notes/internal/store"
	"github.com/joaquinrovira/notes/internal/ui"
	"github.com/joaquinrovira/notes/internal/ui/inertiautil"
	"github.com/joaquinrovira/notes/internal/util/fp"
	httputil "github.com/joaquinrovira/notes/internal/util/http"
	logutil "github.com/joaquinrovira/notes/internal/util/log"
)

func api(
	ctx internal.Context,
	inertia *inertia.Inertia,
	static store.Filesystem,
	notes store.Filesystem,
	cypher *token.Cypher,
	mux *http.ServeMux,
	mw []httputil.Middleware,
) error {
	pw, err := config.Require(ctx.Config, "ADMIN_PASSWORD")
	if err != nil {
		return err
	}

	gmux := httputil.NewGroupServeMux(mux)
	status := func(status int, msg string) http.Handler {
		return ui.Status(inertia)(status, "", msg)
	}
	handle := func(gmux httputil.GroupServeMux, pattern string, handler http.Handler, mw ...httputil.Middleware) {
		gmux.Handle(pattern, httputil.With(handler, mw...))
	}

	// # Magic Link login
	gmux.Handle("GET /auth/login/{$}", auth.Login(ctx.Logger, ctx.Config, cypher, status))

	// Static Content
	handle(gmux.Route("/s/"), "GET /", store.Handler(ctx.Logger, static), mw...)
	handle(gmux.Route("/~/"), "GET /", store.Handler(ctx.Logger, static), mw...) // Backwards compatibility
	handle(gmux, "GET /favicon.ico", http.RedirectHandler("/s/favicon.ico", http.StatusFound), mw...)

	// (Dev Only) Preview for all React pages
	if config.OrZero(ctx.Config, "DEVELOPMENT") != "" {
		handle(gmux.Route("/p/"), "GET /", inertiautil.Preview(inertia))
	}

	// # Notes
	notesmux := gmux.Route("/n/")
	func() {
		mux := notesmux
		mw := fp.Extend(mw, auth.Middleware(ctx.Logger, cypher, status))
		mux.Handle("GET /", httputil.With(store.Handler(ctx.Logger, notes), mw...))
	}()

	mw = fp.Extend(mw, middleware.RequestLogger(logutil.NewSlogFormatter(ctx.Logger)))

	// # Admin
	func() {
		gmux := gmux.Route("/d/")

		sendToDashboard := http.RedirectHandler(gmux.Prefix(), http.StatusSeeOther)
		sendToLogin := http.RedirectHandler(filepath.Join(gmux.Prefix(), "login"), http.StatusSeeOther)

		cookieRedirectTracker, cookieRedirect := httputil.NewCookieRedirect("redirect", sendToDashboard)
		handle(gmux, "/login/{$}", admin.Handler(ctx, inertia, pw, cookieRedirect), mw...) // Admin login page

		mw := mw
		mw = fp.Extend(mw, middleware.Throttle(4))                                        // Stricter throttling for admin APIs
		mw = fp.Extend(mw, admin.Middleware(ctx, pw, cookieRedirectTracker(sendToLogin))) // Admin authentication

		handle(gmux, "GET /{$}", inertiautil.StaticPage(inertiautil.PageRenderNil(inertia, web.PageAdminDashboard)), mw...) // Admin dashoard
		handle(gmux, "/links/{$}", link.Handler(ctx, inertia, cypher, "/auth/login", notesmux.Prefix()), mw...)             // Magic links
		handle(gmux, "/files/{$}", files.Handler(ctx, inertia, files.NewTreeCache(notes, "", time.Minute)), mw...)          // Notes filetree view
		handle(gmux, "/", sendToDashboard, mw...)                                                                           // On not found: redirect to dashboard
	}()

	func() {
		mw := fp.Extend(mw, auth.SendHome(cypher, notesmux.Prefix()))
		handle(gmux, "GET /{$}", inertiautil.PageRenderNil(inertia, web.PageHome), mw...) // Landing Page
		handle(gmux, "/", inertiautil.PageRenderNil(inertia, web.PageNotFound), mw...)    // Global Fallback
	}()

	return nil
}
