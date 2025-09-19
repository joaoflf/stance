package http

import (
	"net/http"
)

type HomeHandler struct {
	R *TemplateRenderer
}

func (h *HomeHandler) Show(w http.ResponseWriter, r *http.Request) {
	h.R.Render(w, "base", nil)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("ok"))
}
