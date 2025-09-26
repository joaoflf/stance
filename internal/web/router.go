package web

import (
	"net/http"

	"github.com/joaoflf/stance/internal/pages"
)

func (s *Server) Router(renderer pages.PageRenderer) *http.ServeMux {
	r := http.NewServeMux()

	// Serve static files
	r.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	r.HandleFunc("GET /", pages.HomeHandler(s.Lifts, s.Logger, renderer))
	r.HandleFunc("GET /health", pages.HealthHandler)

	return r
}
