package pages

import (
	"html/template"
	"log/slog"
	"net/http"
)

type PageRenderer struct {
	Templates *template.Template
	Logger    *slog.Logger
}

func (pr *PageRenderer) Render(w http.ResponseWriter, name string, data any) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := pr.Templates.ExecuteTemplate(w, name, data); err != nil {
		pr.Logger.Error("Error rendering template", "template", name, "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return err
	}
	return nil
}
