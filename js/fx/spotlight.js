(function (global) {
  "use strict";
  function init() {
    const fx = global.RadarFX;
    if (!fx || fx.isLite || fx.reducedMotion() || !fx.finePointer()) return;
    let pending = null, scheduled = false;
    const flush = () => {
      scheduled = false; if (!pending) return;
      const { el, x, y } = pending; pending = null;
      const r = el.getBoundingClientRect();
      el.style.setProperty("--mx", `${x - r.left}px`);
      el.style.setProperty("--my", `${y - r.top}px`);
    };
    document.addEventListener("pointermove", (e) => {
      const card = e.target.closest(".card"); if (!card) return;
      pending = { el: card, x: e.clientX, y: e.clientY };
      if (!scheduled) { scheduled = true; fx.onceFrame(flush); }
    }, { passive: true });
  }
  global.RadarSpotlight = { init };
})(typeof window !== "undefined" ? window : globalThis);
