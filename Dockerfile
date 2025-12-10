# Build stage
# Use the build-base meta-package which includes gcc, musl-dev, make, etc., more efficiently.
FROM golang:1.24-alpine AS builder

# Set working directory
WORKDIR /app

# Copy go mod and sum files early to leverage Docker cache
COPY go.mod go.sum ./

# Download dependencies (this layer can be cached if go.mod/go.sum don't change)
RUN go mod download

# Copy the remaining source code
COPY . .

# Build the application
# CGO_ENABLED=1 is the default for golang:alpine images and is necessary when linking C libraries (like those provided by build-base).
RUN GOOS=linux go build -a -o app ./cmd/main.go

# Final stage - keep the final image minimal
FROM alpine:latest

# Install necessary runtime dependencies (ca-certificates for HTTPS)
RUN apk add --no-cache ca-certificates

# Set working directory
WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /app/app .

# Create the config directory structure and copy config file
RUN mkdir -p internal/config
# Copy the config file from the original source context to avoid dependency on the builder stage's specific file system state if possible
COPY internal/config/config.yml ./internal/config/

# Expose port
EXPOSE 8090

# Command to run the application
CMD ["./app"]
