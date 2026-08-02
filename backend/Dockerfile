FROM golang:1.25-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gudangin ./main.go

FROM alpine:3.22

RUN apk add --no-cache ca-certificates wget && \
    addgroup -S gudangin && \
    adduser -S -G gudangin -H -h /app gudangin

WORKDIR /app
COPY --from=builder /out/gudangin /app/gudangin

USER gudangin
EXPOSE 3000

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:3000/health || exit 1

ENTRYPOINT ["/app/gudangin"]
