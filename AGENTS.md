# Repository guidance

## GitHub repositories

- `pkg/worker/worker.go` refreshes the public repositories from `metamemelord` and `PlanckProject`. It merges the lists, sorts by `pushed_at` descending, and keeps up to 50 entries. If either list request fails, the worker keeps the previous cache. If a fork's parent lookup fails, the worker still includes the fork.
- `GET /api/repos` serves the cached list. `model/repository.go` defines the response, including the optional `homepage`, `fork_url`, and `fork_homepage` fields. The worker uses GitHub's `fork` flag internally to decide which repositories need a parent lookup. If GitHub omits a fork's language, the worker uses the parent's language when available.
- The Vue components under `src/components/Home components/Github/` render the list in API order. Each card links to its code, adds a View action for `homepage`, and links to the upstream repository when `fork_url` is present.

## Verification

- Run `go test ./...` for Go changes. The Docker build generates the Swagger package with `swag init -g server.go` before building the server.
- Run `npm run build` for frontend changes. The Docker build sets `NODE_OPTIONS=--openssl-legacy-provider` for the Vue CLI build.
