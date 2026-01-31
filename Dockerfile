# Build stage
FROM golang:1.22-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/server

# Runtime stage
FROM alpine:3.20

WORKDIR /app

RUN adduser -D -g '' appuser
COPY --from=build /app/server /app/server

USER appuser
EXPOSE 8082

ENV HTTP_ADDR=:8082

ENTRYPOINT ["/app/server"]
