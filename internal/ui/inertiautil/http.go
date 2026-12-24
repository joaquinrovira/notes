package inertiautil

import (
	"log/slog"
	"net/http"

	"github.com/petaki/inertia-go"

	"github.com/joaquinrovira/notes/internal/ui/inertiautil/static"
	render "github.com/joaquinrovira/notes/internal/ui/render/wazero"
	"github.com/joaquinrovira/notes/web"
)

const css = "/bundle.css"
const js = "/bundle.js"

const html = `
<!doctype html>
<html lang="en">
<head>
	<meta charset="utf-8" />
	<meta name="viewport" content="width=device-width, initial-scale=1" />
	<link rel="preconnect" href="https://fonts.googleapis.com" />
	<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin />
	<link
		href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=Newsreader:ital,opsz,wght@0,6..72,500;0,6..72,700;1,6..72,400&display=swap"
		rel="stylesheet"
	/>
	<link rel="stylesheet" href="` + css + `" />
	{{- if .ssr }}
		{{- range .ssr.Head }}{{ raw . }}{{ end }}
	{{- end }}
	<script>
		(() => {
			const saved = localStorage.getItem("theme");
			const prefersDark = window.matchMedia("(prefers-color-scheme: dark)").matches;
			const isDark = saved ? saved === "dark" : prefersDark;
			document.documentElement.classList.toggle("dark", isDark);
		})();
	</script>
</head>
<body>
  {{- if .ssr }}
    {{ raw .ssr.Body }}
  {{- else }}
    <div id="app" data-page="{{ marshal .page }}"></div>
  {{- end }}
  <script type="module" src="` + js + `"></script>
</body>
</html>
`

var PoolSize uint64 = 10

func Inertia(log *slog.Logger, baseUrl string, mux *http.ServeMux) (*inertia.Inertia, error) {
	pool, err := render.New(log, web.SSRBundle)
	if err != nil {
		return nil, err
	}
	// pool, err := render.NewPool(log, PoolSize, web.SSRBundle)
	// if err != nil {
	// 	return nil, err
	// }

	const index = "index.html"
	appVersion := Hash(web.AppBundle)
	appETag := `"` + appVersion + `"`
	cssVersion := Hash(web.CSSBundle)
	cssETag := `"` + cssVersion + `"`

	// Combine asset hashes so Inertia invalidates client state if CSS changes too.
	version := Hash([]byte(appVersion + ":" + cssVersion))

	inertia := inertia.New(baseUrl, index, version, FS(html))
	SSR(inertia, pool)

	mux.HandleFunc("GET "+js, ETaggedAsset(web.AppBundle, "application/javascript; charset=utf-8", appETag))
	mux.HandleFunc("GET "+css, ETaggedAsset(web.CSSBundle, "text/css; charset=utf-8", cssETag))

	return inertia, nil
}

func ETaggedAsset(data []byte, contentType, etag string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("Content-Type", contentType)
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("ETag", etag)
		_, _ = w.Write(data)
	}
}

func StaticPage(h http.Handler) http.Handler {
	return static.StaticPage("public, max-age=300, stale-while-revalidate=600")(h)
}
