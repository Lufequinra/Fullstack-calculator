# Full Stack Calculator

A production-style calculator application built as a technical assessment:
a Go REST API backend and a React + TypeScript frontend, fully tested and
containerized.

## Overview

The frontend never performs arithmetic itself — every calculation is sent
to the backend over a REST API, validated, computed, and returned. The
backend is organized in layers (transport → service → arithmetic) so that
business rules and pure math logic are isolated, independently testable,
and easy to extend.

## Architecture

```
┌─────────────┐        HTTP/JSON        ┌──────────────────┐
│   React UI  │  ───────────────────►   │  Go REST API     │
│ (TypeScript)│  ◄───────────────────   │                  │
└─────────────┘                         └──────────────────┘
                                                │
                                    ┌───────────┼───────────┐
                                    ▼           ▼           ▼
                               handlers      service     calculator
                              (transport)  (validation)  (pure math)
```

- **handlers** — decode HTTP requests, encode responses, map errors to status codes. No business logic.
- **service** — validates the request shape (missing operands, arity) and delegates to the calculator package.
- **calculator** — pure functions per operation, registered in a lookup table. Adding an operation touches only this package.

This separation means the calculator package has zero knowledge of HTTP,
JSON, or validation — it can be unit tested in complete isolation, and new
operations (e.g. logarithm, modulo) can be added by writing one function
and adding one line to a registry map.

## Technologies

**Backend:** Go 1.22, standard library `net/http`, [chi](https://github.com/go-chi/chi) router, Go's built-in `testing` package with table-driven tests.

**Frontend:** React 18, TypeScript, Vite, CSS Modules, Vitest, React Testing Library.

**Infrastructure:** Docker, Docker Compose, Nginx (serving the frontend production build).

## Folder Structure

```
fullstack-calculator/
├── backend/
│   ├── cmd/server/main.go          # Entrypoint
│   ├── internal/
│   │   ├── handlers/               # HTTP transport layer + router
│   │   ├── service/                # Request validation / orchestration
│   │   │   └── calculator/         # Pure arithmetic + operation registry
│   │   ├── models/                 # Request/response types, sentinel errors
│   │   └── middleware/             # CORS, request logging
│   ├── Dockerfile
│   └── go.mod
├── frontend/
│   ├── src/
│   │   ├── api/                    # fetch-based API client (calculator.ts)
│   │   ├── components/             # Calculator.tsx (+ CSS module)
│   │   ├── hooks/                  # useCalculator.ts, validation.ts
│   │   ├── types/                  # Shared TS types matching the API contract
│   │   └── pages/                  # CalculatorPage.tsx
│   ├── Dockerfile
│   ├── nginx.conf
│   └── package.json
├── docker-compose.yml
├── GIT_HISTORY.md
└── README.md
```

## Installation & Running

### Prerequisites

- Go 1.22+
- Node.js 20+
- Docker & Docker Compose (optional, for containerized run)

### Backend

```bash
cd backend
go mod download
go run ./cmd/server
# Server listening on :8080 (override with PORT env var)
```

### Frontend

```bash
cd frontend
npm install
cp .env.example .env   # points at http://localhost:8080 by default
npm run dev
# App available at http://localhost:5173
```

### Running Everything with Docker

```bash
docker compose up --build
```

This builds and starts both services:
- Backend API → `http://localhost:8080`
- Frontend (Nginx) → `http://localhost:5173`

## Running Tests

### Backend

```bash
cd backend
go test ./... -v
go test ./... -cover
```

### Frontend

```bash
cd frontend
npm test              # single run
npm run test:watch    # watch mode
npm run test:coverage # with coverage report
```

All 23 frontend tests and the full backend test suite (calculator
operations, service validation, and HTTP handler integration tests) pass.

## API Documentation

### `POST /api/calculate`

**Request body**

| Field       | Type     | Required                        | Description                                  |
|-------------|----------|----------------------------------|-----------------------------------------------|
| `operation` | string   | yes                              | One of: `add`, `subtract`, `multiply`, `divide`, `power`, `sqrt`, `percentage` |
| `a`         | number   | yes                              | First operand                                 |
| `b`         | number   | yes for binary ops, ignored for `sqrt` | Second operand                       |

**Success response — `200 OK`**

```json
{ "result": 15 }
```

**Error response — `400 Bad Request`**

```json
{ "error": "Division by zero" }
```

### Example Requests

```bash
# Addition
curl -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"add","a":10,"b":5}'
# → {"result":15}

# Square root (unary — "b" omitted)
curl -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"sqrt","a":49}'
# → {"result":7}

# Division by zero
curl -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"operation":"divide","a":5,"b":0}'
# → 400 {"error":"division by zero"}
```

### `GET /api/health`

Returns `200 OK` with `{"status":"ok"}`. Used for container health checks.

## Design Decisions & Tradeoffs

- **Operation registry over a switch statement**: new operations are added
  by writing a pure function and registering it in a map, rather than
  editing a growing switch/if-else chain across multiple files.
- **Pointer fields (`*float64`) for request operands**: distinguishes
  "operand omitted" from "operand is zero," which matters for validation
  (e.g. a missing `b` vs. an intentional `b: 0`).
- **No UI component library**: per the assessment requirements, styling is
  hand-written CSS Modules — a deliberate tradeoff of development speed for
  full control over markup and bundle size.
- **Traditional keypad UI instead of a form**: digits and operators are
  pressed like a physical calculator (chained operations such as
  `2 + 3 × 4 =` work as expected). Every operator press and `=` still calls
  the backend — the frontend never computes a result itself, it only
  tracks which numbers and operation to send next.
- **Chi over Gorilla Mux**: Chi is a lighter-weight, actively maintained
  router with a similar API surface; Gorilla Mux is in maintenance mode.
- **Client-side pre-validation duplicates some backend rules** (e.g.
  division by zero, negative sqrt) so users get instant feedback, but the
  backend re-validates everything independently and is the source of
  truth — the frontend never trusts its own validation as a security
  boundary.
- **DisallowUnknownFields on JSON decoding**: rejects unexpected fields
  early with a clear error rather than silently ignoring typos in the
  request body.

## Future Improvements

- Add a calculation history endpoint/persistence layer (currently stateless).
- Add rate limiting and structured request logging (e.g. via middleware chaining with a request ID).
- Support arbitrary-precision arithmetic for very large numbers (currently `float64`, which has known precision limits).
- Add end-to-end tests (Playwright/Cypress) exercising the full Docker Compose stack.
- Add OpenAPI/Swagger spec generation for the API.
- CI pipeline (GitHub Actions) running backend and frontend test suites on every PR.

## Test Coverage

Coverage reports can be generated with:

```bash
cd backend && go test ./... -cover
cd frontend && npm run test:coverage
```

Backend tests cover all arithmetic operations (including edge cases:
division by zero, negative square roots, overflow, decimals, large
numbers), service-layer validation (missing/invalid operands, unknown
operations), and HTTP handler behavior (malformed JSON, wrong types,
unknown fields, empty bodies). Frontend tests cover rendering, input
validation, loading states, successful and failed API calls, and reset
behavior.
