# Server rendering and startup

Go serves the public HTTP port, API routes, and static assets from `dist/client` (`/assets`, `/img`, `/favicon.ico`, `/robots.txt`, and `/sitemap.xml`). On startup, `frontend.go` launches the Node renderer (`ssr-server.mjs`) on a private loopback port and proxies non-API `GET`/`HEAD` page requests to it. Node reads the existing `/api/*` endpoints over a private Go loopback listener, including when the public site uses TLS.

For local UI testing, `PORTFOLIO_API_BASE_URL` forwards `/api` requests from both the browser and renderer to the configured backend. The browser continues to request the local site’s origin.

On a cache miss, the renderer creates a fresh Vue 3 app, router, and Vuex store (`src/entry-server.js`, `src/main.js`, `src/routes.js`, `src/store/store.js`). Before rendering, `src/page-data.js` loads and trims the route's data and Vue renders the matching components into the Vite document shell (`index.html`). Node caches complete HTML for 60 seconds and supports `ETag` validation for successful pages. It preloads the resolved portrait image and embeds the serialized store state (`#app-state`) so `src/entry-client.js` can hydrate the same markup. When data is unavailable, Node returns the HTML with `Cache-Control: no-store` and the browser retries the missing requests after hydration. Go compresses text/JS/CSS/SVG/JSON responses with gzip and serves `/assets/*` with immutable caching. Keep browser-only work in `mounted` hooks and keep the initial output deterministic between server and browser (for example, deriving relative timestamps and the footer year from `store.state.renderedAt` in UTC).

The science loader (`#startup-loader` in `index.html`) covers the page until Vue hydrates, completes its initial `nextTick`, and the intro portrait (`.main__intro-image`) finishes decoding (up to a 1-second timeout). With JavaScript disabled, `<noscript>` styles hide the loader and reveal the server-rendered page and its links directly. External icon stylesheets (Font Awesome and pinned Devicon) intentionally remain render-blocking so icons render cleanly on first paint.

## Verify changes

1. Run `npm run build` or use `docker compose up --build --detach --wait` to build both bundles (`dist/client` and `dist/server`) and run the application and MongoDB. Use a Compose-compatible local env file if the workspace `.env` cannot be parsed.
2. Fetch `/` without running JavaScript. Check metadata, section anchors, and the external Medium and WordPress links. Compare repository links with `/api/repos`, including View and upstream destinations where present. Former blog pages (`/blogs`, `/blog/:id`) should return 404 and the blog APIs (`/api/blogs`, `/api/wordpress`) should still serve their existing responses.
3. In Chromium, delay the JavaScript from `/assets/` at desktop and mobile widths. Check that the loader covers the viewport and the server DOM exists behind it. Release the script and verify hydration preserves those nodes, reveals the populated page, and enables navigation and the contact dialog.
4. Check for hydration warnings and verify that the existing API endpoints return their expected responses.
