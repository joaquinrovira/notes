package inertiautil

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/petaki/inertia-go"
)

type Renderer interface {
	Render(ctx context.Context, v any) (string, error)
}

func SSR(v *inertia.Inertia, r Renderer) {
	v.EnableSsrWithDefault(&http.Client{
		Timeout:   10 * time.Second,
		Transport: intercept(r),
	})
}

var _ http.RoundTripper = interceptor(nil)

type interceptor func(req *http.Request) (*http.Response, error)

func (fn interceptor) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func intercept(r Renderer) interceptor {
	return func(req *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, fmt.Errorf("ssrbridge: read request body: %w", err)
		}
		_ = req.Body.Close()

		var input any
		if err := json.Unmarshal(body, &input); err != nil {
			return response(req, http.StatusBadRequest, map[string]string{
				"error": "invalid payload",
			}), nil
		}

		output, err := r.Render(req.Context(), input)
		if err != nil {
			// Return 502 so the caller's SSR fallback path triggers cleanly.
			return response(req, http.StatusBadGateway, map[string]string{
				"error": err.Error(),
			}), nil
		}

		return response(req, http.StatusOK, json.RawMessage(output)), nil
	}
}

func response(req *http.Request, status int, payload any) *http.Response {
	raw, err := json.Marshal(payload)
	if err != nil {
		raw = []byte(`{"error":"marshal failed"}`)
		status = http.StatusInternalServerError
	}

	return &http.Response{
		StatusCode:    status,
		Status:        fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Proto:         req.Proto,
		ProtoMajor:    req.ProtoMajor,
		ProtoMinor:    req.ProtoMinor,
		Header:        http.Header{"Content-Type": []string{"application/json; charset=utf-8"}},
		Body:          io.NopCloser(bytes.NewReader(raw)),
		ContentLength: int64(len(raw)),
		Request:       req,
	}
}
