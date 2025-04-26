FROM golang:1.24 AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o api-gateway ./cmd

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/api-gateway .

CMD ["./api-gateway"]