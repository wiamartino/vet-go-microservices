#!/usr/bin/env bash
# Builds every microservice, runs them as local processes against a
# PostgreSQL server, and runs the end-to-end tests through the gateway.
# Useful where Docker isn't available (CI, dev containers). Against a stack
# already running (e.g. docker compose), skip this and run:
#   E2E_GATEWAY_URL=http://localhost:8080 go test -count=1 -v .
#
# PostgreSQL connection: PGHOST, PGPORT, PGUSER, PGPASSWORD (defaults
# localhost, 5432, postgres, postgres). The user must be allowed to create
# databases: the script (re)creates five e2e_* databases.
# Services listen on 8080-8085, so those ports must be free.
set -euo pipefail

cd "$(dirname "$0")/.."
SERVICES_DIR=$(pwd)

export PGHOST=${PGHOST:-localhost} PGPORT=${PGPORT:-5432} PGUSER=${PGUSER:-postgres} PGPASSWORD=${PGPASSWORD:-postgres}
JWT_SECRET_KEY=${JWT_SECRET_KEY:-e2e-only-secret-key-at-least-32-characters}
# auth-service creates this admin account at start-up; the test logs in with it.
export ADMIN_EMAIL=${ADMIN_EMAIL:-admin@e2e.test} ADMIN_PASSWORD=${ADMIN_PASSWORD:-e2e-admin-password}

WORK=$(mktemp -d)
PIDS=()
cleanup() {
	for pid in "${PIDS[@]}"; do kill "$pid" 2>/dev/null || true; done
	wait 2>/dev/null || true
	echo "Service logs: $WORK"
}
trap cleanup EXIT

echo "Building services..."
for svc in auth-service client-service appointment-service medical-service billing-service api-gateway; do
	(cd "$SERVICES_DIR/$svc" && go build -o "$WORK/$svc" .)
done

echo "Creating databases on $PGHOST:$PGPORT..."
for db in auth client appointment medical billing; do
	psql -q -d postgres -c "SET client_min_messages = warning" -c "DROP DATABASE IF EXISTS e2e_$db" -c "CREATE DATABASE e2e_$db"
done

common=(DB_HOST="$PGHOST" DB_PORT="$PGPORT" DB_USER="$PGUSER" DB_PASSWORD="$PGPASSWORD"
	DB_SSLMODE=disable DB_TIMEZONE=UTC JWT_SECRET_KEY="$JWT_SECRET_KEY" LOG_LEVEL=warn
	AUTH_SERVICE_URL=http://localhost:8081 CLIENT_SERVICE_URL=http://localhost:8082
	APPOINTMENT_SERVICE_URL=http://localhost:8083 MEDICAL_SERVICE_URL=http://localhost:8084
	BILLING_SERVICE_URL=http://localhost:8085 GIN_MODE=release)

start() { # name port db
	env "${common[@]}" SERVER_PORT="$2" DB_NAME="$3" "$WORK/$1" >"$WORK/$1.log" 2>&1 &
	PIDS+=($!)
}
start auth-service 8081 e2e_auth  # gets ADMIN_EMAIL and ADMIN_PASSWORD from the environment
start client-service 8082 e2e_client
start appointment-service 8083 e2e_appointment
start medical-service 8084 e2e_medical
start billing-service 8085 e2e_billing
start api-gateway 8080 none

echo "Waiting for services..."
for port in 8080 8081 8082 8083 8084 8085; do
	for _ in $(seq 1 60); do
		curl -sf "http://localhost:$port/health" >/dev/null && break
		sleep 0.5
	done
	curl -sf "http://localhost:$port/health" >/dev/null || { echo "Service on port $port did not start"; exit 1; }
done

cd "$SERVICES_DIR/e2e"
E2E_GATEWAY_URL=http://localhost:8080 go test -count=1 -v "$@" .
