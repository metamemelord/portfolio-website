# Docker Compose Quick Reference

## One-Liner Start

```bash
cp .env.example .env && nano .env && docker compose up -d
```

## Common Commands

| Task | Command |
|------|---------|
| Start all services | `docker compose up -d` |
| Stop all services | `docker compose down` |
| View logs | `docker compose logs -f` |
| Service status | `docker compose ps` |
| Access app | http://localhost:3000 |
| Access Swagger UI | http://localhost:3000/swaggerui/index.html |
| MongoDB shell | `docker compose exec mongodb mongosh -u admin -p --authenticationDatabase admin` |
| Rebuild app | `docker compose build --no-cache` |
| Restart app | `docker compose restart portfolio` |
| Full reset | `docker compose down -v && docker compose up -d` |

## Environment Variables Required

```bash
# Absolute minimum to start
APP_AUTH=admin:password
MONGO_URI=mongodb://admin:password123@mongodb:27017/portfolio?authSource=admin
MONGO_PASSWORD=password123

# For email (optional)
MS_TENANT_ID=your-tenant-id
MS_CLIENT_ID=your-app-id
MS_EMAIL_KEY=your-client-secret
MS_GRAPH_SELF_USER_ID=your-user-id
```

## Service Status

```
Service      Container            Port    Exposure
------------ -------------------- ------- --------
MongoDB      portfolio-mongodb    27017   Host (27017:27017) & Internal
Portfolio    portfolio-app        3000    Host (${PORT:-3000}:3000)
```

## Docker Compose File Structure

```yaml
Services:
├── mongodb          # Database (required)
│   ├── Port: 27017 (mapped to host 27017)
│   ├── Health: mongosh ping
│   └── Volumes: mongodb_data, mongodb_config
│
└── portfolio        # Application (Go API/proxy + internal Node SSR renderer)
    ├── Port: 3000 (host port configurable via PORT)
    ├── Depends on: mongodb (healthy)
    ├── Health: GET /health
    └── Build: Multi-stage Dockerfile (Go builder + Vite UI builder -> node:26-alpine)

Networks:
└── portfolio        # Internal bridge network

Volumes:
├── mongodb_data     # Database persistence
└── mongodb_config   # MongoDB config persistence
```

## Typical Startup Sequence

1. `docker compose up -d` called
2. MongoDB image pulled (if not cached)
3. Portfolio image built (Go binary, Vite client/SSR bundles, Node runtime)
4. MongoDB container started
5. MongoDB health check runs (waits for ready)
6. Portfolio container started (after MongoDB healthy)
7. Go server connects to MongoDB, starts the Node SSR renderer (`ssr-server.mjs`) on a loopback port, and opens the HTTP port
8. Services are ready to use

**First startup**: ~5-10 minutes
**Subsequent startups**: ~10-30 seconds

## .env File Template

```bash
# Required
APP_AUTH=admin:MyPassword
MONGO_PASSWORD=MyMongoPassword
MONGO_URI=mongodb://admin:MyMongoPassword@mongodb:27017/portfolio?authSource=admin

# Optional - UI Testing Against Another Backend
PORTFOLIO_API_BASE_URL=

# Optional - Axiom OTLP Log Forwarding
AXIOM_LOG_INGEST_TOKEN=
AXIOM_LOG_INGEST_LOGSPACE=
AXIOM_LOG_INGEST_URL=

# Optional - Microsoft 365 Email
MS_TENANT_ID=
MS_CLIENT_ID=
MS_EMAIL_KEY=
MS_GRAPH_SELF_USER_ID=
SELF_EMAIL=noreply@gaurav.dev

# Optional - Server Config
PORT=3000
GIN_MODE=release
KEEP_ALIVE_CRON=false
KEEP_ALIVE_BASE_URL=http://localhost:3000

# Optional - TLS (leave blank to disable)
TLS_ENABLED=false
TLS_CERT_PATH=
TLS_KEY_PATH=
```

## Debugging

```bash
# Check if containers are running
docker compose ps

# View real-time logs
docker compose logs -f

# Check specific container
docker compose logs portfolio

# Execute command in container
docker compose exec portfolio sh

# Check MongoDB connection
docker compose exec portfolio sh -c 'echo "$MONGO_URI"'

# Test API endpoint
curl http://localhost:3000/health

# Restart single service
docker compose restart portfolio
```

## File Structure in Repository

```
portfolio-website/
├── docker-compose.yml                  # Docker Compose definition
├── .env.example                        # Example environment variables
├── DOCKER_COMPOSE_QUICK_REFERENCE.md   # Quick reference guide
├── Dockerfile                          # Multi-stage Go + Vite + Node SSR build
├── server.go                           # Main Go entry point
├── frontend.go                         # Node SSR process manager and API proxy
├── ssr-server.mjs                      # Internal Node HTTP server for Vue 3 SSR
├── index.html                          # Vite HTML shell with SSR placeholders
├── vite.config.js                      # Vite build configuration
├── src/                                # Vue 3 SSR frontend source
├── public/                             # Static public assets (favicon, img, robots, sitemap)
├── handlers/                           # API and page handlers
├── model/                              # Data models
├── db/                                 # Database setup
├── pkg/                                # Packages (worker, communication, logging, core)
└── go.mod                              # Go dependencies
```

## Network Diagram

```
┌─────────────────────────────────────────────┐
│  Host Machine (Your Computer)               │
├─────────────────────────────────────────────┤
│                                             │
│  Port ${PORT:-3000} ─► Portfolio Container  │
│                   ├─ Go server (:3000)      │
│                   ├─ Node SSR (127.0.0.1:*) │
│                   └─ http://localhost:3000  │
│                                             │
│  Port 27017 ──────► MongoDB Container       │
│                    ├─ Port 27017 (internal) │
│                    └─ mongodb://localhost   │
│                                             │
│  Docker Bridge Network (portfolio)          │
│  ├─ portfolio (portfolio-app)               │
│  ├─ mongodb (portfolio-mongodb)             │
│  └─ Can communicate freely                  │
│                                             │
└─────────────────────────────────────────────┘
```

## Scaling & Load Balancing

- **Not needed**: Portfolio is a single-instance application
- **MongoDB**: Single instance (can upgrade to replica set later)
- **For high traffic**: Use a reverse proxy (nginx/Cloudflare) in front of the Portfolio container

## Monitoring

```bash
# CPU and Memory usage
docker stats

# Container inspect
docker inspect portfolio-app

# Check resource limits
docker inspect portfolio-app | grep -i '"memory"'
```

## Integration with CI/CD

GitHub Actions (`.github/workflows/build.yml`) builds `linux/arm64` images, publishes them to `ghcr.io/metamemelord/portfolio-website`, and deploys the ARM64 image via Podman and systemd.

```bash
# Local image build with Compose
docker compose build
```
