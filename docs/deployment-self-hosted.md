# Example: Self-Hosted Deployment

This guide walks through deploying and operating the Quickspaces control plane on your own infrastructure.

See [README.md](../README.md) for an overview of the system.

**Disclaimer:** This is a starting point. Production deployments require hardening, monitoring, and backups.

---

## Prerequisites

- A Linux server or VM (Ubuntu 20.04+ recommended)
- Docker and Docker Compose (for containerized deployment)
- PostgreSQL 13+ or managed database (RDS, Cloud SQL, etc.)
- GitHub OAuth app credentials
- At least one runner registered (see [quickspaces-runner](https://github.com/UtopikCode/quickspaces-runner))

---

## Quick Start (Docker Compose)

### 1. Clone the Repository

```bash
git clone https://github.com/UtopikCode/quickspaces-control-plane.git
cd quickspaces-control-plane
```

### 2. Set Up Environment

Create a `.env` file (copy from `.env.example`):

```bash
cp .env.example .env
```

Edit `.env` with your settings:

```bash
# GitHub OAuth
GITHUB_CLIENT_ID=your-github-app-client-id
GITHUB_CLIENT_SECRET=your-github-app-client-secret
GITHUB_OAUTH_REDIRECT_URI=https://your-domain.com/api/v1/auth/github/callback

# Control Plane
QUICKSPACES_LISTEN_ADDR=0.0.0.0:8080
QUICKSPACES_DATABASE_URL=postgresql://user:password@postgres:5432/quickspaces
QUICKSPACES_LOG_LEVEL=info

# Optional: Runner Coordination
QUICKSPACES_RUNNER_TLS_VERIFY=true

# Session Secrets (generate: python -c 'import secrets; print(secrets.token_hex(32))')\nQUICKSPACES_SESSION_SECRET=<your-secret-here>\n\n### 3. Start Services\n\n```bash\ndocker-compose up -d\n```\n\nThis starts:\n- **PostgreSQL** (database)\n- **Control Plane** (API server)\n- **Redis** (optional; for caching and sessions)\n\n### 4. Initialize Database\n\n```bash\ndocker-compose exec control-plane quickspaces-ctl db migrate\n```\n\n### 5. Verify\n\n```bash\ncurl http://localhost:8080/healthz\n```\n\nShould return:\n```json\n{ \"status\": \"healthy\" }\n```\n\n---\n\n## GitHub OAuth Setup\n\n### Create a GitHub OAuth App\n\n1. Go to GitHub Settings → Developer Settings → OAuth Apps\n2. Click \"New OAuth App\"\n3. Fill in:\n   - **Application name:** Quickspaces (Self-Hosted)\n   - **Homepage URL:** https://your-domain.com\n   - **Authorization callback URL:** https://your-domain.com/api/v1/auth/github/callback\n4. Copy **Client ID** and **Client Secret** to `.env`\n\n---\n\n## Runner Registration\n\nOnce the control plane is running, register a runner:\n\n```bash\n# From your runner machine\nexport QUICKSPACES_CONTROL_PLANE=https://your-domain.com\nexport QUICKSPACES_RUNNER_ID=runner-1\nexport QUICKSPACES_RUNNER_CAPACITY=5  # Max concurrent workspaces\n\n./quickspaces-runner\n```\n\nThe runner will register itself and begin accepting workspace assignments.\n\n---\n\n## Production Deployment\n\n### Database Backup\n\nSet up automated PostgreSQL backups:\n\n```bash\n#!/bin/bash\n# backup.sh\nBACKUP_FILE=\"/backups/quickspaces-$(date +%Y%m%d-%H%M%S).sql.gz\"\npg_dump \"$DATABASE_URL\" | gzip > \"$BACKUP_FILE\"\n```\n\nAdd to crontab:\n```bash\n0 2 * * * /usr/local/bin/backup.sh\n```\n\n### Monitoring\n\nSet up Prometheus + Grafana:\n\n```yaml\n# prometheus.yml\nscrape_configs:\n  - job_name: 'quickspaces-control-plane'\n    static_configs:\n      - targets: ['localhost:8080']\n    metrics_path: '/metrics'\n```\n\nThen import Quickspaces dashboard (forthcoming) into Grafana.\n\n### TLS/HTTPS\n\nUse Let's Encrypt (Certbot):\n\n```bash\nsudo certbot certonly --standalone -d your-domain.com\n```\n\nUpdate `docker-compose.yml` to mount certs:\n\n```yaml\nservices:\n  control-plane:\n    volumes:\n      - /etc/letsencrypt:/etc/letsencrypt:ro\n    environment:\n      QUICKSPACES_TLS_CERT=/etc/letsencrypt/live/your-domain.com/fullchain.pem\n      QUICKSPACES_TLS_KEY=/etc/letsencrypt/live/your-domain.com/privkey.pem\n```\n\n### Load Balancing\n\nFor multiple control plane instances:\n\n```\n    User\n      |\n      v\n  Nginx (Load Balancer)\n   /    \\    \\\n  CP-1 CP-2 CP-3\n   \\    |    /\n    v   v   v\n   Shared DB\n```\n\nNginx config:\n\n```nginx\nupstream quickspaces {\n    least_conn;  # Load balance by fewest connections\n    server cp-1.internal:8080;\n    server cp-2.internal:8080;\n    server cp-3.internal:8080;\n}\n\nserver {\n    listen 443 ssl http2;\n    server_name your-domain.com;\n\n    ssl_certificate /etc/letsencrypt/live/your-domain.com/fullchain.pem;\n    ssl_certificate_key /etc/letsencrypt/live/your-domain.com/privkey.pem;\n\n    location / {\n        proxy_pass http://quickspaces;\n        proxy_http_version 1.1;\n        proxy_set_header Upgrade $http_upgrade;\n        proxy_set_header Connection \"upgrade\";\n        proxy_set_header Host $host;\n        proxy_set_header X-Real-IP $remote_addr;\n        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;\n        proxy_set_header X-Forwarded-Proto $scheme;\n    }\n}\n```\n\n---\n\n## Troubleshooting\n\n### Control Plane Won't Start\n\n```bash\ndocker-compose logs control-plane\n```\n\nCheck:\n- Database URL is correct\n- PostgreSQL is running\n- Ports not in use (lsof -i :8080)\n\n### Runner Can't Register\n\n```bash\n# From runner machine\ncurl -X POST https://your-domain.com/api/v1/runners/register \\\n  -H \"Content-Type: application/json\" \\\n  -d '{ \"runner_id\": \"test\", ... }'\n```\n\nCheck:\n- Control plane is reachable\n- Network/firewall rules allow runner to reach control plane\n- TLS certificate is valid\n\n### High Latency\n\n- Check database connection latency\n- Look at GitHub API rate limiting (metrics)\n- Monitor runner heartbeat latency\n\n---\n\n## Maintenance\n\n### Updating\n\n```bash\ngit pull origin main\ndocker-compose pull\ndocker-compose up -d\n```\n\n### Database Migrations\n\n```bash\ndocker-compose exec control-plane quickspaces-ctl db migrate\n```\n\n### Viewing Logs\n\n```bash\ndocker-compose logs -f control-plane\n```\n\n---\n\n## Next Steps\n\n1. Deploy VS Code extension pointing to your control plane\n2. Create sample workspaces and verify startup\n3. Monitor metrics and logs\n4. Scale runners as needed\n\nSee [CONTRIBUTING.md](../CONTRIBUTING.md) for development setup.\n"
