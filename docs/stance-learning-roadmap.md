# Stance Learning Roadmap (Plan Mode: No Code)

A phase-by-phase guide to building Stance while learning Go fundamentals. Each phase includes acceptance criteria, spot checks, and required reading.

## Phase 0 — Foundations and Setup
**Goal:** Comfort with Go basics, tooling, and the project layout.

**Definition of Done:**
- [ ] You can explain GOPATH vs Go modules and initialize a module with `go mod init`
- [ ] You can run a minimal HTTP server locally and hit it in the browser
- [ ] You can render a template with dynamic data and explain auto-escaping

**Spot checks:**
- Explain how net/http ServeMux routes requests (pattern matching rules).
- How does html/template prevent XSS by default?

**Reading:**
- [Tour of Go (Basics → Methods → Interfaces)](https://go.dev/tour)
- [Effective Go: Packages, Methods, Interfaces](https://go.dev/doc/effective_go)
- [Modules: Managing dependencies](https://go.dev/doc/modules/managing-dependencies)
- [net/http overview](https://pkg.go.dev/net/http)
- [html/template overview](https://pkg.go.dev/html/template)
- [HTMX docs (skim fundamentals)](https://htmx.org/docs/)

---

## Phase 1 — Project Skeleton and Server Bootstrap
**Goal:** Runnable server + clean layout + SSR base.

**Definition of Done:**
- [ ] Directory structure matches the project guidelines exactly
- [ ] `/health` returns 200 OK and some JSON or text
- [ ] Home page renders via templates
- [ ] Graceful shutdown on SIGINT/SIGTERM works

**Spot checks:**
- Where do you wire routes vs. template rendering?
- How does context.Context propagate through http.Server.Shutdown?

**Reading:**
- [http.Server and Shutdown](https://pkg.go.dev/net/http#Server.Shutdown)
- [context basics](https://pkg.go.dev/context)
- (Optional) Read on why minimal routing often suffices (search: Go ServeMux best practices)
- [Project layout overview (skim)](https://github.com/golang-standards/project-layout)

---

## Phase 2 — Templates and HTMX Partials
**Goal:** Base layout with content blocks; one HTMX interaction.

**Definition of Done:**
- [ ] Base layout template with a content block and a page using it
- [ ] A button with hx-get hits an endpoint that returns a partial, swapping a target
- [ ] Errors in template rendering are handled and surfaced properly

**Spot checks:**
- Difference between `{{.}}` and `{{block}}` usage
- How does hx-target determine what gets replaced?

**Reading:**
- [html/template actions/pipelines](https://pkg.go.dev/html/template)
- [HTMX reference (hx-get, hx-post, hx-target, swapping)](https://htmx.org/reference/)
- XSS safety caveats in html/template

---

## Phase 3 — Routing, Middleware, Lifecycle
**Goal:** Robust routing with middleware and request context.

**Definition of Done:**
- [ ] Middleware: custom handlers (request ID, logger, recoverer, timeout) built with net/http
- [ ] Subrouters organized (e.g., `/api`, `/web`) and testable
- [ ] Values can be placed into and retrieved from request context

**Spot checks:**
- What happens when a request exceeds timeout?
- How to add and read a request-scoped value safely?

**Reading:**
- Patterns for wrapping http.Handler for middleware (chain manually)
- [Request context patterns](https://go.dev/blog/context)

---

## Phase 4 — Storage (SQLite) and Migrations
**Goal:** Persist lifts/analyses; migrations managed.

**Definition of Done:**
- [ ] SQLite connection configured with WAL; closes cleanly
- [ ] Migrations created/applied (e.g., lifts with UUID primary key)
- [ ] Storage interface defined where it's consumed; CreateLift and GetLiftByID implemented

**Spot checks:**
- What does busy_timeout do?
- How to ensure migrations are idempotent?

**Reading:**
- [database/sql](https://pkg.go.dev/database/sql)
- SQLite driver docs (modernc or mattn)
- [Goose migrations](https://github.com/pressly/goose)

---

## Phase 5 — File Uploads and Validation
**Goal:** Securely accept and store an MP4 tied to a lift.

**Definition of Done:**
- [ ] Upload endpoint enforces max body size and allowed content-types (MP4)
- [ ] Filenames sanitized; storage names randomized; no path traversal possible
- [ ] On failure, partial files are cleaned up

**Spot checks:**
- How do you enforce a hard limit before reading the full body?
- Why validate MIME type beyond file extension?

**Reading:**
- [Multipart forms and ParseMultipartForm](https://pkg.go.dev/net/http#Request.ParseMultipartForm)
- [io](https://pkg.go.dev/io) and [os](https://pkg.go.dev/os) packages
- [OWASP File Upload Security cheatsheet (skim)](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html)

---

## Phase 6 — Analysis Pipeline (FFmpeg)
**Goal:** Extract frames/clips with FFmpeg via safe subprocess.

**Definition of Done:**
- [ ] FFmpeg command builder constructs safe args with context-based timeouts
- [ ] stderr captured and exposed for debugging
- [ ] Temporary frames are removed after analysis completes or fails

**Spot checks:**
- How to detect if FFmpeg is installed?
- How to avoid shell injection risks with exec.Command?

**Reading:**
- [os/exec](https://pkg.go.dev/os/exec)
- [Context with exec](https://pkg.go.dev/os/exec#Cmd)
- [FFmpeg filters basics](https://ffmpeg.org/ffmpeg-filters.html)

---

## Phase 7 — Background Jobs and Status
**Goal:** Queue + worker + HTMX polling for status.

**Definition of Done:**
- [ ] In-memory worker pool and queue implemented
- [ ] Status transitions persisted: queued → processing → done|error
- [ ] HTMX polling endpoint updates status in the UI

**Spot checks:**
- How to handle backpressure when jobs surge?
- How do cancellations propagate into workers?

**Reading:**
- [Effective Go: concurrency](https://go.dev/doc/effective_go#concurrency)
- [Pipelines blog post](https://go.dev/blog/pipelines)
- [HTMX polling (hx-trigger="every …")](https://htmx.org/docs/#polling)

---

## Phase 8 — LLM Integration (Clients + Prompts)
**Goal:** Interface-driven LLM client with env-based keys.

**Definition of Done:**
- [ ] LLM client interface defined in the consumer package
- [ ] Implementation reads API key from env only; clear runtime error if missing
- [ ] Prompt templates are deterministic and testable; no key logging

**Spot checks:**
- What timeouts and retries do you use against the API?
- How to redact sensitive fields in logs?

**Reading:**
- [os.Getenv](https://pkg.go.dev/os#Getenv)
- [net/http client with timeouts](https://pkg.go.dev/net/http)
- OpenAI/Gemini API docs (auth, rate limits, error formats)

**Security:**
- Never log API keys or store them in DB

---

## Phase 9 — End-to-End Flow + UX
**Goal:** Upload → queued → processing → analysis displayed, with clean UX.

**Definition of Done:**
- [ ] Upload → queued → processing → analysis displayed end-to-end
- [ ] Static assets served with reasonable caching headers
- [ ] Error pages/partials present; empty/loading states handled

**Spot checks:**
- What happens if the page is refreshed mid-processing?
- How do you handle lost jobs on restart?

**Reading:**
- [net/http FileServer](https://pkg.go.dev/net/http#FileServer)
- Tailwind basics (minimal)

---

## Phase 10 — Tests, Lint, Hardening
**Goal:** Confidence via tests and vetting.

**Definition of Done:**
- [ ] Unit tests for handlers (httptest), storage (temp DB), analysis command builder
- [ ] `go vet` passes; optional `golangci-lint` passes
- [ ] `-race` tests pass for job queue; any data race fixed or explained

**Spot checks:**
- How to use httptest.NewRecorder properly?
- How to structure tests that need temp files and cleanup?

**Reading:**
- [testing](https://pkg.go.dev/testing)
- [httptest](https://pkg.go.dev/net/http/httptest)
- [go vet](https://pkg.go.dev/cmd/vet)

---

## Phase 11 — Packaging and Ops
**Goal:** Build/run reliably with env-based config and documented deps.

**Definition of Done:**
- [ ] `go build` produces a binary; config via flags/env (port, DB path, worker count)
- [ ] FFmpeg and LLM keys documented as runtime deps
- [ ] Logs to stdout; graceful errors if deps missing

**Spot checks:**
- How do you handle invalid flag values?
- What exit codes do you use for startup failures?

**Reading:**
- [flag package](https://pkg.go.dev/flag)
- Basic ops practices (stdout logging, exit codes)

---

## Security and Privacy Ongoing Checklist
- [ ] No API keys in logs or DB
- [ ] UUIDs used for IDs; inputs validated
- [ ] Temp files cleaned up routinely
- [ ] Defensive error messages without leaking internals

## Suggested Cadence
- **Days 1–2:** Phases 0–2
- **Days 3–4:** Phases 3–5
- **Days 5–6:** Phases 6–7
- **Days 7–8:** Phase 8
- **Days 9–10:** Phases 9–10
- **Day 11:** Phase 11 + review

---

Remember: This is plan mode. No coding until you've read and understood each phase's requirements. Focus on comprehension over speed.

## Phase 2 — Extended (Product-Aligned MVP Flow Plan)

Goal: Stub the full user journey (Settings → New Lift → Lift Detail with simulated status + report) using templates + HTMX and an in-memory store. No DB, ffmpeg, or LLM yet.

Definition of Done (Extended):
- Base layout with navigation (Home, New Lift, Lifts, Settings)
- Pages: home, settings, lifts list, new lift form, lift show (status region + report placeholder)
- Partials: status fragment, report fragment (no <html> wrapper)
- In-memory lift store: map[id]*Lift { ID, Type, Weight, Status, CreatedAt }
- New lift POST: creates lift (status=queued) and launches goroutine to simulate queued → processing → done
- Polling: HTMX div on lift show with hx-get "/lifts/{id}/status" hx-trigger="load, every 3s" hx-swap="outerHTML"
- Report swap: when status=done, /lifts/{id}/status returns report fragment (or redirects HTMX to fetch /lifts/{id}/report)
- Settings page: saves API key ONLY to localStorage (never sent during Phase 2)
- Error injection toggle (e.g. query param) demonstrates safe 500 handling without leaking internals
- No panics under rapid refresh or overlapping polls

Study & Reading Sequence (Before Coding):
1. Go net/http basics (handlers, ServeMux patterns, Server.Shutdown)
2. html/template actions, blocks, escaping
3. HTMX core attributes: hx-get, hx-post, hx-target, hx-swap, hx-trigger
4. In-memory state & goroutines (basic synchronization concept; keep writes simple to avoid races now)
5. Progressive enhancement: page still readable without JS

Spot Checks (You Should Answer):
- Why partial responses must exclude full <html> layout
- Difference between hx-swap="innerHTML" vs "outerHTML"
- How graceful shutdown affects an active polling request
- Why API key remains client-side now (privacy & scope containment)
- How you'd later replace in-memory store with SQLite without changing handler signatures

Template / Fragment Structure:
- base.tmpl.html: defines shell + blocks (title, content, maybe nav)
- home.tmpl.html: overrides title/content blocks
- settings.tmpl.html: form + inline JS writing localStorage.setItem("llm_key", value)
- lift_new.tmpl.html: multipart form (Phase 2 may ignore actual file persistence)
- lifts_list.tmpl.html: iterates over in-memory lifts slice
- lift_show.tmpl.html: scaffold + status container with polling div
- partials/status.tmpl.html: status card fragment
- partials/report.tmpl.html: placeholder analysis (static sample positions)

HTTP Endpoints (Phase 2 Scope):
- GET / (home)
- GET /settings
- GET /lifts
- GET /lifts/new
- POST /lifts (creates lift; ignores file content for now or discards it)
- GET /lifts/{id}
- GET /lifts/{id}/status (fragment)
- GET /lifts/{id}/report (fragment, optional if not inlined via status handler)

Data Model (Temporary In-Memory):
- type Lift struct { ID string; Type string; WeightKG int; Status string; CreatedAt time.Time }
- Status progression via goroutine + time.Sleep; minimal locking or single-thread mutate in handler + goroutine (avoid complexity now)

Deferred Until Later Phases:
- Actual video file persistence & validation (Phase 5)
- Frame extraction (Phase 6)
- LLM client integration (Phase 8)
- SQLite storage & migrations (Phase 4)

Future Replacement Points:
- In-memory map → storage interface consumed by handlers (LiftService)
- Simulated status updates → worker/queue (Phase 7)
- Placeholder report → real JSON-driven rendering post LLM call

Readiness Gates Before Coding:
- Can explain what each new endpoint returns (full page vs partial)
- Can sketch the status polling HTML snippet verbally
- Can state where real analysis logic will slot in later (service layer after video saved)

If any gate is unclear: revisit reading list before implementing.
