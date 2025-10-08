# Stance

Olympic weightlifting form analysis using LLM-based video analysis. Users upload lift videos and receive technique feedback powered by their own LLM API key.

## Requirements

- Go 1.21+
- Node.js (for Tailwind CSS)
- SQLite
- Docker (for LocalStack S3)

## Setup

Install Air for live reload:

```bash
go install github.com/air-verse/air@latest
```

Install Node dependencies for CSS:

```bash
npm install
```

Start LocalStack S3:

```bash
docker-compose up -d
```

Initialize SQLite database:

```bash
touch stance.db
```

Run migrations (if applicable):

```bash
# Add migration commands here when implemented
```

## Development

Run with live reload:

```bash
air
```

Run manually:

```bash
npm run build-css
go run cmd/stance/main.go
```
