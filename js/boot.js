(function () {
  "use strict";
  try {
    var t = localStorage.getItem("open_radar_theme_v1");
    var c = { obsidian: "#070b14", emerald: "#030b08", violet: "#080512", amber: "#0b0804", light: "#f6f9ff" };
    if (t && c[t]) {
      document.documentElement.setAttribute("data-theme", t);
      var m = document.getElementById("meta-theme-color");
      if (m) m.setAttribute("content", c[t]);
    }
    var sp = new URLSearchParams(location.search);
    var l = sp.get("lang") || localStorage.getItem("open_radar_ui_lang_v1");
    if (l === "en") {
      document.documentElement.lang = "en";
      document.documentElement.dir = "ltr";
    }
  } catch (e) {}
})();
