const SW_VERSION = "v8";
const SHELL_CACHE = `open-radar-shell-${SW_VERSION}`;
const DATA_CACHE = `open-radar-data-${SW_VERSION}`;
const MEDIA_CACHE = `open-radar-media-${SW_VERSION}`;
const MAX_MEDIA_ITEMS = 220;

const APP_SHELL = [
  "./",
  "./index.html",
  "./style.css?v=5",
  "./js/search-engine.js?v=7",
  "./js/watchlist.js?v=7",
  "./js/obtainium-packs.js?v=7",
  "./app.js?v=7",
  "./data/synonyms.json",
  "./icon.svg",
  "./manifest.json"
];

const toScopeUrl = (path) => new URL(path, self.registration.scope).href;

async function fetchWithTimeout(input, init, ms = 4500) {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), ms);
  try {
    return await fetch(input, { ...init, signal: ctrl.signal });
  } finally {
    clearTimeout(timer);
  }
}

async function trimCache(cacheName, maxItems) {
  const cache = await caches.open(cacheName);
  const keys = await cache.keys();
  if (keys.length <= maxItems) return;
  const excess = keys.length - maxItems;
  await Promise.all(keys.slice(0, excess).map((k) => cache.delete(k)));
}

self.addEventListener("install", (event) => {
  event.waitUntil((async () => {
    const cache = await caches.open(SHELL_CACHE);
    await Promise.allSettled(
      APP_SHELL.map(async (path) => {
        const url = toScopeUrl(path);
        const res = await fetch(url, { cache: "no-cache" });
        if (res.ok) await cache.put(url, res);
      })
    );
    await self.skipWaiting();
  })());
});

self.addEventListener("activate", (event) => {
  const keep = new Set([SHELL_CACHE, DATA_CACHE, MEDIA_CACHE]);
  event.waitUntil((async () => {
    const names = await caches.keys();
    await Promise.all(
      names.filter((n) => n.startsWith("open-radar-") && !keep.has(n)).map((n) => caches.delete(n))
    );
    await self.clients.claim();
  })());
});

self.addEventListener("message", (event) => {
  const type = event.data?.type;
  if (type === "SKIP_WAITING") {
    self.skipWaiting();
  } else if (type === "CLEAR_CACHE") {
    event.waitUntil(
      caches.keys().then((names) =>
        Promise.all(names.filter((n) => n.startsWith("open-radar-")).map((n) => caches.delete(n)))
      )
    );
  }
});

async function handleDataRequest(request, cleanPath, isFeed = false) {
  const cleanKey = toScopeUrl(cleanPath);
  const cache = await caches.open(DATA_CACHE);
  try {
    const res = await fetchWithTimeout(request.url, { cache: "no-store" }, 7000);
    if (res && res.ok) {
      await cache.put(cleanKey, res.clone());
      return res;
    }
    throw new Error(`HTTP ${res?.status || 0}`);
  } catch {
    const cached = await cache.match(cleanKey);
    if (cached) {
      const headers = new Headers(cached.headers);
      headers.set("X-Radar-Offline", "1");
      const body = await cached.arrayBuffer();
      return new Response(body, {
        status: cached.status,
        statusText: cached.statusText,
        headers
      });
    }
    if (isFeed) {
      return new Response("<?xml version=\"1.0\" encoding=\"UTF-8\"?><rss version=\"2.0\"><channel><title>Offline</title></channel></rss>", {
        status: 503,
        headers: { "Content-Type": "application/rss+xml; charset=utf-8", "X-Radar-Offline": "1" }
      });
    }
    return new Response(JSON.stringify({ error: "offline", apps: [], categories: [] }), {
      status: 503,
      headers: { "Content-Type": "application/json; charset=utf-8", "X-Radar-Offline": "1" }
    });
  }
}

async function handleShellRequest(request) {
  const cache = await caches.open(SHELL_CACHE);
  const isNav = request.mode === "navigate";
  try {
    const res = await fetchWithTimeout(request.url, { cache: "no-cache", credentials: "same-origin" }, 4000);
    if (res && res.ok) {
      await cache.put(isNav ? toScopeUrl("./index.html") : request.url, res.clone());
      return res;
    }
    throw new Error(`HTTP ${res?.status || 0}`);
  } catch {
    const fallback = isNav
      ? (await cache.match(toScopeUrl("./index.html"))) || (await cache.match(toScopeUrl("./")))
      : (await cache.match(request.url)) || (await cache.match(request.url, { ignoreSearch: true }));
    if (fallback) return fallback;
    return new Response("أنت غير متصل بالإنترنت حاليًا. أعد المحاولة عند عودة الاتصال.", {
      status: 503,
      headers: { "Content-Type": "text/plain; charset=utf-8" }
    });
  }
}

async function handleMediaOrFont(request, event) {
  const cache = await caches.open(MEDIA_CACHE);
  const cached = await cache.match(request);
  const networkUpdate = fetch(request)
    .then(async (res) => {
      if (res && (res.ok || res.type === "opaque")) {
        await cache.put(request, res.clone());
        await trimCache(MEDIA_CACHE, MAX_MEDIA_ITEMS);
      }
      return res;
    })
    .catch(() => null);

  if (cached) {
    event.waitUntil(networkUpdate);
    return cached;
  }
  const fresh = await networkUpdate;
  return fresh || new Response("", { status: 404 });
}

self.addEventListener("fetch", (event) => {
  const { request } = event;
  if (request.method !== "GET") return;

  const url = new URL(request.url);
  if (url.protocol !== "http:" && url.protocol !== "https:") return;
  if (url.hostname === "api.github.com") return;

  const isSameOrigin = url.origin === self.location.origin;

  if (isSameOrigin && url.pathname.endsWith("/apps.json")) {
    event.respondWith(handleDataRequest(request, "./apps.json", false));
    return;
  }

  if (isSameOrigin && url.pathname.endsWith("/feed.xml")) {
    event.respondWith(handleDataRequest(request, "./feed.xml", true));
    return;
  }

  if (isSameOrigin) {
    event.respondWith(handleShellRequest(request));
    return;
  }

  const isFont = url.hostname === "fonts.googleapis.com" || url.hostname === "fonts.gstatic.com";
  const isStoreOrAvatar =
    (url.hostname === "github.com" && url.pathname.endsWith(".png")) ||
    url.hostname === "avatars.githubusercontent.com" ||
    url.hostname === "f-droid.org" ||
    url.hostname === "apt.izzysoft.de" ||
    url.hostname === "raw.githubusercontent.com" ||
    url.hostname === "user-images.githubusercontent.com" ||
    url.hostname === "codeberg.org" ||
    url.hostname === "gitlab.com";

  if (isFont || isStoreOrAvatar) {
    event.respondWith(handleMediaOrFont(request, event));
  }
});
