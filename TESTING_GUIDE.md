# Veterinary Management System - Microservices Testing Guide

## 🎉 Complete! All 6 Microservices Are Ready

You now have a fully functional microservices architecture with:
- ✅ Auth Service (Port 8081)
- ✅ Client Service (Port 8082)
- ✅ Appointment Service (Port 8083)
- ✅ Medical Service (Port 8084)
- ✅ Billing Service (Port 8085)
- ✅ API Gateway (Port 8080) - **NEW!**

## Quick Start

### 1. Start All Services with Docker Compose

```bash
# From project root
docker-compose -f docker-compose.microservices.yml up -d

# Or using the Makefile
make -f Makefile.microservices start
```

This will start:
- 5 PostgreSQL databases
- 6 microservices
- All networking configured

### 2. Check Services are Running

```bash
# Check all containers
docker-compose -f docker-compose.microservices.yml ps

# Check health endpoints
curl http://localhost:8080/health  # API Gateway
curl http://localhost:8081/health  # Auth Service
curl http://localhost:8082/health  # Client Service
curl http://localhost:8083/health  # Appointment Service
curl http://localhost:8084/health  # Medical Service
curl http://localhost:8085/health  # Billing Service
```

### 3. View Logs

```bash
# All services
docker-compose -f docker-compose.microservices.yml logs -f

# Specific service
docker-compose -f docker-compose.microservices.yml logs -f api-gateway
docker-compose -f docker-compose.microservices.yml logs -f auth-service
```

## Testing the Complete Flow

### Step 1: Register a User

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@vetclinic.com",
    "password": "admin123",
    "name": "Dr. Smith",
    "role": "admin"
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "data": {
    "id": 1,
    "email": "admin@vetclinic.com",
    "name": "Dr. Smith",
    "role": "admin"
  }
}
```

### Step 2: Login and Get Token

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@vetclinic.com",
    "password": "admin123"
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "user": {
      "id": 1,
      "email": "admin@vetclinic.com",
      "name": "Dr. Smith",
      "role": "admin"
    }
  }
}
```

**Save the token:**
```bash
export TOKEN="<paste-token-here>"
```

### Step 3: Create a Client

```bash
curl -X POST http://localhost:8080/api/v1/clients \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "555-0123",
    "address": "123 Main St, Cityville"
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "555-0123",
    "address": "123 Main St, Cityville"
  }
}
```

### Step 4: Create a Pet

```bash
curl -X POST http://localhost:8080/api/v1/pets \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "client_id": 1,
    "name": "Max",
    "species": "dog",
    "breed": "Golden Retriever",
    "date_of_birth": "2020-05-15",
    "gender": "male",
    "weight": 30.5,
    "microchip_number": "123456789"
  }'
```

### Step 5: Create a Veterinarian

```bash
curl -X POST http://localhost:8080/api/v1/veterinarians \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Dr. Jane Wilson",
    "license_number": "VET12345",
    "specialty": "surgery",
    "phone": "555-0199",
    "email": "dr.wilson@vetclinic.com"
  }'
```

### Step 6: Create an Appointment

```bash
curl -X POST http://localhost:8080/api/v1/appointments \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "pet_id": 1,
    "client_id": 1,
    "veterinarian_id": 1,
    "appointment_date": "2025-01-25T10:00:00Z",
    "reason": "Annual checkup",
    "appointment_type": "checkup"
  }'
```

### Step 7: Create a Medical Record

```bash
curl -X POST http://localhost:8080/api/v1/medical-records \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "pet_id": 1,
    "veterinarian_id": 1,
    "appointment_id": 1,
    "visit_date": "2025-01-25T10:00:00Z",
    "diagnosis": "Healthy - Annual checkup completed",
    "treatment_plan": "Continue current diet, schedule next checkup in 1 year",
    "notes": "Pet is in excellent health"
  }'
```

### Step 8: Create an Invoice

```bash
curl -X POST http://localhost:8080/api/v1/invoices \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "client_id": 1,
    "pet_id": 1,
    "appointment_id": 1,
    "issue_date": "2025-01-25",
    "due_date": "2025-02-25",
    "items": [
      {
        "description": "Annual checkup",
        "item_type": "consultation",
        "quantity": 1,
        "unit_price": 75.00
      },
      {
        "description": "Vaccination - Rabies",
        "item_type": "vaccination",
        "quantity": 1,
        "unit_price": 25.00
      }
    ]
  }'
```

### Step 9: Record a Payment

```bash
curl -X POST http://localhost:8080/api/v1/payments \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "invoice_id": 1,
    "payment_date": "2025-01-25",
    "amount": 100.00,
    "payment_method": "credit_card",
    "transaction_id": "TXN123456"
  }'
```

## Testing All Endpoints

### Auth Service Endpoints
```bash
# Register
POST /api/v1/auth/register

# Login
POST /api/v1/auth/login

# Validate Token
GET /api/v1/auth/validate
```

### Client Service Endpoints
```bash
# Clients
GET    /api/v1/clients
POST   /api/v1/clients
GET    /api/v1/clients/:id
PUT    /api/v1/clients/:id
DELETE /api/v1/clients/:id

# Pets
GET    /api/v1/pets
POST   /api/v1/pets
GET    /api/v1/pets/:id
PUT    /api/v1/pets/:id
DELETE /api/v1/pets/:id
GET    /api/v1/clients/:clientId/pets

# Allergies
GET    /api/v1/allergies
POST   /api/v1/allergies
GET    /api/v1/allergies/:id
PUT    /api/v1/allergies/:id
DELETE /api/v1/allergies/:id
GET    /api/v1/pets/:petId/allergies
```

### Appointment Service Endpoints
```bash
# Appointments
GET    /api/v1/appointments
POST   /api/v1/appointments
GET    /api/v1/appointments/:id
PUT    /api/v1/appointments/:id
DELETE /api/v1/appointments/:id
PATCH  /api/v1/appointments/:id/status
GET    /api/v1/appointments/date-range
GET    /api/v1/pets/:petId/appointments
GET    /api/v1/clients/:clientId/appointments

# Veterinarians
GET    /api/v1/veterinarians
POST   /api/v1/veterinarians
GET    /api/v1/veterinarians/:id
PUT    /api/v1/veterinarians/:id
DELETE /api/v1/veterinarians/:id
GET    /api/v1/veterinarians/specialty/:specialty
```

### Medical Service Endpoints
```bash
# Medical Records
GET    /api/v1/medical-records
POST   /api/v1/medical-records
GET    /api/v1/medical-records/:id
PUT    /api/v1/medical-records/:id
DELETE /api/v1/medical-records/:id
GET    /api/v1/pets/:petId/medical-records
```

### Billing Service Endpoints
```bash
# Invoices
GET    /api/v1/invoices
POST   /api/v1/invoices
GET    /api/v1/invoices/:id
PUT    /api/v1/invoices/:id
DELETE /api/v1/invoices/:id
PATCH  /api/v1/invoices/:id/cancel
GET    /api/v1/invoices/status/:status
GET    /api/v1/invoices/overdue
GET    /api/v1/clients/:clientId/invoices
GET    /api/v1/pets/:petId/invoices

# Payments
GET    /api/v1/payments
POST   /api/v1/payments
GET    /api/v1/payments/:id
PUT    /api/v1/payments/:id
DELETE /api/v1/payments/:id
GET    /api/v1/invoices/:invoiceId/payments
```

## API Gateway Features

The API Gateway (port 8080) provides:

1. **Single Entry Point**: All requests go through http://localhost:8080
2. **Automatic Routing**: Routes requests to appropriate backend services
3. **Circuit Breaker**: Prevents cascade failures with sony/gobreaker
4. **Request Logging**: Logs all requests with latency tracking
5. **Error Handling**: Centralized error handling and recovery
6. **CORS Support**: Allows cross-origin requests for web clients
7. **Health Aggregation**: Check status of all services

### Check Service Status
```bash
curl http://localhost:8080/api/status
```

**Response:**
```json
{
  "success": true,
  "services": {
    "auth": "http://auth-service:8081",
    "client": "http://client-service:8082",
    "appointment": "http://appointment-service:8083",
    "medical": "http://medical-service:8084",
    "billing": "http://billing-service:8085"
  }
}
```

## Troubleshooting

### Services Not Starting
```bash
# Check logs
docker-compose -f docker-compose.microservices.yml logs

# Restart specific service
docker-compose -f docker-compose.microservices.yml restart auth-service

# Rebuild and restart
docker-compose -f docker-compose.microservices.yml up -d --build
```

### Database Connection Issues
```bash
# Check database is healthy
docker-compose -f docker-compose.microservices.yml ps

# Restart database
docker-compose -f docker-compose.microservices.yml restart auth-db
```

### Token Issues
```bash
# Validate token
curl -X GET http://localhost:8080/api/v1/auth/validate \
  -H "Authorization: Bearer $TOKEN"
```

### Port Already in Use
```bash
# Check what's using the port
lsof -i :8080

# Stop all services
docker-compose -f docker-compose.microservices.yml down
```

## Stopping Services

```bash
# Stop all services
docker-compose -f docker-compose.microservices.yml down

# Stop and remove volumes (clears databases)
docker-compose -f docker-compose.microservices.yml down -v

# Using Makefile
make -f Makefile.microservices stop
make -f Makefile.microservices clean  # Also removes volumes
```

## Next Steps

1. **Add Unit Tests**: Create tests for each service
2. **Add Integration Tests**: Test service-to-service communication
3. **Set Up Monitoring**: Add Prometheus and Grafana
4. **Set Up Logging**: Add ELK stack for centralized logging
5. **API Documentation**: Generate Swagger/OpenAPI docs for each service
6. **CI/CD**: Set up automated testing and deployment
7. **Load Testing**: Use tools like k6 or Apache Bench

## Architecture Overview

```
                    ┌─────────────────┐
                    │   API Gateway   │
                    │   Port: 8080    │
                    └────────┬────────┘
                             │
         ┌───────────────────┼───────────────────┐
         │                   │                   │
    ┌────▼────┐         ┌───▼────┐         ┌───▼────┐
    │  Auth   │         │ Client │         │Appoint.│
    │  :8081  │         │ :8082  │         │ :8083  │
    └────┬────┘         └───┬────┘         └───┬────┘
         │                  │                   │
    ┌────▼────┐        ┌───▼────┐         ┌───▼────┐
    │Auth DB  │        │Client  │         │Appoint.│
    │ :5432   │        │  DB    │         │  DB    │
    └─────────┘        │ :5433  │         │ :5434  │
                       └────────┘         └────────┘
         
         ┌──────────────┴──────────────┐
         │                             │
    ┌────▼────┐                   ┌───▼────┐
    │ Medical │                   │Billing │
    │  :8084  │                   │ :8085  │
    └────┬────┘                   └───┬────┘
         │                             │
    ┌────▼────┐                   ┌───▼────┐
    │Medical  │                   │Billing │
    │  DB     │                   │  DB    │
    │ :5435   │                   │ :5436  │
    └─────────┘                   └────────┘
```

## Success!

Your microservices architecture is now complete and ready for testing! All services communicate through the API Gateway, providing a unified API for your veterinary management system.

Access everything at: **http://localhost:8080/api/v1**
