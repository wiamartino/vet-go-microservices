# Architecture

vet-go is five services behind an API gateway. Each service owns one part of
the clinic's data, keeps it in its own PostgreSQL database, and is built,
tested and deployed on its own (its own Go module and Dockerfile).

| Service | Port | Owns | Database |
|---|---|---|---|
| api-gateway | 8080 | nothing: routes requests | none |
| auth-service | 8081 | users, login, JWTs | auth_service_db |
| client-service | 8082 | clients, pets, allergies | client_service_db |
| appointment-service | 8083 | veterinarians, appointments | appointment_service_db |
| medical-service | 8084 | medical records, treatments, medications, vaccinations, surgeries | medical_service_db |
| billing-service | 8085 | invoices, payments | billing_service_db |

`services/shared` is a library module (not a service) with the JWT, error,
response, logging and HTTP client helpers the services share.

## Request path

```
client ──▶ api-gateway ──▶ owning service ──▶ its database
                               │
                               ├──▶ auth-service: validate the token
                               └──▶ other services: check referenced records
```

**Gateway.** Matches the path prefix (`/api/v1/clients`, `/api/v1/surgeries`,
...) to the owning service and forwards the request unchanged, headers
included. Sub-resources of clients and pets go to the service that owns
them: `/pets/:id/medical-records`, `/pets/:id/vaccinations` and
`/pets/:id/surgeries` go to medical-service, `/pets/:id/appointments` and
`/clients/:id/appointments` to appointment-service, `/pets/:id/invoices` and
`/clients/:id/invoices` to billing-service. Each service has a circuit
breaker: an unreachable service answers 502, and after repeated failures the
gateway answers 503 at once for a while instead of waiting. The gateway
handles CORS (`CORS_ORIGINS`) and does not authenticate requests itself.

**Authentication.** auth-service issues HS256 JWTs carrying the user ID,
email, role and expiry. Every other service checks the bearer token on each
request by calling auth-service's `GET /api/v1/auth/validate`.
Self-registration always creates role `user`.

## Data ownership and references

A service stores only the IDs of records owned by other services, and checks
them over HTTP when a request refers to them, forwarding the caller's token:

| Service | Checks | In |
|---|---|---|
| appointment-service | the pet exists and belongs to the client | client-service |
| medical-service | the pet exists; the veterinarian exists | client-service, appointment-service |
| billing-service | the client and pet exist, and the pet is the client's | client-service |

A missing record is a 400 to the caller. If the owning service can't be
reached the request fails with 502, so no reference is stored unchecked.

Within a service, consistency is enforced locally: a client with pets, a
veterinarian with appointments and an invoice with payments can't be deleted
(409); deleting a pet deletes its allergies; deleting a medical record
deletes its treatments and medications and unlinks its vaccinations and
surgeries.

## Error responses

Services answer `{"status": "error", "message": ...}` (billing:
`{"success": false, "message": ...}`) with a status that says what went
wrong: 400 invalid input or a reference to a missing record, 401 missing or
invalid token, 404 the addressed record doesn't exist, 409 the change
conflicts with the record's state, 502/503 a service couldn't be reached.
Unexpected failures are logged and answered with a generic 500.

## Configuration

Every service reads its settings from the environment; see
`docker-compose.microservices.yml` and each service's `.env.example`.
`JWT_SECRET_KEY` and `POSTGRES_PASSWORD` have no defaults: compose refuses to
start without them (see `.env.microservices.example`). Schemas are created
and upgraded by GORM migrations when each service starts.

## Known limitations

- **Auth on every request.** Each protected request costs a call to
  auth-service, so if auth-service is down every protected route fails. The
  shared JWT package could validate tokens locally instead.
- **No cross-service clean-up.** Deleting a pet leaves its appointments,
  medical records and invoices in the other services. Fixing this needs
  events between services (for example a "pet deleted" message) or
  clean-up calls.
- **No role-based authorization.** Any logged-in user can read or change
  any record; the role in the token isn't checked yet.
- **Inconsistent success responses.** Billing wraps responses as
  `{"success": ..., "data": ...}` and answers deletes with 200, where the
  other services use `{"status": ..., "data": ...}` and 204.
