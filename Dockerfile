FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /rate-limiter ./cmd/server/main.go

FROM alpine:latest

WORKDIR /
COPY --from=builder /rate-limiter .

COPY .env .

EXPOSE 8080

CMD ["/rate-limiter"]