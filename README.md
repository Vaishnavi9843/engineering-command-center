# Engineering Command Center

A full-stack dashboard that shows an engineering team's software activity in one place. A **Go** REST API serves a **React + TypeScript** frontend, pulls live repository activity from the GitHub API, and ships as a single Docker image.

**Live demo:** https://engineering-command-center.onrender.com (free hosting, so the first load after idle time can take about a minute)

![Dashboard screenshot](docs/images/dashboard-new.png)

## What is real and what is sample data

| Part | Status |
|---|---|
| GitHub panel (open pull requests, recent commits) | **Live** data from the GitHub REST API |
| Four metric cards (services, deployments, alerts, cloud cost) | **Sample data** from the backend, clearly labelled in the UI |

Persistent storage and real infrastructure metrics are not built yet. See [Limitations](#limitations) and [Roadmap](#roadmap).

## Features

- Layered Go REST API: router, handlers, services, models, and a separate GitHub client package
- Live GitHub integration with an in-memory cache (5-minute freshness)
- Shared refresh: concurrent requests wait on one upstream call instead of each making their own
- Stale-data fallback: if GitHub fails, the last good result is served and retries pause for 30 seconds
- Server timeouts and graceful shutdown on Ctrl+C or SIGTERM
- Configuration through environment variables, structured JSON logging
- React dashboard with loading, error, retry and refresh states
- Multi-stage Docker build: one container serves both the API and the built frontend
- Continuous integration with GitHub Actions: Go vet and race-detector tests, frontend build and lint, Docker image build
- Reproducible benchmark of the cache against a fake GitHub server

## Architecture

```mermaid
flowchart LR
    Browser["Browser: React + TypeScript"] -->|"/api requests"| API["Go server"]
    API --> Mock["Dashboard service (sample data)"]
    API --> Client["GitHub client: cache, shared refresh, stale fallback"]
    Client --> GH["GitHub REST API"]
    API -->|"serves built frontend in Docker"| Browser
```

In development, Vite serves the frontend on port 5173 and proxies `/api` to the Go server on port 8080. In Docker, the Go server serves the built frontend itself.

## Tech stack

| Area | Tools |
|---|---|
| Backend | Go (standard library only), `log/slog` |
| Frontend | React 19, TypeScript, Vite, Tailwind CSS, React Router, Axios |
| Quality | Go tests with `httptest`, race detector in CI, ESLint |
| Delivery | Docker (multi-stage), Docker Compose, GitHub Actions |

## Quick start

### With Docker

    docker compose up --build

Open http://localhost:8080. Optionally set `GITHUB_REPO` and `GITHUB_TOKEN` in your shell first.

### Without Docker

You need Go 1.26 or newer and Node.js 24 (the version CI uses).

Backend:

    cd backend
    go run ./cmd/server

Frontend, in a second terminal:

    cd frontend
    npm ci
    npm run dev

Open http://localhost:5173.

## API

| Endpoint | Description |
|---|---|
| `GET /api/health` | Health check, returns `{"status":"healthy"}` |
| `GET /api/dashboard/summary` | Sample metrics: `runningServices`, `deploymentsToday`, `activeAlerts`, `cloudCost`, `healthyServices` |
| `GET /api/github/summary` | Live data: `repo`, `openPullRequests` (counts up to 100), `recentCommits` (five newest: `sha`, `message`) |

If GitHub cannot be reached and nothing is cached yet, `/api/github/summary` returns `502`.

## Configuration

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `8080` | Port to listen on |
| `GITHUB_REPO` | `Vaishnavi9843/engineering-command-center` | Repository to summarise (`owner/name`) |
| `GITHUB_TOKEN` | none | Optional; raises GitHub's rate limit. Never commit it. |
| `STATIC_DIR` | none | If set, serves the built frontend from this folder (the Docker image sets it) |

## Engineering decisions

**Shared refresh instead of one call per visitor.** When the cache expires, the first request starts a refresh and every concurrent request waits for that same result. A test sends 20 concurrent requests and confirms they cause only two upstream calls (one for pull requests, one for commits). The shared refresh is detached from the first request's cancellation, so one impatient visitor cannot fail it for the others. It is implemented with a mutex and a small in-flight record rather than an extra dependency.

**The lock is never held during network calls.** Holding it would let one slow GitHub response block every other request.

**Stale data beats an error page.** If a refresh fails and an earlier result exists, the server returns that result and waits 30 seconds before trying again, so a failing upstream is not hit on every request.

**One image for the whole app.** The Go server serves the built React files, with a fallback to `index.html` for client-side routes and a proper 404 for unknown `/api/` paths. This keeps deployment to a single container.

**Honest interface.** Sample numbers carry a "Sample data" badge, and the GitHub panel says it is cached for up to five minutes and shows when it was loaded.

## Testing and CI

The backend has 9 tests plus a benchmark: cache behaviour, shared refresh, stale fallback, token header, handlers and static file serving, mostly against fake servers so they run without internet access.

Run everything locally:

    cd backend
    go vet ./...
    go test ./...

    cd ../frontend
    npm run build
    npm run lint

On every push and pull request, GitHub Actions runs three jobs:

1. **backend**: `go vet` and `go test -race`
2. **frontend**: `npm ci`, build and lint
3. **docker**: builds the Docker image

The frontend has no automated tests yet.

## Benchmarks

The GitHub client is benchmarked against a fake GitHub server that takes 50 ms to answer, so results do not depend on GitHub's rate limits. The benchmark runs about 64 concurrent callers and measures the Go code path only (no HTTP or network).

    cd backend
    go test ./internal/github -bench Summary -benchtime 3s -run '^$'

Results on Windows 11, amd64, Intel Core i5-11300H (8 threads):

| Mode | Time per request | GitHub calls per request |
|---|---|---|
| 5-minute cache | 62.9 ns | about 0 |
| No cache | 1.61 ms | 0.032 |

- With the cache, requests are served from memory with almost no upstream calls.
- With the cache off, concurrent requests share one refresh: each refresh (two upstream calls) served about 63 requests.
- Time per request is an average across concurrent callers, not the latency one visitor sees. A single visitor still waits for a full refresh (about 100 ms with this fake server).
- Numbers depend on the machine and the number of concurrent callers.

## Project structure

    backend/
      cmd/server/           entry point: config, logging, graceful shutdown
      internal/
        github/             GitHub client: cache, shared refresh, stale fallback, tests, benchmark
        handlers/           HTTP handlers and tests
        models/, services/  dashboard data (sample)
        router/             route registration
        server/             HTTP server, timeouts, static file serving
    frontend/
      src/
        app/                router and layout
        components/         layout and UI building blocks
        features/           dashboard, GitHub panel, 404 page
        services/, lib/     API client
    docs/images/            README screenshot
    Dockerfile              multi-stage build
    docker-compose.yml
    .github/workflows/      CI

## Development history

The project was built step by step through pull requests:

1. Initial scaffold: layered Go backend and React dashboard layout
2. Connected the dashboard to the API and fixed the build
3. Added continuous integration
4. Added the architecture diagram and screenshot
5. Backend hardening: shared refresh, stale fallback, timeouts, graceful shutdown, configuration, logging, handler tests
6. Dashboard cleanup: removed non-working controls, labelled sample data, added refresh and retry
7. Docker setup, single-container serving and cache benchmarks

## Limitations

- The four metric cards show fixed sample values
- No database: nothing is stored, so there is no history or trend view
- Open pull requests are counted up to 100 only
- The cache is in memory and per server instance
- No frontend tests, no authentication, one repository at a time

## Roadmap

- Store GitHub snapshots in PostgreSQL and chart trends over time
- Replace the sample cards with real metrics
- Deploy a live demo
- Add frontend tests
