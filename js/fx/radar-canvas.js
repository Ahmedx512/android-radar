(function (global) {
  "use strict";
  const NS = "http://www.w3.org/2000/svg";
  const BLIP_COORDS = [
    [0, 0, 8], [51, -73, 4], [-87, -8, 3], [110, 72, 4], [-55, 118, 3],
    [0, -132, 3], [-140, 108, 3], [174, -30, 3], [-164, -66, 3], [37, 24, 2]
  ];
  const FLOAT_ICONS = [
    ["firefox", -104, -106, 68, -11, "Firefox"],
    ["telegram", 135, -75, 59, 12, "Telegram"],
    ["visual-studio-code", -168, 49, 61, -12, "VS Code"],
    ["vlc", 52, 129, 63, 10, "VLC"],
    ["obs-studio", -43, 68, 46, -7, "OBS Studio"]
  ];

  let blipApps = [];
  let onPick = null;
  let scopeEl = null;
  let tipEl = null;

  function el(tag, attrs, parent) {
    const node = document.createElementNS(NS, tag);
    for (const [k, v] of Object.entries(attrs || {})) node.setAttribute(k, String(v));
    if (parent) parent.appendChild(node);
    return node;
  }

  function renderScope() {
    scopeEl = document.getElementById("hero-radar-wrap");
    if (!scopeEl) return;
    scopeEl.innerHTML = "";

    // Layer 1: Precision SVG background (halo, mesh, 6 rings, 120 ticks, crosshairs, 85 ambient stars)
    const bgSvg = el("svg", { viewBox: "-315 -225 630 450", fill: "none", class: "scope-svg", "aria-hidden": "true" }, scopeEl);
    const defs = el("defs", {}, bgSvg);
    const grad = el("radialGradient", { id: "radar-halo" }, defs);
    el("stop", { stopColor: "#116bff", "stop-color": "#116bff", "stop-opacity": ".4" }, grad);
    el("stop", { offset: "1", "stop-color": "#006bff", "stop-opacity": "0" }, grad);
    const pat = el("pattern", { id: "radar-mesh", width: "30", height: "30", patternUnits: "userSpaceOnUse" }, defs);
    el("path", { d: "M30 0H0V30", stroke: "#3587ff", "stroke-opacity": ".18" }, pat);

    el("circle", { r: "270", fill: "url(#radar-halo)" }, bgSvg);
    el("circle", { r: "190", fill: "url(#radar-mesh)" }, bgSvg);
    [45, 88, 132, 177, 193, 238].forEach((r, i) => {
      const attrs = { r, stroke: "#368fff", "stroke-opacity": [0.6, 0.55, 0.5, 0.65, 0.7, 0.22][i] };
      if (i === 4) attrs["stroke-dasharray"] = "1 5";
      if (i === 5) attrs["stroke-dasharray"] = "3 8";
      el("circle", attrs, bgSvg);
    });
    for (let i = 0; i < 120; i++) {
      el("path", { d: `M0 -177v${i % 5 ? 4 : 10}`, transform: `rotate(${i * 3})`, stroke: "#5fbaff", opacity: i % 5 ? "0.32" : "0.8" }, bgSvg);
    }
    [0, 45, 90, 135].forEach((ang) => {
      const attrs = { d: "M-215 0H215", transform: `rotate(${ang})`, stroke: "#4c9eff", "stroke-opacity": ".32" };
      if (ang % 90) attrs["stroke-dasharray"] = "4 5";
      el("path", attrs, bgSvg);
    });
    for (let i = 0; i < 85; i++) {
      el("circle", { cx: (Math.sin(i * 11) * 301).toFixed(1), cy: (Math.cos(i * 19) * 213).toFixed(1), r: i % 4 ? "0.8" : "1.6", fill: "#409bff", opacity: (0.24 + (i % 5) * 0.14).toFixed(2) }, bgSvg);
    }

    // Layer 2: Rotating conic sweep
    const sweep = document.createElement("div");
    sweep.className = "sweep";
    sweep.setAttribute("aria-hidden", "true");
    scopeEl.appendChild(sweep);

    // Layer 3: Glowing blips
    const blipSvg = el("svg", { viewBox: "-315 -225 630 450", fill: "none", class: "scope-blips", "aria-hidden": "true" }, scopeEl);
    BLIP_COORDS.forEach(([x, y, r]) => {
      const g = el("g", { transform: `translate(${x} ${y})` }, blipSvg);
      el("circle", { r: r * 2.5, stroke: "#3599ff", fill: "#0974ff", opacity: ".3" }, g);
      el("circle", { class: "blip", r, fill: "#cfedff", stroke: "#39abff", "stroke-width": "2" }, g);
    });

    // Layer 4: 5 tilted frosted-glass clickable floating app icons
    FLOAT_ICONS.forEach(([iconName, x, y, sz, rot, label]) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "floatIcon";
      btn.setAttribute("aria-label", label);
      btn.dataset.radarIcon = iconName;
      // Scope is dir="ltr", so left/top align with exact SVG coordinates
      btn.style.left = `${50 + x / 6.3}%`;
      btn.style.top = `${50 + y / 4.5}%`;
      btn.style.width = `${sz / 6.3}%`;
      btn.style.transform = `translate(-50%, -50%) rotate(${rot}deg)`;
      const img = document.createElement("img");
      img.src = `./icons/${iconName}.png`;
      img.alt = "";
      btn.appendChild(img);
      btn.addEventListener("pointerenter", () => {
        if (tipEl) {
          const hit = findAppForFloat(iconName, label);
          tipEl.textContent = hit ? `${hit.name} • ${hit.radar_score || 0}/100` : label;
          tipEl.classList.add("show");
        }
        btn.style.transform = `translate(-50%, -52%) scale(1.08) rotate(${rot * 0.4}deg)`;
      });
      btn.addEventListener("pointerleave", () => {
        tipEl?.classList.remove("show");
        btn.style.transform = `translate(-50%, -50%) rotate(${rot}deg)`;
      });
      btn.addEventListener("click", () => {
        const hit = findAppForFloat(iconName, label);
        if (hit && typeof onPick === "function") onPick(hit);
      });
      scopeEl.appendChild(btn);
    });

    tipEl = document.createElement("div");
    tipEl.id = "radar-tooltip";
    tipEl.className = "radar-tooltip";
    tipEl.setAttribute("role", "status");
    scopeEl.appendChild(tipEl);

    // Pause sweep when offscreen
    if ("IntersectionObserver" in window) {
      new IntersectionObserver((entries) => {
        const vis = Boolean(entries[0]?.isIntersecting);
        if (!global.RadarFX?.isLite && !global.RadarFX?.reducedMotion()) {
          sweep.style.animationPlayState = vis ? "running" : "paused";
        }
      }, { threshold: 0.05 }).observe(scopeEl);
    }
  }

  function findAppForFloat(iconName, label) {
    const lowI = iconName.toLowerCase(), lowL = label.toLowerCase();
    return blipApps.find((a) =>
      String(a.local_icon || "").toLowerCase() === lowI ||
      String(a.name || "").toLowerCase() === lowL ||
      String(a.id || "").toLowerCase().includes(lowI)
    ) || null;
  }

  function init(items, pickCb) {
    onPick = pickCb;
    blipApps = Array.isArray(items) ? items : [];
    renderScope();
  }

  function updateItems(items) {
    blipApps = Array.isArray(items) ? items : [];
  }

  global.RadarCanvas = { init, updateItems };
})(typeof window !== "undefined" ? window : globalThis);
