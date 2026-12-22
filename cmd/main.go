package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/petaki/inertia-go"

	"github.com/joaquinrovira/notes/internal"
	"github.com/joaquinrovira/notes/internal/config"
	"github.com/joaquinrovira/notes/internal/notes/auth/token"
	"github.com/joaquinrovira/notes/internal/store"
	"github.com/joaquinrovira/notes/internal/ui/inertiautil"
	httputil "github.com/joaquinrovira/notes/internal/util/http"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprint(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func run() error {
	wg := &sync.WaitGroup{}
	defer wg.Wait()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx, _ = signal.NotifyContext(ctx, os.Interrupt, os.Kill)

	cfg, err := config.New()
	if err != nil {
		return fmt.Errorf("loading configuration: %w", err)
	}

	log := logger(cfg)
	if !cfg.Production {
		log.Warn("running in development mode")
	}

	appctx := internal.Context{
		Context:   ctx,
		Logger:    log,
		Config:    cfg,
		WaitGroup: wg,
	}

	fs, err := fs(appctx)
	if err != nil {
		return fmt.Errorf("store: %w", err)
	}

	cypher, err := cypher(appctx)
	if err != nil {
		return fmt.Errorf("token service: %v", err)
	}

	mux := http.NewServeMux()
	inertia, err := inertiamgr(appctx, mux)
	if err != nil {
		return fmt.Errorf("inertia: %w", err)
	}

	mw := []httputil.Middleware{
		middleware.ThrottleWithOpts(middleware.ThrottleOpts{
			Limit:          10,
			RetryAfterFn:   func(done bool) time.Duration { return 5 * time.Second },
			BacklogLimit:   100,
			BacklogTimeout: 5 * time.Second,
		}),
		middleware.RequestID,
		middleware.ClientIPFromHeader("CF-Connecting-IP"),
		middleware.Recoverer,
		inertia.Middleware,
	}

	static := store.Prefixed("static", fs)
	notes := store.Prefixed("data", fs)
	err = api(appctx, inertia, static, notes, cypher, mux, mw)
	if err != nil {
		return err
	}

	return listener(appctx, mux)()
}

func logger(cfg config.Config) *slog.Logger {
	raw := config.OrDefault(cfg, "LOG_LEVEL", slog.LevelDebug.String())
	leveler := new(slog.Level)
	err := leveler.UnmarshalText([]byte(raw))
	if err != nil {
		leveler = new(slog.LevelDebug)
	}
	opts := &slog.HandlerOptions{Level: leveler}

	switch strings.ToLower(config.OrDefault(cfg, "LOG_FORMAT", "text")) {
	default:
		fallthrough
	case "text":
		return slog.New(slog.NewTextHandler(os.Stderr, opts))
	case "json":
		return slog.New(slog.NewJSONHandler(os.Stderr, opts))
	}
}

func fs(ctx internal.Context) (store.Filesystem, error) {
	ctx.Logger = ctx.Logger.With("service", "storage")
	switch strings.ToLower(config.OrZero(ctx.Config, "STORE")) {
	default:
		fallthrough
	case "git", "":
		ctx.Logger.Info("sourcing content from git store")
		ctx.Logger = ctx.Logger.With("backend", "git")
		return store.FromGit(ctx)
	case "fs":
		ctx.Logger.Info("sourcing content from filesystem")
		return store.FromFS(ctx.Config)
	}
}

func cypher(ctx internal.Context) (*token.Cypher, error) {
	key, err := config.Require(ctx.Config, "ENCRYPTION_KEY")
	if err != nil {
		ctx.Logger.Error(err.Error())
		ctx.Logger.Warn("using default dev key - do not use in production")
		key = "12345678901234567890123456789012"
	}

	return token.NewCypher(key)
}

func inertiamgr(ctx internal.Context, mux *http.ServeMux) (*inertia.Inertia, error) {
	port := config.OrDefault(ctx.Config, "LISTEN_PORT", "8080")
	base := config.OrDefault(ctx.Config, "BASE_URL", "https://127.0.0.1:"+port)
	_, err := url.ParseRequestURI(base)
	if err != nil {
		return nil, fmt.Errorf("invalid base url: %w", err)
	}
	return inertiautil.Inertia(ctx.Logger, base, mux)
}

func listener(ctx internal.Context, mux *http.ServeMux) func() error {
	port := config.OrDefault(ctx.Config, "LISTEN_PORT", "8080")
	socket := config.OrDefault(
		ctx.Config,
		"SOCKET",
		fmt.Sprintf(
			"%s:%s",
			config.OrDefault(ctx.Config, "LISTEN_ADDRESS", "0.0.0.0"),
			port,
		),
	)

	return func() error {
		log := ctx.Logger.With(slog.String("service", "http"))
		var err error

		wg := &sync.WaitGroup{}
		srv := &http.Server{Addr: socket, Handler: mux}
		wg.Go(func() {
			<-ctx.Context.Done()
			ctx, cancel := context.WithDeadline(
				context.Background(),
				time.Now().Add(15*time.Second),
			)
			defer cancel()

			localerr := srv.Shutdown(ctx)
			if errors.Is(localerr, http.ErrServerClosed) {
				return
			}
			err = localerr
		})

		log.Info("listening on socket", slog.String("socket", socket))
		err = srv.ListenAndServe()
		wg.Wait()
		return err
	}
}
