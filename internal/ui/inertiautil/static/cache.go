package static

import (
	"bytes"
	"net/http"
	"sync"
)

func StaticPage(cacheControl string) func(http.Handler) http.Handler {
	var (
		mu      sync.RWMutex
		htmlBuf bytes.Buffer
		jsonBuf bytes.Buffer
		htmlHdr http.Header
		jsonHdr http.Header
	)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			isInertia := r.Header.Get("X-Inertia") == "true"

			mu.RLock()
			var payload []byte
			var headers http.Header
			if isInertia && jsonBuf.Len() > 0 {
				payload = bytes.Clone(jsonBuf.Bytes())
				headers = jsonHdr.Clone()
			} else if !isInertia && htmlBuf.Len() > 0 {
				payload = bytes.Clone(htmlBuf.Bytes())
				headers = htmlHdr.Clone()
			}
			mu.RUnlock()

			if payload != nil {
				write(w, http.StatusOK, headers, payload, cacheControl, isInertia)
				return
			}

			rec := &recorder{header: make(http.Header), status: http.StatusOK}
			next.ServeHTTP(rec, r)

			payload = bytes.Clone(rec.buf.Bytes())
			headers = rec.header.Clone()

			cc := ""
			if rec.status == http.StatusOK {
				cc = cacheControl
				mu.Lock()
				if isInertia {
					if jsonBuf.Len() == 0 {
						jsonBuf.Write(payload)
						jsonHdr = headers.Clone()
					}
				} else {
					if htmlBuf.Len() == 0 {
						htmlBuf.Write(payload)
						htmlHdr = headers.Clone()
					}
				}
				mu.Unlock()
			}

			write(w, rec.status, headers, payload, cc, isInertia)
		})
	}
}

func write(w http.ResponseWriter, status int, hdr http.Header, body []byte, cacheControl string, isInertia bool) {
	dst := w.Header()
	for k, vals := range hdr {
		dst[k] = append([]string(nil), vals...)
	}
	dst.Set("Vary", "X-Inertia")
	if isInertia {
		dst.Set("X-Inertia", "true")
		if dst.Get("Content-Type") == "" {
			dst.Set("Content-Type", "application/json")
		}
	}
	if cacheControl != "" {
		dst.Set("Cache-Control", cacheControl)
	}
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

type recorder struct {
	header http.Header
	buf    bytes.Buffer
	status int
}

func (r *recorder) Header() http.Header         { return r.header }
func (r *recorder) WriteHeader(code int)        { r.status = code }
func (r *recorder) Write(p []byte) (int, error) { return r.buf.Write(p) }
