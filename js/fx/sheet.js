(function (global) {
  "use strict";
  function bindDragDismiss(overlayId, closeCb) {
    const ov = document.getElementById(overlayId), sheet = ov?.querySelector(".sheet"), handle = ov?.querySelector(".handle");
    if (!ov || !sheet || !handle) return;
    let startY = 0, deltaY = 0, startT = 0, dragging = false;
    handle.addEventListener("pointerdown", (e) => {
      if (window.innerWidth >= 760) return;
      dragging = true; startY = e.clientY; startT = performance.now(); deltaY = 0;
      handle.setPointerCapture?.(e.pointerId); sheet.style.transition = "none";
    });
    handle.addEventListener("pointermove", (e) => {
      if (!dragging) return; deltaY = Math.max(0, e.clientY - startY); sheet.style.transform = `translateY(${deltaY}px)`;
    });
    const end = () => {
      if (!dragging) return; dragging = false;
      const v = deltaY / Math.max(1, performance.now() - startT);
      sheet.style.transition = "";
      if (deltaY > 110 || v > 0.55) { sheet.style.transform = "translateY(100%)"; setTimeout(() => { sheet.style.transform = ""; closeCb(); }, 180); }
      else sheet.style.transform = "";
    };
    handle.addEventListener("pointerup", end); handle.addEventListener("pointercancel", end);
  }
  function bindDetailTabs(root) {
    if (!root) return;
    const tabs = Array.from(root.querySelectorAll(".d-tab")), panels = Array.from(root.querySelectorAll(".d-panel"));
    tabs.forEach((tab) => tab.addEventListener("click", () => {
      const k = tab.dataset.dtab;
      tabs.forEach((t) => { const on = t === tab; t.classList.toggle("active", on); t.setAttribute("aria-selected", String(on)); });
      panels.forEach((p) => { p.hidden = p.dataset.dpanel !== k; });
    }));
  }
  global.RadarSheetFX = { bindDragDismiss, bindDetailTabs };
})(typeof window !== "undefined" ? window : globalThis);
