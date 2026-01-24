# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /build

# Copy shared library first
COPY shared/ /build/shared/

# Set working directory to service
WORKDIR /build/client-service

# Copy service files
COPY client-service/go.mod client-service/go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY client-service/ .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /build/client-service/main .

# Expose port
EXPOSE 8082

# Run the application
CMD ["./main"]
