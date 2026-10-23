# ----------------------------------------------------------------------------------------------------------------------
# STAGE 1: Base
FROM golang:1.27-alpine AS base

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

# ----------------------------------------------------------------------------------------------------------------------
# STAGE 2: Development
FROM base AS dev

RUN go install github.com/air-verse/air@latest

CMD ["air"]

# ----------------------------------------------------------------------------------------------------------------------
# STAGE 3: Build
FROM base AS builder

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o server ./cmd/server

# ----------------------------------------------------------------------------------------------------------------------
# STAGE 4: Production
FROM alpine:3.20 AS production

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/server /app/server

EXPOSE 8085

ENTRYPOINT ["/app/server"]