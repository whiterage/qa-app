FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install goose for migrations
RUN go install github.com/pressly/goose/v3/cmd/goose@latest

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy goose binary
COPY --from=builder /go/bin/goose /usr/local/bin/goose

# Copy the built application
COPY --from=builder /app/server .

# Copy migrations
COPY migrations ./migrations

EXPOSE 8080

CMD ["/app/server"]

