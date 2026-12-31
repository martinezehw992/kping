FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o kping .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=builder /app/kping /usr/local/bin/kping
ENTRYPOINT ["kping"]
