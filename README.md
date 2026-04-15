# TaskFlow

A full-stack task management system where users can register, log in, create projects, and manage tasks with a Kanban board interface. Built with Go, React, and PostgreSQL, fully containerized with Docker.

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.25, chi v5 (router), pgx v5 (Postgres driver), golang-jwt v5, bcrypt, slog |
| Frontend | React 19, TypeScript, Vite 8, Tailwind CSS 4, shadcn/ui (Base UI), TanStack Query, React Router, dnd-kit |
| Database | PostgreSQL 16 |
| Tooling | Bun (package manager), Docker (multi-stage builds), golang-migrate |

---

## Architecture Decisions

### Backend

- **chi router**: Lightweight, idiomatic Go HTTP router with middleware support. No heavy framework overhead.
- **pgx (not an ORM)**: Direct SQL for full control over queries, performance, and schema. Avoids magic and makes debugging straightforward.
- **Layered architecture**: handler, service, and repository separation. Handlers parse HTTP, services contain business logic, repositories talk to the database. Each layer is independently testable.
- **golang-migrate**: File-based migrations run automatically on server startup. Both up and down migrations included for every schema change.
- **slog with JSON output**: Structured logging to stdout, easy to pipe into any log aggregator.
- **Graceful shutdown**: Server listens for SIGTERM/SIGINT, drains in-flight requests with a 10 second timeout before stopping.

### Frontend

- **shadcn/ui (Base UI)**: Unstyled accessible primitives with full control over styling via Tailwind. No opinionated design system to fight against.
- **TanStack Query**: Server state management with caching, background refetching, and optimistic updates for task status changes.
- **dnd-kit**: Drag and drop library for the Kanban board. Tasks can be dragged between status columns, with immediate UI updates and backend sync.
- **Sheet (side panel) for task editing**: Keeps context visible while editing, instead of covering the board with a modal.

### Tradeoffs

- **No WebSocket/SSE**: Real-time updates are not implemented. Multiple users editing simultaneously will see stale data until a refresh or re-fetch. Chose to invest time in polish and drag and drop instead.
- **Owner-only project delete**: Simplified authorization. A more complete system would have role-based access (admin, member, viewer).
- **Single JWT, no refresh token**: Simpler auth flow. A production system would use short-lived access tokens with a refresh token rotation.

---

## Running Locally

Prerequisites: Docker and Docker Compose installed.

```bash
git clone https://github.com/vanshavenger/taskflow
cd taskflow
cp .env.example .env
docker compose up
```

That's it. Once all three containers are healthy:

- **App:** [http://localhost:3000](http://localhost:3000)
- **API:** [http://localhost:8080](http://localhost:8080)
- **Database:** `localhost:5432`

To run in the background: `docker compose up -d`
To rebuild after code changes: `docker compose up --build -d`
To stop: `docker compose down`

---

## Running Migrations

Migrations run **automatically** when the backend container starts. No manual steps required.

The backend uses `golang-migrate` and reads migration files from `/app/migrations/` inside the container. On each startup it applies any pending migrations and loads seed data.

Migration files are located in `backend/migrations/`:

| File | Description |
|------|-------------|
| `001_create_users` | Users table with uuid-ossp |
| `002_create_projects` | Projects table with owner FK |
| `003_create_tasks` | Tasks table with status/priority enums, FKs to project and user |

Each migration has both `.up.sql` and `.down.sql` files.

---

## Test Credentials

Seed data is loaded automatically. Log in with:

```
Email:    test@example.com
Password: password123
```

A second test user is also available:

```
Email:    jane@example.com
Password: password123
```

The seed includes 3 projects and 10+ tasks across different statuses and priorities.

---

## Running Tests

Integration tests run against a live PostgreSQL database. Make sure the Docker containers are running first:

```bash
docker compose up -d
cd backend
DATABASE_URL="postgres://taskflow:taskflow_secret@localhost:5432/taskflow?sslmode=disable" go test -v ./cmd/server/
```

The test suite includes **20 integration tests** covering:

| Category | Tests |
|----------|-------|
| **Auth** | Register success, duplicate email, validation (5 cases), login success, invalid password, nonexistent user |
| **Middleware** | No token returns 401, invalid token returns 401 |
| **Projects** | Full CRUD, create validation, update/delete forbidden (403), not found (404) |
| **Tasks** | Full CRUD, create/update validation, status filter, assignee filter, delete forbidden (403) |
| **Stats** | Task counts by status (bonus) |
| **Users** | List users, no passwords in response |

---

## API Reference

All endpoints return `Content-Type: application/json`. Non-auth endpoints require `Authorization: Bearer <token>`.

### Authentication

**POST `/auth/register`**
```json
// Request
{ "name": "Jane Doe", "email": "jane@example.com", "password": "secret123!" }

// Response 201
{ "token": "<jwt>", "user": { "id": "uuid", "name": "Jane Doe", "email": "jane@example.com" } }
```

**POST `/auth/login`**
```json
// Request
{ "email": "test@example.com", "password": "password123" }

// Response 200
{ "token": "<jwt>", "user": { "id": "uuid", "name": "Test User", "email": "test@example.com" } }
```

### Projects

**GET `/projects`** supports `?page=&limit=`
```json
// Response 200
{ "projects": [{ "id": "uuid", "name": "Website Redesign", "description": "Q2 project", "owner_id": "uuid", "created_at": "2026-04-01T10:00:00Z" }] }
```

**POST `/projects`**
```json
// Request
{ "name": "New Project", "description": "Optional" }
// Response 201
{ "id": "uuid", "name": "New Project", "description": "Optional", "owner_id": "uuid", "created_at": "..." }
```

**GET `/projects/:id`**
```json
// Response 200
{ "id": "uuid", "name": "...", "description": "...", "owner_id": "uuid", "tasks": [{ "id": "uuid", "title": "...", "status": "todo", "priority": "high", ... }] }
```

**PATCH `/projects/:id`** (owner only)
```json
// Request
{ "name": "Updated Name", "description": "Updated" }
// Response 200: updated project object
```

**DELETE `/projects/:id`** (owner only) returns `204 No Content`

**GET `/projects/:id/stats`** (bonus)
```json
// Response 200
{ "by_status": { "todo": 3, "in_progress": 2, "done": 1 }, "by_assignee": { "uuid": 4, "unassigned": 2 } }
```

### Tasks

**GET `/projects/:id/tasks`** supports `?status=`, `?assignee=`, `?page=`, `?limit=`
```json
// Response 200
{ "tasks": [{ "id": "uuid", "title": "Design homepage", "status": "in_progress", "priority": "high", "assignee_id": "uuid", "due_date": "2026-04-15", ... }] }
```

**POST `/projects/:id/tasks`**
```json
// Request
{ "title": "New task", "description": "...", "priority": "medium", "assignee_id": "uuid", "due_date": "2026-04-20" }
// Response 201: created task object
```

**PATCH `/tasks/:id`** (all fields optional)
```json
// Request
{ "title": "Updated", "status": "done", "priority": "low", "assignee_id": "uuid", "due_date": "2026-04-25" }
// Response 200: updated task object
```

**DELETE `/tasks/:id`** (project owner or task creator) returns `204 No Content`

### Users

**GET `/users`**
```json
// Response 200
{ "users": [{ "id": "uuid", "name": "Test User", "email": "test@example.com" }] }
```

### Error Responses

```json
// 400 Validation error
{ "error": "validation failed", "fields": { "email": "is required" } }

// 401 Unauthenticated
{ "error": "unauthorized" }

// 403 Forbidden
{ "error": "forbidden" }

// 404 Not found
{ "error": "not found" }
```

---

## What You'd Do With More Time

- **Refresh tokens**: Short-lived access tokens (15 min) with httpOnly refresh token rotation for better security.
- **RSA JWT signing**: Replace symmetric HMAC signing with RS256 asymmetric keys. This allows a separate validation server to verify tokens using only the public key, without needing access to the signing secret. Enables a microservices architecture where an auth server signs tokens and other services independently validate them.
- **WebSocket/SSE**: Real-time task updates when another user changes a task. Would use a pub/sub model with goroutines.
- **Role-based access**: Project members with roles (admin, editor, viewer) instead of just owner/everyone.
- **File attachments**: Task attachments stored in S3/MinIO with presigned URLs.
- **Task comments**: Threaded discussion on tasks.
- **Activity log**: Audit trail of who changed what and when.
- **Search**: Full-text search across tasks and projects using PostgreSQL `tsvector`.
- **CI/CD pipeline**: GitHub Actions for lint, test, build, and deploy on push.
- **Rate limiting**: Per-user API rate limits to prevent abuse.
- **Input sanitization**: Although Go's pgx uses parameterized queries (preventing SQL injection), adding explicit input length limits and sanitization at the handler level would be defense in depth.
