# SPA SEO snapshot and startup loader

`public/index.html` is the Vue CLI template for the first HTTP response. It ships a static copy of the rendered homepage so a crawler can read the title, metadata, headings, text, and links before running JavaScript. The only visible part of that response is the full-viewport science loader. Once the initial route is ready, Vue replaces the loader and the snapshot with the live app.

### When to update the snapshot

- Refresh `public/index.html` in the same change whenever you change homepage content, headings, link destinations, repository cards, visible sections, shared navigation or footer content, or page metadata. Treat changes to which links the homepage displays as snapshot changes even when they originate in the backend or API.
- Use the latest rendered `https://gaurav.dev/` homepage as the production baseline. If the branch changes content that production has yet to ship, run the branch locally and incorporate the changed markup and metadata from its rendered UI. Keep the rest of the current public content and links. Capture the branch's complete rendered homepage when it has the full public data available.
- For CSS-only adjustments that leave the rendered content and links intact, run the frontend build. For changes to the loader, mount timing, route startup, or the snapshot itself, run the Docker and browser checks below as well.

### Capture and refresh the HTML

1. Open `https://gaurav.dev/` in a browser with JavaScript enabled. Wait for Vue to replace the startup loader and for the main content and API-driven sections to render. With Playwright, use `page.goto(...)`, wait for the expected repository card links under `#app`, then capture `await page.content()` or clone `document.documentElement` in `page.evaluate(...)`. Use the live DOM in the Elements panel if working manually. View Source shows the previous snapshot, so use it only to inspect what the server sent.
2. Check the live homepage against `GET /api/repos` at the same origin. For each entry displayed in the cards, capture its `html_url`, its View link from `homepage` when shown, and its upstream link from `fork_url` when shown. Capture links from both `metamemelord` and `PlanckProject` when the feed includes them. Check those URLs against the actual rendered anchors. The current UI only links to URLs it displays, so use the Vue card output to decide which optional URLs belong in the snapshot.
3. Copy the rendered homepage content, as HTML, into the hidden snapshot inside `#app`. Preserve meaningful headings, visible text, and real `<a href="...">` links, including the site navigation, blog, social profiles, technology links, project demos, and forks. Keep link destinations and labels from the live UI, including ordinary relative links such as `/blogs`. Freeze the animated profile heading to the full name from its `aria-label` and remove the transient typed cursor. Mark snapshot images `loading="lazy"` so they stay deferred while the snapshot is hidden.
4. Preserve the relevant head metadata, including the title, description, robots directives, sitemap, favicon, and any applicable social or structured metadata. Strip Cloudflare instrumentation and deployed application bundles from the copy. Remove their script tags, stylesheet links, and prefetch or preload links for hashed files under `/js/` and `/css/`. Keep intentional external stylesheets and the `/img/science.svg` image preload. Vue CLI injects the local build's current bundle references into `dist/index.html`.
5. Review the result for transient UI captured from the browser, such as an open dialog, a loading skeleton, or time-of-day classes on `<html>` or `<body>`. Reload the page into its normal state and recapture affected sections if needed. Keep the checked-in snapshot as a point-in-time copy. Live API updates enter the first response the next time the snapshot is refreshed.

### Preserve the startup structure

Keep a single `#app` mount element with this structure. The comment stands for the actual rendered HTML.

```html
<div id="app">
  <div id="startup-loader" role="status" style="position:fixed;inset:0;z-index:1000;display:flex;justify-content:center;align-items:center;background:#fff">
    <img src="/img/science.svg" alt="Loading portfolio">
  </div>
  <div hidden style="display:none!important">
    <!-- Rendered homepage headings, content, and links go here. -->
  </div>
</div>
```

The loader must be the first element inside `#app`, with an opaque background and full viewport coverage. The snapshot wrapper must be its hidden sibling. The inline `display:none!important` keeps the snapshot hidden from the first paint, including its text, links, and images. Keep the snapshot as ordinary HTML so a crawler reading the response can discover its anchors. The loader image is served from `public/img/science.svg` and may load eagerly.

Keep `src/main.js` mounting the Vue instance with `router.onReady(() => app.$mount("#app"))`. Initial routes are lazy-loaded. Waiting for the router prevents the app shell from replacing the loader while the initial route component is still downloading. Vue replaces the entire original `#app` node, which removes the loader and its hidden sibling together and renders the interactive UI. The live components load their API data through their normal lifecycle.

### Verify the result before finishing

1. Run `npm run build` with `NODE_OPTIONS=--openssl-legacy-provider`, or use the Docker build, whose UI stage runs the same command. Inspect the built `dist/index.html` to confirm Vue CLI injected current bundles and the static snapshot remains inside `#app`.
2. Build and run the app through Docker. `docker compose up --build --detach --wait` starts the app and MongoDB with the repository's compose file. Use the port reported by `docker compose ps`. If the local `.env` uses syntax Compose cannot parse, use an explicit Compose-compatible local env file or build with `docker buildx build --load -t portfolio-seo-check .` and run the image against a local MongoDB with test `APP_AUTH` and `MONGO_URI` values. Keep verification isolated from production.
3. Fetch `/` directly and confirm a successful HTTP response. Inspect its raw HTML or parse the response in a browser with JavaScript disabled. Confirm the title, description, headings, and actual `<a href>` elements are present. Compare the captured repository, View, and upstream URLs against the rendered homepage and its feed. Check the other important anchors too, including the blog and social links. Use the current URLs as the expected set instead of relying on a hard-coded link count. A browser inspected only after Vue mounts cannot establish what the first response contained.
4. In headless Chromium, register a Playwright request handler before navigating. Hold a promise for local requests whose resource type is `script` and whose pathname matches `/^\/js\/chunk-(?!vendors)/` in the current build. Allow the main and vendor bundles, styles, and loader image to load. Navigate with `waitUntil: "commit"` so the test can inspect the page while the route chunk is pending. Wait for the held request and for the loader image to have a positive `naturalWidth`.
5. With the chunk still held, confirm that `#startup-loader` is the first element in `#app`, the snapshot wrapper computes to `display: none`, and the science SVG is the only visible image. Use `document.elementFromPoint(...)` at the four viewport corners and the center to verify full-screen coverage. Check desktop and mobile viewport sizes. Repeat on `/blogs` when changing startup or routing behavior.
6. Release the route chunk. Confirm the original loader and snapshot nodes detach, the route content appears, and a real interaction works, such as opening the Contact me dialog. Check for uncaught browser errors. Report the raw-response link check and the browser handoff separately. Search engine indexing is a separate verification from serving discoverable links in the first response.
