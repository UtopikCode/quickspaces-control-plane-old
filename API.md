# API Reference

The Quickspaces Control Plane exposes a REST API.

## Endpoint Summary

### Health

```http
GET /api/v1/health
```

### Status

```http
GET /api/v1/status
```

### Authentication

```http
GET  /api/v1/auth/oauth/login
GET  /api/v1/auth/oauth/callback
POST /api/v1/auth/oauth/token
POST /api/v1/auth/logout
```

### Workspaces

```http
POST   /api/v1/workspaces
GET    /api/v1/workspaces
GET    /api/v1/workspaces/{id}
PUT    /api/v1/workspaces/{id}
DELETE /api/v1/workspaces/{id}
POST   /api/v1/workspaces/{id}/start
POST   /api/v1/workspaces/{id}/stop
POST   /api/v1/workspaces/{id}/reconcile
```

### Runners

```http
POST /api/v1/runners
GET  /api/v1/runners
GET  /api/v1/runners/{id}
POST /api/v1/runners/{id}/heartbeat
```

### Events

```http
GET /api/v1/events
GET /api/v1/events/{id}
```
