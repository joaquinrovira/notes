package inertiautil

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"net/http"

	"github.com/joaquinrovira/notes/web"
	"github.com/petaki/inertia-go"
)

func Render[T any](inertia *inertia.Inertia, w http.ResponseWriter, r *http.Request, page web.Page, props Provider[T]) error {
	p, err := ProviderToProps(props)
	if err != nil {
		return fmt.Errorf("props: %w", err)
	}

	if err := inertia.Render(w, r, string(page), p); err != nil {
		return fmt.Errorf("intertia render: %w", err)
	}

	return nil
}

func ProviderToProps[T any](props Provider[T]) (map[string]any, error) {
	if props == nil {
		return nil, nil
	}

	provided := props()
	if p, ok := any(provided).(map[string]any); ok {
		return p, nil
	}

	data, err := json.Marshal(provided)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	v := map[string]jsontext.Value{}
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}

	p := make(map[string]any, len(v))
	for k, v := range v {
		p[k] = v
	}
	return p, nil
}

func PageRender[T any](inertia *inertia.Inertia, page web.Page, props HTTPProvider[T]) http.Handler {
	if props == nil {
		props = func(w http.ResponseWriter, r *http.Request) Provider[T] { return nil }
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := Render(inertia, w, r, page, props(w, r))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
}

func PageRenderNil(inertia *inertia.Inertia, page web.Page) http.Handler {
	return PageRender[any](inertia, page, nil)
}
