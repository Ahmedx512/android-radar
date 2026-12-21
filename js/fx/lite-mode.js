(function (global) {
  "use strict";
  const reducedMotion = () => window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const finePointer = () => window.matchMedia && window.matchMedia("(hover: hover) and (pointer: fine)").matches;
  const isLite = Boolean(navigator.connection && navigator.connection.saveData) || Number(navigator.deviceMemory || 8) <= 4 || Number(navigator.hardwareConcurrency || 8) <= 4;
  if (isLite) document.documentElement.classList.add("lite-mode");
  const listeners = new Set();
  let rafId = 0;
  function tick(ts) {
    rafId = 0;
    for (const fn of listeners) { try { fn(ts); } catch {} }
    if (listeners.size > 0 && !document.hidden) rafId = requestAnimationFrame(tick);
  }
  function onFrame(fn) {
    if (typeof fn !== "function") return () => {};
    listeners.add(fn);
    if (!rafId && !document.hidden) rafId = requestAnimationFrame(tick);
    return () => { listeners.delete(fn); if (!listeners.size && rafId) { cancelAnimationFrame(rafId); rafId = 0; } };
  }
  document.addEventListener("visibilitychange", () => {
    if (document.hidden && rafId) { cancelAnimationFrame(rafId); rafId = 0; }
    else if (!document.hidden && listeners.size && !rafId) rafId = requestAnimationFrame(tick);
  });
  global.RadarFX = { isLite, reducedMotion, finePointer, onFrame, onceFrame: (fn) => requestAnimationFrame(fn) };
})(typeof window !== "undefined" ? window : globalThis);
