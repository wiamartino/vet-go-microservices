# Veterinary Management System - Microservices

This directory contains the microservices architecture for the veterinary management system.

## Architecture Overview

The system is split into 6 microservices plus an API Gateway:

### Services

1. **Auth Service** (Port 8081) - Authentication and authorization
2. **Client Service** (Port 8082) - Client and pet management
3. **Appointment Service** (Port 8083) - Appointments and veterinarians
4. **Medical Service** (Port 8084) - Medical records, treatments, medications
5. **Billing Service** (Port 8085) - Invoices and payments
6. **API Gateway** (Port 8080) - Request routing and orchestration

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

### API Gateway Endpoints

All requests go through the API Gateway at `http://localhost:8080`

#### Authentication

```
POST /api/v1/auth/register     - Register new user
POST /api/v1/auth/login        - Login and get JWT token
POST /api/v1/auth/refresh      - Refresh JWT token
```

#### Clients

```
GET    /api/v1/clients         - List all clients
GET    /api/v1/clients/:id     - Get client by ID
POST   /api/v1/clients         - Create client
PUT    /api/v1/clients/:id     - Update client
DELETE /api/v1/clients/:id     - Delete client
```

#### Pets

```
GET    /api/v1/pets            - List all pets
GET    /api/v1/pets/:id        - Get pet by ID
POST   /api/v1/pets            - Create pet
PUT    /api/v1/pets/:id        - Update pet
DELETE /api/v1/pets/:id        - Delete pet
```

#### Appointments

```
GET    /api/v1/appointments            - List all appointments
GET    /api/v1/appointments/:id        - Get appointment by ID
POST   /api/v1/appointments            - Create appointment
PUT    /api/v1/appointments/:id        - Update appointment
DELETE /api/v1/appointments/:id        - Delete appointment
```

#### Veterinarians

```
GET    /api/v1/veterinarians           - List all veterinarians
GET    /api/v1/veterinarians/:id       - Get veterinarian by ID
POST   /api/v1/veterinarians           - Create veterinarian
PUT    /api/v1/veterinarians/:id       - Update veterinarian
```

#### Medical Records

```
GET    /api/v1/medical-records         - List all medical records
GET    /api/v1/medical-records/:id     - Get medical record by ID
POST   /api/v1/medical-records         - Create medical record
PUT    /api/v1/medical-records/:id     - Update medical record
DELETE /api/v1/medical-records/:id     - Delete medical record
```

#### Invoices

```
GET    /api/v1/invoices                - List all invoices
GET    /api/v1/invoices/:id            - Get invoice by ID
POST   /api/v1/invoices                - Create invoice
PUT    /api/v1/invoices/:id            - Update invoice
DELETE /api/v1/invoices/:id            - Delete invoice
```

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
# Test individual service
cd services/auth-service
go test ./...

# Integration testing
# Make sure services are running
docker-compose -f docker-compose.microservices.yml up -d
# Run integration tests
go test ./tests/integration/...
```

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

Apache 2.0
