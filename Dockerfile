FROM golang:1.25.9-alpine AS builder

WORKDIR /app

RUN apk add --no-cache make git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o control-plane ./cmd/control-plane/main.go

FROM alpine:latest

RUN apk add --no-cache ca-certificates

WORKDIR /root/

COPY --from=builder /app/control-plane .
COPY --from=builder /app/docs ./docs

EXPOSE 8080

CMD ["./control-plane", "-addr", ":8080"]
