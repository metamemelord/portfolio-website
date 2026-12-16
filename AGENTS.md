# Repository guidance

Read the instructions for the files and behavior your task changes. When starting from the repository root, open the applicable files below before editing. For changes that span multiple areas, use the guidance for each affected area.

- **Go backend.** Run `go test ./...` for Go changes. The Docker build generates the Swagger package with `swag init -g server.go` before building the server.
- **GitHub repository feed.** Read [worker guidance](pkg/worker/AGENTS.md) when changing the worker, the `/api/repos` contract, or how repository cards consume the feed.
- **Frontend.** Read [frontend guidance](src/AGENTS.md) for changes under `src/`, to `index.html`, `vite.config.js`, `ssr-server.mjs`, `frontend.go`, the Vue/Vite build, or frontend assets under `public/`.
- **SSR and startup.** Read the [SSR runbook](src/SPA-SEO.md) for changes to `index.html`, `ssr-server.mjs`, `frontend.go`, the science loader, Vue SSR/hydration, route data, metadata, or what rendered pages display or link to. This applies when a backend change affects rendered homepage content or links.
