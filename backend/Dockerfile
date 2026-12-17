# Stage 1: Build Go binary
FROM golang:1.27-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /calculator-app ./cmd/api

# Stage 2: Minimal runtime image
FROM alpine:3.20

RUN apk --no-cache add ca-certificates && adduser -D -u 10001 appuser
WORKDIR /app

COPY --from=builder /calculator-app /app/calculator-app

USER appuser

ENV PORT=18080
EXPOSE 18080

ENTRYPOINT ["/app/calculator-app"]