package web

import (
	"context"
	"errors"
	"github.com/joaoflf/stance/internal/models"
	"github.com/joaoflf/stance/internal/pages"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"
)

type Server struct {
	Logger        *slog.Logger
	Lifts         *models.LiftModel
	TemplateCache *template.Template
}

func (s *Server) StartServer(port string) {

	renderer := pages.PageRenderer{Templates: s.TemplateCache, Logger: s.Logger}

	server := http.Server{Addr: ":" + port, Handler: s.Router(renderer), ReadHeaderTimeout: 10 * time.Second}
	idleConnsClosed := make(chan struct{})

	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt)
		<-sigint

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			s.Logger.Error("Server shutdown error", "error", err)
		}
		close(idleConnsClosed)

	}()

	s.Logger.Info("Server starting", "port", port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		s.Logger.Error("Server failed", "error", err)
		close(idleConnsClosed)
	}
	<-idleConnsClosed
}
