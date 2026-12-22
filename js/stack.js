/* Local-only "My Stack" tracker (localStorage, try/catch safe, zero server sync) */
(function (global) {
  "use strict";
  const KEY = "open_radar_my_stack_v1";

  class RadarMyStack {
    constructor() {
      this.entries = {}; // key (lowercase id/full_name) -> { id, name, installedTag, addedAt }
      this.load();
    }
    load() {
      try {
        const raw = localStorage.getItem(KEY);
        if (raw) {
          const parsed = JSON.parse(raw);
          if (parsed && typeof parsed === "object" && !Array.isArray(parsed)) this.entries = parsed;
        }
      } catch {
        this.entries = {};
      }
      return this.entries;
    }
    save() {
      try { localStorage.setItem(KEY, JSON.stringify(this.entries)); } catch {}
    }
    keyOf(item) {
      return String(item?.id || item?.full_name || "").toLowerCase().trim();
    }
    has(item) {
      const k = this.keyOf(item);
      return Boolean(k && this.entries[k]);
    }
    count() {
      return Object.keys(this.entries).length;
    }
    toggle(item) {
      const k = this.keyOf(item);
      if (!k) return { added: false };
      if (this.entries[k]) {
        delete this.entries[k];
        this.save();
        return { added: false };
      }
      this.entries[k] = {
        id: item.id || item.full_name,
        name: item.display_name || item.name || k,
        installedTag: String(item.tag || ""),
        addedAt: new Date().toISOString()
      };
      this.save();
      return { added: true };
    }
    markUpdated(item) {
      const k = this.keyOf(item);
      if (!k || !this.entries[k]) return;
      this.entries[k].installedTag = String(item.tag || "");
      this.save();
    }
    hasUpdate(item) {
      const k = this.keyOf(item);
      const e = k ? this.entries[k] : null;
      if (!e || !e.installedTag || !item?.tag) return false;
      return String(e.installedTag).trim() !== String(item.tag).trim();
    }
    resolveAll(catalog) {
      const byK = new Map();
      for (const it of Array.isArray(catalog) ? catalog : []) {
        byK.set(this.keyOf(it), it);
      }
      const list = [];
      for (const [k, meta] of Object.entries(this.entries)) {
        const live = byK.get(k);
        if (live) {
          list.push({
            item: live,
            installedTag: meta.installedTag,
            hasUpdate: Boolean(meta.installedTag && live.tag && meta.installedTag !== live.tag)
          });
        }
      }
      return list;
    }
    recommendFromAlternatives(catalog, limit = 6) {
      const stackItems = this.resolveAll(catalog).map((x) => x.item);
      if (!stackItems.length) return [];
      const owned = new Set(Object.keys(this.entries));
      const targets = new Set();
      for (const it of stackItems) {
        for (const alt of it.alternative_to || []) targets.add(alt);
      }
      if (!targets.size) return [];
      const recs = [];
      for (const cand of Array.isArray(catalog) ? catalog : []) {
        if (owned.has(this.keyOf(cand))) continue;
        const shared = (cand.alternative_to || []).filter((t) => targets.has(t));
        if (shared.length) recs.push({ item: cand, shared });
      }
      recs.sort((a, b) => (b.item.radar_score || 0) - (a.item.radar_score || 0));
      return recs.slice(0, limit);
    }
  }

  global.RadarMyStack = RadarMyStack;
})(typeof window !== "undefined" ? window : globalThis);
