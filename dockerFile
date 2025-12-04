# ------------ Build Stage ------------
FROM golang:1.21-alpine AS build
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build binary from cmd/server
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

# ------------ Runtime Stage ------------
FROM alpine:3.18
WORKDIR /app

COPY --from=build /app/server /app/server

EXPOSE 8080
ENTRYPOINT ["/app/server"]
