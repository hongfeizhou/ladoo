FROM golang:1.27.5-alpine AS builder

WORKDIR /app
RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o /gooo .

FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /gooo /app/gooo
COPY .env.example /app/.env.example
COPY i18n /app/i18n
COPY extra_addons /app/extra_addons
COPY resources /app/resources
COPY public /app/public

EXPOSE 8069
ENTRYPOINT ["/app/gooo"]
