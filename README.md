# vet-go

A veterinary clinic management system built as Go microservices: clients and
their pets, veterinarians and appointments, medical history (records,
treatments, medications, vaccinations, surgeries) and billing.

```
                         ┌──────────────────────┐
         clients ──────▶ │  API Gateway  :8080  │
                         └──────────┬───────────┘
      ┌─────────────┬──────────────┼──────────────┬─────────────┐
      ▼             ▼              ▼              ▼             ▼
 auth :8081    client :8082  appointment :8083  medical :8084  billing :8085
 users, JWT    clients, pets, vets,             records,       invoices,
               allergies     appointments       treatments,    payments
                                                medications,
                                                vaccinations,
                                                surgeries
      │             │              │              │             │
   auth DB     client DB      appointment DB   medical DB   billing DB
```

Each service owns its data in its own PostgreSQL database. The gateway is
the single entry point and forwards each request to the service that owns
the resource. See [ARCHITECTURE.md](ARCHITECTURE.md) for how the services
work together, and [services/README.md](services/README.md) for every
endpoint.

## Quick start

Requires Docker with Docker Compose.

```bash
cp .env.microservices.example .env   # then set JWT_SECRET_KEY, POSTGRES_PASSWORD, ADMIN_EMAIL and ADMIN_PASSWORD
```

```bash
make start     # build and start the databases, services and gateway
```

```bash
make health    # every service should answer "healthy"
```

`make help` lists the other commands (logs, stop, clean, tests).

## Try it

A short visit through the gateway, with [jq](https://jqlang.github.io/jq/)
to carry IDs from one step to the next. Every route except login needs the
token. There is no public sign-up: auth-service creates the admin account
from `ADMIN_EMAIL` and `ADMIN_PASSWORD` in `.env`, and the admin creates the
other staff accounts.

```bash
API=http://localhost:8080/api/v1
set -a; . ./.env; set +a              # ADMIN_EMAIL and ADMIN_PASSWORD
EMAIL="me-$(date +%s)@example.com"

# Log in as the admin
TOKEN=$(curl -s -X POST $API/auth/login -H 'Content-Type: application/json' \
  -d "{\"email\":\"$ADMIN_EMAIL\",\"password\":\"$ADMIN_PASSWORD\"}" | jq -r .data.token)
AUTH="Authorization: Bearer $TOKEN"

# A receptionist account (roles: admin, veterinarian, receptionist)
curl -s -X POST $API/users -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"email\":\"$EMAIL\",\"password\":\"password123\",\"name\":\"Front Desk\",\"role\":\"receptionist\"}" | jq -r .data.role

# A client and their pet
CLIENT=$(curl -s -X POST $API/clients -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"first_name\":\"Ana\",\"last_name\":\"Lopez\",\"address\":\"12 Main Street\",\"phone\":\"5551234567\",\"email\":\"ana-$EMAIL\"}" \
  | jq -r .data.client_id)
PET=$(curl -s -X POST $API/pets -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"name\":\"Rex\",\"species\":\"Dog\",\"breed\":\"Beagle\",\"client_id\":$CLIENT}" | jq -r .data.pet_id)

# A veterinarian and an appointment in three days
VET=$(curl -s -X POST $API/veterinarians -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"name\":\"Dr. Jane Wilson\",\"email\":\"wilson-$EMAIL\",\"license_number\":\"LIC-$(date +%s)\"}" | jq -r .data.id)
WHEN=$(date -u -d '+3 days' +%Y-%m-%dT10:00:00Z 2>/dev/null || date -u -v+3d +%Y-%m-%dT10:00:00Z)
curl -s -X POST $API/appointments -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"pet_id\":$PET,\"client_id\":$CLIENT,\"veterinarian_id\":$VET,\"appointment_date\":\"$WHEN\",\"reason\":\"Annual checkup\"}" \
  | jq '.data | {id, status, appointment_date}'

# Medical history: a record, then a vaccination due next month
TODAY=$(date -u +%Y-%m-%dT%H:%M:%SZ)
RECORD=$(curl -s -X POST $API/medical-records -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"pet_id\":$PET,\"date\":\"$TODAY\",\"chief_complaint\":\"Annual checkup\",\"diagnosis\":\"Healthy\"}" | jq -r .data.id)
DUE=$(date -u -d '+30 days' +%Y-%m-%dT00:00:00Z 2>/dev/null || date -u -v+30d +%Y-%m-%dT00:00:00Z)
curl -s -X POST $API/vaccinations -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"pet_id\":$PET,\"medical_record_id\":$RECORD,\"vaccine_name\":\"Rabies\",\"next_due_date\":\"$DUE\"}" \
  | jq '.data | {id, status, next_due_date}'

# Bill the visit: the total is computed from the items
curl -s -X POST $API/invoices -H "$AUTH" -H 'Content-Type: application/json' \
  -d "{\"client_id\":$CLIENT,\"pet_id\":$PET,\"issue_date\":\"$TODAY\",\"due_date\":\"$DUE\",
       \"items\":[{\"description\":\"Checkup\",\"item_type\":\"consultation\",\"quantity\":1,\"unit_price\":60}]}" \
  | jq '.data | {id, total_amount, status}'
```

To explore every endpoint, import [postman_collection.json](postman_collection.json)
into Postman: it walks the whole API in order, storing the token and the
IDs it creates as it goes.

## Testing

```bash
make test           # unit tests of every service
```

```bash
make test-e2e       # end-to-end test through the gateway (stack must be running)
```

```bash
make test-postman   # run the whole Postman collection (stack running, needs Node.js)
```

Without Docker, `make test-e2e-local` starts every service as a local
process against a PostgreSQL server and runs the end-to-end test; see
[services/e2e/run_local.sh](services/e2e/run_local.sh).

## Repository layout

```
services/
├── shared/                # JWT, errors, responses, logging, HTTP client
├── auth-service/          # each service: domain, application,
├── client-service/        #   infrastructure, controllers, routes,
├── appointment-service/   #   its own go.mod and Dockerfile
├── medical-service/
├── billing-service/
├── api-gateway/           # routing, CORS, circuit breaker per service
└── e2e/                   # end-to-end test of the whole system
scripts/                   # generator for postman_collection.json
docker-compose.microservices.yml
```

## Contributing

See [AGENTS.md](AGENTS.md) for conventions, commands and how to add an
endpoint or a service.

## License

BSD 3-Clause, see [LICENSE](LICENSE).
