package inertiautil

import (
	"bytes"
	"iter"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/joaquinrovira/notes/web"
	"github.com/petaki/inertia-go"
)

func Preview(inertia *inertia.Inertia) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, ok := match(r.URL.Path, maps.Keys(web.AllPages))
		if ok {
			switch page {
			default:
				Render[any](inertia, w, r, page, nil)
			}
			return
		}
		list(w, r)
	}
}

func list(w http.ResponseWriter, r *http.Request) {
	buf := bytes.Buffer{}
	buf.WriteString(`<!doctype html><html lang="en"><body style="font-size: 3rem;"><ul>`)
	for _, page := range slices.Sorted(maps.Keys(web.AllPages)) {
		buf.WriteString(`<li><a href="./`)
		buf.WriteString(string(page))
		buf.WriteString(`"><code>`)
		buf.WriteString(string(page))
		buf.WriteString(`</code></a></li>`)
	}
	buf.WriteString(`</ul></body></html>`)
	w.Write(buf.Bytes())
}

func match(v string, pages iter.Seq[web.Page]) (web.Page, bool) {
	p := strings.ToLower(v)
	segments := strings.Split(p, "/")
	for _, page := range slices.Sorted(pages) {
		target := strings.Split(strings.ToLower(string(page)), "/")
		if compare(segments, target) {
			return page, true
		}
	}
	return "", false
}

func compare(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range len(a) {
		if param(a[i]) {
			continue
		}
		if param(b[i]) {
			continue
		}
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func param(v string) bool {
	if len(v) < 2 {
		return false
	}

	r := []rune(v)
	switch {
	default:
		return false
	case r[0] == '{' && r[len(r)-1] == '}':
	case r[0] == '[' && r[len(r)-1] == ']':
	}
	return true
}
