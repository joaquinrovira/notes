package logutil

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

type SlogFormatter struct {
	Logger *slog.Logger
}

func NewSlogFormatter(logger *slog.Logger) middleware.LogFormatter {
	if logger == nil {
		logger = slog.Default()
	}
	return &SlogFormatter{Logger: logger}
}

func (f *SlogFormatter) NewLogEntry(r *http.Request) middleware.LogEntry {
	attrs := []any{
		slog.String("method", r.Method),
		slog.String("path", r.RequestURI),
		slog.String("proto", r.Proto),
	}

	if reqID := middleware.GetReqID(r.Context()); reqID != "" {
		attrs = append(attrs, slog.String("request_id", reqID))
	}
	if ua := r.UserAgent(); ua != "" {
		attrs = append(attrs, slog.String("user_agent", ua))
	}

	return &slogEntry{
		logger: f.Logger.With(attrs...),
		req:    r,
	}
}

type slogEntry struct {
	logger *slog.Logger
	req    *http.Request
}

func (e *slogEntry) Write(status, bytes int, header http.Header, elapsed time.Duration, extra any) {
	level := slog.LevelInfo
	switch {
	case status >= http.StatusInternalServerError:
		level = slog.LevelError
	case status >= http.StatusBadRequest:
		level = slog.LevelWarn
	}

	attrs := []any{
		slog.Int("status", status),
		slog.Int("bytes", bytes),
		slog.Duration("duration", elapsed),
	}
	if extra != nil {
		attrs = append(attrs, slog.Any("extra", extra))
	}

	e.logger.Log(e.req.Context(), level, "request", attrs...)
}

func (e *slogEntry) Panic(v any, stack []byte) {
	e.logger.ErrorContext(
		e.req.Context(),
		"panic",
		slog.Any("panic", v),
		slog.String("stack", fmt.Sprintf("%s", stack)),
	)
}
