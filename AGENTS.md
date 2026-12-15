# Repository guidance

Read the instructions for the files and behavior your task changes. When starting from the repository root, open the applicable files below before editing. For changes that span multiple areas, use the guidance for each affected area.

- **Go backend.** Run `go test ./...` for Go changes. The Docker build generates the Swagger package with `swag init -g server.go` before building the server.
- **GitHub repository feed.** Read [worker guidance](pkg/worker/AGENTS.md) when changing the worker, the `/api/repos` contract, or how repository cards consume the feed.
- **Frontend.** Read [frontend guidance](src/AGENTS.md) for changes under `src/`, to the Vue build, or to frontend assets under `public/`.
- **Homepage SEO and startup.** Read the [snapshot runbook](src/SPA-SEO.md) for changes to `public/index.html`, the science loader, Vue startup, or what the homepage displays or links to. This applies when a backend change affects rendered homepage content or links.
