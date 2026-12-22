import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import vm from "node:vm";

function loadScript(filePath, sandbox) {
  const code = fs.readFileSync(filePath, "utf8");
  vm.runInContext(code, sandbox, { filename: filePath });
}

function makeSandbox() {
  const storage = new Map();
  const ctx = vm.createContext({
    console,
    URL,
    URLSearchParams,
    localStorage: {
      getItem: (k) => (storage.has(k) ? storage.get(k) : null),
      setItem: (k, v) => storage.set(k, String(v)),
      removeItem: (k) => storage.delete(k)
    }
  });
  ctx.window = ctx;
  ctx.globalThis = ctx;
  return ctx;
}

test("Search Engine 3.0: Arabic normalization, Arabizi, XSS escaping & ranking", () => {
  const ctx = makeSandbox();
  loadScript("js/search-engine.js", ctx);
  const syn = JSON.parse(fs.readFileSync("data/synonyms.json", "utf8"));
  const { RadarSearchEngine, normalizeText, escapeHtml } = ctx.RadarSearch;

  assert.equal(normalizeText("الْقُرْآنُ الكَـرِيمُ"), "القران الكريم");
  assert.equal(normalizeText("أندرويد ١٥"), "اندرويد 15");
  assert.ok(!escapeHtml('<img src=x onerror="alert(1)">').includes("<img"));

  const eng = new RadarSearchEngine(syn);
  eng.indexItems([
    { name: "Quran-Offline", full_name: "dev/quran-offline", description: "Offline Quran mushaf reader", topics: ["quran", "mushaf"], categories: ["quran-apps"], stars: 120, radar_score: 84, has_apk: true, activity_status: "hot", alternative_to: ["muslim-pro"] },
    { name: "MegaNotes", full_name: "org/meganotes", description: "Notes app mentioning quran once", topics: ["notes"], categories: ["productivity"], stars: 90000, radar_score: 95, has_apk: true, activity_status: "hot" }
  ]);

  const r1 = eng.search("تطبيق قرآن بدون نت");
  assert.equal(r1.results[0].item.name, "Quran-Offline");

  const r2 = eng.search("mos7af offline");
  assert.equal(r2.results[0].item.name, "Quran-Offline");
});

test("Device Compatibility Engine 2.0: 3-state compatible / incompatible / unknown", () => {
  const ctx = makeSandbox();
  loadScript("js/obtainium-packs.js", ctx);
  const dp = new ctx.RadarExtras.RadarDeviceProfile();
  dp.save({ abi: "arm64-v8a", androidSdk: 30, preferFoss: true, preferNoGms: false, preferUniversal: false });

  assert.equal(dp.checkCompatibility({ has_apk: true, min_sdk: 26, apk_abis: ["arm64-v8a"] }).status, "compatible");
  assert.equal(dp.checkCompatibility({ has_apk: true, min_sdk: 33, apk_abis: ["arm64-v8a"] }).status, "incompatible");
  assert.equal(dp.checkCompatibility({ has_apk: true, min_sdk: 0, apk_abis: ["arm64-v8a"] }).status, "unknown");
  assert.equal(dp.checkCompatibility({ has_apk: true, min_sdk: 26, apk_abis: ["armeabi-v7a"] }).status, "incompatible");
});

test("Watchlist migration & backup/restore integrity", () => {
  const ctx = makeSandbox();
  loadScript("js/watchlist.js", ctx);
  const wl = new ctx.RadarWatchlist();
  wl.toggle({ full_name: "mihonapp/mihon", name: "Mihon", tag: "v0.18", html_url: "https://github.com/mihonapp/mihon" });
  assert.equal(wl.count(), 1);
  const updates = wl.syncWithCatalog([{ full_name: "mihonapp/mihon", name: "Mihon", tag: "v0.19", html_url: "https://github.com/mihonapp/mihon" }]);
  assert.equal(updates.length, 1);
  const backup = wl.exportBackup();
  const wl2 = new ctx.RadarWatchlist();
  const res = wl2.importBackup(backup);
  assert.equal(res.total, 1);
});

test("Taxonomy & Community Catalog & Windows Data Integrity", () => {
  const cats = JSON.parse(fs.readFileSync("categories.json", "utf8"));
  assert.ok(cats.categories.length >= 40, `expected >= 40 categories, got ${cats.categories.length}`);
  const comm = JSON.parse(fs.readFileSync("data/community_catalog.json", "utf8"));
  assert.ok(Array.isArray(comm.entries) && comm.entries.length >= 20);
  const win = JSON.parse(fs.readFileSync("data/windows.json", "utf8"));
  assert.ok(Array.isArray(win.apps) && win.apps.length >= 30);
});

test("My Stack local persistence, update detection & alternative_to recommendations", () => {
  const ctx = makeSandbox();
  loadScript("js/stack.js", ctx);
  const st = new ctx.RadarMyStack();
  const catalog = [
    { id: "mihonapp/mihon", name: "Mihon", tag: "v0.19", radar_score: 92, alternative_to: ["tachiyomi"] },
    { id: "komikku-app/komikku", name: "Komikku", tag: "v1.12", radar_score: 88, alternative_to: ["tachiyomi"] }
  ];
  st.toggle({ id: "mihonapp/mihon", name: "Mihon", tag: "v0.18" });
  assert.equal(st.count(), 1);
  assert.equal(st.hasUpdate(catalog[0]), true);
  const recs = st.recommendFromAlternatives(catalog);
  assert.equal(recs.length, 1);
  assert.equal(recs[0].item.id, "komikku-app/komikku");
});

test("v13 Config Feature Flags & Manual Overrides & Schema v9", () => {
  const ff = JSON.parse(fs.readFileSync("config/features.json", "utf8"));
  assert.equal(ff.flags.score_v4, true);
  assert.equal(ff.flags.index_min, true);
  const ov = JSON.parse(fs.readFileSync("data/overrides.json", "utf8"));
  assert.ok(ov.entries["godotengine/godot"]);
  assert.ok(ov.entries["connectbot/connectbot"]);
  const sc = JSON.parse(fs.readFileSync("schemas/apps.schema.json", "utf8"));
  assert.equal(sc.properties.schema_version.minimum, 9);
});
