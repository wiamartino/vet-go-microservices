# Veterinary Management System - Microservices

This directory contains the microservices architecture for the veterinary management system.

## Architecture Overview

The system is split into 5 microservices behind an API Gateway:

### Services

1. **Auth Service** (Port 8081) - Staff accounts, roles, login and JWT tokens
2. **Client Service** (Port 8082) - Clients, pets and allergies
3. **Appointment Service** (Port 8083) - Appointments and veterinarians
4. **Medical Service** (Port 8084) - Medical records, treatments, medications, vaccinations and surgeries
5. **Billing Service** (Port 8085) - Invoices and payments

The **API Gateway** (Port 8080) is the single entry point: it forwards each
request to the service that owns the resource.

### Databases

Each service has its own PostgreSQL database:
- Auth DB (Port 5432)
- Client DB (Port 5433)
- Appointment DB (Port 5434)
- Medical DB (Port 5435)
- Billing DB (Port 5436)

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.24+ (for local development)

### Running with Docker Compose

Compose requires `JWT_SECRET_KEY` and `POSTGRES_PASSWORD`; there are no
built-in defaults. Copy `.env.microservices.example` to `.env` in the
repository root and fill them in (or export them in your shell).

```bash
# Build and start all services
docker-compose -f docker-compose.microservices.yml up --build

# Start in detached mode
docker-compose -f docker-compose.microservices.yml up -d

# Stop all services
docker-compose -f docker-compose.microservices.yml down

# Stop and remove volumes (clean database)
docker-compose -f docker-compose.microservices.yml down -v

# View logs
docker-compose -f docker-compose.microservices.yml logs -f

# View logs for specific service
docker-compose -f docker-compose.microservices.yml logs -f auth-service
```

### Running Locally (Development)

Each service can be run independently for development:

```bash
# Run Auth Service
cd services/auth-service
cp .env.example .env
# Edit .env with your configuration
go run main.go

# Run Client Service
cd services/client-service
cp .env.example .env
go run main.go

# Similar for other services...
```

## API Documentation

All requests go through the API Gateway at `http://localhost:8080`. Every
route except login needs an `Authorization: Bearer <token>` header; the
token comes from login. Accounts are for clinic staff only and carry one
role: `admin`, `veterinarian` or `receptionist`. Every role can read
everything; what each may change is listed in ARCHITECTURE.md
(Authorization). A forbidden request answers 403.

Every service, and the gateway itself, answers in the same shape. Success:
`{"status": "success", "data": ...}`, with 201 for creates and 204 (no body)
for deletes. Errors: `{"status": "error", "code": ..., "message": ...}`,
with a status that says what went
wrong: 400 invalid input or a reference to a record that doesn't exist, 401
missing or invalid token, 403 the role may not do this, 404 the addressed record doesn't exist, 409 the
change conflicts with the record's state, 502 another service couldn't be
reached.

#### Authentication (auth-service)

```
POST   /api/v1/auth/login                 Log in and get a JWT
POST   /api/v1/auth/refresh               New JWT with the account's current role
GET    /api/v1/auth/validate              Check a token
```

#### Staff accounts (auth-service, admin only)

```
GET    /api/v1/users                      List accounts
GET    /api/v1/users/:id                  Get an account
POST   /api/v1/users                      Create (role defaults to receptionist; duplicate email: 409)
PATCH  /api/v1/users/:id/role             Change role, body {"role": ...} (last admin: 409)
DELETE /api/v1/users/:id                  Delete (own account or last admin: 409)
```

The first admin is created at start-up from `ADMIN_EMAIL` and
`ADMIN_PASSWORD`. There is no public sign-up.

#### Clients, pets and allergies (client-service)

```
GET    /api/v1/clients                    List clients
GET    /api/v1/clients/:id                Get a client
POST   /api/v1/clients                    Create (email must be unique: 409)
PUT    /api/v1/clients/:id                Update
DELETE /api/v1/clients/:id                Delete (409 while the client has pets)
GET    /api/v1/clients/:id/pets           A client's pets

GET    /api/v1/pets                       List pets
GET    /api/v1/pets/:id                   Get a pet
POST   /api/v1/pets                       Create (client must exist: 400)
PUT    /api/v1/pets/:id                   Update
DELETE /api/v1/pets/:id                   Delete, with its allergies; the other services then delete its
                                          appointments, medical history and unpaid invoices
                                          (409 while any invoice has payments; 502 if billing is down)
GET    /api/v1/pets/:id/allergies         A pet's allergies
GET    /api/v1/pets/:id/allergies/active  A pet's active allergies

GET    /api/v1/allergies                  List allergies
GET    /api/v1/allergies/:id              Get an allergy
GET    /api/v1/allergies/severity?severity=mild|moderate|severe|fatal
POST   /api/v1/allergies                  Create
PUT    /api/v1/allergies/:id              Update
PATCH  /api/v1/allergies/:id/deactivate   Mark resolved
PATCH  /api/v1/allergies/:id/reactivate   Mark active again
DELETE /api/v1/allergies/:id              Delete
```

#### Appointments and veterinarians (appointment-service)

```
GET    /api/v1/appointments               List appointments
GET    /api/v1/appointments/:id           Get an appointment
GET    /api/v1/appointments/range?start=<RFC3339>&end=<RFC3339>
GET    /api/v1/appointments/status?status=<status>
POST   /api/v1/appointments               Book (future date, active vet, pet of that client)
PUT    /api/v1/appointments/:id           Update (409 once completed, cancelled or no-show)
PATCH  /api/v1/appointments/:id/status    Change status
DELETE /api/v1/appointments/:id           Delete
GET    /api/v1/pets/:id/appointments      A pet's appointments
GET    /api/v1/clients/:id/appointments   A client's appointments

GET    /api/v1/veterinarians              List veterinarians
GET    /api/v1/veterinarians/active       Active veterinarians
GET    /api/v1/veterinarians/specialty?specialty=<name>
GET    /api/v1/veterinarians/:id          Get a veterinarian
POST   /api/v1/veterinarians              Create (email and license unique: 409)
PUT    /api/v1/veterinarians/:id          Update
DELETE /api/v1/veterinarians/:id          Delete (409 with appointments: deactivate instead)
GET    /api/v1/veterinarians/:id/appointments
```

#### Medical history (medical-service)

```
GET    /api/v1/medical-records            List records
GET    /api/v1/medical-records/:id        Get a record with its treatments, medications, vaccinations, surgeries
POST   /api/v1/medical-records            Create (pet must exist: 400)
PUT    /api/v1/medical-records/:id        Update
DELETE /api/v1/medical-records/:id        Delete with its treatments and medications;
                                          linked vaccinations and surgeries are kept, unlinked
GET    /api/v1/pets/:id/medical-records   A pet's records

GET|POST        /api/v1/treatments        List / create (on an existing medical record)
GET|PUT|DELETE  /api/v1/treatments/:id
GET|POST        /api/v1/medications       List / create (on an existing medical record)
GET|PUT|DELETE  /api/v1/medications/:id

GET    /api/v1/vaccinations               List vaccinations
GET    /api/v1/vaccinations/:id           Get a vaccination
GET    /api/v1/vaccinations/due?days=30   Scheduled and due within N days (overdue included)
GET    /api/v1/vaccinations/overdue       Scheduled and past due
POST   /api/v1/vaccinations               Schedule (pet must exist)
PUT    /api/v1/vaccinations/:id           Update details (status is kept)
PATCH  /api/v1/vaccinations/:id/complete  Record as given: {"veterinarian_id", "side_effects"}
PATCH  /api/v1/vaccinations/:id/cancel    Cancel a scheduled vaccination
DELETE /api/v1/vaccinations/:id           Delete
GET    /api/v1/pets/:id/vaccinations      A pet's vaccinations

GET    /api/v1/surgeries                  List surgeries
GET    /api/v1/surgeries/:id              Get a surgery
GET    /api/v1/surgeries/status?status=scheduled|in_progress|completed|cancelled
GET    /api/v1/surgeries/scheduled?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD   (both days inclusive)
POST   /api/v1/surgeries                  Schedule (pet and veterinarian must exist)
PUT    /api/v1/surgeries/:id              Update details (status is kept)
PATCH  /api/v1/surgeries/:id/start        scheduled -> in_progress
PATCH  /api/v1/surgeries/:id/complete     -> completed: {"post_op_care", "complications"}
PATCH  /api/v1/surgeries/:id/cancel       Cancel one that isn't completed
DELETE /api/v1/surgeries/:id              Delete
GET    /api/v1/pets/:id/surgeries         A pet's surgeries
```

#### Billing (billing-service)

```
GET    /api/v1/invoices                   List invoices
GET    /api/v1/invoices/:id               Get an invoice with items and payments
GET    /api/v1/invoices/status/:status    Invoices in a status
GET    /api/v1/invoices/overdue           Unpaid invoices past their due date
POST   /api/v1/invoices                   Create (client and pet must exist; at least one item;
                                          totals are computed from the items)
PUT    /api/v1/invoices/:id               Update due_date, notes, appointment_id, items
PATCH  /api/v1/invoices/:id/cancel        Cancel
DELETE /api/v1/invoices/:id               Delete (409 once it has payments: cancel instead)
GET    /api/v1/invoices/:id/payments      An invoice's payments
GET    /api/v1/clients/:id/invoices       A client's invoices
GET    /api/v1/pets/:id/invoices          A pet's invoices

GET|POST        /api/v1/payments          List / record (can't exceed the balance)
GET|PUT|DELETE  /api/v1/payments/:id
```

### How the services depend on each other

Records owned by another service are checked over HTTP when they're
referenced, forwarding the caller's token:

- appointment-service asks client-service that the pet exists and belongs to the client
- medical-service asks client-service for pets and appointment-service for veterinarians
- billing-service asks client-service for the client and pet

If the owning service can't be reached, the request fails with 502 rather
than storing a reference that was never checked.

## Health Checks

Each service exposes a health endpoint:

```
GET /health
```

Example:
```bash
curl http://localhost:8081/health  # Auth Service
curl http://localhost:8082/health  # Client Service
curl http://localhost:8083/health  # Appointment Service
curl http://localhost:8084/health  # Medical Service
curl http://localhost:8085/health  # Billing Service
curl http://localhost:8080/health  # API Gateway
```

## Service Communication

Services communicate via HTTP/REST:

- **Synchronous**: HTTP requests for real-time data
- **Circuit Breaker**: Implemented using sony/gobreaker
- **Retry Logic**: Built into HTTP client

## Development

### Adding a New Service

1. Create service directory in `services/`
2. Copy structure from existing service (e.g., auth-service)
3. Implement domain, application, infrastructure, controllers
4. Add database to docker-compose.microservices.yml
5. Add service to docker-compose.microservices.yml
6. Update API Gateway routes

### Testing

```bash
# Unit tests of every service
make test

# End-to-end test of the whole system through the gateway, against the
# running compose stack
docker-compose -f docker-compose.microservices.yml up -d
make test-e2e

# Or without Docker: runs every service as a local process against a
# PostgreSQL server (PGHOST/PGPORT/PGUSER/PGPASSWORD), then the same test
make test-e2e-local
```

The end-to-end test (`services/e2e`) walks through a clinic visit: admin
login, client and pet, allergies, a veterinarian and an appointment, a
medical record with treatments and medications, a vaccination and a surgery
through their workflows, and an invoice paid in full. It checks the
cross-service lookups and the deletion rules along the way. A second test
creates a receptionist and a veterinarian and checks what each role may do.

### Monitoring

Each service logs in JSON format. Use centralized logging:

```bash
# View all logs
docker-compose -f docker-compose.microservices.yml logs -f

# Filter by service
docker-compose -f docker-compose.microservices.yml logs -f auth-service
```

## Deployment

### Production Checklist

- [ ] Change JWT_SECRET_KEY in all services
- [ ] Use strong database passwords
- [ ] Enable TLS/SSL
- [ ] Set up reverse proxy (nginx)
- [ ] Configure firewall rules
- [ ] Set up monitoring (Prometheus + Grafana)
- [ ] Set up centralized logging (ELK stack)
- [ ] Implement distributed tracing (Jaeger)
- [ ] Set up CI/CD pipeline
- [ ] Configure auto-scaling

### Kubernetes Deployment

See `k8s/` directory for Kubernetes manifests (coming soon).

## Troubleshooting

### Service won't start

```bash
# Check logs
docker-compose -f docker-compose.microservices.yml logs service-name

# Check if database is ready
docker-compose -f docker-compose.microservices.yml ps

# Restart service
docker-compose -f docker-compose.microservices.yml restart service-name
```

### Database connection issues

```bash
# Check database logs
docker-compose -f docker-compose.microservices.yml logs auth-db

# Verify database is healthy
docker-compose -f docker-compose.microservices.yml ps
```

### Port conflicts

```bash
# Check what's using the port
lsof -i :8080

# Change port in docker-compose.microservices.yml
```

## License

BSD 3-Clause, see [LICENSE](../LICENSE).
