const SW_VERSION = "v14";
const SHELL_CACHE = `open-radar-shell-${SW_VERSION}`;
const DATA_CACHE = `open-radar-data-${SW_VERSION}`;
const MEDIA_CACHE = `open-radar-media-${SW_VERSION}`;
const MAX_MEDIA_ITEMS = 240;

const APP_SHELL = [
  "./", "./index.html", "./style.css?v=13",
  "./js/boot.js?v=13", "./js/icons.js?v=13", "./js/i18n.js?v=13",
  "./js/search-engine.js?v=13", "./js/watchlist.js?v=13", "./js/stack.js?v=13",
  "./js/obtainium-packs.js?v=13",
  "./js/fx/lite-mode.js?v=13", "./js/fx/radar-canvas.js?v=13", "./js/fx/spotlight.js?v=13",
  "./js/fx/cards.js?v=13", "./js/fx/scroll.js?v=13", "./js/fx/counters.js?v=13",
  "./js/fx/magnetic.js?v=13", "./js/fx/transitions.js?v=13", "./js/fx/sheet.js?v=13",
  "./js/fx/palette.js?v=13", "./app.js?v=13",
  "./data/synonyms.json", "./data/alternatives.json", "./data/windows.json",
  "./data/curated_meta.json", "./config/features.json", "./icon.svg", "./manifest.json"
];

const toScopeUrl = (path) => new URL(path, self.registration.scope).href;

async function fetchWithTimeout(input, init, ms = 6000) {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), ms);
  try { return await fetch(input, { ...init, signal: ctrl.signal }); }
  finally { clearTimeout(timer); }
}

async function trimCache(cacheName, maxItems) {
  const cache = await caches.open(cacheName);
  const keys = await cache.keys();
  if (keys.length <= maxItems) return;
  await Promise.all(keys.slice(0, keys.length - maxItems).map((k) => cache.delete(k)));
}

function isValidCatalogPayload(d) {
  return Boolean(d && typeof d === "object" && Array.isArray(d.apps) && Array.isArray(d.categories) && d.apps.length > 0);
}

self.addEventListener("install", (event) => {
  event.waitUntil((async () => {
    const cache = await caches.open(SHELL_CACHE);
    await Promise.allSettled(APP_SHELL.map(async (p) => {
      const u = toScopeUrl(p);
      const r = await fetch(u, { cache: "no-cache" });
      if (r.ok) await cache.put(u, r);
    }));
  })());
});

self.addEventListener("activate", (event) => {
  const keep = new Set([SHELL_CACHE, DATA_CACHE, MEDIA_CACHE]);
  event.waitUntil((async () => {
    const names = await caches.keys();
    await Promise.all(names.filter((n) => n.startsWith("open-radar-") && !keep.has(n)).map((n) => caches.delete(n)));
    await self.clients.claim();
  })());
});

self.addEventListener("message", (event) => {
  const type = event.data?.type;
  if (type === "SKIP_WAITING") self.skipWaiting();
  else if (type === "CLEAR_CACHE") {
    event.waitUntil(caches.keys().then((ns) => Promise.all(ns.filter((n) => n.startsWith("open-radar-")).map((n) => caches.delete(n)))));
  }
});

// Stale-While-Revalidate for index.min.json (validates JSON before replacing cache!)
async function handleCatalogSWR(request, cleanPath, event) {
  const cleanKey = toScopeUrl(cleanPath);
  const cache = await caches.open(DATA_CACHE);
  const cached = await cache.match(cleanKey);

  const revalidate = (async () => {
    try {
      const res = await fetchWithTimeout(request.url, { cache: "no-store" }, 8000);
      if (!res || !res.ok) return null;
      const parsed = await res.clone().json();
      if (!isValidCatalogPayload(parsed)) return null;
      await cache.put(cleanKey, res.clone());
      return res;
    } catch {
      return null;
    }
  })();

  if (cached) {
    event.waitUntil(revalidate);
    return cached;
  }
  const fresh = await revalidate;
  if (fresh) return fresh;
  return new Response(JSON.stringify({ error: "offline", apps: [], categories: [] }), {
    status: 503, headers: { "Content-Type": "application/json; charset=utf-8", "X-Radar-Offline": "1" }
  });
}

async function handleDataRequest(request, cleanPath, isFeed = false) {
  const cleanKey = toScopeUrl(cleanPath);
  const cache = await caches.open(DATA_CACHE);
  try {
    const res = await fetchWithTimeout(request.url, { cache: "no-store" }, 7500);
    if (res && res.ok) {
      if (!isFeed) {
        const parsed = await res.clone().json();
        if (!isValidCatalogPayload(parsed)) throw new Error("Invalid catalog payload");
      }
      await cache.put(cleanKey, res.clone());
      return res;
    }
    throw new Error(`HTTP ${res?.status || 0}`);
  } catch {
    const cached = await cache.match(cleanKey);
    if (cached) {
      const headers = new Headers(cached.headers);
      headers.set("X-Radar-Offline", "1");
      return new Response(await cached.arrayBuffer(), { status: cached.status, statusText: cached.statusText, headers });
    }
    return isFeed
      ? new Response('<?xml version="1.0" encoding="UTF-8"?><rss version="2.0"><channel><title>Offline</title></channel></rss>', { status: 503, headers: { "Content-Type": "application/rss+xml; charset=utf-8", "X-Radar-Offline": "1" } })
      : new Response(JSON.stringify({ error: "offline", apps: [], categories: [] }), { status: 503, headers: { "Content-Type": "application/json; charset=utf-8", "X-Radar-Offline": "1" } });
  }
}

async function handleShellRequest(request) {
  const cache = await caches.open(SHELL_CACHE);
  const isNav = request.mode === "navigate";
  try {
    const res = await fetchWithTimeout(request.url, { cache: "no-cache", credentials: "same-origin" }, 4500);
    if (res && res.ok) { await cache.put(isNav ? toScopeUrl("./index.html") : request.url, res.clone()); return res; }
    throw new Error(`HTTP ${res?.status || 0}`);
  } catch {
    const fb = isNav ? ((await cache.match(toScopeUrl("./index.html"))) || (await cache.match(toScopeUrl("./")))) : ((await cache.match(request.url)) || (await cache.match(request.url, { ignoreSearch: true })));
    return fb || new Response("Offline. Please reconnect.", { status: 503, headers: { "Content-Type": "text/plain; charset=utf-8" } });
  }
}

async function handleMedia(request, event) {
  const cache = await caches.open(MEDIA_CACHE);
  const cached = await cache.match(request);
  const net = fetch(request).then(async (res) => {
    if (res && (res.ok || res.type === "opaque")) { await cache.put(request, res.clone()); await trimCache(MEDIA_CACHE, MAX_MEDIA_ITEMS); }
    return res;
  }).catch(() => null);
  if (cached) { event.waitUntil(net); return cached; }
  return (await net) || new Response("", { status: 404 });
}

self.addEventListener("fetch", (event) => {
  const { request } = event;
  if (request.method !== "GET") return;
  const url = new URL(request.url);
  if (url.protocol !== "http:" && url.protocol !== "https:") return;
  if (url.hostname === "api.github.com" || url.hostname === "reports.exodus-privacy.eu.org") return;
  const same = url.origin === self.location.origin;

  if (same && url.pathname.endsWith("/index.min.json")) { event.respondWith(handleCatalogSWR(request, "./index.min.json", event)); return; }
  if (same && url.pathname.endsWith("/apps.json")) { event.respondWith(handleDataRequest(request, "./apps.json", false)); return; }
  if (same && url.pathname.endsWith("/feed.xml")) { event.respondWith(handleDataRequest(request, "./feed.xml", true)); return; }
  if (same && (url.pathname.includes("/icons/") || url.pathname.includes("/data/shards/") || url.pathname.includes("/api/v1/"))) {
    event.respondWith(handleMedia(request, event));
    return;
  }
  if (same && (
    url.pathname.includes("/app/") || url.pathname.endsWith("/app") ||
    url.pathname.includes("/en/") || url.pathname.endsWith("/en") ||
    url.pathname.includes("/alternatives/") || url.pathname.endsWith("/alternatives") ||
    url.pathname.includes("/obtainium/") || url.pathname.endsWith("/obtainium") ||
    url.pathname.includes("/digest/") || url.pathname.includes("/badge/") ||
    url.pathname.includes("/sitemaps/") || url.pathname.endsWith("/sitemap.xml") ||
    url.pathname.endsWith("/robots.txt")
  )) return;
  if (same) { event.respondWith(handleShellRequest(request)); return; }

  const isMedia = (url.hostname === "github.com" && url.pathname.endsWith(".png")) ||
    url.hostname === "avatars.githubusercontent.com" || url.hostname === "f-droid.org" ||
    url.hostname === "apt.izzysoft.de" || url.hostname === "raw.githubusercontent.com" ||
    url.hostname === "user-images.githubusercontent.com" || url.hostname === "codeberg.org" || url.hostname === "gitlab.com";
  if (isMedia) event.respondWith(handleMedia(request, event));
});
