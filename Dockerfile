# ── build stage ──────────────────────────────────────────────────────────────
FROM golang:1.26.2-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /weather-api ./main.go

# ── runtime stage ─────────────────────────────────────────────────────────────
FROM scratch

COPY --from=builder /weather-api /weather-api
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

EXPOSE 8080

ENTRYPOINT ["/weather-api"]