# Frontend guidance

- Run `npm run build` from the repository root for frontend changes. This uses Vite to build the Vue 3 browser bundle (`dist/client`) and SSR bundle (`dist/server`).
- Follow the [SSR runbook](SPA-SEO.md) when changing route data, metadata, the document shell (`index.html`), the Node renderer (`ssr-server.mjs`), the Go proxy (`frontend.go`), the loader, or hydration.
