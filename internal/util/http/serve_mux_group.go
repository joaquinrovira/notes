package httputil

import (
	"net/http"
	"path"
	"strings"
)

type GroupServeMux struct {
	ServeMux *http.ServeMux
	pattern  string
}

func NewGroupServeMux(mux *http.ServeMux) GroupServeMux {
	return GroupServeMux{ServeMux: mux}
}

func (m GroupServeMux) Route(pattern string) GroupServeMux {
	m.pattern = joinPatternPath(m.Prefix(), pattern)
	return m
}

func (m GroupServeMux) Handle(pattern string, handler http.Handler) {
	rawPath := pattern
	prefix := ""
	if i := strings.LastIndex(pattern, " "); i != -1 {
		prefix = pattern[:i+1] // e.g. "GET "
		rawPath = pattern[i+1:]
	}
	fullPath := joinPatternPath(m.Prefix(), rawPath)
	m.ServeMux.Handle(prefix+fullPath, http.StripPrefix(m.Prefix(), handler))
}
func (m GroupServeMux) Prefix() string {
	return joinPatternPath("/", m.pattern)
}

func joinPatternPath(prefix, p string) string {
	hasTrailingSlash := strings.HasSuffix(p, "/")
	joined := path.Join("/", prefix, p)
	if hasTrailingSlash && !strings.HasSuffix(joined, "/") {
		joined += "/"
	}
	return joined
}
