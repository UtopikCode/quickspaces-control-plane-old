FROM golang:1.22-alpine

WORKDIR /workspace

RUN apk add --no-cache make git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

EXPOSE 8080

CMD ["go", "run", "./cmd/control-plane", "-addr", ":8080"]
