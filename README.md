# go-notify-api

A small Go REST API for user + notification management, built to learn Go by
shipping something real: HTTP handlers, PostgreSQL persistence, a genuine
third-party integration, layered architecture, and a CI pipeline.

Functionally it mirrors the Node.js/TypeScript notification service I
maintain at work — same shape (users, notifications, delivery status,
read receipts), different language, so the design decisions below can be
compared directly against that stack.

## Architecture

```
cmd/api          entrypoint: wiring + HTTP server + graceful shutdown
internal/
  config         env var loading
  database       connection pool + embedded SQL migrations
  models         domain structs
  store          repository pattern: interface + Postgres implementation
  provider       third-party delivery abstraction (ntfy.sh)
  service        business logic that ties store + provider together
  handlers       HTTP request/response handling
  httputil       JSON response helpers
  middleware     request logging
```

Each layer only depends on the interface of the layer below it (`handlers`
depend on `store.UserStore`, not `store.PostgresUserStore`), so tests can
substitute fakes without a mocking framework and without touching a
database or the network.

## Third-party integration

Notifications are delivered via [ntfy.sh](https://ntfy.sh), a free pub/sub
push service — no API key required. POSTing to `https://ntfy.sh/<topic>`
pushes the message to anyone subscribed to that topic (via the ntfy
mobile app, desktop app, or a browser tab at that URL). Delivery is
abstracted behind a `Provider` interface so swapping in a paid provider
(Firebase Cloud Messaging, SendGrid, Twilio) later means adding one file,
not touching handlers or storage.

In production this send step would go through a queue (matching the
BullMQ-based delivery pipeline I run at work) so a slow or down provider
can't block the request thread or lose a notification on a crash. It's
synchronous here to keep the demo's moving parts to a minimum.

## Running it

**Docker Compose (Postgres + API):**
```bash
NTFY_TOPIC=your-topic-name docker compose up --build
```
Subscribe to `https://ntfy.sh/your-topic-name` in a browser tab before
sending a notification to see it arrive live.

**Locally, against Dockerized Postgres:**
```bash
make up            # starts Postgres on localhost:5433
DATABASE_URL="postgres://notify:notify@localhost:5433/notifydb?sslmode=disable" \
NTFY_TOPIC=your-topic-name \
  make run
```

## Testing

```bash
make test              # unit tests: handlers, service, provider — fakes only, no DB/network
make up                # start Postgres for integration tests
make test-integration  # store tests against a real Postgres instance
```

CI (`.github/workflows/ci.yml`) runs `go vet`, a `gofmt` check, `go build`,
unit tests on every push/PR, and a separate job that runs the Postgres
integration tests against a service container.

## API

| Method | Path                          | Description                        |
|--------|-------------------------------|-------------------------------------|
| GET    | `/health`                     | Liveness check                      |
| POST   | `/users`                      | Create a user                       |
| GET    | `/users/{id}`                 | Fetch a user                        |
| POST   | `/notifications`              | Create + send a notification        |
| GET    | `/notifications/{id}`         | Fetch a notification                |
| GET    | `/users/{id}/notifications`   | List a user's notifications         |
| PATCH  | `/notifications/{id}/read`    | Mark a notification as read         |

## What I'd add next

- Push the delivery step onto a queue instead of sending synchronously
- Structured logging (slog) instead of `log.Printf`
- OpenAPI spec + generated client
- Rate limiting on `POST /notifications`
