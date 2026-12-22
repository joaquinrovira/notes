package ui

import (
	"net/http"

	"github.com/joaquinrovira/notes/internal/ui/inertiautil"
	"github.com/joaquinrovira/notes/web"
	"github.com/petaki/inertia-go"
)

func Status(inertia *inertia.Inertia) func(status int, title, msg string) http.Handler {
	type Props struct {
		Status  int    `json:"status"`
		Title   string `json:"title"`
		Message string `json:"message"`
	}
	return func(status int, title, msg string) http.Handler {
		if title == "" {
			title = http.StatusText(status)
		}
		return inertiautil.PageRender[Props](inertia, web.PageStatus, inertiautil.Constant(Props{
			Status:  status,
			Title:   title,
			Message: msg,
		}))
	}
}
