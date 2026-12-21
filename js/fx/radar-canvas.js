(function (global) {
  "use strict";
  let stopFn = null, blips = [], hoveredIdx = -1, angle = 0, onPickApp = null, canvasEl = null, ctx = null, dpr = 1, size = 320, visible = true;
  function hashNum(s) { let h = 2166136261; for (let i = 0; i < s.length; i++) { h ^= s.charCodeAt(i); h = Math.imul(h, 16777619); } return Math.abs(h); }
  function buildBlips(items) {
    blips = (Array.isArray(items) ? items : []).filter((x) => x && x.name && x.full_name).slice(0, 26).map((it, idx) => {
      const h = hashNum(it.full_name);
      const a = ((h % 360) * Math.PI) / 180;
      const r = Math.min(0.86, Math.max(0.22, 0.24 + (((it.radar_score ? (100 - it.radar_score) : (h % 65)) / 100) * 0.62)));
      return { item: it, angle: a, radius: r, phase: (idx * 0.7) % (Math.PI * 2), isHot: it.activity_status === "hot" || it.is_new_24h };
    });
  }
  function resize() {
    if (!canvasEl) return;
    const rect = canvasEl.getBoundingClientRect();
    size = Math.max(200, Math.min(rect.width || 320, 368));
    dpr = Math.min(window.devicePixelRatio || 1, 2);
    canvasEl.width = Math.round(size * dpr);
    canvasEl.height = Math.round(size * dpr);
  }
  const getVar = (n, fb) => getComputedStyle(document.documentElement).getPropertyValue(n).trim() || fb;
  function draw(ts) {
    if (!ctx || !visible) return;
    const w = size, c = w / 2, maxR = c - 14;
    const accent = getVar("--accent", "#38bdf8"), ok = getVar("--ok", "#34d399"), line = getVar("--line-strong", "rgba(148,163,184,0.25)");
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, w, w);
    ctx.strokeStyle = line; ctx.lineWidth = 1;
    [0.33, 0.66, 1].forEach((f) => { ctx.beginPath(); ctx.arc(c, c, maxR * f, 0, Math.PI * 2); ctx.stroke(); });
    ctx.beginPath(); ctx.moveTo(c - maxR, c); ctx.lineTo(c + maxR, c); ctx.moveTo(c, c - maxR); ctx.lineTo(c, c + maxR); ctx.stroke();
    angle = (angle + 0.011) % (Math.PI * 2);
    ctx.save(); ctx.translate(c, c); ctx.rotate(angle);
    ctx.fillStyle = accent; ctx.globalAlpha = 0.14; ctx.beginPath(); ctx.moveTo(0, 0); ctx.arc(0, 0, maxR, -0.56, 0); ctx.closePath(); ctx.fill();
    ctx.globalAlpha = 0.85; ctx.strokeStyle = accent; ctx.lineWidth = 1.6; ctx.beginPath(); ctx.moveTo(0, 0); ctx.lineTo(maxR, 0); ctx.stroke();
    ctx.restore();
    ctx.fillStyle = accent; ctx.beginPath(); ctx.arc(c, c, 4.5, 0, Math.PI * 2); ctx.fill();
    const t = ts * 0.003;
    blips.forEach((b, idx) => {
      b.x = c + Math.cos(b.angle) * maxR * b.radius;
      b.y = c + Math.sin(b.angle) * maxR * b.radius;
      const pulse = 0.5 + 0.5 * Math.sin(t + b.phase);
      const col = b.isHot ? ok : accent;
      if (idx === hoveredIdx) { ctx.strokeStyle = col; ctx.lineWidth = 1.5; ctx.beginPath(); ctx.arc(b.x, b.y, 10, 0, Math.PI * 2); ctx.stroke(); }
      else { ctx.fillStyle = col; ctx.globalAlpha = 0.14 * (1 - pulse * 0.5); ctx.beginPath(); ctx.arc(b.x, b.y, 5 + pulse * 4, 0, Math.PI * 2); ctx.fill(); }
      ctx.globalAlpha = 1; ctx.fillStyle = col; ctx.beginPath(); ctx.arc(b.x, b.y, idx === hoveredIdx ? 4.8 : 3.2, 0, Math.PI * 2); ctx.fill();
    });
  }
  function findHit(evt) {
    if (!canvasEl) return -1;
    const r = canvasEl.getBoundingClientRect(), x = evt.clientX - r.left, y = evt.clientY - r.top;
    let best = -1, bestD = 16;
    blips.forEach((b, i) => { const d = Math.hypot((b.x || 0) - x, (b.y || 0) - y); if (d < bestD) { bestD = d; best = i; } });
    return best;
  }
  function init(items, pickCb) {
    onPickApp = pickCb;
    const wrap = document.getElementById("hero-radar-wrap"), fb = document.getElementById("radar-svg-fallback"), tip = document.getElementById("radar-tooltip");
    canvasEl = document.getElementById("radar-canvas");
    if (!wrap || !canvasEl) return;
    const fx = global.RadarFX;
    if (!fx || fx.isLite || fx.reducedMotion() || !canvasEl.getContext) { canvasEl.hidden = true; if (fb) fb.hidden = false; return; }
    canvasEl.hidden = false; if (fb) fb.hidden = true;
    ctx = canvasEl.getContext("2d");
    buildBlips(items); resize();
    if ("IntersectionObserver" in window) new IntersectionObserver((e) => { visible = Boolean(e[0]?.isIntersecting); }, { threshold: 0.05 }).observe(wrap);
    window.addEventListener("resize", resize, { passive: true });
    canvasEl.addEventListener("pointermove", (e) => {
      hoveredIdx = findHit(e);
      canvasEl.style.cursor = hoveredIdx >= 0 ? "pointer" : "default";
      if (tip) {
        if (hoveredIdx >= 0) { const it = blips[hoveredIdx].item; tip.textContent = `${it.name} • ${it.radar_score || 0}/100`; tip.classList.add("show"); }
        else tip.classList.remove("show");
      }
    }, { passive: true });
    canvasEl.addEventListener("pointerleave", () => { hoveredIdx = -1; tip?.classList.remove("show"); }, { passive: true });
    canvasEl.addEventListener("click", (e) => { const h = findHit(e); if (h >= 0 && typeof onPickApp === "function") onPickApp(blips[h].item); });
    if (stopFn) stopFn();
    stopFn = fx.onFrame(draw);
  }
  global.RadarCanvas = { init, updateItems: buildBlips };
})(typeof window !== "undefined" ? window : globalThis);
