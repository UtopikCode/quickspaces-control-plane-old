# Quick Start Guide

## 5-Minute Local Setup

### Prerequisites

- Go 1.24 SDK
- Docker
- PostgreSQL 15+ (Docker container recommended)

### Run Locally

```bash
git clone https://github.com/UtopikCode/quickspaces-control-plane.git
cd quickspaces-control-plane

docker-compose up -d postgres
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/quickspaces?sslmode=disable"
go run ./main.go
```

API available at **http://localhost:8080**.

### First Test

```bash
curl http://localhost:8080/api/v1/health
```

Expected output:

```json
{"status":"healthy"}
```
