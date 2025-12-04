# Stage 1: builder
FROM golang:1.25.1-alpine AS builder

# install git (for go modules) and ca-certificates if needed
RUN apk add --no-cache git ca-certificates

WORKDIR /app

# copy go mod files first (cache)
COPY go.mod go.sum ./

# download modules
RUN go mod download

# copy entire source
COPY . .

# ensure we build the server binary from cmd/server
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

RUN go build -o /out/server ./cmd/server

# Stage 2: runtime
FROM alpine:3.18
RUN apk add --no-cache ca-certificates

# create non-root user (optional)
RUN addgroup -S app && adduser -S -G app app

COPY --from=builder /out/server /usr/local/bin/sample-service

USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/sample-service"]
