package http

import (
	"net/http"
)

func NewRouter(renderer *TemplateRenderer) *http.ServeMux {
	r := http.NewServeMux()

	// Serve static files
	r.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	homeHandler := HomeHandler{R: renderer}
	r.HandleFunc("GET /", homeHandler.Show)
	r.HandleFunc("GET /health", healthHandler)

	return r
}
