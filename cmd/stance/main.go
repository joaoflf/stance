package main

import (
	"fmt"
	"html/template"
	"log/slog"
	"os"

	"github.com/joaoflf/stance/internal/models"
	"github.com/joaoflf/stance/internal/web"
	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		fmt.Printf("No .env file found: %v\n", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	templateCache := template.Must(template.ParseGlob("internal/views/*.tmpl.html"))

	server := &web.Server{Logger: logger, Lifts: &models.LiftModel{}, TemplateCache: templateCache}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server.StartServer(port)

}
