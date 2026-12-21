(function (global) {
  "use strict";
  function withThemeTransition(originEl, applyFn) {
    if (!document.startViewTransition || global.RadarFX?.reducedMotion() || global.RadarFX?.isLite) { applyFn(); return; }
    const r = originEl ? originEl.getBoundingClientRect() : { left: window.innerWidth / 2, top: 24, width: 0, height: 0 };
    const x = r.left + r.width / 2, y = r.top + r.height / 2;
    const endR = Math.hypot(Math.max(x, window.innerWidth - x), Math.max(y, window.innerHeight - y));
    const tr = document.startViewTransition(applyFn);
    tr.ready.then(() => {
      document.documentElement.animate(
        { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${endR}px at ${x}px ${y}px)`] },
        { duration: 420, easing: "cubic-bezier(0.16, 1, 0.3, 1)", pseudoElement: "::view-transition-new(root)" }
      );
    }).catch(() => {});
  }
  function withViewTransition(fn) {
    if (!document.startViewTransition || global.RadarFX?.reducedMotion() || global.RadarFX?.isLite) { fn(); return; }
    try { document.startViewTransition(fn); } catch { fn(); }
  }
  global.RadarTransitions = { withThemeTransition, withViewTransition };
})(typeof window !== "undefined" ? window : globalThis);
