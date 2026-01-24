# Veterinary Management System - Microservices Architecture

## Overview

This document describes the microservices architecture for the veterinary management system. The monolithic application has been split into 6 independent microservices with an API Gateway.

## Architecture Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                        API Gateway                          │
│              (Port 8080 - Main Entry Point)                 │
└────┬──────┬──────┬──────┬──────┬──────────────────────────┘
     │      │      │      │      │
     ▼      ▼      ▼      ▼      ▼
┌─────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐
│  Auth   │ │  Client  │ │Appoint.  │ │ Medical  │ │ Billing  │
│ Service │ │ Service  │ │ Service  │ │ Service  │ │ Service  │
│  :8081  │ │  :8082   │ │  :8083   │ │  :8084   │ │  :8085   │
└────┬────┘ └────┬─────┘ └────┬─────┘ └────┬─────┘ └────┬─────┘
     │           │             │             │             │
     ▼           ▼             ▼             ▼             ▼
┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐
│Auth DB  │ │Client DB│ │Appt. DB │ │Medical  │ │Billing  │
│  :5432  │ │  :5433  │ │  :5434  │ │  DB     │ │  DB     │
│         │ │         │ │         │ │  :5435  │ │  :5436  │
└─────────┘ └─────────┘ └─────────┘ └─────────┘ └─────────┘
```

## Microservices

### 1. Auth Service (Port 8081)
**Responsibility**: Authentication and Authorization

**Entities**:
- User (authentication credentials)
- Roles and permissions

**Endpoints**:
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - Login and get JWT token
- `POST /api/v1/auth/refresh` - Refresh JWT token
- `GET /api/v1/auth/validate` - Validate JWT token (internal)

**Database**: PostgreSQL (Port 5432)

---

### 2. Client Service (Port 8082)
**Responsibility**: Client and Pet management

**Entities**:
- Client
- Pet
- Allergies (pet allergies)

**Endpoints**:
- `GET /api/v1/clients` - List all clients
- `GET /api/v1/clients/:id` - Get client by ID
- `POST /api/v1/clients` - Create client
- `PUT /api/v1/clients/:id` - Update client
- `DELETE /api/v1/clients/:id` - Delete client
- `GET /api/v1/pets` - List all pets
- `GET /api/v1/pets/:id` - Get pet by ID
- `POST /api/v1/pets` - Create pet
- `PUT /api/v1/pets/:id` - Update pet
- `DELETE /api/v1/pets/:id` - Delete pet
- `GET /api/v1/pets/:id/allergies` - Get pet allergies

**Database**: PostgreSQL (Port 5433)

---

### 3. Appointment Service (Port 8083)
**Responsibility**: Appointment scheduling and veterinarian management

**Entities**:
- Appointment
- Veterinarian

**Endpoints**:
- `GET /api/v1/appointments` - List all appointments
- `GET /api/v1/appointments/:id` - Get appointment by ID
- `POST /api/v1/appointments` - Create appointment
- `PUT /api/v1/appointments/:id` - Update appointment
- `DELETE /api/v1/appointments/:id` - Delete appointment
- `GET /api/v1/veterinarians` - List all veterinarians
- `GET /api/v1/veterinarians/:id` - Get veterinarian by ID
- `POST /api/v1/veterinarians` - Create veterinarian
- `PUT /api/v1/veterinarians/:id` - Update veterinarian

**Database**: PostgreSQL (Port 5434)

**External Calls**: 
- Client Service (to validate pet and client)

---

### 4. Medical Service (Port 8084)
**Responsibility**: Medical records, treatments, medications, vaccinations, surgeries

**Entities**:
- MedicalRecord
- Treatment
- Medication
- Vaccination
- Surgery

**Endpoints**:
- `GET /api/v1/medical-records` - List all medical records
- `GET /api/v1/medical-records/:id` - Get medical record by ID
- `GET /api/v1/medical-records/pet/:petId` - Get records by pet ID
- `POST /api/v1/medical-records` - Create medical record
- `PUT /api/v1/medical-records/:id` - Update medical record
- `DELETE /api/v1/medical-records/:id` - Delete medical record
- `GET /api/v1/treatments` - List all treatments
- `POST /api/v1/treatments` - Create treatment
- `GET /api/v1/medications` - List all medications
- `POST /api/v1/medications` - Create medication
- `GET /api/v1/vaccinations` - List all vaccinations
- `POST /api/v1/vaccinations` - Create vaccination
- `GET /api/v1/surgeries` - List all surgeries
- `POST /api/v1/surgeries` - Create surgery

**Database**: PostgreSQL (Port 5435)

**External Calls**:
- Client Service (to validate pet)
- Appointment Service (to link with appointments)

---

### 5. Billing Service (Port 8085)
**Responsibility**: Invoicing and payment processing

**Entities**:
- Invoice
- Payment (future)

**Endpoints**:
- `GET /api/v1/invoices` - List all invoices
- `GET /api/v1/invoices/:id` - Get invoice by ID
- `POST /api/v1/invoices` - Create invoice
- `PUT /api/v1/invoices/:id` - Update invoice
- `DELETE /api/v1/invoices/:id` - Delete invoice
- `GET /api/v1/invoices/client/:clientId` - Get invoices by client

**Database**: PostgreSQL (Port 5436)

**External Calls**:
- Client Service (to get client info)
- Appointment Service (to link with appointments)
- Medical Service (to get treatment costs)

---

### 6. API Gateway (Port 8080)
**Responsibility**: Request routing, authentication, rate limiting, load balancing

**Features**:
- Route requests to appropriate microservices
- JWT token validation (calls Auth Service)
- Request/Response logging
- CORS handling
- API documentation aggregation (Swagger)
- Circuit breaker pattern
- Health checks for all services

---

## Shared Library

A common `shared` package provides:
- JWT utilities
- HTTP client with circuit breaker
- Common error types
- Validation utilities
- Logging configuration
- Health check utilities
- Response helpers

## Communication Patterns

### Synchronous (HTTP/REST)
- API Gateway ↔ Microservices
- Inter-service communication for real-time data

### Future Enhancements
- **Message Queue (RabbitMQ/Kafka)**: For async events
- **Service Mesh (Istio)**: For advanced traffic management
- **gRPC**: For faster inter-service communication

## Database Strategy

### Database per Service
Each microservice has its own PostgreSQL database to ensure:
- Independent scaling
- Data ownership
- Service isolation
- Technology flexibility

### Data Consistency
- **Eventual consistency** for cross-service data
- **Saga pattern** for distributed transactions (future)
- **Event sourcing** for audit trails (future)

## Deployment

### Local Development
```bash
docker-compose up
```

### Production
- Kubernetes cluster
- Separate deployments per service
- Horizontal Pod Autoscaling
- Service mesh for observability

## Monitoring & Observability

- **Logging**: Centralized logging (ELK stack)
- **Metrics**: Prometheus + Grafana
- **Tracing**: Jaeger for distributed tracing
- **Health Checks**: `/health` endpoint on each service

## Security

- JWT-based authentication via Auth Service
- API Gateway validates all tokens
- Service-to-service authentication using API keys
- TLS/SSL for all communication
- Secret management (Vault/K8s Secrets)

## Migration Strategy

1. **Strangler Fig Pattern**: Gradually migrate endpoints
2. Keep monolith running alongside microservices
3. Route new features to microservices
4. Migrate existing features incrementally
5. Decommission monolith when complete
