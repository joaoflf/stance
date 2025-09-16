package http

import (
	"fmt"
	"html/template"
	"net/http"
)

type Renderer interface {
	Render(w http.ResponseWriter, name string, data any) error
}

type TemplateRenderer struct {
	templates *template.Template
}

func NewTemplateRenderer(t *template.Template) *TemplateRenderer {
	return &TemplateRenderer{templates: t}
}

func (tr *TemplateRenderer) Render(w http.ResponseWriter, name string, data any) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := tr.templates.ExecuteTemplate(w, name, data); err != nil {
		fmt.Printf("Error rendering template %q: %v", name, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return err
	}
	return nil
}
