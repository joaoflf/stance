package pages

import (
	"github.com/joaoflf/stance/internal/models"
	"log/slog"
	"net/http"
)

func HomeHandler(lifts *models.LiftModel, Logger *slog.Logger, renderer PageRenderer) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		lifts, err := lifts.GetLatest(20)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			Logger.Error(err.Error())
		}
		renderer.Render(w, "base", lifts)
	}
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("ok"))
}
