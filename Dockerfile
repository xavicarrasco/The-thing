# --- Stage 1: Builder ---
# We use a recent golang image that satisfies the go.mod requirements
FROM golang:alpine AS builder

# Ensure we have git installed if we need to fetch any dependencies
RUN apk update && apk add --no-cache git

# Set the working directory inside the container
WORKDIR /app

# Copy the go mod and sum files first to leverage Docker layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the statically linked Go binary
# CGO_ENABLED=0 ensures the binary has absolutely no C dependencies, allowing it to run on 'scratch' or 'alpine'
# GOOS=linux GOARCH=amd64 targets standard container architecture
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o telemetry-service ./cmd/telemetry-service


# --- Stage 2: Final Production Image ---
# We use 'alpine' for a tiny base footprint (< 5MB) that includes standard certificates (crucial for HTTPS)
FROM alpine:3.18

# Add certificates in case the Go backend needs to make external secure calls
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy specifically the compiled binary from the 'builder' stage
COPY --from=builder /app/telemetry-service .

# Inform Docker that the container listens on the standard API port
EXPOSE 8080

# Run the binary as the entrypoint
ENTRYPOINT ["./telemetry-service"]
