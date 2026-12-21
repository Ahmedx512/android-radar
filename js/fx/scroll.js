(function (global) {
  "use strict";
  function init() {
    const hdr = document.querySelector("header.site-header");
    let ticking = false;
    const onScroll = () => {
      if (ticking) return; ticking = true;
      requestAnimationFrame(() => { if (hdr) hdr.classList.toggle("is-scrolled", window.scrollY > 24); ticking = false; });
    };
    window.addEventListener("scroll", onScroll, { passive: true });
    onScroll();
    const targets = document.querySelectorAll(".reveal");
    if (!targets.length) return;
    if (!("IntersectionObserver" in window) || global.RadarFX?.reducedMotion()) { targets.forEach((el) => el.classList.add("is-in")); return; }
    const io = new IntersectionObserver((entries) => {
      entries.forEach((en) => { if (en.isIntersecting) { en.target.classList.add("is-in"); io.unobserve(en.target); } });
    }, { threshold: 0.08 });
    targets.forEach((el) => io.observe(el));
  }
  global.RadarScrollFX = { init };
})(typeof window !== "undefined" ? window : globalThis);
