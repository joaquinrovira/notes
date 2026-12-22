package link

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	pkg "github.com/joaquinrovira/notes/internal"
	"github.com/joaquinrovira/notes/internal/notes/auth/token"
	"github.com/joaquinrovira/notes/internal/ui/inertiautil"
	"github.com/joaquinrovira/notes/internal/util/fp"
	"github.com/joaquinrovira/notes/web"
	"github.com/petaki/inertia-go"
)

const timeInputLayout = "2006-01-02T15:04"

func Handler(ctx pkg.Context, inertia *inertia.Inertia, cypher *token.Cypher, loginEndpoint, notesEndpoint string) http.Handler {
	type Request struct {
		Paths string `json:"paths"`
		NBF   string `json:"nbf"`
		NAF   string `json:"naf"`
		EXP   string `json:"exp"`
		Index string `json:"index"`
	}
	type Props struct {
		GeneratedLink string `json:"generatedLink"`
	}

	Get := inertiautil.StaticPage(inertiautil.PageRenderNil(inertia, web.PageAdminMagicLink))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			Get.ServeHTTP(w, r)
			return
		}

		fail := func(key string, v any) {
			errCtx := inertia.WithErrorProp(r.Context(), key, v)
			inertiautil.PageRenderNil(inertia, web.PageAdminMagicLink).ServeHTTP(w, r.WithContext(errCtx))
		}

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var req Request
		if err := json.UnmarshalRead(r.Body, &req, json.RejectUnknownMembers(true)); err != nil {
			fail("form", "Invalid JSON payload.")
			return
		}

		var paths []string
		if pathsRaw := strings.TrimSpace(req.Paths); pathsRaw != "" {
			for _, p := range strings.Split(pathsRaw, ",") {
				if trimmed := strings.TrimSpace(p); trimmed != "" {
					paths = append(paths, trimmed)
				}
			}
		}
		if len(paths) == 0 {
			paths = []string{"/"}
		}

		parseOptionalTime := func(field, raw string) (*time.Time, bool) {
			raw = strings.TrimSpace(raw)
			if raw == "" {
				return nil, true
			}
			parsed, err := time.Parse(timeInputLayout, raw)
			if err != nil {
				fail(field, fmt.Sprintf("Invalid %s timestamp: %v", field, err))
				return nil, false
			}
			return &parsed, true
		}

		nbf, ok := parseOptionalTime("nbf", req.NBF)
		if !ok {
			return
		}
		naf, ok := parseOptionalTime("naf", req.NAF)
		if !ok {
			return
		}
		exp, ok := parseOptionalTime("exp", req.EXP)
		if !ok {
			return
		}

		indexRaw := strings.TrimSpace(req.Index)
		if indexRaw == "" {
			fail("index", "Index path is required.")
			return
		}
		index := filepath.Clean(indexRaw)

		payload := token.NewTokenV1()
		payload.NotBefore = nbf
		payload.NotAfter = naf
		payload.Expiration = exp
		payload.Paths = fp.Map(paths, filepath.Clean)
		payload.Home = filepath.Join(notesEndpoint, index)

		tokenStr, err := cypher.Encrypt(payload)
		if err != nil {
			fail("form", "Failed to generate magic link.")
			return
		}

		fullLink := fmt.Sprintf(loginEndpoint+"?token=%s", tokenStr)
		inertiautil.PageRender(
			inertia,
			web.PageAdminMagicLink,
			inertiautil.Constant(Props{GeneratedLink: fullLink}),
		).ServeHTTP(w, r)
	})
}
