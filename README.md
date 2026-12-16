[![Build and publish](https://github.com/metamemelord/portfolio-website/actions/workflows/build.yml/badge.svg)](https://github.com/metamemelord/portfolio-website/actions/workflows/build.yml)

# Gaurav Saini Portfolio Website 

**Live at**: [grv.app](https://grv.app) | [gaurav.dev](https://gaurav.dev) | [gauravsaini.dev](https://gauravsaini.dev) | [metamemelord.com](https://metamemelord.com) | [metamemelord.dev](https://metamemelord.dev)

## Features

### 📊 Content Management
- **Blog Posts API**: Create, read, update, and delete blog posts with visibility control via `/api/blogs` and `/api/blog` (the frontend links directly to external Medium and WordPress blogs rather than hosting blog pages)
- **Work Experience**: Manage professional experience entries with dates, companies, and descriptions
- **Technologies**: Curate and showcase technology stack with metadata, ordering, and display flags
- **Social Media Links**: Manage social profiles with custom handles, metadata, and display flags
- **User Profile**: Dynamic portfolio profile with occupation, location, and contact information

### 🔄 Real-time Data Integration
- **GitHub Repositories**: Syncs up to 50 public repositories from `metamemelord` and `PlanckProject`, ordered by most recent push across both sources
- **WordPress Blogs API**: Live sync of WordPress blog posts with scheduled updates via `/api/wordpress` and `/api/wordpress/:id` (intentionally kept intact as an API while the UI links externally to WordPress and Medium)
- **Automatic Scheduler**: Periodic data refresh every 2 hours to keep content current
- **Data Caching**: In-memory caching for profile, GitHub, WordPress, and redirection data; short-TTL SSR response caching with `ETag`; gzip compression; and immutable `Cache-Control` headers for Vite hashed assets (`/assets/*`)

### 🔗 URL Management
- **Built-in URL Shortener**: Create short, memorable URLs backed by MongoDB
- **Query Parameter Support**: Forward query parameters through short links
- **Path Forwarding**: Support for path-based routing in redirections
- **Expiry Management**: Set expiration dates for temporary short links
- **Hit Tracking**: Track click counts on all redirections
- **Subdomain Redirection**: Route requests through subdomains without relying on DNS changes

### 🔐 Authentication & Security
- **Basic Auth**: Secure endpoints with basic authentication
- **Credential Verification**: Admin-only operations for content management
- **Role-based Access**: Separate public GET endpoints from authenticated POST/PUT/DELETE operations

### 📧 Communication
- **Email Integration**: Send emails via Microsoft 365 Graph API
- **Contact Form**: Public endpoint for portfolio visitors to send messages
- **Dynamic Email Routing**: Support for custom email templates and recipients

### 📚 API Documentation
- **Swagger UI**: Complete interactive API documentation at `/swaggerui/index.html`
- **Auto-generated Docs**: Documentation automatically generated and embedded in Docker image
- **CI/CD Integration**: Swagger docs regenerated on every deployment

### 🐳 DevOps & Infrastructure
- **Docker Support**: Multi-stage Docker build (Go server builder, Vite UI builder, and Node 26 Alpine runtime hosting both the Go server and the internal Node SSR renderer)
- **Docker Compose**: Complete local development environment with MongoDB
- **MongoDB Integration**: Persistent data storage with health checks
- **Environment Configuration**: Configurable via environment variables (see `.env.example`)
- **TLS/HTTPS**: Optional TLS encryption with custom certificates
- **GitHub Actions**: Automated CI/CD pipeline with ARM64 (`linux/arm64`) builds published to GHCR and automated deployment
- **Keep-Alive Service**: Automatic uptime monitoring and keep-alive pings
- **Container Health Checks**: Built-in health endpoints for orchestration

### 🎨 Frontend
- **Vue 3 SSR**: Server-rendered portfolio (Go reverse-proxying page requests to an internal Node renderer `ssr-server.mjs`) with section navigation, external writing links, and browser hydration
- **Dynamic Time-of-Day Theme**: Continuous 24-hour theme engine driven by CSS variables and the viewer's local clock, paired with an interactive sun/moon celestial slider along the bottom edge of the navbar (6 dynamic SVG stages; dragging locks the chosen theme)
- **Repository Cards**: Shows original repositories and forks in one list. Cards link to the source code, the repository homepage when provided, and the upstream repository when available for a fork. When GitHub omits a fork's language, the card uses the upstream language if available.
- **Static Asset Serving**: Optimized CSS, JavaScript, and image delivery from `dist/client`
- **Sitemap & Robots.txt**: SEO optimization support
- **CORS Support**: Cross-origin requests properly configured

### 🛠️ Developer Experience
- **Frontend Build**: Vite builds browser (`dist/client`) and SSR (`dist/server`) bundles via `npm run build`
- **Code Generation**: Enum types generated from code (`go generate ./...`)
- **Dependency Management**: Go modules for backend, npm for frontend
- **Database Persistence**: MongoDB volumes for data retention across restarts

## Testing the UI against another backend

Set `PORTFOLIO_API_BASE_URL` to the backend root. Server-rendered data and browser API requests both use that backend. Include a deployment prefix if needed, such as `https://example.com/portfolio`. The app adds `/api/...` to that root.

For a backend running on your computer, run this from PowerShell with Docker Desktop:

```powershell
$env:PORTFOLIO_API_BASE_URL = 'http://host.docker.internal:8080'
$env:PORT = '3001'
docker compose --env-file .env.example up -d --wait
```

Open `http://localhost:3001`. Clear the setting and rerun Compose to switch back to the bundled Go API and local MongoDB. Changing the URL only requires recreating the Compose app container, or restarting the process if running Go directly.

## Axiom logs

Set `AXIOM_LOG_INGEST_TOKEN` to an ingest token, `AXIOM_LOG_INGEST_LOGSPACE` to the
target dataset, and `AXIOM_LOG_INGEST_URL` to the full OTLP logs endpoint in your
local `.env`. The Go server forwards application and Gin logs to Axiom in batches
while continuing to write to the container console. Leave `AXIOM_LOG_INGEST_TOKEN`
empty for console-only logging. See the [Axiom OTLP setup guide](https://axiom.co/docs/send-data/opentelemetry).

For GitHub Actions deployments, configure the `CONTAINER_AXIOM_LOG_INGEST_TOKEN`
repository secret and the `CONTAINER_AXIOM_LOG_INGEST_LOGSPACE` and
`CONTAINER_AXIOM_LOG_INGEST_URL` repository variables.
