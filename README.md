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

## API

- `GET /api/health`
- `GET /api/dashboard/summary` (mock data)
- `GET /api/github/summary` (live, cached 5 minutes; set `GITHUB_REPO=owner/name` to change repository)

## Planned

GitHub integration, PostgreSQL, Docker, Kubernetes monitoring, authentication, alerts, real-time updates.
