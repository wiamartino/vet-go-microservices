# Makefile for the vet-go microservices

.PHONY: help build-all start stop restart logs ps clean health test test-e2e test-e2e-local fmt vet lint tidy postman test-postman

# Colors for output
GREEN  := $(shell tput -Txterm setaf 2)
YELLOW := $(shell tput -Txterm setaf 3)
RESET  := $(shell tput -Txterm sgr0)

help:
	@echo "$(GREEN)Microservices Management$(RESET)"
	@echo ""
	@echo "$(YELLOW)Available commands:$(RESET)"
	@echo "  make start           - Start all microservices"
	@echo "  make stop            - Stop all microservices"
	@echo "  make restart         - Restart all microservices"
	@echo "  make build-all       - Build all microservices"
	@echo "  make logs            - View logs from all services"
	@echo "  make logs-auth       - View Auth Service logs"
	@echo "  make logs-client     - View Client Service logs"
	@echo "  make logs-appointment- View Appointment Service logs"
	@echo "  make logs-medical    - View Medical Service logs"
	@echo "  make logs-billing    - View Billing Service logs"
	@echo "  make logs-gateway    - View API Gateway logs"
	@echo "  make ps              - Show service status"
	@echo "  make clean           - Stop and remove all containers and volumes"
	@echo "  make test            - Run every service's unit tests"
	@echo "  make test-e2e        - Run the end-to-end test against the running stack"
	@echo "  make test-e2e-local  - Run the stack as local processes and test it (needs PostgreSQL)"
	@echo "  make health          - Check health of all services"
	@echo "  make fmt             - Format the Go code of every module"
	@echo "  make vet             - Run go vet in every module"
	@echo "  make lint            - Run staticcheck in every module (if installed)"
	@echo "  make tidy            - Run go mod tidy in every module"
	@echo "  make postman         - Regenerate postman_collection.json"
	@echo "  make test-postman    - Run the Postman collection against the running stack (needs Node.js)"

start:
	@echo "$(GREEN)Starting all microservices...$(RESET)"
	docker-compose -f docker-compose.microservices.yml up -d

stop:
	@echo "$(YELLOW)Stopping all microservices...$(RESET)"
	docker-compose -f docker-compose.microservices.yml down

restart: stop start

build-all:
	@echo "$(GREEN)Building all microservices...$(RESET)"
	docker-compose -f docker-compose.microservices.yml build

logs:
	docker-compose -f docker-compose.microservices.yml logs -f

logs-auth:
	docker-compose -f docker-compose.microservices.yml logs -f auth-service

logs-client:
	docker-compose -f docker-compose.microservices.yml logs -f client-service

logs-appointment:
	docker-compose -f docker-compose.microservices.yml logs -f appointment-service

logs-medical:
	docker-compose -f docker-compose.microservices.yml logs -f medical-service

logs-billing:
	docker-compose -f docker-compose.microservices.yml logs -f billing-service

logs-gateway:
	docker-compose -f docker-compose.microservices.yml logs -f api-gateway

ps:
	docker-compose -f docker-compose.microservices.yml ps

clean:
	@echo "$(YELLOW)Cleaning up...$(RESET)"
	docker-compose -f docker-compose.microservices.yml down -v
	@echo "$(GREEN)Cleanup complete$(RESET)"

SERVICE_MODULES := shared auth-service client-service appointment-service medical-service billing-service api-gateway
GO_MODULES := $(SERVICE_MODULES) e2e

# Runs $(1) in every Go module, stopping at the first failure.
define in_modules
	@for m in $(GO_MODULES); do \
		echo "== $$m"; (cd services/$$m && $(1)) || exit 1; \
	done
endef

fmt:
	$(call in_modules,gofmt -l -w .)

vet:
	$(call in_modules,go vet ./...)

lint:
	@command -v staticcheck >/dev/null || { echo "staticcheck not installed: go install honnef.co/go/tools/cmd/staticcheck@latest"; exit 1; }
	$(call in_modules,staticcheck ./...)

tidy:
	$(call in_modules,go mod tidy)

test:
	@echo "$(GREEN)Running unit tests in every service...$(RESET)"
	@for m in $(SERVICE_MODULES); do \
		echo "== $$m"; (cd services/$$m && go test -race ./...) || exit 1; \
	done

# End-to-end test through the gateway against the running compose stack.
test-e2e:
	@set -a; [ ! -f .env ] || . ./.env; set +a; \
	cd services/e2e && E2E_GATEWAY_URL=http://localhost:8080 go test -count=1 -v .

# End-to-end test with every service run as a local process (no Docker);
# needs a PostgreSQL server, see services/e2e/run_local.sh.
test-e2e-local:
	@services/e2e/run_local.sh

health:
	@echo "$(GREEN)Checking service health...$(RESET)"
	@echo "API Gateway:"; curl -s http://localhost:8080/health | jq . || echo "Not available"
	@echo "Auth Service:"; curl -s http://localhost:8081/health | jq . || echo "Not available"
	@echo "Client Service:"; curl -s http://localhost:8082/health | jq . || echo "Not available"
	@echo "Appointment Service:"; curl -s http://localhost:8083/health | jq . || echo "Not available"
	@echo "Medical Service:"; curl -s http://localhost:8084/health | jq . || echo "Not available"
	@echo "Billing Service:"; curl -s http://localhost:8085/health | jq . || echo "Not available"

postman:
	python3 scripts/generate_postman_collection.py postman_collection.json

# Runs every request of the collection, in order, against the running stack.
test-postman:
	@set -a; [ ! -f .env ] || . ./.env; set +a; \
	npx --yes newman@6 run postman_collection.json \
		--env-var "adminEmail=$$ADMIN_EMAIL" --env-var "adminPassword=$$ADMIN_PASSWORD"
