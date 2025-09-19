package http

import (
	"html/template"
	"log/slog"
	"net/http"
)

type Renderer interface {
	Render(w http.ResponseWriter, name string, data any) error
}

type TemplateRenderer struct {
	templates *template.Template
	logger    *slog.Logger
}

func NewTemplateRenderer(t *template.Template, logger *slog.Logger) *TemplateRenderer {
	return &TemplateRenderer{templates: t, logger: logger}
}

func (tr *TemplateRenderer) Render(w http.ResponseWriter, name string, data any) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := tr.templates.ExecuteTemplate(w, name, data); err != nil {
		tr.logger.Error("Error rendering template", "template", name, "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return err
	}
	return nil
}
