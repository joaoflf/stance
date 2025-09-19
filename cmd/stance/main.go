package main

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	internalHttp "github.com/joaoflf/stance/internal/http"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		fmt.Printf("No .env file found: %v\n", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	templates := template.Must(template.ParseGlob("internal/views/*.tmpl.html"))
	renderer := internalHttp.NewTemplateRenderer(templates, logger)
	router := internalHttp.NewRouter(renderer)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := http.Server{Addr: ":" + port, Handler: router, ReadHeaderTimeout: 10 * time.Second}
	idleConnsClosed := make(chan struct{})

	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt)
		<-sigint

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			logger.Error("Server shutdown error", "error", err)
		}
		close(idleConnsClosed)

	}()

	logger.Info("Server starting", "port", port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("Server failed", "error", err)
		close(idleConnsClosed)
	}
	<-idleConnsClosed
}
