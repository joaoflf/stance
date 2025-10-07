package main

import (
	"database/sql"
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

	dsn := os.Getenv("DSN")
	if dsn == "" {
		dsn = "stance.db"
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	if err := db.Ping(); err != nil {
		logger.Error(err.Error())
	}
	defer db.Close()

	templateCache := template.Must(template.ParseGlob("internal/views/*.tmpl.html"))

	server := &web.Server{Logger: logger, Lifts: &models.LiftModel{DB: db}, TemplateCache: templateCache}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server.StartServer(port)

}
