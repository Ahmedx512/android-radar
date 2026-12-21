(function (global) {
  "use strict";
  function animate(el, target) {
    if (!el) return;
    const num = Number(target || 0);
    if (global.RadarFX?.reducedMotion()) { el.textContent = String(num); return; }
    const start = performance.now();
    const step = (now) => {
      const p = Math.min(1, (now - start) / 520);
      el.textContent = String(Math.round(num * (1 - Math.pow(1 - p, 3))));
      if (p < 1) requestAnimationFrame(step);
    };
    requestAnimationFrame(step);
  }
  global.RadarCounters = { animate };
})(typeof window !== "undefined" ? window : globalThis);
