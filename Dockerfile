# --- build stage ---
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p /app/storage \
    && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/students-api ./cmd/students-api

# --- final stage ---
FROM scratch

COPY --from=builder /out/students-api /students-api
COPY --from=builder /app/config/docker.yaml /config/docker.yaml
COPY --from=builder /app/storage /app/storage

ENV CONFIG_PATH=/config/docker.yaml

VOLUME ["/app/storage"]

EXPOSE 8082

ENTRYPOINT ["/students-api"]
