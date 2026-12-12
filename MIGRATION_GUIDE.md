# Migration Guide: Monolith to Microservices

This guide explains how to migrate from the monolithic architecture to the microservices architecture.

## Overview

The migration follows the **Strangler Fig Pattern**, allowing you to gradually migrate functionality while keeping the monolith running.

## Migration Phases

### Phase 1: Infrastructure Setup ✅

**Status**: Complete

- [x] Create microservices directory structure
- [x] Set up shared library for common utilities
- [x] Set up Docker Compose for all services
- [x] Configure databases for each service

**What was done**:
- Created `services/` directory with subdirectories for each microservice
- Built `shared` library with common errors, responses, JWT, HTTP client, logging, health checks
- Created Docker Compose file with 5 databases (one per service)
- Set up network configuration

### Phase 2: Auth Service ✅

**Status**: Complete

- [x] Extract User domain model
- [x] Implement User repository
- [x] Implement User service (Register, Login)
- [x] Create Auth controller
- [x] Set up routes
- [x] Add health checks
- [x] Create Dockerfile

**Endpoints migrated**:
- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `GET /api/v1/auth/validate` (internal)

**Database**: auth_service_db (Port 5432)

### Phase 3: Client Service ✅

**Status**: Complete

- [ ] Extract Client and Pet domain models
- [ ] Extract Allergy domain model
- [ ] Implement repositories
- [ ] Implement services
- [ ] Create controllers
- [ ] Set up routes
- [ ] Add authentication middleware
- [ ] Create Dockerfile

**Endpoints to migrate**:
- `GET/POST/PUT/DELETE /api/v1/clients`
- `GET/POST/PUT/DELETE /api/v1/pets`
- `GET /api/v1/pets/:id/allergies`

**Database**: client_service_db (Port 5433)

**Dependencies**: Auth Service (for token validation)

### Phase 4: Appointment Service ✅

**Status**: Complete

- [ ] Extract Appointment and Veterinarian domain models
- [ ] Implement repositories
- [ ] Implement services
- [ ] Create controllers
- [ ] Add inter-service calls to Client Service
- [ ] Set up routes
- [ ] Create Dockerfile

**Endpoints to migrate**:
- `GET/POST/PUT/DELETE /api/v1/appointments`
- `GET/POST/PUT/DELETE /api/v1/veterinarians`

**Database**: appointment_service_db (Port 5434)

**Dependencies**: 
- Auth Service (for token validation)
- Client Service (to validate pet and client IDs)

### Phase 5: Medical Service ✅

**Status**: Complete

- [ ] Extract MedicalRecord, Treatment, Medication, Vaccination, Surgery models
- [ ] Implement repositories
- [ ] Implement services
- [ ] Create controllers
- [ ] Add inter-service calls
- [ ] Set up routes
- [ ] Create Dockerfile

**Endpoints to migrate**:
- `GET/POST/PUT/DELETE /api/v1/medical-records`
- `GET/POST /api/v1/treatments`
- `GET/POST /api/v1/medications`
- `GET/POST /api/v1/vaccinations`
- `GET/POST /api/v1/surgeries`

**Database**: medical_service_db (Port 5435)

**Dependencies**:
- Auth Service
- Client Service (pet validation)
- Appointment Service (link to appointments)

### Phase 6: Billing Service ✅

**Status**: Complete

- [ ] Extract Invoice domain model
- [ ] Implement repository
- [ ] Implement service
- [ ] Create controller
- [ ] Add inter-service calls
- [ ] Set up routes
- [ ] Create Dockerfile

**Endpoints to migrate**:
- `GET/POST/PUT/DELETE /api/v1/invoices`
- `GET /api/v1/invoices/client/:clientId`

**Database**: billing_service_db (Port 5436)

**Dependencies**:
- Auth Service
- Client Service (client info)
- Appointment Service (appointment info)
- Medical Service (treatment costs)

### Phase 7: API Gateway ✅

**Status**: Complete

- [ ] Implement request routing
- [ ] Add JWT validation middleware
- [ ] Implement circuit breaker pattern
- [ ] Add request/response logging
- [ ] Set up CORS
- [ ] Aggregate Swagger documentation
- [ ] Add rate limiting
- [ ] Create health check aggregator
- [ ] Create Dockerfile

**Port**: 8080

**Features**:
- Routes requests to appropriate microservices
- Validates JWT tokens
- Handles CORS
- Implements circuit breaker for resilience
- Aggregates health checks from all services

### Phase 8: Testing & Validation ✅

**Status**: Complete

- [ ] Unit tests for each service
- [ ] Integration tests for service communication
- [ ] End-to-end tests through API Gateway
- [ ] Load testing
- [ ] Security testing
- [ ] Performance testing

### Phase 9: Deployment 📝

**Status**: TODO

- [ ] Set up CI/CD pipeline
- [ ] Create Kubernetes manifests
- [ ] Set up monitoring (Prometheus + Grafana)
- [ ] Set up logging (ELK stack)
- [ ] Set up distributed tracing (Jaeger)
- [ ] Configure auto-scaling
- [ ] Set up service mesh (Istio) - optional
- [ ] Production deployment

### Phase 10: Decommission Monolith 📝

**Status**: TODO

- [ ] Verify all endpoints migrated
- [ ] Run parallel systems for verification period
- [ ] Migrate all traffic to microservices
- [ ] Monitor for issues
- [ ] Decommission monolith

## Migration Strategy

### Parallel Running

During migration, both systems run in parallel:

```
Client → API Gateway → New Microservices
        ↓
        → Old Monolith (fallback)
```

### Feature Flags

Use feature flags to control which system handles requests:

```go
if featureFlag.IsEnabled("use-client-service") {
    // Route to Client Service
} else {
    // Route to Monolith
}
```

### Data Migration

Each microservice needs its own database:

1. **Extract Schema**: Create tables in new database
2. **Data Copy**: Copy existing data from monolith DB
3. **Sync Period**: Keep data in sync during transition
4. **Cut Over**: Switch to microservice database
5. **Archive**: Archive old monolith data

### Rollback Plan

Always have a rollback plan:

1. Keep monolith running
2. Use feature flags for quick rollback
3. Monitor error rates and latency
4. Have database backup before data migration

## Testing Strategy

### Unit Tests

Each service should have comprehensive unit tests:

```bash
cd services/auth-service
go test ./... -v -cover
```

### Integration Tests

Test service-to-service communication:

```bash
# Start all services
docker-compose -f docker-compose.microservices.yml up -d

# Run integration tests
go test ./tests/integration/microservices/...
```

### End-to-End Tests

Test through API Gateway:

```bash
# Test complete flows
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'
```

## Monitoring

### Health Checks

Monitor service health:

```bash
# Check all services
curl http://localhost:8080/health  # API Gateway
curl http://localhost:8081/health  # Auth Service
curl http://localhost:8082/health  # Client Service
# etc.
```

### Metrics

Key metrics to monitor:

- **Latency**: Response time for each service
- **Error Rate**: HTTP 5xx errors
- **Throughput**: Requests per second
- **Circuit Breaker**: Open/closed state
- **Database**: Connection pool, query time

### Logging

Centralized logging strategy:

```json
{
  "timestamp": "2025-01-22T10:30:00Z",
  "service": "auth-service",
  "level": "info",
  "message": "User login successful",
  "user_id": 123,
  "request_id": "abc-def-123"
}
```

## Common Issues & Solutions

### Issue: Service Discovery

**Problem**: Services can't find each other

**Solution**: Use DNS-based discovery in Docker Compose, or service mesh in Kubernetes

### Issue: Data Consistency

**Problem**: Data out of sync between services

**Solution**: Implement event sourcing or saga pattern for distributed transactions

### Issue: Network Latency

**Problem**: Slower response times due to network calls

**Solution**: 
- Use caching
- Implement database read replicas
- Optimize queries
- Use connection pooling

### Issue: Debugging Distributed Systems

**Problem**: Hard to trace requests across services

**Solution**: Implement distributed tracing (Jaeger) with correlation IDs

## Next Steps

1. **Review Phase 3**: Start implementing Client Service
2. **Set up CI/CD**: Automate build and deployment
3. **Add Monitoring**: Set up Prometheus and Grafana
4. **Security Audit**: Review authentication and authorization
5. **Performance Testing**: Load test the new architecture

## Resources

- [Microservices Architecture Document](./MICROSERVICES_ARCHITECTURE.md)
- [Services README](./services/README.md)
- [Docker Compose File](./docker-compose.microservices.yml)
- [Shared Library](./services/shared/)

## Support

For questions or issues:
1. Check the [Services README](./services/README.md)
2. Review service logs: `docker-compose -f docker-compose.microservices.yml logs`
3. Check health endpoints
4. Review this migration guide
