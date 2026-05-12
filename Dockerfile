# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY go.mod .
COPY go.sum .
RUN go mod download
COPY . .
RUN go build -o /app/controlplane ./main.go

# Runtime stage
FROM alpine:3.19
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /app/controlplane .

EXPOSE 8080
ENV APP_PORT=8080
ENTRYPOINT ["/app/controlplane"]
