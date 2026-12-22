package admin

import (
	"encoding/base64"
	"encoding/json/v2"
	"net/http"

	pkg "github.com/joaquinrovira/notes/internal"
	"github.com/joaquinrovira/notes/internal/ui/inertiautil"
	httputil "github.com/joaquinrovira/notes/internal/util/http"
	"github.com/joaquinrovira/notes/web"
	"github.com/petaki/inertia-go"
)

const CookieAdmin = "$admin"

func Middleware(ctx pkg.Context, pw string, fail http.Handler) httputil.Middleware {
	empty := &http.Cookie{
		Name:     CookieAdmin,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   ctx.Config.Production,
		SameSite: http.SameSiteLaxMode,
	}
	clear := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, empty)
		fail.ServeHTTP(w, r)
	})
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(CookieAdmin)
			if err != nil {
				clear(w, r)
				return
			}
			v, err := base64.StdEncoding.DecodeString(cookie.Value)
			if err != nil {
				clear(w, r)
				return
			}
			if string(v) != pw {
				clear(w, r)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func Handler(ctx pkg.Context, inertia *inertia.Inertia, pw string, success http.Handler) http.Handler {
	set := &http.Cookie{
		Name:     CookieAdmin,
		Value:    base64.StdEncoding.EncodeToString([]byte(pw)),
		Path:     "/",
		HttpOnly: true,
		Secure:   ctx.Config.Production,
		SameSite: http.SameSiteLaxMode,
	}
	type Request struct {
		Secret string `json:"secret"`
	}
	Get := inertiautil.StaticPage(inertiautil.PageRenderNil(inertia, web.PageAdminLogin))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			Get.ServeHTTP(w, r)
			return
		}

		fail := func(key string, v any) http.Handler {
			ctx := inertia.WithErrorProp(r.Context(), key, v)
			r = r.WithContext(ctx)
			return inertiautil.PageRenderNil(inertia, web.PageAdminLogin)
		}

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var req Request
		if err := json.UnmarshalRead(r.Body, &req, json.RejectUnknownMembers(true)); err != nil {
			fail("form", "Invalid JSON payload.")
			return
		}

		if req.Secret != pw {
			fail("secret", "Invalid secret.").ServeHTTP(w, r)
			return
		}

		http.SetCookie(w, set)
		success.ServeHTTP(w, r)
	})
}
