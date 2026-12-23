(function () {
  "use strict";

  const THEMES = ["obsidian", "emerald", "violet", "amber", "light"];
  const THEME_COLORS = { obsidian: "#070b14", emerald: "#030b08", violet: "#080512", amber: "#0b0804", light: "#f6f9ff" };
  const BODY = document.body;
  const LANG = BODY?.dataset.obsLang === "en" ? "en" : "ar";
  const IS_EN = LANG === "en";
  const ROOT = BODY?.dataset.obsRoot || "../";
  const TIP = document.getElementById("obs-tooltip");
  const OUT = document.getElementById("obs-root");
  const REDUCED_MOTION = window.matchMedia?.("(prefers-reduced-motion: reduce)")?.matches || false;

  let DATA = null;
  let fwSort = { key: "count", dir: -1 };
  let catColorMetric = "offline_pct";
  let mapMorph = 0;
  let mapMorphRAF = 0;
  let radarSelA = "";
  let radarSelB = "";
  let activeBoard = "pareto_frontier";
  let permColorMode = "community"; // "community" | "sensitivity"
  const COMM_PALETTE = ["#34e4a4", "#499bff", "#a78bfa", "#ffbc43", "#ff7b82", "#38bdf8", "#f472b6", "#facc15"];

  const T = (ar, en) => (IS_EN ? en : ar);
  const esc = (s) => String(s ?? "").replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;").replace(/'/g, "&#39;");
  const safeHttps = (u) => {
    const s = String(u || "").trim();
    return s.startsWith("https://") || s.startsWith("./") || s.startsWith("../") ? s : "#";
  };
  const gradeCls = (g) => (g === "A+" || g === "A" ? "obs-grade" : g === "B" ? "obs-grade g-b" : g === "C" ? "obs-grade g-c" : "obs-grade g-d");

  function showTip(ev, htmlStr) {
    if (!TIP) return;
    TIP.innerHTML = htmlStr;
    TIP.hidden = false;
    TIP.style.left = `${Math.min(window.innerWidth - 305, Math.max(8, ev.clientX + 14))}px`;
    TIP.style.top = `${Math.min(window.innerHeight - 140, Math.max(8, ev.clientY + 14))}px`;
  }
  function hideTip() { if (TIP) TIP.hidden = true; }

  function bindTheme() {
    document.getElementById("obs-theme-btn")?.addEventListener("click", () => {
      const cur = document.documentElement.getAttribute("data-theme") || "obsidian";
      const next = THEMES[(THEMES.indexOf(cur) + 1) % THEMES.length];
      document.documentElement.setAttribute("data-theme", next);
      const m = document.getElementById("meta-theme-color");
      if (m && THEME_COLORS[next]) m.setAttribute("content", THEME_COLORS[next]);
      try { localStorage.setItem("open_radar_theme_v1", next); } catch {}
      if (DATA) { drawBubbleCanvas(); drawPermGraphFrame(); }
    });
  }

  function downloadCSV(filename, headers, rows) {
    const cell = (v) => `"${String(v ?? "").replace(/"/g, '""')}"`;
    const body = [headers.map(cell).join(","), ...rows.map((r) => r.map(cell).join(","))].join("\n");
    const a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob(["\uFEFF" + body], { type: "text/csv;charset=utf-8;" }));
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    setTimeout(() => { URL.revokeObjectURL(a.href); a.remove(); }, 400);
  }

  function renderRingSVG(val, colorVar) {
    const r = 36, c = 2 * Math.PI * r;
    const dash = (Math.max(0, Math.min(100, Number(val || 0))) / 100) * c;
    return `<svg viewBox="0 0 86 86" width="86" height="86" aria-hidden="true"><circle cx="43" cy="43" r="${r}" fill="none" stroke="var(--surface-3)" stroke-width="8"/><circle cx="43" cy="43" r="${r}" fill="none" stroke="${colorVar}" stroke-width="8" stroke-linecap="round" stroke-dasharray="${dash.toFixed(1)} ${c.toFixed(1)}" transform="rotate(-90 43 43)"/></svg>`;
  }

  function renderBarList(items, mode = "accent") {
    const max = Math.max(1, ...items.map((x) => Number(x.value || 0)));
    const cls = mode === "ok" ? " ok" : mode === "warn" ? " warn" : mode === "bad" ? " bad" : "";
    return `<div class="obs-bar-list">${items.map((x) => `<div class="obs-bar-row"><span class="ltr" title="${esc(x.label)}">${esc(x.label)}</span><div class="obs-bar-track"><div class="obs-bar-fill${cls}" style="inline-size:${Math.max(2, (x.value / max) * 100).toFixed(1)}%"></div></div><span class="ltr" style="color:var(--muted)">${esc(x.display)}</span></div>`).join("")}</div>`;
  }

  function renderQuantileStrip(q, unit = "") {
    if (!q || !q.n) return "";
    const parts = [["n", q.n], ["p10", q.p10], ["p25", q.p25], ["median", q.p50], ["p75", q.p75], ["p90", q.p90], ["mean", q.mean], ["σ", q.std_dev], ["IQR", q.iqr], ["skew", q.skewness], ["kurt", q.kurtosis]];
    return `<div class="obs-q-strip">${parts.map(([k, v]) => `<span class="obs-q-pill"><strong>${k}:</strong> ${v}${unit}</span>`).join("")}</div>`;
  }

  // ---- 1. Animated Quadrant <-> Jacobi-5x5 2D PCA Manifold ----
  let bubbles = [];
  function drawBubbleCanvas() {
    const canvas = document.getElementById("obs-bubble-canvas");
    if (!canvas || !DATA?.categories?.length) return;
    const dpr = Math.min(2, window.devicePixelRatio || 1);
    const W = Math.max(320, canvas.parentElement.clientWidth || 880);
    const H = W < 540 ? 350 : 440;
    canvas.width = Math.round(W * dpr); canvas.height = Math.round(H * dpr);
    canvas.style.inlineSize = `${W}px`; canvas.style.blockSize = `${H}px`;
    const ctx = canvas.getContext("2d");
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

    const cs = getComputedStyle(document.documentElement);
    const colLine = cs.getPropertyValue("--line").trim() || "#212c3e";
    const colMuted = cs.getPropertyValue("--muted").trim() || "#9aa8bf";
    const colText = cs.getPropertyValue("--text").trim() || "#f5f8ff";
    const padL = 54, padR = 26, padT = 28, padB = 44, pw = W - padL - padR, ph = H - padT - padB;

    ctx.clearRect(0, 0, W, H);
    if (mapMorph < 0.5) { ctx.fillStyle = "rgba(52, 228, 164, 0.05)"; ctx.fillRect(padL + pw / 2, padT, pw / 2, ph / 2); }
    ctx.strokeStyle = colLine; ctx.lineWidth = 1;
    for (let i = 0; i <= 4; i++) {
      const gx = padL + (pw * i) / 4, gy = padT + (ph * i) / 4;
      ctx.beginPath(); ctx.moveTo(gx, padT); ctx.lineTo(gx, padT + ph); ctx.stroke();
      ctx.beginPath(); ctx.moveTo(padL, gy); ctx.lineTo(padL + pw, gy); ctx.stroke();
      if (mapMorph < 0.5) {
        ctx.fillStyle = colMuted; ctx.font = "11px system-ui, sans-serif";
        ctx.fillText(`${i * 25}%`, gx - 10, padT + ph + 18);
        ctx.fillText(`${100 - i * 25}`, 14, gy + 4);
      }
    }
    ctx.fillStyle = colMuted; ctx.font = "600 12px system-ui, sans-serif";
    if (mapMorph < 0.5) {
      ctx.fillText(T("نسبة المشاريع النشطة (Active %)", "Active Projects (%)"), padL + pw / 2 - 75, H - 8);
      ctx.fillText(T("وسيط التقييم", "Median Score"), padL + 8, padT + 14);
    } else {
      ctx.fillText(`Jacobi PC1 (${DATA.pca?.pc1_var_pct || 0}% var)`, padL + pw / 2 - 70, H - 8);
      ctx.fillText(`Jacobi PC2 (${DATA.pca?.pc2_var_pct || 0}% var)`, padL + 8, padT + 14);
    }

    const pc1s = DATA.categories.map((c) => Number(c.pc1 || 0));
    const pc2s = DATA.categories.map((c) => Number(c.pc2 || 0));
    const minP1 = Math.min(-1, ...pc1s), maxP1 = Math.max(1, ...pc1s);
    const minP2 = Math.min(-1, ...pc2s), maxP2 = Math.max(1, ...pc2s);
    const spanP1 = maxP1 - minP1 || 1, spanP2 = maxP2 - minP2 || 1;
    const maxCount = Math.max(1, ...DATA.categories.map((c) => c.total));

    const metricColor = (c) => {
      const v = Number(c[catColorMetric] || 0);
      if (catColorMetric === "anti_feature_pct") return v > 25 ? "rgba(255,123,130,0.75)" : v > 10 ? "rgba(255,188,67,0.75)" : "rgba(52,228,164,0.75)";
      return v >= 60 ? "rgba(52,228,164,0.75)" : v >= 35 ? "rgba(73,155,255,0.75)" : "rgba(255,188,67,0.70)";
    };

    bubbles = DATA.categories.map((c) => {
      const qx = padL + (Math.min(100, Math.max(0, c.active_pct)) / 100) * pw;
      const qy = padT + ph - (Math.min(100, Math.max(0, c.median_score)) / 100) * ph;
      const px = padL + ((Number(c.pc1 || 0) - minP1) / spanP1) * pw;
      const py = padT + ph - ((Number(c.pc2 || 0) - minP2) / spanP2) * ph;
      const r = 7 + Math.sqrt(c.total / maxCount) * (W < 540 ? 18 : 26);
      return { x: qx + (px - qx) * mapMorph, y: qy + (py - qy) * mapMorph, r, cat: c, fill: metricColor(c) };
    });

    for (const b of bubbles) {
      ctx.beginPath(); ctx.arc(b.x, b.y, b.r, 0, Math.PI * 2);
      ctx.fillStyle = b.fill; ctx.fill();
      ctx.strokeStyle = colText; ctx.globalAlpha = 0.28; ctx.lineWidth = 1; ctx.stroke(); ctx.globalAlpha = 1;
      if (b.r >= 15) {
        ctx.fillStyle = colText; ctx.font = "600 10.5px system-ui, sans-serif"; ctx.textAlign = "center";
        ctx.fillText((IS_EN ? b.cat.label_en : b.cat.label_ar).slice(0, 12), b.x, b.y + 3);
        ctx.textAlign = "start";
      }
    }
  }

  function animateMapMode(nextMode) {
    const target = nextMode === "pca" ? 1 : 0;
    cancelAnimationFrame(mapMorphRAF);
    if (REDUCED_MOTION) { mapMorph = target; drawBubbleCanvas(); return; }
    const step = () => {
      const diff = target - mapMorph;
      if (Math.abs(diff) < 0.02) { mapMorph = target; drawBubbleCanvas(); return; }
      mapMorph += diff * 0.16;
      drawBubbleCanvas();
      mapMorphRAF = requestAnimationFrame(step);
    };
    mapMorphRAF = requestAnimationFrame(step);
  }

  function bindBubbleCanvasEvents() {
    const canvas = document.getElementById("obs-bubble-canvas");
    if (!canvas) return;
    const hit = (ev) => {
      const rect = canvas.getBoundingClientRect();
      const mx = ev.clientX - rect.left, my = ev.clientY - rect.top;
      for (let i = bubbles.length - 1; i >= 0; i--) if (Math.hypot(mx - bubbles[i].x, my - bubbles[i].y) <= bubbles[i].r + 3) return bubbles[i];
      return null;
    };
    canvas.addEventListener("mousemove", (ev) => {
      const b = hit(ev);
      if (!b) { hideTip(); return; }
      const c = b.cat;
      showTip(ev, `<strong>${esc(IS_EN ? c.label_en : c.label_ar)}</strong> (${esc(c.health_grade)})<br/>${T("المشاريع", "Projects")}: <b>${c.total}</b> | Score: <b>${c.median_score}</b> | Active: <b>${c.active_pct}%</b><br/>Offline: <b>${c.offline_pct}%</b> | PCA: (<span class="ltr">${c.pc1}, ${c.pc2}</span>)`);
    });
    canvas.addEventListener("mouseleave", hideTip);
    canvas.addEventListener("click", (ev) => {
      const b = hit(ev);
      if (!b) return;
      radarSelB = radarSelA || b.cat.id; radarSelA = b.cat.id;
      renderRadarCompare();
      document.getElementById("sec-radar")?.scrollIntoView({ behavior: "smooth" });
    });
    document.getElementById("obs-color-metric")?.addEventListener("change", (ev) => { catColorMetric = ev.target.value; drawBubbleCanvas(); });
    document.querySelectorAll("[data-mapmode]").forEach((btn) => btn.addEventListener("click", () => {
      document.querySelectorAll("[data-mapmode]").forEach((x) => x.classList.toggle("active", x === btn));
      animateMapMode(btn.dataset.mapmode);
    }));
    window.addEventListener("resize", () => { if (DATA) { drawBubbleCanvas(); drawPermGraphFrame(); } });
  }

  // ---- 2. Force-Directed Physics Permission Graph (Nodes sized by PageRank!) ----
  let pgNodes = [], pgEdges = [], pgDrag = null, pgHover = null, pgRAF = 0, pgTicks = 0;
  function initPermPhysicsGraph() {
    const g = DATA?.perm_graph;
    const canvas = document.getElementById("obs-perm-canvas");
    if (!canvas || !g?.nodes?.length) return;
    const W = Math.max(320, canvas.parentElement.clientWidth || 640), H = 380;
    const maxPR = Math.max(0.01, ...g.nodes.map((n) => n.pagerank || 0.05));
    pgNodes = g.nodes.map((n, i) => {
      const ang = (i / g.nodes.length) * Math.PI * 2, rad = Math.min(W, H) * 0.30;
      return { ...n, x: W / 2 + Math.cos(ang) * rad, y: H / 2 + Math.sin(ang) * rad, vx: 0, vy: 0, r: 9 + Math.sqrt((n.pagerank || 0.05) / maxPR) * 16 };
    });
    const byId = new Map(pgNodes.map((n) => [n.id, n]));
    pgEdges = (g.edges || []).map((e) => ({ ...e, a: byId.get(e.source), b: byId.get(e.target) })).filter((e) => e.a && e.b);
    pgTicks = 0;

    const getPos = (ev) => { const r = canvas.getBoundingClientRect(); return { x: ev.clientX - r.left, y: ev.clientY - r.top }; };
    const pick = (pt) => pgNodes.find((n) => Math.hypot(pt.x - n.x, pt.y - n.y) <= n.r + 5) || null;
    canvas.addEventListener("pointerdown", (ev) => { const n = pick(getPos(ev)); if (n) { pgDrag = n; canvas.setPointerCapture(ev.pointerId); pgTicks = 0; startPermLoop(); } });
    canvas.addEventListener("pointermove", (ev) => {
      const pt = getPos(ev);
      if (pgDrag) { pgDrag.x = pt.x; pgDrag.y = pt.y; pgDrag.vx = 0; pgDrag.vy = 0; drawPermGraphFrame(); return; }
      const n = pick(pt); pgHover = n;
      if (n) showTip(ev, `<strong>${esc(IS_EN ? n.id : n.label_ar)}</strong><br/><span class="ltr">${esc(n.id)}</span><br/>PageRank: <b>${(n.pagerank * 100).toFixed(2)}%</b> • Comm: <b>#${n.community || 0}</b> • Deg: <b>${n.degree}</b> • In ${n.pct}% of APKs`);
      else hideTip();
      drawPermGraphFrame();
    });
    const rel = () => { pgDrag = null; };
    canvas.addEventListener("pointerup", rel); canvas.addEventListener("pointercancel", rel);
    canvas.addEventListener("mouseleave", () => { pgHover = null; hideTip(); drawPermGraphFrame(); });
    startPermLoop();
  }

  function stepPermPhysics(W, H) {
    const cx = W / 2, cy = H / 2;
    for (let i = 0; i < pgNodes.length; i++) {
      const a = pgNodes[i];
      for (let j = i + 1; j < pgNodes.length; j++) {
        const b = pgNodes[j];
        const dx = b.x - a.x, dy = b.y - a.y, d2 = dx * dx + dy * dy + 0.01, d = Math.sqrt(d2), rep = 3000 / d2;
        a.vx -= (dx / d) * rep; a.vy -= (dy / d) * rep; b.vx += (dx / d) * rep; b.vy += (dy / d) * rep;
      }
      a.vx += (cx - a.x) * 0.008; a.vy += (cy - a.y) * 0.008;
    }
    for (const e of pgEdges) {
      const dx = e.b.x - e.a.x, dy = e.b.y - e.a.y, d = Math.sqrt(dx * dx + dy * dy) || 1;
      const f = (d - Math.max(55, 130 - Math.min(45, e.jaccard * 95))) * 0.018 * (1 + Math.min(2, e.jaccard));
      e.a.vx += (dx / d) * f; e.a.vy += (dy / d) * f; e.b.vx -= (dx / d) * f; e.b.vy -= (dy / d) * f;
    }
    for (const n of pgNodes) {
      if (n === pgDrag) continue;
      n.vx *= 0.84; n.vy *= 0.84;
      n.x = Math.max(n.r + 12, Math.min(W - n.r - 12, n.x + n.vx));
      n.y = Math.max(n.r + 12, Math.min(H - n.r - 12, n.y + n.vy));
    }
  }

  function drawPermGraphFrame() {
    const canvas = document.getElementById("obs-perm-canvas");
    if (!canvas || !pgNodes.length) return;
    const dpr = Math.min(2, window.devicePixelRatio || 1), W = Math.max(320, canvas.parentElement.clientWidth || 640), H = 380;
    canvas.width = Math.round(W * dpr); canvas.height = Math.round(H * dpr);
    canvas.style.inlineSize = `${W}px`; canvas.style.blockSize = `${H}px`;
    const ctx = canvas.getContext("2d"); ctx.setTransform(dpr, 0, 0, dpr, 0, 0); ctx.clearRect(0, 0, W, H);
    const colText = getComputedStyle(document.documentElement).getPropertyValue("--text").trim() || "#f5f8ff";
    for (const e of pgEdges) {
      const hi = pgHover && (e.a === pgHover || e.b === pgHover);
      ctx.beginPath(); ctx.moveTo(e.a.x, e.a.y); ctx.lineTo(e.b.x, e.b.y);
      ctx.strokeStyle = hi ? "#34e4a4" : "rgba(73, 155, 255, 0.34)";
      ctx.lineWidth = hi ? 2.4 : Math.max(0.8, e.jaccard * 3.8); ctx.stroke();
    }
    for (const n of pgNodes) {
      const isH = n === pgHover || n === pgDrag;
      ctx.beginPath(); ctx.arc(n.x, n.y, n.r, 0, Math.PI * 2);
      ctx.fillStyle = permColorMode === "community" ? COMM_PALETTE[(n.community || 0) % COMM_PALETTE.length] : (n.sensitive ? "rgba(255, 123, 130, 0.85)" : "rgba(73, 155, 255, 0.85)"); ctx.fill();
      ctx.lineWidth = isH ? 2.8 : 1.2; ctx.strokeStyle = isH ? "#34e4a4" : colText; ctx.stroke();
      ctx.fillStyle = colText; ctx.font = "600 10px system-ui, sans-serif"; ctx.textAlign = "center";
      ctx.fillText(n.id.replace("ACCESS_", "").replace("FOREGROUND_", "FG_").slice(0, 14), n.x, n.y - n.r - 4);
      ctx.textAlign = "start";
    }
  }

  function startPermLoop() {
    cancelAnimationFrame(pgRAF);
    const canvas = document.getElementById("obs-perm-canvas");
    if (!canvas) return;
    const W = Math.max(320, canvas.parentElement.clientWidth || 640);
    const tick = () => {
      stepPermPhysics(W, 380); drawPermGraphFrame(); pgTicks++;
      if ((pgTicks < (REDUCED_MOTION ? 40 : 180)) || pgDrag) pgRAF = requestAnimationFrame(tick);
    };
    pgRAF = requestAnimationFrame(tick);
  }

  // ---- 3. Kaplan-Meier Survival + Nelson-Aalen Hazard SVG ----
  function renderKaplanMeierSVG() {
    const sv = DATA?.survival;
    if (!sv?.points?.length) return `<p class="obs-sec-sub">${T("لا توجد بيانات created_at كافية.", "Insufficient cohort data.")}</p>`;
    const W = 500, H = 250, pL = 44, pR = 20, pT = 22, pB = 38, pw = W - pL - pR, ph = H - pT - pB;
    const xOf = (yr) => pL + (Math.min(10, yr) / 10) * pw, yOf = (pct) => pT + ph - (pct / 100) * ph;
    let stepD = `M${xOf(0).toFixed(1)},${yOf(100).toFixed(1)}`;
    const hiPts = [[xOf(0), yOf(100)]], loPts = [[xOf(0), yOf(100)]];
    let prevY = 100;
    for (const pt of sv.points) {
      const x = xOf(pt.years);
      stepD += ` L${x.toFixed(1)},${yOf(prevY).toFixed(1)} L${x.toFixed(1)},${yOf(pt.survival).toFixed(1)}`;
      hiPts.push([x, yOf(pt.ci95_high)]); loPts.push([x, yOf(pt.ci95_low)]);
      prevY = pt.survival;
    }
    const ciPoly = [...hiPts, ...loPts.reverse()].map(([x, y]) => `${x.toFixed(1)},${y.toFixed(1)}`).join(" ");
    const dots = sv.points.map((pt) => `<circle cx="${xOf(pt.years).toFixed(1)}" cy="${yOf(pt.survival).toFixed(1)}" r="4.5" fill="var(--ok)" data-tip="${esc(`${pt.label}: S(t)=${pt.survival}% (95% CI ${pt.ci95_low}%–${pt.ci95_high}%) | Nelson-Aalen H(t)=${pt.cum_hazard}`)}"/>
      <text x="${xOf(pt.years).toFixed(1)}" y="${H - 12}" text-anchor="middle" fill="var(--muted)" font-size="10">${pt.label}</text>`).join("");
    return `<div class="obs-svg-wrap"><svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}">
      <line x1="${pL}" y1="${yOf(50).toFixed(1)}" x2="${pL + pw}" y2="${yOf(50).toFixed(1)}" stroke="var(--warn)" stroke-dasharray="4 4" stroke-opacity="0.55"/>
      <polygon points="${ciPoly}" fill="var(--ok)" fill-opacity="0.14"/>
      <path d="${stepD}" fill="none" stroke="var(--ok)" stroke-width="2.6"/>${dots}
      <text x="8" y="${pT + 10}" fill="var(--muted)" font-size="10">100%</text>
      <text x="12" y="${yOf(50) + 4}" fill="var(--warn)" font-size="10">50%</text>
      <text x="${pL + 10}" y="${pT + 16}" fill="var(--text)" font-size="11.5" font-weight="700">n=${sv.sample_size} • Alive=${sv.censored_alive} • Events=${sv.abandoned_events}${sv.median_lifespan_yr ? ` • Med=${sv.median_lifespan_yr}y` : ""}</text>
    </svg></div>`;
  }

  // ---- 4. 6x6 Spearman Matrix with p-value significance stars ----
  function renderSpearmanHTML() {
    const sp = DATA?.spearman;
    if (!sp?.cells?.length) return "";
    const labels = IS_EN ? sp.variables : sp.variables_ar;
    let out = `<div class="obs-spearman"><div class="obs-hm-lbl"></div>` + labels.map((l) => `<div class="obs-hm-lbl">${esc(l)}</div>`).join("");
    for (let r = 0; r < 6; r++) {
      out += `<div class="obs-hm-lbl">${esc(labels[r])}</div>`;
      for (let c = 0; c < 6; c++) {
        const cell = sp.cells.find((x) => x.row === r && x.col === c) || { rho: 0, p_value: 1, sig: "", sample: 0 };
        const mag = Math.min(1, Math.abs(cell.rho));
        const bg = r === c ? "rgba(148,163,184,0.18)" : cell.rho >= 0
          ? `rgba(52, 228, 164, ${(0.12 + mag * 0.72).toFixed(2)})`
          : `rgba(255, 123, 130, ${(0.12 + mag * 0.72).toFixed(2)})`;
        out += `<div class="obs-hm-cell" style="background:${bg}" data-tip="${esc(`${labels[r]} × ${labels[c]}: ρ = ${cell.rho >= 0 ? "+" : ""}${cell.rho.toFixed(2)} (p=${cell.p_value}, n=${cell.sample})`)}">${cell.rho.toFixed(2)}${cell.sig || ""}</div>`;
      }
    }
    return `${out}</div><p class="obs-sec-sub" style="margin-block-start:10px">${esc(IS_EN ? sp.top_pair_en : sp.top_pair_ar)} (* p&lt;0.05, ** p&lt;0.01, *** p&lt;0.001)</p>`;
  }

  // ---- 5. Power-Law Log-Log Tail Plot & Benford's Law First-Digit Chart ----
  function renderPowerLawSVG() {
    const pl = DATA?.power_law;
    if (!pl?.points?.length) return `<p class="obs-sec-sub">${T("العينة غير كافية لاختبار قانون القوة.", "Insufficient star tail sample.")}</p>`;
    const W = 460, H = 240, pL = 44, pR = 20, pT = 22, pB = 34, pw = W - pL - pR, ph = H - pT - pB;
    const minX = Math.min(...pl.points.map((p) => p.log_x)), maxX = Math.max(...pl.points.map((p) => p.log_x));
    const minY = Math.min(...pl.points.map((p) => Math.min(p.log_ccdf, p.fit_ccdf))), maxY = 0;
    const sx = maxX - minX || 1, sy = maxY - minY || 1;
    const xOf = (v) => pL + ((v - minX) / sx) * pw, yOf = (v) => pT + ph - ((v - minY) / sy) * ph;
    const fitD = pl.points.map((p, i) => `${i === 0 ? "M" : "L"}${xOf(p.log_x).toFixed(1)},${yOf(p.fit_ccdf).toFixed(1)}`).join(" ");
    const dots = pl.points.map((p) => `<circle cx="${xOf(p.log_x).toFixed(1)}" cy="${yOf(p.log_ccdf).toFixed(1)}" r="4" fill="var(--accent)" data-tip="${esc(`log10(stars)=${p.log_x} | emp log10(CCDF)=${p.log_ccdf} | MLE fit=${p.fit_ccdf}`)}"/>`).join("");
    return `<div class="obs-svg-wrap"><svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}">
      <path d="${fitD}" fill="none" stroke="var(--warn)" stroke-width="2.2" stroke-dasharray="5 4"/>${dots}
      <text x="${pL + 10}" y="${pT + 16}" fill="var(--text)" font-size="12" font-weight="800">α = ${pl.alpha} ± ${pl.sigma_alpha} (x_min=${pl.x_min}, n=${pl.n_tail})</text>
      <text x="${pL + 10}" y="${pT + 34}" fill="var(--ok)" font-size="11">KS D = ${pl.ks_stat} • ${esc(IS_EN ? pl.regime_en : pl.regime_ar)}</text>
      <text x="${pL + pw / 2}" y="${H - 8}" text-anchor="middle" fill="var(--muted)" font-size="10.5">log10(Stars) vs log10(P(X ≥ x))</text>
    </svg></div>`;
  }

  function renderBenfordSVG() {
    const bf = DATA?.benford;
    if (!bf?.digits?.length) return "";
    const W = 460, H = 240, pL = 36, pR = 16, pT = 24, pB = 34, pw = W - pL - pR, ph = H - pT - pB;
    const maxP = Math.max(35, ...bf.digits.map((d) => Math.max(d.observed_pct, d.expected_pct)));
    const bw = pw / 9;
    const bars = bf.digits.map((d, i) => {
      const h = (d.observed_pct / maxP) * ph, x = pL + i * bw + 6, y = pT + ph - h;
      return `<rect x="${x.toFixed(1)}" y="${y.toFixed(1)}" width="${(bw - 12).toFixed(1)}" height="${h.toFixed(1)}" rx="4" fill="var(--accent)" opacity="0.82" data-tip="${esc(`Digit ${d.digit}: Observed ${d.observed_pct}% (${d.count}) vs Benford ${d.expected_pct}%`)}"/>
        <text x="${(x + (bw - 12) / 2).toFixed(1)}" y="${H - 12}" text-anchor="middle" fill="var(--muted)" font-size="11">${d.digit}</text>`;
    }).join("");
    const expLine = bf.digits.map((d, i) => `${i === 0 ? "M" : "L"}${(pL + i * bw + bw / 2).toFixed(1)},${(pT + ph - (d.expected_pct / maxP) * ph).toFixed(1)}`).join(" ");
    return `<div class="obs-svg-wrap"><svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}">
      ${bars}<path d="${expLine}" fill="none" stroke="var(--ok)" stroke-width="2.5"/>
      <text x="${pL + 8}" y="${pT + 14}" fill="var(--text)" font-size="11.5" font-weight="800">χ² = ${bf.chi_square} • MAD = ${bf.mad} (n=${bf.sample_size})</text>
      <text x="${pL + 8}" y="${pT + 30}" fill="var(--ok)" font-size="11">${esc(IS_EN ? bf.verdict_en : bf.verdict_ar)}</text>
    </svg></div>`;
  }

  // ---- 6. Histogram with Continuous Gaussian KDE Overlay ----
  function renderHistogramWithKDESVG(bins, kde, color = "var(--accent)") {
    if (!bins?.length) return "";
    const W = 460, H = 205, pL = 22, pR = 14, pT = 18, pB = 34, pw = W - pL - pR, ph = H - pT - pB;
    const max = Math.max(1, ...bins.map((b) => b.count)), bw = pw / bins.length;
    const bars = bins.map((b, i) => {
      const h = Math.max(2, (b.count / max) * ph), x = pL + i * bw + 3, y = pT + ph - h;
      const lbl = IS_EN ? b.label : (b.label_ar || b.label);
      return `<rect x="${x.toFixed(1)}" y="${y.toFixed(1)}" width="${Math.max(4, bw - 6).toFixed(1)}" height="${h.toFixed(1)}" rx="5" fill="${color}" opacity="0.62" data-tip="${esc(`${lbl}: ${b.count} (${b.pct}%)`)}"/>
        <text x="${(x + (bw - 6) / 2).toFixed(1)}" y="${H - 12}" text-anchor="middle" fill="var(--muted)" font-size="9.5">${esc(b.label.slice(0, 7))}</text>`;
    }).join("");
    let kdePath = "";
    if (kde?.points?.length) {
      const maxY = Math.max(1e-6, ...kde.points.map((p) => p.y));
      const minX = kde.points[0].x, spanX = (kde.points[kde.points.length - 1].x - minX) || 1;
      const d = kde.points.map((p, i) => `${i === 0 ? "M" : "L"}${(pL + ((p.x - minX) / spanX) * pw).toFixed(1)},${(pT + ph - (p.y / maxY) * ph * 0.94).toFixed(1)}`).join(" ");
      kdePath = `<path d="${d}" fill="none" stroke="var(--ok)" stroke-width="2.4"/><text x="${W - pR}" y="${pT + 10}" text-anchor="end" fill="var(--ok)" font-size="10">KDE h=${kde.bandwidth}${kde.peaks?.length ? ` • peaks: ${kde.peaks.join(", ")}` : ""}</text>`;
    }
    return `<div class="obs-svg-wrap"><svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}">${bars}${kdePath}</svg></div>`;
  }

  function renderRadarCompare() {
    const box = document.getElementById("obs-radar-box");
    const sA = document.getElementById("obs-cat-a"), sB = document.getElementById("obs-cat-b");
    if (!box || !DATA?.categories?.length) return;
    if (!radarSelA) radarSelA = DATA.categories[0].id;
    if (!radarSelB) radarSelB = DATA.categories[Math.min(1, DATA.categories.length - 1)].id;
    if (sA) sA.value = radarSelA; if (sB) sB.value = radarSelB;
    const cA = DATA.categories.find((c) => c.id === radarSelA) || DATA.categories[0];
    const cB = DATA.categories.find((c) => c.id === radarSelB) || DATA.categories[0];
    const axes = [
      { k: T("التقييم", "Score"), fn: (c) => c.median_score }, { k: T("النشاط", "Active"), fn: (c) => c.active_pct },
      { k: T("أوفلاين", "Offline"), fn: (c) => c.offline_pct }, { k: T("رخص OSI", "OSI Lic"), fn: (c) => c.osi_pct },
      { k: T("بلا Anti-F", "Clean AF"), fn: (c) => Math.max(0, 100 - c.anti_feature_pct) },
      { k: T("الحجم", "Scale"), fn: (c) => Math.min(100, (Math.log10(c.total + 1) / 3) * 100) }
    ];
    const cx = 180, cy = 155, R = 108;
    const pt = (i, val) => { const a = -Math.PI / 2 + (i * Math.PI * 2) / axes.length, rd = (Math.max(0, Math.min(100, val)) / 100) * R; return [cx + Math.cos(a) * rd, cy + Math.sin(a) * rd]; };
    const poly = (c) => axes.map((ax, i) => pt(i, ax.fn(c)).map((v) => v.toFixed(1)).join(",")).join(" ");
    const rings = [25, 50, 75, 100].map((p) => `<polygon points="${axes.map((_, i) => pt(i, p).map((v) => v.toFixed(1)).join(",")).join(" ")}" fill="none" stroke="var(--line)" stroke-width="1"/>`).join("");
    const spokes = axes.map((ax, i) => { const [x, y] = pt(i, 100), [lx, ly] = pt(i, 118); return `<line x1="${cx}" y1="${cy}" x2="${x.toFixed(1)}" y2="${y.toFixed(1)}" stroke="var(--line)" stroke-width="1"/><text x="${lx.toFixed(1)}" y="${(ly + 4).toFixed(1)}" text-anchor="middle" fill="var(--muted)" font-size="11">${esc(ax.k)}</text>`; }).join("");
    box.innerHTML = `<div class="obs-grid-2" style="align-items:center"><svg viewBox="0 0 360 310" width="360" height="310" style="margin:auto;max-inline-size:100%">${rings}${spokes}<polygon points="${poly(cA)}" fill="#499bff" fill-opacity="0.26" stroke="#499bff" stroke-width="2.4"/><polygon points="${poly(cB)}" fill="#34e4a4" fill-opacity="0.22" stroke="#34e4a4" stroke-width="2.4"/></svg><div class="obs-table-wrap"><table class="obs-table"><thead><tr><th>${T("المؤشر", "Metric")}</th><th style="color:#499bff">${esc(IS_EN ? cA.label_en : cA.label_ar)}</th><th style="color:#34e4a4">${esc(IS_EN ? cB.label_en : cB.label_ar)}</th></tr></thead><tbody>${axes.map((ax) => `<tr><td>${esc(ax.k)}</td><td class="ltr">${ax.fn(cA).toFixed(1)}</td><td class="ltr">${ax.fn(cB).toFixed(1)}</td></tr>`).join("")}<tr><td>${T("المشاريع", "Projects")}</td><td class="ltr">${cA.total}</td><td class="ltr">${cB.total}</td></tr></tbody></table></div></div>`;
  }

  function renderSankeySVG() {
    const links = DATA?.flow_links || [];
    if (!links.length) return "";
    const cols = [0, 1, 2].map(() => ({}));
    for (const l of links) {
      if (l.stage === 1) { cols[0][l.source] = (cols[0][l.source] || 0) + l.value; cols[1][l.target] = (cols[1][l.target] || 0) + l.value; }
      else cols[2][l.target] = (cols[2][l.target] || 0) + l.value;
    }
    const W = 900, H = 310, padY = 24, nodeW = 18, gap = 14, xs = [130, W / 2 - nodeW / 2, W - 148];
    const palette = ["#499bff", "#34e4a4", "#a78bfa", "#ffbc43", "#ff7b82", "#38bdf8"];
    const pos = [{}, {}, {}], nodesSVG = [];
    for (let ci = 0; ci < 3; ci++) {
      const entries = Object.entries(cols[ci]).sort((a, b) => b[1] - a[1]);
      const sum = entries.reduce((s, e) => s + e[1], 0) || 1;
      const avail = H - padY * 2 - gap * Math.max(0, entries.length - 1);
      let y = padY;
      entries.forEach(([name, val], idx) => {
        const h = Math.max(10, (val / sum) * avail), col = palette[idx % palette.length];
        pos[ci][name] = { x: xs[ci], y, h, curOut: y, curIn: y, val, col };
        const txtX = ci === 0 ? xs[ci] - 8 : ci === 2 ? xs[ci] + nodeW + 8 : xs[ci] + nodeW / 2;
        const anchor = ci === 0 ? "end" : ci === 2 ? "start" : "middle";
        const txtY = ci === 1 ? y - 5 : y + h / 2 + 4;
        nodesSVG.push(`<rect x="${xs[ci]}" y="${y.toFixed(1)}" width="${nodeW}" height="${h.toFixed(1)}" rx="5" fill="${col}" opacity="0.9"/><text x="${txtX}" y="${txtY.toFixed(1)}" text-anchor="${anchor}" fill="var(--text-soft)" font-size="11.5" font-weight="600">${esc(name)} (${val})</text>`);
        y += h + gap;
      });
    }
    const totalVal = Object.values(cols[0]).reduce((s, v) => s + v, 0) || 1;
    const linksSVG = links.map((l) => {
      const src = l.stage === 1 ? pos[0][l.source] : pos[1][l.source], dst = l.stage === 1 ? pos[1][l.target] : pos[2][l.target];
      if (!src || !dst) return "";
      const sh = Math.max(2, (l.value / (src.val || 1)) * src.h), dh = Math.max(2, (l.value / (dst.val || 1)) * dst.h);
      const sy = src.curOut + sh / 2, dy = dst.curIn + dh / 2;
      src.curOut += sh; dst.curIn += dh;
      const x1 = src.x + nodeW, x2 = dst.x, mx = (x1 + x2) / 2;
      return `<path class="obs-sankey-link" d="M${x1},${sy.toFixed(1)} C${mx},${sy.toFixed(1)} ${mx},${dy.toFixed(1)} ${x2},${dy.toFixed(1)}" stroke="${src.col}" stroke-width="${Math.max(2, (sh + dh) / 2).toFixed(1)}" data-tip="${esc(`${l.source} → ${l.target}: ${l.value} (${((l.value / totalVal) * 100).toFixed(1)}%)`)}"/>`;
    }).join("");
    return `<div class="obs-svg-wrap"><svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}">${linksSVG}${nodesSVG.join("")}</svg></div>`;
  }

  function updateSimulator() {
    const cube = DATA?.compat_cube || [];
    const apiSel = Number(document.getElementById("sim-android")?.value || 6);
    const abiBit = Number(document.getElementById("sim-abi")?.value || 1);
    const sizeIdx = Number(document.getElementById("sim-size")?.value || 7);
    const needOff = Boolean(document.getElementById("sim-off")?.checked);
    const needClean = Boolean(document.getElementById("sim-clean")?.checked);
    const needAct = Boolean(document.getElementById("sim-active")?.checked);
    let totalAPK = 0, matched = 0;
    for (const [minB, abiM, szB, flM, cnt] of cube) {
      totalAPK += cnt;
      if (minB > 0 && minB > apiSel) continue;
      if (abiM > 0 && !(abiM & abiBit) && !(abiM & 16)) continue;
      if (sizeIdx < 7 && szB > sizeIdx) continue;
      if (needOff && !(flM & 1)) continue;
      if (needClean && !(flM & 2)) continue;
      if (needAct && !(flM & 4)) continue;
      matched += cnt;
    }
    const pct = totalAPK > 0 ? ((matched / totalAPK) * 100).toFixed(1) : "0.0";
    if (document.getElementById("sim-count")) document.getElementById("sim-count").textContent = `${matched} / ${totalAPK}`;
    if (document.getElementById("sim-pct")) document.getElementById("sim-pct").textContent = `${pct}%`;
    if (document.getElementById("sim-bar")) document.getElementById("sim-bar").style.inlineSize = `${pct}%`;
  }

  function renderLorenzSVG() {
    const ineq = DATA?.star_concentration;
    if (!ineq?.lorenz?.length) return "";
    const W = 460, H = 250, pL = 44, pB = 34, pT = 18, pR = 20, pw = W - pL - pR, ph = H - pT - pB;
    const xOf = (p) => pL + (p / 100) * pw, yOf = (p) => pT + ph - (p / 100) * ph;
    const lineD = ineq.lorenz.map((pt, i) => `${i === 0 ? "M" : "L"}${xOf(pt.pct_projects).toFixed(1)},${yOf(pt.pct_stars).toFixed(1)}`).join(" ");
    const dots = ineq.lorenz.map((pt) => `<circle cx="${xOf(pt.pct_projects).toFixed(1)}" cy="${yOf(pt.pct_stars).toFixed(1)}" r="4" fill="var(--accent)" data-tip="${esc(T(`أعلى ${100 - pt.pct_projects}% تملك ${(100 - pt.pct_stars).toFixed(1)}% من النجوم`, `Top ${100 - pt.pct_projects}% hold ${(100 - pt.pct_stars).toFixed(1)}% of stars`))}"/>`).join("");
    return `<div class="obs-svg-wrap"><svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}"><line x1="${pL}" y1="${pT + ph}" x2="${pL + pw}" y2="${pT}" stroke="var(--muted)" stroke-dasharray="5 5" stroke-opacity="0.5"/><path d="${lineD} L${xOf(100)},${yOf(100)} L${xOf(0)},${yOf(0)} Z" fill="var(--accent)" fill-opacity="0.18"/><path d="${lineD}" fill="none" stroke="var(--accent)" stroke-width="2.5"/>${dots}<text x="${pL + 12}" y="${pT + 22}" fill="var(--text)" font-size="13" font-weight="800">Gini = ${ineq.gini.toFixed(3)}</text><text x="${pL + 12}" y="${pT + 40}" fill="var(--ok)" font-size="11.5">Top 1%: ${ineq.top_1_pct_share}% | Top 10%: ${ineq.top_10_pct_share}%</text></svg></div>`;
  }

  function renderSDKReachSVG() {
    const pts = DATA?.sdk_reach || [];
    if (!pts.length) return "";
    const W = 500, H = 215, pL = 42, pR = 20, pT = 18, pB = 34, pw = W - pL - pR, ph = H - pT - pB;
    const step = pts.length > 1 ? pw / (pts.length - 1) : pw;
    const path = pts.map((p, i) => `${i === 0 ? "M" : "L"}${(pL + i * step).toFixed(1)},${(pT + ph - (p.reach_pct / 100) * ph).toFixed(1)}`).join(" ");
    const dots = pts.map((p, i) => `<circle cx="${(pL + i * step).toFixed(1)}" cy="${(pT + ph - (p.reach_pct / 100) * ph).toFixed(1)}" r="4" fill="var(--ok)" data-tip="${esc(`Android ${p.android_ver} (API ${p.api}): ${p.reach_pct}% (${p.reach_count})`)}"/>
      <text x="${(pL + i * step).toFixed(1)}" y="${H - 10}" text-anchor="middle" fill="var(--muted)" font-size="9.5">${p.api}</text>`).join("");
    return `<div class="obs-svg-wrap"><svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}"><path d="${path} L${pL + pw},${pT + ph} L${pL},${pT + ph} Z" fill="var(--ok)" fill-opacity="0.14"/><path d="${path}" fill="none" stroke="var(--ok)" stroke-width="2.5"/>${dots}</svg></div>`;
  }

  function renderVennSVG() {
    const o = DATA?.source_overlap || {};
    return `<div class="obs-svg-wrap"><svg viewBox="0 0 420 255" width="420" height="255" style="margin:auto;max-inline-size:100%"><circle cx="165" cy="106" r="76" fill="#499bff" fill-opacity="0.22" stroke="#499bff" stroke-width="2"/><circle cx="255" cy="106" r="76" fill="#34e4a4" fill-opacity="0.20" stroke="#34e4a4" stroke-width="2"/><circle cx="210" cy="170" r="72" fill="#a78bfa" fill-opacity="0.20" stroke="#a78bfa" stroke-width="2"/><g fill="var(--text)" font-size="12" font-weight="700" text-anchor="middle"><text x="125" y="70">F-Droid</text><text x="125" y="90" font-size="14">${o.fdroid_only || 0}</text><text x="295" y="70">IzzyOnDroid</text><text x="295" y="90" font-size="14">${o.izzy_only || 0}</text><text x="210" y="216">GitHub / Forges</text><text x="210" y="196" font-size="14">${o.forge_only || 0}</text><text x="210" y="88" font-size="12" fill="var(--text-soft)">${o.fdroid_izzy || 0}</text><text x="166" y="154" font-size="12" fill="var(--text-soft)">${o.fdroid_forge || 0}</text><text x="254" y="154" font-size="12" fill="var(--text-soft)">${o.izzy_forge || 0}</text><text x="210" y="130" font-size="15" fill="var(--ok)">${o.all_three || 0}</text></g></svg></div>`;
  }

  function renderLicenseDonutSVG() {
    const l = DATA?.licenses || {};
    const parts = [{ k: "Copyleft", v: l.copyleft_count || 0, c: "#499bff" }, { k: "Permissive", v: l.permissive_count || 0, c: "#34e4a4" }, { k: "Other", v: l.other_count || 0, c: "#ffbc43" }, { k: "Unknown", v: l.unknown_count || 0, c: "#64748b" }];
    const total = parts.reduce((s, p) => s + p.v, 0) || 1, R = 58, C = 2 * Math.PI * R;
    let off = 0;
    const arcs = parts.map((p) => { const len = (p.v / total) * C, el = `<circle cx="80" cy="80" r="${R}" fill="none" stroke="${p.c}" stroke-width="22" stroke-dasharray="${len.toFixed(1)} ${(C - len).toFixed(1)}" stroke-dashoffset="${(-off).toFixed(1)}" transform="rotate(-90 80 80)" data-tip="${esc(`${p.k}: ${p.v} (${((p.v / total) * 100).toFixed(1)}%)`)}"/>`; off += len; return el; }).join("");
    return `<div style="display:flex;flex-wrap:wrap;gap:14px;align-items:center"><svg viewBox="0 0 160 160" width="160" height="160">${arcs}<text x="80" y="78" text-anchor="middle" fill="var(--text)" font-size="18" font-weight="800">${l.osi_pct || 0}%</text><text x="80" y="96" text-anchor="middle" fill="var(--muted)" font-size="10">OSI</text></svg><div style="display:flex;flex-direction:column;gap:6px;font-size:12.5px">${parts.map((p) => `<div><span style="display:inline-block;inline-size:10px;block-size:10px;border-radius:3px;background:${p.c};margin-inline-end:6px"></span><strong>${p.k}:</strong> ${p.v}</div>`).join("")}</div></div>`;
  }

  function renderFrameworkTable() {
    const wrap = document.getElementById("obs-fw-table");
    if (!wrap || !DATA?.frameworks) return;
    const rows = [...DATA.frameworks].sort((a, b) => (typeof a[fwSort.key] === "string" ? a[fwSort.key].localeCompare(b[fwSort.key]) : (a[fwSort.key] || 0) - (b[fwSort.key] || 0)) * fwSort.dir);
    const cols = [["name", T("الإطار", "Framework")], ["count", T("العدد", "Count")], ["median_size_mb", T("وسيط الحجم", "Med Size")], ["median_score", T("الوسيط", "Med Score")], ["offline_pct", T("أوفلاين %", "Offline %")], ["active_pct", T("نشط %", "Active %")], ["avg_target_sdk", "targetSdk"], ["v3_plus_pct", "v3+/v4 %"]];
    wrap.innerHTML = `<table class="obs-table"><thead><tr>${cols.map(([k, l]) => `<th data-fwsort="${k}">${esc(l)}${fwSort.key === k ? (fwSort.dir < 0 ? " ↓" : " ↑") : ""}</th>`).join("")}</tr></thead><tbody>${rows.map((r) => `<tr><td class="ltr"><strong>${esc(r.name)}</strong></td><td class="ltr">${r.count} (${r.share_pct}%)</td><td class="ltr">${r.median_size_mb ? `${r.median_size_mb} MB` : "—"}</td><td class="ltr">${r.median_score}</td><td class="ltr">${r.offline_pct}%</td><td class="ltr">${r.active_pct}%</td><td class="ltr">${r.avg_target_sdk || "—"}</td><td class="ltr">${r.v3_plus_pct}%</td></tr>`).join("")}</tbody></table>`;
    wrap.querySelectorAll("[data-fwsort]").forEach((th) => th.addEventListener("click", () => { const k = th.dataset.fwsort; fwSort = { key: k, dir: fwSort.key === k ? -fwSort.dir : -1 }; renderFrameworkTable(); }));
  }

  function renderLeaderboard() {
    const box = document.getElementById("obs-board-grid");
    if (!box || !DATA) return;
    const list = DATA[activeBoard] || [];
    if (!list.length) { box.innerHTML = `<p class="obs-sec-sub">${T("لا توجد عناصر في هذه القائمة حاليًا.", "No entries currently match this list.")}</p>`; return; }
    box.innerHTML = list.map((a) => {
      const href = a.slug ? `${ROOT}${IS_EN ? "en/" : ""}app/${encodeURIComponent(a.slug)}/` : safeHttps(a.html_url);
      return `<a class="obs-board-item" href="${esc(href)}"><strong class="ltr">${esc(a.name)}</strong><span>${esc(a.reason || a.tag || "")}</span><span>Score ${a.score} • Conf ${a.confidence}% • ★ ${a.stars}</span></a>`;
    }).join("");
  }

  function renderHistorySparklines() {
    const pts = DATA?.history_points || [];
    if (pts.length < 2) return `<div class="obs-callout">${T(`السجل اليومي يحتوي حاليًا على ${pts.length} لقطة — تبدأ المنحنيات الزمنية تلقائيًا من اليوم الثاني.`, `Daily history currently has ${pts.length} snapshot(s) — sparklines render starting at day 2.`)}</div>`;
    const spark = (label, key, col, unit = "") => {
      const vals = pts.map((p) => Number(p[key] || 0)), min = Math.min(...vals), max = Math.max(...vals), span = max - min || 1;
      const d = vals.map((v, i) => `${i === 0 ? "M" : "L"}${((i / (vals.length - 1)) * 220).toFixed(1)},${(54 - ((v - min) / span) * 44).toFixed(1)}`).join(" ");
      return `<div class="obs-kpi" style="text-align:start"><span class="obs-kpi-lbl">${esc(label)}</span><span class="obs-kpi-val" style="font-size:1.2rem;color:${col}">${vals[vals.length - 1]}${unit}</span><svg viewBox="0 0 220 60" width="220" height="60" style="inline-size:100%"><path d="${d}" fill="none" stroke="${col}" stroke-width="2.2"/></svg></div>`;
    };
    return `<div class="obs-grid-3">${spark(T("إجمالي المشاريع", "Total Projects"), "total", "var(--accent)")}${spark(T("وسيط التقييم", "Median Score"), "median_score", "var(--ok)")}${spark(T("أوفلاين %", "Offline %"), "offline_pct", "var(--warn)", "%")}</div>`;
  }

  function renderAll(d) {
    DATA = d;
    const findings = IS_EN ? (d.findings_en || []) : (d.findings_ar || []);
    const catOpts = (d.categories || []).map((c) => `<option value="${esc(c.id)}">${esc(IS_EN ? c.label_en : c.label_ar)} (${c.total})</option>`).join("");
    const eigText = (d.pca?.eigenvalues || []).map((v, i) => `λ${i + 1}=${v}`).join(" • ");

    OUT.innerHTML = `
      <section class="obs-sec" id="sec-pulse">
        <div class="obs-sec-head"><div><h2>${T("مؤشرات النبض والاستنتاجات الرياضية", "Ecosystem Pulse & Mathematical Findings")}</h2></div></div>
        <div class="obs-grid-3">
          <div class="obs-pulse-card"><div class="obs-ring-wrap">${renderRingSVG(d.pulse.vitality, "var(--ok)")}<span class="obs-ring-val">${d.pulse.vitality}</span></div><div><strong>${T("الحيوية والصيانة", "Vitality Pulse")}</strong><br/><span class="${gradeCls(d.pulse.vitality_grade)}">${esc(d.pulse.vitality_grade)}</span></div></div>
          <div class="obs-pulse-card"><div class="obs-ring-wrap">${renderRingSVG(d.pulse.privacy, "var(--accent)")}<span class="obs-ring-val">${d.pulse.privacy}</span></div><div><strong>${T("الخصوصية والأوفلاين", "Privacy & Offline")}</strong><br/><span class="${gradeCls(d.pulse.privacy_grade)}">${esc(d.pulse.privacy_grade)}</span></div></div>
          <div class="obs-pulse-card"><div class="obs-ring-wrap">${renderRingSVG(d.pulse.modernity, "var(--warn)")}<span class="obs-ring-val">${d.pulse.modernity}</span></div><div><strong>${T("الحداثة والتوقيع", "Modernity & Signing")}</strong><br/><span class="${gradeCls(d.pulse.modernity_grade)}">${esc(d.pulse.modernity_grade)}</span></div></div>
        </div>
        ${(d.bootstrap_cis || []).length ? `<div class="obs-q-strip" style="margin-block-start:14px">${d.bootstrap_cis.map((b) => `<span class="obs-q-pill"><strong>${esc(IS_EN ? b.metric : b.metric_ar)}:</strong> ${b.estimate}${b.unit || ""} <small style="color:var(--ok)">[95% CI: ${b.ci95_low}–${b.ci95_high}${b.unit || ""}]</small></span>`).join("")}</div>` : ""}
        <div class="obs-findings">${findings.map((f) => `<div class="obs-finding">• ${esc(f)}</div>`).join("")}</div>
      </section>

      <section class="obs-sec" id="sec-map">
        <div class="obs-sec-head">
          <div><h2>${T("خريطة الأرباع ↔ إسقاط Jacobi-5×5 PCA الذاتي", "Quadrant Map ↔ Exact Jacobi-5×5 2D PCA")}</h2>
          <p class="obs-sec-sub">${esc(eigText)}</p></div>
          <div class="obs-controls">
            <div class="obs-tabs">
              <button type="button" class="obs-tab active" data-mapmode="quadrant">${T("الأرباع", "Quadrant")}</button>
              <button type="button" class="obs-tab" data-mapmode="pca">Jacobi PCA (${d.pca?.total_var_pct || 0}%)</button>
            </div>
            <select id="obs-color-metric" class="obs-select" aria-label="Color Metric">
              <option value="offline_pct">${T("اللون: أوفلاين %", "Color: Offline %")}</option>
              <option value="osi_pct">${T("اللون: رخص OSI %", "Color: OSI %")}</option>
              <option value="anti_feature_pct">${T("اللون: Anti-Features %", "Color: Anti-Features %")}</option>
            </select>
          </div>
        </div>
        <div class="obs-canvas-box"><canvas id="obs-bubble-canvas" height="440"></canvas></div>
      </section>

      <section class="obs-sec" id="sec-science">
        <div class="obs-sec-head"><div><h2>${T("تحليل البقاء (Kaplan-Meier / Nelson-Aalen) + ارتباط Spearman (p-value)", "Survival Analysis & Spearman Rank Matrix (p-value)")}</h2></div></div>
        <div class="obs-grid-2">
          <div><h3 style="margin:0 0 8px;font-size:1rem">${T("منحنى البقاء Kaplan-Meier S(t) بحزمة ثقة 95%", "Kaplan-Meier Survival S(t) + 95% Greenwood CI")}</h3>${renderKaplanMeierSVG()}</div>
          <div><h3 style="margin:0 0 8px;font-size:1rem">${T("مصفوفة ارتباط Spearman (ρ + دلالة إحصائية)", "Spearman Rank Correlation (ρ + Significance)")}</h3>${renderSpearmanHTML()}</div>
        </div>
        <div style="margin-block-start:18px"><h3 style="margin:0 0 10px;font-size:1rem">${T("إنتروبيا Shannon (H)، الأنواع الفعّالة (2^H) ومؤشر HHI", "Shannon Entropy (H), Effective Species (2^H) & HHI")}</h3>
          <div class="obs-grid-4">${(d.diversity || []).map((dv) => `<div class="obs-kpi" style="text-align:start"><span class="obs-kpi-lbl">${esc(IS_EN ? dv.axis : dv.axis_ar)} (${dv.distinct})</span><span class="obs-kpi-val" style="font-size:1.3rem">${dv.entropy_bits} bits</span><span class="obs-kpi-lbl">N_eff: <b>${dv.effective_species}</b> • HHI: <b>${dv.hhi}</b></span><span class="obs-kpi-lbl" style="color:var(--ok)">${esc(IS_EN ? dv.regime_en : dv.regime_ar)}</span></div>`).join("")}</div>
        </div>
      </section>

      <section class="obs-sec" id="sec-powerlaw">
        <div class="obs-sec-head"><div><h2>${T("فيزياء الشبكات والطب الشرعي الإحصائي: قانون القوة (CSN MLE) وقانون Benford", "Scale-Free Physics (Power-Law MLE) & Benford's Law Forensics")}</h2></div></div>
        <div class="obs-grid-2">
          <div><h3 style="margin:0 0 8px;font-size:1rem">${T("ذيل النجوم اللوغاريتمي (Clauset-Shalizi-Newman MLE)", "Log-Log Star Tail (Clauset-Shalizi-Newman MLE)")}</h3>${renderPowerLawSVG()}</div>
          <div><h3 style="margin:0 0 8px;font-size:1rem">${T("اختبار الرقم الأول لقانون Benford على النجوم (χ²)", "Newcomb-Benford Leading-Digit Test (χ²)")}</h3>${renderBenfordSVG()}</div>
        </div>
        ${(d.channel_jsd || []).length ? `<div style="margin-block-start:18px"><h3 style="margin:0 0 10px;font-size:1rem">${T("تباعد Jensen–Shannon (JSD) ومسافة Hellinger بين قنوات التوزيع", "Jensen–Shannon Divergence (JSD) & Hellinger Distance Across Channels")}</h3>
          <div class="obs-grid-3">${d.channel_jsd.map((c) => `<div class="obs-kpi" style="text-align:start">
            <span class="obs-kpi-lbl ltr">${esc(c.channel_a)} ↔ ${esc(c.channel_b)}</span>
            <span class="obs-kpi-val" style="font-size:1.3rem">JSD = ${c.jsd_bits} bits</span>
            <span class="obs-kpi-lbl">Hellinger: <b>${c.hellinger}</b> • n=(${c.count_a}, ${c.count_b})</span>
            <span class="obs-kpi-lbl" style="color:var(--ok)">${esc(IS_EN ? c.verdict_en : c.verdict_ar)}</span>
          </div>`).join("")}</div></div>` : ""}
      </section>

      <section class="obs-sec" id="sec-clusters">
        <div class="obs-sec-head"><div><h2>${T("عنقدة K-Means++ (5 أنماط) — معامل Silhouette الكلي", "K-Means++ Archetypes (k=5) — Global Silhouette")}: ${d.global_silhouette || 0}</h2></div></div>
        <div class="obs-grid-3">${(d.clusters || []).map((cl) => `<div class="obs-cluster-card" style="border-inline-start:4px solid ${esc(cl.color)}"><div style="display:flex;justify-content:space-between;align-items:center"><strong>${esc(IS_EN ? cl.name_en : cl.name_ar)}</strong><span class="obs-q-pill">${cl.count} (${cl.share_pct}%)</span></div><div class="obs-sec-sub">Avg Score: <b>${cl.avg_score}</b> • Med ★: <b>${cl.median_stars}</b> • Sil: <b>${cl.silhouette}</b></div><div class="obs-sec-sub">Active: <b>${cl.active_pct}%</b> • Offline: <b>${cl.offline_pct}%</b> • Med Size: <b>${cl.median_size_mb} MB</b></div><div style="display:flex;flex-wrap:wrap;gap:6px;margin-block-start:4px">${(cl.exemplars || []).map((ex) => `<a class="chip-action ltr" href="${esc(ex.slug ? `${ROOT}${IS_EN ? "en/" : ""}app/${encodeURIComponent(ex.slug)}/` : safeHttps(ex.html_url))}">${esc(ex.name)}</a>`).join("")}</div></div>`).join("")}</div>
      </section>

      <section class="obs-sec" id="sec-perms">
        <div class="obs-sec-head">
          <div><h2>${T("شبكة الصلاحيات الفيزيائية (PageRank + Modularity Q + PMI)", "Force-Directed Permission Graph (PageRank + Modularity Q + PMI)")}</h2>
          <p class="obs-sec-sub">Density: <b>${d.perm_graph?.density || 0}</b> • Clustering C: <b>${d.perm_graph?.avg_clustering || 0}</b> • Modularity Q: <b>${d.perm_graph?.modularity_q || 0}</b> (${d.perm_graph?.communities || 0} ${T("مجتمعات", "communities")})</p></div>
          <div class="obs-controls">
            <button type="button" class="obs-tab active" data-pcolor="community">${T("تلوين: المجتمعات (Q)", "Color: Communities")}</button>
            <button type="button" class="obs-tab" data-pcolor="sensitivity">${T("تلوين: الحساسية", "Color: Sensitivity")}</button>
            <button type="button" class="obs-tab" id="obs-perm-reset">${T("إعادة الفيزياء", "Reset Physics")}</button>
          </div>
        </div>
        <div class="obs-grid-2">
          <div class="obs-canvas-box"><canvas id="obs-perm-canvas" height="380"></canvas></div>
          <div class="obs-table-wrap"><table class="obs-table"><thead><tr><th>${T("الزوج", "Pair")}</th><th>Count</th><th>Jaccard</th><th>Lift</th><th>PMI (bits)</th></tr></thead><tbody>${(d.perm_pairs || []).map((pr) => `<tr><td class="ltr" style="white-space:normal">${esc(pr.a)} + ${esc(pr.b)}</td><td class="ltr">${pr.count}</td><td class="ltr">${pr.jaccard}</td><td class="ltr">${pr.lift}×</td><td class="ltr"><strong>${pr.pmi}</strong></td></tr>`).join("")}</tbody></table></div>
        </div>
      </section>

      <section class="obs-sec" id="sec-radar">
        <div class="obs-sec-head"><h2>${T("مقارنة رادارية سداسية بين أي تصنيفين", "6-Axis Category Radar Comparison")}</h2><div class="obs-controls"><select id="obs-cat-a" class="obs-select">${catOpts}</select><span>vs</span><select id="obs-cat-b" class="obs-select">${catOpts}</select></div></div>
        <div id="obs-radar-box"></div>
      </section>

      <section class="obs-sec" id="sec-flow">
        <div class="obs-sec-head"><h2>${T("تدفق المنظومة (Sankey)", "Ecosystem Flow Topology (Sankey)")}</h2></div>
        ${renderSankeySVG()}
      </section>

      <section class="obs-sec" id="sec-sim">
        <div class="obs-sec-head"><h2>${T("محاكي توافق الهاتف الدقيق (Compat Cube)", "Exact Phone Compatibility Simulator")}</h2></div>
        <div class="obs-sim-grid">
          <label class="obs-sim-field">${T("إصدار أندرويد", "Android Version")}<select id="sim-android" class="obs-select"><option value="1">Android 5.0 (API 21)</option><option value="2">Android 6.0 (API 23)</option><option value="3">Android 7.0 (API 24)</option><option value="4">Android 8.0 (API 26)</option><option value="5">Android 9 (API 28)</option><option value="6" selected>Android 10 (API 29)</option><option value="7">Android 11 (API 30)</option><option value="8">Android 12 (API 31–32)</option><option value="9">Android 13 (API 33)</option><option value="10">Android 14 (API 34)</option><option value="11">Android 15–16 (API 35+)</option></select></label>
          <label class="obs-sim-field">${T("معمارية المعالج", "CPU ABI")}<select id="sim-abi" class="obs-select"><option value="1" selected>arm64-v8a</option><option value="2">armeabi-v7a</option><option value="4">x86_64</option><option value="8">x86</option></select></label>
          <label class="obs-sim-field">${T("أقصى حجم APK", "Max Size")}<select id="sim-size" class="obs-select"><option value="1">≤ 5 MB</option><option value="2">≤ 15 MB</option><option value="3">≤ 30 MB</option><option value="4">≤ 60 MB</option><option value="5">≤ 120 MB</option><option value="6">≤ 250 MB</option><option value="7" selected>${T("بلا حد", "No limit")}</option></select></label>
          <div class="obs-sim-field" style="justify-content:center"><label><input type="checkbox" id="sim-off"/> ${T("بلا إنترنت فقط", "Offline only")}</label><label><input type="checkbox" id="sim-clean" checked/> ${T("بدون Anti-Features", "Zero Anti-Features")}</label><label><input type="checkbox" id="sim-active"/> ${T("نشط فقط", "Active only")}</label></div>
        </div>
        <div class="obs-sim-result"><div><div class="obs-sim-big" id="sim-count">—</div><span class="obs-sec-sub">${T("تطبيق APK متوافق بدقة", "Matching APK apps")}</span></div><div style="flex:1;min-inline-size:200px"><div style="display:flex;justify-content:space-between;font-size:13px;margin-block-end:6px"><span>${T("نسبة التوافق", "Share")}</span><strong class="ltr" id="sim-pct">0%</strong></div><div class="obs-bar-track" style="block-size:14px"><div class="obs-bar-fill ok" id="sim-bar" style="inline-size:0%"></div></div></div></div>
      </section>

      <section class="obs-sec" id="sec-tech">
        <div class="obs-sec-head"><h2>${T("الأطر البرمجية، اللغات، وتركّز المؤسسات", "Frameworks, Languages & Org Supply-Chain")}</h2></div>
        <div class="obs-table-wrap" id="obs-fw-table"></div>
        <div class="obs-grid-2" style="margin-block-start:18px">
          <div><h3 style="margin:0 0 8px;font-size:1rem">${T("لغات البرمجة", "Languages")}</h3>${renderBarList((d.languages || []).slice(0, 10).map((l) => ({ label: l.language, value: l.count, display: `${l.count} (${l.share_pct}%)` })))}</div>
          <div><h3 style="margin:0 0 8px;font-size:1rem">${T("أكبر المنظمات والمطوّرين", "Top Maintainer Orgs")}</h3>${renderBarList((d.top_orgs || []).slice(0, 10).map((o) => ({ label: o.owner, value: o.apps_count, display: `${o.apps_count} apps • ★${o.total_stars}` })), "warn")}</div>
        </div>
      </section>

      <section class="obs-sec" id="sec-dist">
        <div class="obs-sec-head"><h2>${T("تقدير الكثافة الغاوسي (Gaussian KDE)، العزوم، ومنحنى Lorenz", "Gaussian KDE Density, Higher Moments & Lorenz Curve")}</h2></div>
        <div class="obs-grid-2">
          <div><h3 style="margin:0 0 8px;font-size:1rem">${T("توزيع Radar Score 4.0 + منحنى KDE", "Radar Score 4.0 + Gaussian KDE")}</h3>${renderHistogramWithKDESVG(d.score_histogram, d.score_kde, "var(--accent)")}${renderQuantileStrip(d.score_stats)}</div>
          <div><h3 style="margin:0 0 8px;font-size:1rem">${T("منحنى Lorenz لتركّز النجوم", "Lorenz Star Inequality")}</h3>${renderLorenzSVG()}${renderQuantileStrip(d.stars_stats)}</div>
          <div><h3 style="margin:0 0 8px;font-size:1rem">${T("توزيع أحجام APK", "APK Size Distribution")}</h3>${renderHistogramWithKDESVG(d.size_histogram, null, "var(--ok)")}${renderQuantileStrip(d.size_stats, " MB")}</div>
          <div><h3 style="margin:0 0 8px;font-size:1rem">${T("دعم إصدارات أندرويد (minSdk Reach)", "minSdk Cumulative Reach")}</h3>${renderSDKReachSVG()}</div>
        </div>
        <div class="obs-grid-2" style="margin-block-start:18px">
          <div><h3 style="margin:0 0 8px;font-size:1rem">${T("تقاطع المصادر (Venn)", "Multi-Source Venn")}</h3>${renderVennSVG()}</div>
          <div><h3 style="margin:0 0 8px;font-size:1rem">${T("الرخص (SPDX)", "SPDX Licenses")}</h3>${renderLicenseDonutSVG()}</div>
        </div>
      </section>

      <section class="obs-sec" id="sec-boards">
        <div class="obs-sec-head">
          <h2>${T("جبهة Pareto المثلى + قوائم التميّز وشواذ MAD", "Pareto Frontier (Skyline) & MAD Statistical Outliers")}</h2>
          <div class="obs-tabs" id="obs-board-tabs">
            <button type="button" class="obs-tab active" data-b="pareto_frontier">${T("جبهة Pareto المثلى", "Pareto Frontier")}</button>
            <button type="button" class="obs-tab" data-b="offline_hall_of_fame">${T("أوفلاين نقي", "Offline Pure")}</button>
            <button type="button" class="obs-tab" data-b="slimmest_apps">${T("الأخف حجمًا", "Slimmest")}</button>
            <button type="button" class="obs-tab" data-b="hidden_gems">${T("جواهر مخفية", "Hidden Gems")}</button>
            <button type="button" class="obs-tab" data-b="mad_outliers">${T("شواذ الحجم (MAD)", "MAD Outliers")}</button>
            <button type="button" class="obs-tab" data-b="data_anomalies">${T("تنبيهات السلامة", "Anomalies")}</button>
          </div>
        </div>
        <div class="obs-board" id="obs-board-grid"></div>
      </section>


      <section class="obs-sec" id="sec-math">
        <div class="obs-sec-head"><div><h2>${T("المرجع الرياضي والخوارزمي للمرصد (Pure Go Stdlib)", "Mathematical & Algorithmic Specification (Pure Go Stdlib)")}</h2>
        <p class="obs-sec-sub">${T("كل خوارزمية مكتوبة من الصفر بدون أي مكتبات خارجية ومختبرة في observatory_test.go.", "Every algorithm is implemented from scratch in Go stdlib and verified in observatory_test.go.")}</p></div></div>
        <div class="obs-grid-2">
          <div class="obs-finding"><strong>Jacobi 5×5 Eigen-PCA:</strong> <span class="insp-mono">A' = Gᵀ A G, |a_pq| &lt; 10⁻¹¹</span><br/>${T("تحليل متعامد دقيق لمصفوفة التغاير لاستخراج PC1×PC2 ونسبة التباين المفسّر.", "Exact orthogonal rotations on the 5×5 covariance matrix for lossless 2D eigen-projection.")}</div>
          <div class="obs-finding"><strong>Power-Law CSN MLE:</strong> <span class="insp-mono">α̂ = 1 + n[Σ ln(xᵢ/x_min)]⁻¹, min KS D</span><br/>${T("تقدير أقصى احتمال لذيل النجوم باختيار عتبة x_min الأقل في مسافة كولموغوروف–سميرنوف.", "Clauset-Shalizi-Newman tail exponent with Kolmogorov-Smirnov minimal threshold.")}</div>
          <div class="obs-finding"><strong>Kaplan–Meier &amp; Nelson–Aalen:</strong> <span class="insp-mono">S(t)=Π(1-dᵢ/nᵢ), H(t)=Σ dᵢ/nᵢ</span><br/>${T("تحليل البقاء مع فترة ثقة Greenwood 95% ومعالجة المشاريع النشطة كـ right-censored.", "Right-censored cohort survival with 95% Greenwood variance bands & cumulative hazard.")}</div>
          <div class="obs-finding"><strong>Jensen–Shannon &amp; Hellinger:</strong> <span class="insp-mono">JSD(P‖Q) = ½D_KL(P‖M)+½D_KL(Q‖M)</span><br/>${T("قياس التباعد المتماثل بالبتات بين توزيعات F-Droid وIzzyOnDroid وGitHub.", "Symmetric information-theoretic divergence across F-Droid, IzzyOnDroid & GitHub.")}</div>
          <div class="obs-finding"><strong>Permission Network (PageRank + Q):</strong> <span class="insp-mono">Q = (1/2m)Σ[wᵢⱼ - kᵢkⱼ/2m]δ(cᵢ,cⱼ)</span><br/>${T("كشف المجتمعات بانتشار الوسوم الموزون + PageRank بالتكرار المتقارب + PMI بالبتات.", "Weighted Label Propagation communities, Newman-Girvan Modularity Q, PageRank & PMI.")}</div>
          <div class="obs-finding"><strong>Pareto 3D Skyline &amp; Bootstrap CI:</strong> <span class="insp-mono">max(Score), min(MB), min(Perms) | B=500</span><br/>${T("استخراج الجبهة غير المهيمن عليها + فترات ثقة Bootstrap حتمية بـ Xorshift64*.", "Undominated 3-objective Skyline frontier + deterministic Xorshift64* percentile CIs.")}</div>
        </div>
      </section>
      <section class="obs-sec" id="sec-history">
        <div class="obs-sec-head"><h2>${T("التطور الزمني اليومي", "Daily History")}</h2></div>
        ${renderHistorySparklines()}
      </section>
    `;

    drawBubbleCanvas();
    bindBubbleCanvasEvents();
    initPermPhysicsGraph();
    document.querySelectorAll("[data-pcolor]").forEach((btn) => btn.addEventListener("click", () => {
      permColorMode = btn.dataset.pcolor;
      document.querySelectorAll("[data-pcolor]").forEach((x) => x.classList.toggle("active", x === btn));
      drawPermGraphFrame();
    }));
    document.getElementById("obs-perm-reset")?.addEventListener("click", () => initPermPhysicsGraph());
    renderRadarCompare();
    document.getElementById("obs-cat-a")?.addEventListener("change", (e) => { radarSelA = e.target.value; renderRadarCompare(); });
    document.getElementById("obs-cat-b")?.addEventListener("change", (e) => { radarSelB = e.target.value; renderRadarCompare(); });
    ["sim-android", "sim-abi", "sim-size", "sim-off", "sim-clean", "sim-active"].forEach((id) => document.getElementById(id)?.addEventListener("change", updateSimulator));
    updateSimulator();
    renderFrameworkTable();
    renderLeaderboard();
    document.getElementById("obs-board-tabs")?.querySelectorAll("[data-b]").forEach((btn) => {
      btn.addEventListener("click", () => {
        activeBoard = btn.dataset.b;
        document.querySelectorAll("#obs-board-tabs .obs-tab").forEach((x) => x.classList.toggle("active", x === btn));
        renderLeaderboard();
      });
    });

    OUT.addEventListener("mousemove", (ev) => {
      const target = ev.target.closest("[data-tip]");
      if (target) showTip(ev, esc(target.getAttribute("data-tip")));
    });
    OUT.addEventListener("mouseleave", hideTip);

    document.getElementById("obs-export-csv")?.addEventListener("click", () => {
      downloadCSV("open-android-radar-observatory-categories.csv", ["id", "label_ar", "label_en", "total", "apk_count", "median_score", "active_pct", "offline_pct", "osi_pct", "anti_feature_pct", "median_size_mb", "pc1", "pc2", "health_grade"], (d.categories || []).map((c) => [c.id, c.label_ar, c.label_en, c.total, c.apk_count, c.median_score, c.active_pct, c.offline_pct, c.osi_pct, c.anti_feature_pct, c.median_size_mb, c.pc1, c.pc2, c.health_grade]));
    });
    document.getElementById("obs-copy-badge")?.addEventListener("click", async (ev) => {
      const md = "[![Open Android Radar FOSS Observatory](https://ahmedx512.github.io/android-radar/observatory/card.svg)](https://ahmedx512.github.io/android-radar/observatory/)";
      try {
        await navigator.clipboard.writeText(md);
        ev.currentTarget.textContent = T("تم النسخ!", "Copied!");
        setTimeout(() => { ev.currentTarget.textContent = T("نسخ بطاقة README", "Copy README Card"); }, 1800);
      } catch {}
    });
    hydrateTicker(d);
    bindMotionFX();
    if (location.hash) document.getElementById(location.hash.slice(1))?.scrollIntoView();
  }


  // ---- Studio-Grade Motion Engine: Cursor Spotlight, Scroll Reveal & Live Ticker ----
  function bindMotionFX() {
    if (REDUCED_MOTION) return;
    // Cursor spotlight coordinates (--mx, --my) on glass cards & sections
    document.addEventListener("pointermove", (ev) => {
      const card = ev.target.closest?.(".obs-sec, .obs-kpi");
      if (!card) return;
      const r = card.getBoundingClientRect();
      card.style.setProperty("--mx", `${(ev.clientX - r.left).toFixed(1)}px`);
      card.style.setProperty("--my", `${(ev.clientY - r.top).toFixed(1)}px`);
    }, { passive: true });

    // Scroll-triggered reveal animations
    if ("IntersectionObserver" in window) {
      const io = new IntersectionObserver((entries) => {
        for (const en of entries) {
          if (en.isIntersecting) {
            en.target.classList.add("obs-reveal");
            io.unobserve(en.target);
          }
        }
      }, { threshold: 0.08 });
      document.querySelectorAll(".obs-sec").forEach((el) => io.observe(el));
    }
  }

  function hydrateTicker(d) {
    const tr = document.getElementById("obs-ticker-track");
    if (!tr || !d) return;
    const items = [
      `● PROJECTS: ${d.total_projects}`,
      `● APKs INSPECTED: ${d.apk_inspected}`,
      `● MEDIAN SCORE: ${d.score_stats?.p50 ?? 0}/100`,
      `● JACOBI-PCA VAR: ${d.pca?.total_var_pct ?? 0}%`,
      `● POWER-LAW α: ${d.power_law?.alpha ?? 0}`,
      `● GINI STARS: ${d.star_concentration?.gini ?? 0}`,
      `● SILHOUETTE: ${d.global_silhouette ?? 0}`,
      `● MODULARITY Q: ${d.perm_graph?.modularity_q ?? 0}`,
      `● OSI LICENSES: ${d.licenses?.osi_pct ?? 0}%`,
      `● OFFLINE PURE: ${d.offline_count ?? 0}`
    ];
    const html = items.map((s) => `<span>${esc(s)}</span>`).join("");
    // Duplicate seamlessly for infinite CSS marquee loop
    tr.innerHTML = html + html;
  }

  function animateHeroKPIs() {
    if (REDUCED_MOTION) return;
    document.querySelectorAll("#obs-hero-kpis .obs-kpi-val").forEach((el) => {
      const raw = el.textContent.trim();
      const m = raw.match(/^([0-9]+(?:\.[0-9]+)?)(%?)$/);
      if (!m) return;
      const target = parseFloat(m[1]);
      const suffix = m[2] || "";
      const decimals = (m[1].split(".")[1] || "").length;
      const start = performance.now();
      const dur = 850;
      const step = (now) => {
        const p = Math.min(1, (now - start) / dur);
        const eased = 1 - Math.pow(1 - p, 3);
        el.textContent = (target * eased).toFixed(decimals) + suffix;
        if (p < 1) requestAnimationFrame(step);
      };
      requestAnimationFrame(step);
    });
  }

  async function init() {
    bindTheme();
    animateHeroKPIs();
    bindMotionFX();
    try {
      const res = await fetch(`${ROOT}observatory/observatory.json?t=${Date.now()}`, { cache: "default" });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      renderAll(await res.json());
    } catch (err) {
      if (OUT) {
        const msg = T("لم يتم توليد لقطة المرصد بعد — ستظهر تلقائيًا بعد أول تشغيل لمحرك go-radar/14.0 في Actions.", "Observatory snapshot not generated yet — appears automatically after first go-radar/14.0 Actions run.");
        OUT.innerHTML = `<div class="obs-loading">${esc(msg)}<br/><small class="ltr">${esc(err?.message || "")}</small></div>`;
      }
    }
  }

  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init);
  else init();
})();
