(function (global) {
  "use strict";
  function init() {
    const fx = global.RadarFX;
    if (!fx || fx.isLite || fx.reducedMotion() || !fx.finePointer()) return;
    document.querySelectorAll(".live-btn, .more-btn").forEach((btn) => {
      btn.addEventListener("pointermove", (e) => {
        const r = btn.getBoundingClientRect();
        const dx = Math.max(-6, Math.min(6, (e.clientX - (r.left + r.width / 2)) * 0.16));
        const dy = Math.max(-6, Math.min(6, (e.clientY - (r.top + r.height / 2)) * 0.16));
        btn.style.transform = `translate3d(${dx.toFixed(1)}px, ${dy.toFixed(1)}px, 0)`;
      }, { passive: true });
      btn.addEventListener("pointerleave", () => { btn.style.transform = ""; }, { passive: true });
    });
  }
  global.RadarMagnetic = { init };
})(typeof window !== "undefined" ? window : globalThis);
