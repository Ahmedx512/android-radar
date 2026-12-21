(function (global) {
  "use strict";
  const RECENT_KEY = "open_radar_recent_searches_v1";
  let dialogEl = null, inputEl = null, listEl = null, selIdx = 0, currentHits = [], ctx = null;
  function loadRecents() { try { const v = JSON.parse(localStorage.getItem(RECENT_KEY) || "[]"); return Array.isArray(v) ? v.slice(0, 5) : []; } catch { return []; } }
  function saveRecent(q) { const c = String(q || "").trim(); if (c.length < 2) return; try { localStorage.setItem(RECENT_KEY, JSON.stringify([c, ...loadRecents().filter((x) => x !== c)].slice(0, 5))); } catch {} }
  function render() {
    if (!listEl || !ctx) return;
    const q = (inputEl?.value || "").trim(), esc = ctx.esc;
    if (!q) {
      currentHits = [...loadRecents().map((r) => ({ kind: "query", label: r, sub: "recent" })), ...ctx.getItems().slice(0, 6).map((it) => ({ kind: "app", label: it.name, sub: it.full_name, item: it }))];
    } else {
      currentHits = (ctx.searchEngine ? ctx.searchEngine.search(q).results.slice(0, 10) : []).map((r) => ({ kind: "app", label: r.item.name, sub: `${r.item.full_name} • ${r.item.radar_score || 0}/100`, item: r.item }));
      if (!currentHits.length) currentHits = [{ kind: "query", label: q, sub: "search" }];
    }
    selIdx = Math.min(selIdx, Math.max(0, currentHits.length - 1));
    listEl.innerHTML = currentHits.map((h, i) => `<button type="button" class="cmd-item" role="option" aria-selected="${i === selIdx}" data-cidx="${i}"><span>${esc(h.label)}</span><span class="ac-sub ltr">${esc(h.sub)}</span></button>`).join("");
  }
  function pick(i) {
    const h = currentHits[i]; if (!h || !ctx) return;
    close();
    if (h.kind === "app" && h.item) { saveRecent(inputEl?.value || h.item.name); ctx.openDetail(h.item); }
    else { saveRecent(h.label); ctx.applyQuery(h.label); }
  }
  function open() {
    if (!dialogEl) return; selIdx = 0; if (inputEl) inputEl.value = ""; render();
    if (typeof dialogEl.showModal === "function") dialogEl.showModal(); else dialogEl.setAttribute("open", "");
    inputEl?.focus();
  }
  function close() { if (!dialogEl) return; if (typeof dialogEl.close === "function" && dialogEl.open) dialogEl.close(); else dialogEl.removeAttribute("open"); }
  function init(options) {
    ctx = options; dialogEl = document.getElementById("cmd-palette"); inputEl = document.getElementById("cmd-input"); listEl = document.getElementById("cmd-results");
    if (!dialogEl || !inputEl || !listEl) return;
    document.getElementById("cmd-trigger")?.addEventListener("click", open);
    document.getElementById("cmd-close")?.addEventListener("click", close);
    dialogEl.addEventListener("click", (e) => { if (e.target === dialogEl) close(); });
    inputEl.addEventListener("input", () => { selIdx = 0; render(); });
    listEl.addEventListener("click", (e) => { const b = e.target.closest("[data-cidx]"); if (b) pick(Number(b.dataset.cidx)); });
    dialogEl.addEventListener("keydown", (e) => {
      if (e.key === "ArrowDown") { e.preventDefault(); selIdx = (selIdx + 1) % Math.max(1, currentHits.length); render(); }
      else if (e.key === "ArrowUp") { e.preventDefault(); selIdx = (selIdx - 1 + Math.max(1, currentHits.length)) % Math.max(1, currentHits.length); render(); }
      else if (e.key === "Enter") { e.preventDefault(); pick(selIdx); }
      else if (e.key === "Escape") close();
    });
    document.addEventListener("keydown", (e) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") { e.preventDefault(); if (dialogEl.open) close(); else open(); }
      else if (e.key === "/" && !/INPUT|TEXTAREA|SELECT/.test(document.activeElement?.tagName || "")) { e.preventDefault(); open(); }
    });
  }
  global.RadarPalette = { init, open, close, saveRecent };
})(typeof window !== "undefined" ? window : globalThis);
