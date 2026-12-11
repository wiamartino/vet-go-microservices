# Microservices Quick Reference

## 🚀 Quick Start

```bash
# One-time: provide secrets (JWT_SECRET_KEY, POSTGRES_PASSWORD), then edit .env
cp .env.microservices.example .env

# Start all services
docker-compose -f docker-compose.microservices.yml up -d

# OR using Makefile
make -f Makefile.microservices start

# View logs
make -f Makefile.microservices logs

# Check health
make -f Makefile.microservices health

# Stop all services
make -f Makefile.microservices stop
```

## 📍 Service Endpoints

| Service | Port | Health Check | Database Port |
|---------|------|--------------|---------------|
| API Gateway | 8080 | http://localhost:8080/health | - |
| Auth Service | 8081 | http://localhost:8081/health | 5432 |
| Client Service | 8082 | http://localhost:8082/health | 5433 |
| Appointment Service | 8083 | http://localhost:8083/health | 5434 |
| Medical Service | 8084 | http://localhost:8084/health | 5435 |
| Billing Service | 8085 | http://localhost:8085/health | 5436 |

## 🔑 API Examples

### Authentication

```bash
# Register
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123","name":"John Doe","role":"user"}'

# Login
curl -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'

# Response includes token:
# {"token":"eyJhbGc...","user_id":1,"email":"user@example.com",...}

# Use token in subsequent requests
export TOKEN="eyJhbGc..."
curl -H "Authorization: Bearer $TOKEN" http://localhost:8082/api/v1/clients
```

## 📁 Project Structure

```
services/
├── shared/              # Common utilities for all services
├── auth-service/        # ✅ Authentication & authorization
├── client-service/      # 📝 Clients & pets management
├── appointment-service/ # 📝 Appointments & veterinarians
├── medical-service/     # 📝 Medical records & treatments
├── billing-service/     # 📝 Invoices & payments
└── api-gateway/         # 📝 Request routing & orchestration
```

## 🛠️ Development Commands

```bash
# Run service locally
cd services/auth-service
cp .env.example .env
go run main.go

# Run tests
go test ./... -v

# Build service
go build -o bin/auth-service

# Install dependencies
go mod download
go mod tidy
```

## 📊 Architecture at a Glance

```
Client Request
     ↓
API Gateway (8080)
     ↓
┌────┴────┬────────┬─────────┬──────────┐
│         │        │         │          │
Auth    Client  Appoint.  Medical  Billing
(8081)  (8082)   (8083)   (8084)   (8085)
  │       │        │         │          │
  ↓       ↓        ↓         ↓          ↓
Auth    Client   Appt.    Medical   Billing
  DB      DB       DB        DB        DB
(5432)  (5433)  (5434)    (5435)    (5436)
```

## 🔄 Service Dependencies

- **Auth Service**: No dependencies (base service)
- **Client Service**: → Auth Service
- **Appointment Service**: → Auth Service, Client Service
- **Medical Service**: → Auth Service, Client Service, Appointment Service
- **Billing Service**: → Auth Service, Client Service, Appointment Service, Medical Service
- **API Gateway**: → All services

## 📝 Implementation Status

| Component | Status | Files Created |
|-----------|--------|---------------|
| Architecture Design | ✅ Complete | MICROSERVICES_ARCHITECTURE.md |
| Shared Library | ✅ Complete | services/shared/* |
| Auth Service | ✅ Complete | services/auth-service/* |
| Docker Compose | ✅ Complete | docker-compose.microservices.yml |
| Documentation | ✅ Complete | Multiple .md files |
| Client Service | 📝 Pending | - |
| Appointment Service | 📝 Pending | - |
| Medical Service | 📝 Pending | - |
| Billing Service | 📝 Pending | - |
| API Gateway | 📝 Pending | - |

## 🐛 Troubleshooting

### Service won't start
```bash
docker-compose -f docker-compose.microservices.yml logs auth-service
```

### Database connection issues
```bash
# Check if database is running
docker-compose -f docker-compose.microservices.yml ps

# Restart database
docker-compose -f docker-compose.microservices.yml restart auth-db
```

### Port conflicts
```bash
# Check what's using the port
lsof -i :8081

# OR use netstat
netstat -an | grep 8081
```

### Clear everything and restart
```bash
make -f Makefile.microservices clean
make -f Makefile.microservices start
```

## 📚 Documentation Files

- **MICROSERVICES_SUMMARY.md** - This summary
- **MICROSERVICES_ARCHITECTURE.md** - Detailed architecture
- **MIGRATION_GUIDE.md** - Step-by-step migration plan
- **services/README.md** - Services documentation
- **QUICK_REFERENCE.md** - This file

## 💡 Key Concepts

### Circuit Breaker
Prevents cascade failures by stopping requests to failing services.

### Database per Service
Each service owns its data - no shared databases.

### JWT Authentication
Stateless tokens validated by Auth Service.

### Strangler Fig Pattern
Gradually replace monolith by routing requests to new services.

## 🔐 Security Checklist

- [ ] Change JWT_SECRET_KEY in all .env files
- [ ] Use strong database passwords
- [ ] Enable TLS/SSL in production
- [ ] Set up firewall rules
- [ ] Implement rate limiting in API Gateway
- [ ] Add request validation
- [ ] Enable audit logging

## 📈 Next Steps

1. **Immediate**: Implement Client Service
2. **Week 2**: Implement Appointment Service
3. **Week 3**: Implement Medical & Billing Services
4. **Week 4**: Implement API Gateway
5. **Week 5**: Testing & monitoring
6. **Week 6+**: Production deployment

---

For detailed information, see [MICROSERVICES_SUMMARY.md](./MICROSERVICES_SUMMARY.md)
