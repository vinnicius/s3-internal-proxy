FROM golang:1.21-alpine AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o s3-internal-proxy .

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /build/s3-internal-proxy .

EXPOSE 8080

ENTRYPOINT ["./s3-internal-proxy"]
CMD ["--listen=:8080", "--config=/etc/s3-proxy/config.yaml"]
