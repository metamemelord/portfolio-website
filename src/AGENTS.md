# Frontend guidance

- Run `npm run build` from the repository root for frontend changes. The Docker build sets `NODE_OPTIONS=--openssl-legacy-provider` for the Vue CLI build.
- Follow the [SPA SEO runbook](SPA-SEO.md) when changing homepage content, metadata, or links, including shared navigation and footer content. Refresh `public/index.html` in the same change when the runbook calls for a refresh.
- Use the same runbook for changes to the snapshot, loader, mount timing, or initial route startup. It covers the raw HTTP response and the browser handoff.
