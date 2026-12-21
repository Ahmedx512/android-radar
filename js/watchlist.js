/* ==========================================================================
   Android Radar 2.0 — Personal Watchlist & Version-Diff Engine (js/watchlist.js)
   - Migrates seamlessly from open_radar_favorites_v2 (zero data loss)
   - Tracks last-seen release tag per saved app to detect newer versions locally
   - Export / Import validated JSON backups (no backend required)
   - Transparent static-site behavior: checks diffs when fresh apps.json loads
   ========================================================================== */

(function (global) {
  "use strict";

  const LEGACY_FAV_KEY = "open_radar_favorites_v2";
  const WATCHLIST_KEY = "open_radar_watchlist_v3";

  function safeParse(raw, fallback) {
    try {
      const v = JSON.parse(raw);
      return v ?? fallback;
    } catch {
      return fallback;
    }
  }

  class RadarWatchlist {
    constructor() {
      this.entries = [];
      this.load();
    }

    load() {
      let raw = null;
      try { raw = localStorage.getItem(WATCHLIST_KEY); } catch {}
      if (raw) {
        const parsed = safeParse(raw, []);
        if (Array.isArray(parsed)) {
          this.entries = parsed.filter((e) => e && e.full_name);
          return this.entries;
        }
      }
      let legacyRaw = null;
      try { legacyRaw = localStorage.getItem(LEGACY_FAV_KEY); } catch {}
      if (legacyRaw) {
        const legacy = safeParse(legacyRaw, []);
        if (Array.isArray(legacy)) {
          const now = new Date().toISOString();
          this.entries = legacy
            .filter((item) => item && item.full_name)
            .map((item) => ({
              full_name: item.full_name,
              github_id: item.github_id || 0,
              seen_tag: item.tag || "",
              saved_at: now,
              snapshot: item
            }));
          this.save();
          return this.entries;
        }
      }
      this.entries = [];
      return this.entries;
    }

    save() {
      try {
        localStorage.setItem(WATCHLIST_KEY, JSON.stringify(this.entries));
        localStorage.setItem(LEGACY_FAV_KEY, JSON.stringify(this.entries.map((e) => e.snapshot).filter(Boolean)));
      } catch {}
    }

    count() { return this.entries.length; }

    has(fullName, ghId) {
      const slug = String(fullName || "").toLowerCase();
      return this.entries.some((e) =>
        (ghId && e.github_id && e.github_id === ghId) ||
        String(e.full_name || "").toLowerCase() === slug
      );
    }

    getEntry(fullName, ghId) {
      const slug = String(fullName || "").toLowerCase();
      return this.entries.find((e) =>
        (ghId && e.github_id && e.github_id === ghId) ||
        String(e.full_name || "").toLowerCase() === slug
      ) || null;
    }

    toggle(item) {
      if (!item?.full_name) return { added: false };
      const slug = item.full_name.toLowerCase();
      const idx = this.entries.findIndex((e) =>
        (item.github_id && e.github_id && e.github_id === item.github_id) ||
        String(e.full_name || "").toLowerCase() === slug
      );
      if (idx >= 0) {
        this.entries.splice(idx, 1);
        this.save();
        return { added: false };
      }
      this.entries.unshift({
        full_name: item.full_name,
        github_id: item.github_id || 0,
        seen_tag: item.tag || "",
        saved_at: new Date().toISOString(),
        snapshot: item
      });
      this.save();
      return { added: true };
    }

    syncWithCatalog(items) {
      if (!Array.isArray(items) || !items.length) return [];
      const bySlug = new Map();
      const byGhId = new Map();
      for (const it of items) {
        if (it.full_name) bySlug.set(it.full_name.toLowerCase(), it);
        if (it.github_id) byGhId.set(it.github_id, it);
      }
      const updates = [];
      let changed = false;
      for (const entry of this.entries) {
        const live = (entry.github_id && byGhId.get(entry.github_id)) || bySlug.get(String(entry.full_name || "").toLowerCase());
        if (!live) continue;
        if (live.full_name !== entry.full_name) { entry.full_name = live.full_name; changed = true; }
        if (live.github_id && !entry.github_id) { entry.github_id = live.github_id; changed = true; }
        const liveTag = live.tag || "";
        const hasNewVersion = Boolean(liveTag && entry.seen_tag && liveTag !== entry.seen_tag);
        entry.has_update = hasNewVersion;
        entry.latest_tag = liveTag;
        entry.snapshot = live;
        changed = true;
        if (hasNewVersion) updates.push({ item: live, fromTag: entry.seen_tag, toTag: liveTag });
      }
      if (changed) this.save();
      return updates;
    }

    markSeen(item) {
      if (!item?.full_name) return;
      const entry = this.getEntry(item.full_name, item.github_id);
      if (!entry) return;
      if (item.tag && entry.seen_tag !== item.tag) {
        entry.seen_tag = item.tag;
        entry.has_update = false;
        this.save();
      }
    }

    markAllSeen() {
      for (const e of this.entries) {
        if (e.latest_tag) e.seen_tag = e.latest_tag;
        else if (e.snapshot?.tag) e.seen_tag = e.snapshot.tag;
        e.has_update = false;
      }
      this.save();
    }

    getItems() {
      return this.entries.map((e) => {
        const snap = e.snapshot ? { ...e.snapshot } : { full_name: e.full_name, name: e.full_name };
        snap._watch_seen_tag = e.seen_tag || "";
        snap._watch_has_update = Boolean(e.has_update);
        return snap;
      });
    }

    getUpdates() {
      return this.entries
        .filter((e) => e.has_update && e.snapshot)
        .map((e) => ({ item: e.snapshot, fromTag: e.seen_tag, toTag: e.latest_tag || e.snapshot.tag }));
    }

    exportBackup() {
      return JSON.stringify({
        schema: "open-android-radar-watchlist/v1",
        exported_at: new Date().toISOString(),
        count: this.entries.length,
        entries: this.entries.map((e) => ({
          full_name: e.full_name,
          github_id: e.github_id || 0,
          seen_tag: e.seen_tag || "",
          saved_at: e.saved_at || "",
          snapshot: e.snapshot || null
        }))
      }, null, 2);
    }

    importBackup(jsonText) {
      const parsed = safeParse(jsonText, null);
      if (!parsed || typeof parsed !== "object") {
        throw new Error("ملف النسخة الاحتياطية غير صالح (JSON غير صحيح).");
      }
      const list = Array.isArray(parsed.entries)
        ? parsed.entries
        : (Array.isArray(parsed.items) ? parsed.items.map((it) => ({ full_name: it.full_name, github_id: it.github_id || 0, seen_tag: it.tag || "", snapshot: it })) : null);
      if (!list) {
        throw new Error("هيكل ملف النسخة الاحتياطية غير معروف.");
      }
      let added = 0;
      for (const raw of list) {
        const fn = typeof raw?.full_name === "string" ? raw.full_name.trim() : "";
        if (!fn || !fn.includes("/")) continue;
        if (this.has(fn, raw.github_id)) continue;
        this.entries.push({
          full_name: fn,
          github_id: Number(raw.github_id || 0),
          seen_tag: typeof raw.seen_tag === "string" ? raw.seen_tag : "",
          saved_at: typeof raw.saved_at === "string" ? raw.saved_at : new Date().toISOString(),
          snapshot: raw.snapshot && typeof raw.snapshot === "object" ? raw.snapshot : { full_name: fn, name: fn.split("/")[1] || fn, html_url: `https://github.com/${fn}` }
        });
        added++;
      }
      this.save();
      return { added, total: this.entries.length };
    }
  }

  RadarWatchlist.prototype.requestAndNotifyUpdates = async function (updates) {
    if (!("Notification" in window)) return { supported: false, granted: false };
    let perm = Notification.permission;
    if (perm === "default") {
      try { perm = await Notification.requestPermission(); } catch { return { supported: true, granted: false }; }
    }
    if (perm !== "granted") return { supported: true, granted: false };
    if (Array.isArray(updates) && updates.length > 0) {
      const top = updates[0];
      try { new Notification("Open Android Radar", { body: `${top.item.name}: ${top.fromTag} -> ${top.toTag}`, icon: "./icon.svg" }); } catch {}
    }
    return { supported: true, granted: true };
  };
  global.RadarWatchlist = RadarWatchlist;
})(typeof window !== "undefined" ? window : globalThis);
