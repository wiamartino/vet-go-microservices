# Agent Guidelines for vet-go

Guidelines for AI coding agents working on the vet-go veterinary clinic
system. Read [ARCHITECTURE.md](ARCHITECTURE.md) first: it says which service
owns what and how the services talk to each other.

## Project overview

Five Go services behind an API gateway, each with its own PostgreSQL
database, all under `services/`:

| Directory | Port | Go module |
|---|---|---|
| `api-gateway` | 8080 | `api-gateway` |
| `auth-service` | 8081 | `github.com/vet-go/auth-service` |
| `client-service` | 8082 | `github.com/vet-go/client-service` |
| `appointment-service` | 8083 | `github.com/vet-go/appointment-service` |
| `medical-service` | 8084 | `github.com/vet-go/medical-service` |
| `billing-service` | 8085 | `billing-service` |
| `shared` | library | `github.com/vet-go/shared` |
| `e2e` | test only | `vet-go-e2e` |

Every directory is its own Go module (Go 1.24). Services use `shared`
through a `replace github.com/vet-go/shared => ../shared` directive. A
service must never import another service's packages: it reaches other
services over HTTP only.

Stack: Gin, GORM with PostgreSQL, JWT (golang-jwt v5), logrus,
sony/gobreaker in the gateway, Swagger comments on handlers.

## Commands

Run from the repository root:

```bash
make help            # list every target
make start           # build and start the stack with Docker Compose (needs .env)
make stop            # stop it
make health          # check every service's /health
make test            # unit tests of every service, with -race
make test-e2e        # end-to-end test through the gateway (stack running)
make test-e2e-local  # end-to-end test with services as local processes (needs PostgreSQL)
make test-postman    # run postman_collection.json with newman (stack running)
make vet             # go vet in every module
make lint            # staticcheck in every module (if installed)
make fmt             # gofmt every module
make tidy            # go mod tidy in every module
make postman         # regenerate postman_collection.json
```

Before `make start`, copy `.env.microservices.example` to `.env` and set
`JWT_SECRET_KEY`, `POSTGRES_PASSWORD`, `ADMIN_EMAIL` and `ADMIN_PASSWORD`;
compose refuses to start without them. auth-service creates that admin
account at start-up; log in with it (there is no public sign-up).

To work on one service, run commands inside its directory:

```bash
cd services/client-service
go build ./...
go test ./... -race
go test ./application -run TestPetService -v
```

`make test-e2e-local` reads `PGHOST`, `PGPORT`, `PGUSER` and `PGPASSWORD`
(see `services/e2e/run_local.sh`); it creates the five databases itself.

Before finishing a change, run `make fmt vet lint test`. If the change
touches routes or behaviour across services, also run an end-to-end test.

## Service layout

Every service follows the same clean-architecture layout:

```
services/<name>/
├── domain/           # entities, repository interfaces, ErrNotFound
├── application/      # business rules; ServiceError; *_test.go
├── infrastructure/
│   ├── database/     # connection and migrations
│   └── repositories/ # GORM implementations of the domain interfaces
├── controllers/      # Gin handlers; respondError helper
├── middlewares/      # auth: local token check via shared/auth
├── routes/           # route registration
├── main.go           # wiring: config, DB, repositories, services, routes
├── Dockerfile
└── .env.example
```

billing-service keeps each layer in a single file (`services.go`,
`controllers.go`). The gateway has `config/`, `proxy/` (forwarding and
circuit breakers), `middlewares/` (CORS, logging) and `routes/`, and no
database.

## Code conventions

### Imports

Group imports as standard library, external packages, then this service's
and the shared module's packages, separated by blank lines:

```go
import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/vet-go/client-service/application"
	sharedErrors "github.com/vet-go/shared/errors"
	"github.com/vet-go/shared/response"
)
```

### Naming

Snake-case file names (`pet_service.go`), lowercase single-word packages,
PascalCase exported identifiers, camelCase unexported ones.

### Errors

Repositories return `domain.ErrNotFound` when a record doesn't exist.
Services turn business-rule failures into a `ServiceError` carrying the HTTP
status (see `application/errors.go`):

```go
func badRequest(msg string) error // 400: invalid input, or a referenced record is missing
func notFound(msg string) error   // 404: the addressed record doesn't exist
func conflict(msg string) error   // 409: the change conflicts with the record's state

return mapNotFound(err, "pet")    // ErrNotFound → 404
return mapMissingRef(err, "pet")  // ErrNotFound for a referenced record → 400
```

Controllers answer with `respondError(c, err, "Failed to create pet")`, which
sends a `ServiceError` with its status and message, and logs anything else
and answers a generic 500. Never send `err.Error()` of an unexpected error
to the client.

### Responses

Use the helpers in `github.com/vet-go/shared/response`
(`RespondWithSuccess`, `RespondWithCreated`, `RespondWithError`,
`RespondWithAppError`, `RespondWithNoContent`) in every service and in the
gateway, so all responses share one shape: `{"status": "success", "data"}`
or `{"status": "error", "code", "message"}`. Creates answer 201, deletes 204
without a body. Don't write `c.JSON` bodies by hand.

### References to other services

Store only the ID of a record owned by another service. When a request
refers to one, check it over HTTP with the caller's `Authorization` header
forwarded and a timeout set; answer 400 if it doesn't exist and 502 if the
service can't be reached. Never store a reference unchecked.

### Events

When a change in one service must be followed by others (today: a pet is
deleted), publish an event from `services/shared/events` through
client-service's outbox: store the `OutboxMessage`s in the same transaction
as the change and call `Notify()`; never call the other services directly
from the request. Subscribers register a handler for the event type with
`events.Handler`, mounted at `events.Path` behind the auth middleware and
`RequireRole(events.RoleService)`. Handlers must be idempotent (delivery is
at least once) and return an error only when a retry can help. See the
Events section of ARCHITECTURE.md.

### Authorization

Accounts are clinic staff with one role: `admin`, `veterinarian` or
`receptionist` (constants in `services/shared/auth/roles.go`). Every
protected group requires a staff role (`RequireRole(auth.StaffRoles...)`),
so service tokens can't call the public API. Each write route then names
the roles allowed to make it, following the table in ARCHITECTURE.md
(Authorization): deletes are admin only, medical history needs admin or
veterinarian, clients, pets and billing need admin or receptionist. Give a
new route its guard in `routes/routes.go`, and add a case to
`services/e2e/roles_test.go` when it introduces a new rule.

### Updates

Load the existing record, copy only the editable fields from the request,
and save that. Don't `Save()` the struct bound from the request body: it
would reset `created_at` and overwrite associations.

### Logging

Use logrus with fields: `logrus.WithError(err).Error("Failed to create pet")`.

### Swagger

Add Swagger comments (`@Summary`, `@Tags`, `@Param`, `@Success`,
`@Router`, `@Security BearerAuth`) to every handler.

## Testing

- **Unit tests** live next to the code in `application/*_test.go`. They use
  the standard `testing` package with hand-written in-memory fakes of the
  repository interfaces and `httptest` servers for other services. Don't
  add testify or mockery.
- **Gateway tests** (`api-gateway/routes/routes_test.go`) run the gateway
  against fake backends and check which service each path reaches.
- **End-to-end** (`services/e2e`) drives a whole clinic visit through the
  gateway against real databases.
- Prefer table-driven tests. Name a test after the rule it checks.

## Adding an endpoint

1. Add the domain field or repository method, the service logic with its
   `ServiceError`s, the controller handler with Swagger comments, and the
   route.
2. Add unit tests for the business rules.
3. If the path is new to the gateway, route it in
   `api-gateway/routes/routes.go` and add a case to its tests.
4. Add the request to `scripts/generate_postman_collection.py` and run
   `make postman`.
5. Extend `services/e2e/e2e_test.go` when the endpoint is part of a
   cross-service flow.
6. Update `services/README.md` (API reference) and `ARCHITECTURE.md` if
   ownership or references change.

## Adding a service

Copy an existing service's layout; give it its own module, database,
Dockerfile, `.env.example` and port. Add it to
`docker-compose.microservices.yml`, the gateway configuration and routes,
`SERVICE_MODULES` and `health` in the `Makefile`, `services/e2e/run_local.sh`,
and the docs.

## Environment variables

Per service (see each `.env.example`): `SERVER_PORT`, `DB_HOST`, `DB_PORT`,
`DB_USER`, `DB_PASSWORD`, `DB_NAME`, `JWT_SECRET_KEY` (the same secret in
every service: tokens are validated locally) and the URLs of the services it
checks references in. client-service reads `APPOINTMENT_SERVICE_URL`,
`MEDICAL_SERVICE_URL` and `BILLING_SERVICE_URL` to deliver events (and to
ask billing before deleting a pet). auth-service also reads `JWT_ISSUER`,
`JWT_TIMEOUT_HOURS`, and `ADMIN_EMAIL`, `ADMIN_PASSWORD` and `ADMIN_NAME`
(the admin account it creates at start-up if that email has no account). The gateway reads
the service URLs and `CORS_ORIGINS` (comma-separated browser origins; empty
or `*` allows any origin without credentials).

## Key rules

1. A service owns its data: no other service reads its database.
2. No imports between services; share code only through `services/shared`.
3. Dependency injection through constructors; no globals.
4. Return errors, don't panic, except for fatal start-up failures.
5. Keep the gateway thin: routing, CORS and circuit breaking only.
6. Never commit secrets; `.env` files are ignored, `*.example` are tracked.
