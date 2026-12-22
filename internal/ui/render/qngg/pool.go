package qngg

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/joaquinrovira/notes/internal/util/sizedpool"
)

type Pool struct {
	errors func(err error)
	pool   *sizedpool.Pool[*Renderer]
}

func NewPool(log *slog.Logger, sz uint64, bundle []byte) (Pool, error) {
	qjs := func() (*Renderer, error) {
		qjs, err := New(log, bundle)
		if err != nil {
			return nil, fmt.Errorf("initializing QNGG: %w", err)
		}
		return qjs, nil
	}

	// Ensure renderer loads correctly
	v, err := qjs()
	if err != nil {
		return Pool{}, err
	}
	v.Close()

	pool := Pool{
		errors: func(err error) { panic(err) },
		pool: sizedpool.New(sz, func() *Renderer {
			v, err := qjs()
			if err != nil {
				panic(err)
			}
			return v
		}),
	}

	return pool, nil
}

func (p Pool) Render(ctx context.Context, v any) (string, error) {
	lease := p.pool.Get()
	defer lease.Release()
	return lease.Value.Render(ctx, v)
}
