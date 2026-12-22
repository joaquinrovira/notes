package internal

import (
	"context"
	"log/slog"
	"sync"

	"github.com/joaquinrovira/notes/internal/config"
)

type Context struct {
	Context   context.Context
	Logger    *slog.Logger
	Config    config.Config
	WaitGroup *sync.WaitGroup
}
