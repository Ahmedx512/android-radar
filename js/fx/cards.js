(function (global) {
  "use strict";
  let ringIO = null;
  function initTilt() {
    const fx = global.RadarFX;
    if (!fx || fx.isLite || fx.reducedMotion() || !fx.finePointer()) return;
    let activeCard = null;
    document.addEventListener("pointermove", (e) => {
      const card = e.target.closest(".card");
      if (!card) { if (activeCard) { activeCard.style.setProperty("--rx", "0deg"); activeCard.style.setProperty("--ry", "0deg"); activeCard = null; } return; }
      if (activeCard && activeCard !== card) { activeCard.style.setProperty("--rx", "0deg"); activeCard.style.setProperty("--ry", "0deg"); }
      activeCard = card;
      const r = card.getBoundingClientRect();
      const px = (e.clientX - r.left) / Math.max(1, r.width) - 0.5;
      const py = (e.clientY - r.top) / Math.max(1, r.height) - 0.5;
      card.style.setProperty("--ry", `${(px * 6).toFixed(2)}deg`);
      card.style.setProperty("--rx", `${(-py * 6).toFixed(2)}deg`);
    }, { passive: true });
    document.addEventListener("pointerleave", () => { if (activeCard) { activeCard.style.setProperty("--rx", "0deg"); activeCard.style.setProperty("--ry", "0deg"); activeCard = null; } }, { passive: true });
  }
  function observeRings(root) {
    if (!root) return;
    const rings = root.querySelectorAll(".score-ring circle.val[data-target-offset]");
    if (!rings.length) return;
    const fx = global.RadarFX;
    if (!("IntersectionObserver" in window) || fx?.reducedMotion() || fx?.isLite) {
      rings.forEach((c) => { c.style.strokeDashoffset = c.dataset.targetOffset; }); return;
    }
    if (!ringIO) {
      ringIO = new IntersectionObserver((entries) => {
        entries.forEach((en) => { if (en.isIntersecting) { en.target.style.strokeDashoffset = en.target.dataset.targetOffset; ringIO.unobserve(en.target); } });
      }, { threshold: 0.2 });
    }
    rings.forEach((c) => ringIO.observe(c));
  }
  global.RadarCardsFX = { initTilt, observeRings };
})(typeof window !== "undefined" ? window : globalThis);
