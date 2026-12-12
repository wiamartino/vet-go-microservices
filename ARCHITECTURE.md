# Architecture

vet-go is five services behind an API gateway. Each service owns one part of
the clinic's data, keeps it in its own PostgreSQL database, and is built,
tested and deployed on its own (its own Go module and Dockerfile).

| Service | Port | Owns | Database |
|---|---|---|---|
| api-gateway | 8080 | nothing: routes requests | none |
| auth-service | 8081 | staff accounts, roles, login, JWTs | auth_service_db |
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
email, role and expiry. Every service checks the bearer token itself, with
the middleware in `services/shared/auth` and the same `JWT_SECRET_KEY`
auth-service signs with: no call to auth-service is made per request, so
protected routes keep working while auth-service is down (only login,
refresh and account management need it). Tokens are self-contained and can't be revoked
before they expire (`JWT_TIMEOUT_HOURS`, 24 by default).
`GET /api/v1/auth/validate` remains for clients that want to check a token.

**Authorization.** Only clinic staff have accounts, and there is no public
sign-up. At start-up auth-service creates an admin from `ADMIN_EMAIL` and
`ADMIN_PASSWORD` if no account has that email; it never changes an existing
account. The admin manages accounts at `/api/v1/users` (create, list, change
role, delete). Each staff account has one role, and every service checks it
with `RequireRole` from `services/shared/auth` on top of the token check:

| | admin | veterinarian | receptionist |
|---|---|---|---|
| Read anything | yes | yes | yes |
| Clients, pets: create, update | yes | | yes |
| Allergies, appointments: create, update | yes | yes | yes |
| Medical history (records, treatments, medications, vaccinations, surgeries) | yes | yes | |
| Invoices, payments: create, update, cancel | yes | | yes |
| Veterinarian profiles: create, update | yes | | |
| Delete anything | yes | | |
| Staff accounts | yes | | |

A forbidden request answers 403. The role is read from the token, so a role
change applies from the account's next login or token refresh; refresh
reloads the account and refuses deleted ones. The last admin can't be
demoted or deleted (409), and an admin can't delete their own account.
Service tokens (role `service`) are accepted only by the internal events
endpoint.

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

## Events

Deletions that other services must follow are announced with events
(`services/shared/events`). Today there is one: `pet.deleted`, published by
client-service.

**Deleting a pet.** client-service first asks billing-service whether any of
the pet's invoices has payments; if so it refuses with 409, because payment
history must be kept (and with 502 if billing can't be asked). Otherwise it
deletes the pet and its allergies and, in the same database transaction,
stores one `pet.deleted` message per subscriber in its `outbox_messages`
table. The response is 204 at once; the subscribers then delete what they
hold for the pet:

| Subscriber | Deletes |
|---|---|
| appointment-service | the pet's appointments |
| medical-service | its medical records, treatments, medications, vaccinations and surgeries |
| billing-service | its invoices without payments (with their items) |

**Delivery.** A dispatcher in client-service sends each stored message to
`POST /internal/events` on its subscriber, signed with a short-lived service
token (role `service`), right after the deletion and then every few seconds,
retrying failures with exponential back-off (1s, 2s, 4s ... up to 5 minutes)
until the subscriber answers 2xx. Because the message is stored with the
deletion, an event is never lost when a subscriber, or client-service
itself, is down or restarts: the clean-up finishes once the subscriber is
reachable. Delivery is at least once, so handlers are idempotent (deleting
by pet ID twice is harmless). `/internal/events` accepts only service
tokens (403 for users) and isn't routed by the gateway.

Between the 204 and the subscribers' clean-up there is a short window (well
under a second when every service is up) in which the pet's records are
still listed. New records for the pet are refused from the moment it is
deleted, because creating one checks the pet in client-service; only a
create that passed that check just before the deletion could slip in after
the clean-up.

## Responses

Every service and the gateway use the same envelope
(`services/shared/response`). Successes are
`{"status": "success", "data": ...}`, with 201 for creates and 204 without a
body for deletes. Errors are `{"status": "error", "code": ..., "message": ...}`
with a status that says what went wrong: 400 invalid input or a reference to a missing record, 401 missing or
invalid token, 404 the addressed record doesn't exist, 409 the change
conflicts with the record's state, 502/503 a service couldn't be reached.
Unexpected failures are logged and answered with a generic 500.

## Configuration

Every service reads its settings from the environment; see
`docker-compose.microservices.yml` and each service's `.env.example`.
`JWT_SECRET_KEY`, `POSTGRES_PASSWORD`, `ADMIN_EMAIL` and `ADMIN_PASSWORD` have
no defaults: compose refuses to start without them (see `.env.microservices.example`). Schemas are created
and upgraded by GORM migrations when each service starts.

## Known limitations

- **Delivered events are kept.** `outbox_messages` rows stay in
  client-service's database after delivery (one per subscriber per deleted
  pet); nothing prunes them yet.
- **Tokens can't be revoked.** A deleted account's token, or one with a
  role that was since changed, keeps working until it expires
  (`JWT_TIMEOUT_HOURS`); only refresh checks the account again.
