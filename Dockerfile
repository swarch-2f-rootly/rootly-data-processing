# Multi-stage build for Go application
FROM golang:1.25-alpine AS builder

# Install git (required for some Go modules)
RUN apk add --no-cache git

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application from the correct entry point
RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -o rootly cmd/go-app/main.go

# Build the seeding script
RUN CGO_ENABLED=0 GOOS=linux go build -mod=readonly -o seed_data scripts/seed_data.go

# Final stage - use builder image to allow running tests
FROM golang:1.25-alpine

# Install ca-certificates for HTTPS requests and wget for healthcheck
RUN apk --no-cache add ca-certificates wget

WORKDIR /app

# Copy the entire source code (needed for tests)
COPY --from=builder /app /app

# Copy the binaries
COPY --from=builder /app/rootly /app/rootly
COPY --from=builder /app/seed_data /app/seed_data

# Expose the port the app runs on
EXPOSE 8080

# Run the binary
CMD ["./rootly"]