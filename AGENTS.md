# Stance Agent Guidelines

## Project Overview
Stance is a Go-based web app for Olympic weightlifting form analysis using LLMs. Architecture uses Go backend + SSR with HTMX for frontend.

## Build/Test Commands
- **Run**: `go run cmd/stance/main.go`
- **Test**: `go test ./...`
- **Test single**: `go test ./internal/services -v -run TestSpecificFunction`
- **Build**: `go build -o stance cmd/stance/main.go`
- **Lint**: `go vet ./...` and `golangci-lint run`

## Project Structure (Follow Exactly)
```
cmd/stance/main.go          # Bootstrap server
internal/http/              # HTTP handlers, router
internal/services/          # Business logic
internal/storage/           # SQLite, migrations
internal/analysis/          # ffmpeg, prompts
internal/llm/              # LLM clients (OpenAI/Gemini)
internal/views/            # HTML templates
web/static/               # CSS, JS
```

## Code Style
- Use standard Go conventions: PascalCase exports, camelCase locals
- Imports: stdlib first, third-party, then internal packages
- Error handling: explicit error returns, wrap with context
- Types: define interfaces in consuming packages
- No external dependencies beyond: chi router, sqlite, goose migrations
- HTMX patterns: hx-get/hx-post for partial updates, polling for status
- Templates: Go html/template with .tmpl.html extension

## Security
- Never log or store user API keys server-side
- Use UUIDs for lift IDs, sanitize file uploads
- Remove temporary frame files after analysis