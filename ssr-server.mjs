import { createHash } from "node:crypto";
import { readFile } from "node:fs/promises";
import { createServer } from "node:http";
import { render } from "./dist/server/entry-server.js";

const [apiOrigin] = process.argv.slice(2);
const shell = await readFile(new URL("./dist/client/index.html", import.meta.url), "utf8");

const CACHE_TTL_MS = 60_000;
const pageCache = new Map();
const inFlight = new Map();

function escapeHTML(value) {
  const entities = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" };
  return String(value ?? "").replace(/[&<>"]/g, character => entities[character]);
}

function normalizePathname(rawUrl) {
  try {
    return new URL(rawUrl || "/", "http://127.0.0.1").pathname;
  } catch {
    return "/404";
  }
}

function buildPreloadLinks(portraitUrl) {
  if (!portraitUrl || typeof portraitUrl !== "string") return "";
  return `<link rel="preload" as="image" href="${escapeHTML(portraitUrl)}" fetchpriority="high">`;
}

async function renderDocument(pathname) {
  const page = await render(pathname, apiOrigin);
  const fields = {
    html: page.html,
    state: JSON.stringify(page.state).replace(/</g, "\\u003c"),
    title: escapeHTML(page.title),
    description: escapeHTML(page.description),
    robots: page.status === 404 ? "noindex, follow" : "index, follow",
    preload: page.status === 200 ? buildPreloadLinks(page.portraitUrl) : ""
  };
  const html = shell.replace(/<!--app-(html|state|title|description|robots|preload)-->/g, (_, key) => fields[key]);
  const etag = `W/"${createHash("sha256").update(html).digest("base64url").slice(0, 16)}"`;
  return {
    status: page.status,
    html,
    byteLength: Buffer.byteLength(html),
    etag,
    cacheable: page.state.pageDataComplete,
    expiresAt: Date.now() + CACHE_TTL_MS
  };
}

function getCachedDocument(pathname) {
  const cacheKey = pathname === "/" ? "/" : "__not_found__";
  const cached = pageCache.get(cacheKey);
  if (cached && cached.expiresAt > Date.now()) {
    return Promise.resolve(cached);
  }
  const pending = inFlight.get(cacheKey);
  if (pending) return pending;

  const request = renderDocument(pathname)
    .then(entry => {
      if (entry.cacheable) pageCache.set(cacheKey, entry);
      return entry;
    })
    .finally(() => {
      inFlight.delete(cacheKey);
    });
  inFlight.set(cacheKey, request);
  return request;
}

const server = createServer(async (request, response) => {
  try {
    const pathname = normalizePathname(request.url);
    const entry = await getCachedDocument(pathname);
    const headers = {
      "Content-Type": "text/html; charset=utf-8",
      "Content-Length": entry.byteLength,
      "Cache-Control": entry.cacheable ? "no-cache" : "no-store",
      ETag: entry.etag
    };
    if (entry.status === 200 && entry.cacheable && request.headers["if-none-match"] === entry.etag) {
      response.writeHead(304, {
        "Cache-Control": "no-cache",
        ETag: entry.etag
      }).end();
      return;
    }
    response.writeHead(entry.status, headers);
    response.end(request.method === "HEAD" ? undefined : entry.html);
  } catch (error) {
    console.error(error);
    response.writeHead(500, { "Content-Type": "text/plain; charset=utf-8" });
    response.end("Could not render the portfolio.");
  }
});

server.listen(0, "127.0.0.1", () => console.log(server.address().port));
