# Engineering Command Center

A dashboard for engineering teams to view their software infrastructure in one place.

## Status

In development. The React dashboard reads from a Go API that currently returns **mock data**.

![Dashboard screenshot](docs/images/dashboard.png)

## Architecture

```mermaid
flowchart LR
    A[React + TypeScript] -->|/api, via Vite proxy in dev| B[Go REST API]
    B --> C[Mock dashboard service]
    B --> D[GitHub client with 5-minute cache]
    D --> E[GitHub REST API]
```

## Built with

React, TypeScript, Vite, Tailwind CSS, Go

## Run locally

Backend (http://localhost:8080):

    cd backend
    go run ./cmd/server

Frontend, in a second terminal:

    cd frontend
    npm ci
    npm run dev

## Run with Docker

    docker compose up --build

Then open http://localhost:8080. The single container serves the API and the built frontend. Optionally set `GITHUB_REPO` and `GITHUB_TOKEN` in your shell first.

## API

- `GET /api/health`
- `GET /api/dashboard/summary` (mock data)
- `GET /api/github/summary` (live GitHub data, cached for 5 minutes)

## Configuration (backend environment variables)

| Variable | Default | Purpose |
|---|---|---|
| `PORT` | `8080` | Port to listen on |
| `GITHUB_REPO` | `Vaishnavi9843/engineering-command-center` | Repository to summarise (`owner/name`) |
| `GITHUB_TOKEN` | none | Optional; raises GitHub's rate limit |
| `STATIC_DIR` | none | If set, serves the built frontend from this folder (the Docker image sets it) |

## Design notes

- One request refreshes the GitHub cache while concurrent requests wait for that result, so GitHub is not called once per visitor.
- If GitHub fails, the last good data is served and the next attempt is delayed by 30 seconds.
- The server has request timeouts and shuts down gracefully on Ctrl+C or SIGTERM.

## Benchmarks

The cache is measured against a fake GitHub server that takes 50 ms to answer, so results do not depend on GitHub's rate limits:

    cd backend
    go test ./internal/github -bench Summary -benchtime 3s -run '^$'

`github-calls/request` shows how many upstream calls each request caused.

## Planned

PostgreSQL, Docker, Kubernetes monitoring, authentication, alerts, real-time updates.
