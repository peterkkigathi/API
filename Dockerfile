# syntax=docker/dockerfile:1
FROM golang:1.23-alpine AS builder
WORKDIR /src
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
# Copy go mod files first for better caching
COPY go.mod go.sum ./
# Download dependencies
RUN go mod download
# Copy all source code
COPY . .
# Build application (use -mod=mod to ignore vendor directory)
RUN go build -mod=mod -ldflags="-w -s" -o server ./main.go

FROM alpine:latest
RUN adduser -D -g '' appuser
WORKDIR /home/appuser
COPY --from=builder /src/server /usr/local/bin/server
USER appuser
EXPOSE 9090
ENV GIN_MODE=release
ENTRYPOINT ["server"]

