# Stance MVP Architecture (Go backend + SSR + HTMX)

This is the trimmed, focused MVP plan. Frontend is server-side rendered (SSR) with HTMX for partial updates. Go powers the backend with a clean, minimal stack.

## High-level architecture

- Client: Server-rendered HTML + HTMX for progressive enhancement
  - HTMX (recommended): forms + hx-post/hx-get for partial updates
- Backend: Go (net/http standard library), layered
  - HTTP handlers (transport)
  - Services (business logic)
  - Storage (SQLite)
  - Background jobs (Go worker) for analysis, or synchronous analysis per request
  - LLM clients (OpenAI/Gemini) using the user’s API key
- Storage
  - SQLite for MVP (migrations with goose)
  - Object storage for videos: local disk for MVP
- Processing
  - Upon upload: store file, create lift record, optionally enqueue job
  - Extract frames at 5 fps (ffmpeg)
  - Prompt LLM, validate JSON, persist report
- Auth
  - No accounts for MVP; user’s LLM API key stays in browser localStorage
  - Short session cookie only to correlate uploads to device (anonymous device_id)

## Data model (SQLite)

- lifts
  - id (uuid)
  - created_at
  - lift_type enum: snatch | clean | jerk
  - weight_kg (int)
  - video_path (string)
  - status enum: queued | processing | done | error
  - error_msg (text, nullable)
- analyses
  - id (uuid)
  - lift_id (fk)
  - model (string)
  - raw_json (json)
  - summary_text (text)

(For MVP you can store job state on lifts and skip a separate jobs table.)

## Endpoints

- GET /              — Home: “New Lift”, “My Lifts”
- GET /settings      — Form to capture API key; JS saves to localStorage
- GET /lifts         — List recent lifts (SSR)
- GET /lifts/new     — Form: lift_type, weight, file input
- POST /lifts        — Upload handler; saves video; creates lift (status=queued); redirects to /lifts/{id}
- GET /lifts/{id}    — Shows status; when done, renders analysis report
- GET /lifts/{id}/status — JSON or partial HTML for polling/HTMX swap
- GET /lifts/{id}/report — Partial to render report body (HTMX target)
- POST /lifts/{id}/analyze — Triggers analysis (MVP: auto on upload or via button)
- Static: /static/*

HTMX pattern:
- /lifts/{id} contains a div with hx-get="/lifts/{id}/status" hx-trigger="load, every 3s" hx-swap="outerHTML".
- When status=done, server returns the rendered report fragment for swap.

## Background worker

- Start with synchronous analysis triggered by POST /lifts/{id}/analyze using client-supplied header X-LLM-Key.
- Optionally add a single in-process worker loop that picks queued lifts, marks processing, runs ffmpeg, calls LLM, saves analysis, and marks done.

## LLM integration

- Define interface:
  - type VisionLLM interface { Analyze(ctx, frames, meta) (Report, error) }
- Implement OpenAI first (GPT-4o-mini or equivalent). Add Gemini later.
- Input frames: cap to ~60 images (sample if needed).
- Output: strict JSON mapped to Go structs; validate before saving.
- Retries: exponential backoff on transient errors; one retry on invalid JSON with stricter instruction.

## Prompt template (MVP)

- System: expert Olympic Weightlifting coach persona.
- User content:
  - Lift type + weight
  - Ordered image sequence
  - Strict JSON format requirement:
    {
      "positions": [
        {"name":"Start","checkpoints":[{"name":"Flat Back","rating":"Good|Needs Improvement|Fault","advice":"string|null"}]}
      ],
      "overall_summary": "string"
    }

## Frontend implementation

- SSR with Go html/template
- Pages
  - settings: input for API key; save to localStorage; optional “Test” button hitting /llm/ping (server forwards a minimal check)
  - new lift: multipart form POST to /lifts
  - show lift: status card with HTMX polling; renders report when ready
- Styling: Water.css (or Pico.css) via CDN

LocalStorage + headers
- For requests that need the key (analyze), set hx-headers='js:{ "X-LLM-Key": localStorage.getItem("llm_key") }'.

## Go project layout

- cmd/stance/main.go — bootstrap server, router
- internal/http/{router.go,handlers.go}
- internal/services/lifts.go — core logic
- internal/storage/{db.go,sqlite.go,migrations/*.sql}
- internal/analysis/{ffmpeg.go,prompt.go}
- internal/llm/{interface.go,openai.go}
- internal/views/*.tmpl.html — templates
- web/static/{app.js,styles.css}
- .env.sample

## Dependencies

- Router: net/http ServeMux (no external router)
- Templates: html/template
- DB: modernc.org/sqlite (or mattn/go-sqlite3 if CGO is fine)
- Migrations: goose
- HTMX via CDN
- CSS via CDN (Water.css)
- ffmpeg installed on host

## Implementation steps

1) Bootstrap project (Go module, basic ServeMux, logging, config)
2) DB migrations and storage methods
   - CreateLift, GetLift, ListLifts, UpdateLiftStatus, SaveAnalysis
3) File storage layout under DATA_DIR
   - videos/{lift_id}.mp4; frames/{lift_id}/frame_0001.jpg
4) Routes and templates (SSR pages + HTMX fragments)
5) ffmpeg integration (ExtractFrames(video, outDir, fps))
6) LLM client (OpenAI first), prompt builder, JSON validation
7) Error handling, timeouts, max upload size, content-type checks
8) Tests (prompt, validation, handler happy-path with fake LLM)

## Security and privacy

- Do not store user API keys server-side
- Constrain uploads (size, type); sanitize file names; random IDs
- Remove temporary frames after analysis
- Minimal logging; avoid PII in logs

## Deployment

- Single Go binary + SQLite + ffmpeg on a small VM (Fly.io, Render, Railway, Hetzner)
- Persistent volume for DATA_DIR
- Optional reverse proxy (Caddy) for TLS; or platform-managed TLS
- Health endpoint: /healthz
