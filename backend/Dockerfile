FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.* ./
RUN go mod download
COPY internal ./internal
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -o /api ./cmd/api
FROM alpine:3.23
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /api /api
USER 65532
CMD ["/api"]
