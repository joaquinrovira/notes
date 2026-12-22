package qngg

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"sync"

	"github.com/ironpark/qngg"
	"github.com/joaquinrovira/notes/internal/ui/render/polyfills"
)

type Renderer struct {
	log      *slog.Logger
	mu       sync.Mutex
	rt       *qngg.Runtime
	snapshot *qngg.Snapshot
}

func New(log *slog.Logger, bundle []byte) (*Renderer, error) {
	if len(bundle) == 0 {
		return nil, fmt.Errorf("empty bundle")
	}

	rt, err := qngg.New(
		qngg.WithMemoryLimit(math.MaxInt),
	)
	if err != nil {
		return nil, fmt.Errorf("runtime: %w", err)
	}

	cleanup := func() {
		_ = rt.Close()
	}

	v, err := rt.Eval(
		context.Background(),
		polyfills.Polyfills,
		qngg.WithFilename("polyfills.js"),
	)
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("polyfills: %w", err)
	}
	v.Free()

	v, err = rt.Eval(
		context.Background(),
		string(bundle),
		qngg.WithFilename("ssr.js"),
	)
	if err != nil {
		cleanup()
		return nil, fmt.Errorf("bundle: %w", err)
	}
	v.Free()

	snapshot, err := rt.Snapshot()
	if err != nil {
		rt.Close()
		return nil, fmt.Errorf("snapshot: %w", err)
	}

	return &Renderer{
		log:      log,
		rt:       rt,
		snapshot: snapshot,
	}, nil
}

func (r *Renderer) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.rt != nil {
		err := r.rt.Close()
		r.rt = nil
		return err
	}

	return nil
}

func (r *Renderer) Render(ctx context.Context, v any) (html string, err error) {
	data, ok := v.(map[string]any)
	if ok {
		page := data["component"]
		url := data["url"]
		r.log.Debug("rendering", "Page", page, "Url", url)
	}

	payload, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("marshal payload: %w", err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return "", err
	}

	if r.rt == nil {
		return "", fmt.Errorf("renderer runtime is closed")
	}

	defer func() {
		if restoreErr := r.rt.Restore(r.snapshot); restoreErr != nil {
			html = ""
			err = errors.Join(
				err,
				fmt.Errorf("restore snapshot: %w", restoreErr),
			)
		}
	}()

	if err := r.rt.Set("__inertiaPageJSON", string(payload)); err != nil {
		return "", fmt.Errorf("set __inertiaPageJSON: %w", err)
	}

	html, err = r.rt.EvalAs[string](
		ctx,
		`globalThis.__inertiaRender(globalThis.__inertiaPageJSON)`,
		qngg.WithFilename("render.js"),
	)
	if err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("eval __inertiaRender: %w", ctx.Err())
		}
		r.log.Warn("failed render", "Error", err)
		return "", fmt.Errorf("eval __inertiaRender: %w", err)
	}

	return html, nil
}

func (r *Renderer) recover() error {
	if r.rt != nil {
		if err := r.rt.Restore(r.snapshot); err == nil {
			return nil
		} else {
			_ = r.rt.Close()
			r.rt = nil
		}
	}

	rt, err := r.snapshot.New()
	if err != nil {
		return fmt.Errorf("recreate runtime: %w", err)
	}

	r.rt = rt
	return nil
}
