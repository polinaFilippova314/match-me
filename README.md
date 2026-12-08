# match-me

## Overview

## Setup and installation

### Requirements

- [Docker](https://docs.docker.com/get-docker/) with Docker Compose v2

Nothing else needs to be installed: Go, Node.js and PostgreSQL run inside containers.

### Run

From the repository root:

```bash
docker compose up -d --build
```

This starts three services:

| Service    | URL                   | Description                |
| ---------- | --------------------- | -------------------------- |
| `frontend` | http://localhost:3000 | React app served by nginx  |
| `backend`  | http://localhost:8080 | Go REST API                |
| `db`       | `localhost:5432`      | PostgreSQL 16 with PostGIS |

Check that the backend is running:

```bash
curl localhost:8080/health
# ok
```

Database migrations are applied automatically when the backend starts.

### Stop and reset

```bash
docker compose down      # stop containers, keep data
docker compose down -v   # stop containers and delete all data (empty database)
```

### Local development (without Docker for the app)

Start only the database:

```bash
docker compose up -d db
```

Backend:

```bash
cd backend
export DATABASE_URL="postgres://matchme:matchme@localhost:5432/matchme?sslmode=disable"
go run ./cmd/server
```

Frontend (with hot reload):

```bash
cd frontend
npm install
npm run dev   # http://localhost:5173
```

## Usage

## Matching logic

### Data points

### Weights

### Weak match cut-off

### Location filter

## Design decisions

### Project structure

- **One repository** for backend and frontend. The reviewer clones and runs one
  project, API changes on both sides go into one commit, and `AI_LOG.md` /
  `SPECS.md` live at the root as the task requires.
- **Backend layers:** `handlers` (HTTP only) → `service` (business logic) →
  `repository` (SQL only). Access rules such as "who can see a profile" live
  in one place in the service layer, so every endpoint uses the same check.
  Matching logic is kept in pure functions, so it can be unit-tested without
  a database.

### Backend libraries

| Need         | Choice               | Why                                                    |
| ------------ | -------------------- | ------------------------------------------------------ |
| Routing      | `net/http` (stdlib)  | Go 1.22+ supports methods and path parameters natively |
| PostgreSQL   | `pgx/v5` + `pgxpool` | Modern, actively maintained driver; connection pool    |
| Migrations   | `golang-migrate`     | Versioned schema; we wanted to try a library this time |
| Passwords    | `x/crypto/bcrypt`    | Required by the task; crypto is never hand-written     |
| Sessions     | `golang-jwt/jwt/v5`  | Standard JWT library                                   |
| Real-time    | `coder/websocket`    | Actively maintained, context-based API                 |
| Config, CORS | own code             | Small enough to write ourselves                        |

### Database

- **PostGIS image** (`postgis/postgis:16-3.4`) instead of plain PostgreSQL,
  so proximity-based location can be added later without changing the database.
- **Migrations run on backend startup.** SQL files are embedded into the Go
  binary with `go:embed`, so the final image needs no extra files. A fresh
  `docker compose up` always creates the same schema.
- **Seeding is a separate step** from migrations, so the app can be shown with
  an empty database first and fake users loaded afterwards.

### Docker

- **Multi-stage builds** for both backend and frontend. The build stage has
  the toolchain (Go / Node), the final stage has only the result. Backend
  image: ~1.49 GB → ~30 MB.
- **Backend binary built with `CGO_ENABLED=0`** so it runs on Alpine.
- **Frontend is served as static files by nginx.** Node.js is only needed to
  build the app, not to run it.
- **Database healthcheck uses `pg_isready -h localhost`.** On the first start
  PostgreSQL runs a temporary init server that is reachable only through a
  local socket. Checking over TCP makes the backend wait for the real server.

### Frontend

- **React + Vite** instead of Next.js. All server logic must be in Go, so a
  framework with its own server layer would add complexity we can't use.
- **ESLint** as the linter: the industry standard with the most documentation.

## Extra and bonus features

## AI addition

### What it is

### Who it is for

### Why it matters

### How to run it
