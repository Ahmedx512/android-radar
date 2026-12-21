(function (global) {
  "use strict";
  const LANG_KEY = "open_radar_ui_lang_v1";
  const DICT = {
    ar: {
      brand: "رادار المصادر المفتوحة", heroEyebrow: "مؤشر مفتوح المصدر يتحدّث كل 3 ساعات",
      heroTitlePre: "اكتشف تطبيقات أندرويد", heroTitleAccent: "المفتوحة والمفحوصة",
      heroSub: "محرك ذكي يفهرس تطبيقات APK من GitHub وCodeberg وGitLab، ويفحص الصلاحيات وشهادات التوقيع والمتتبّعات والتوافق مع جهازك — بدون سيرفر أو تتبّع.",
      searchPlaceholder: "ابحث بالعربي أو الأرابيزي أو الإنجليزي: قرآن، mos7af، بديل واتساب...",
      liveSearch: "بحث حي", filter: "فلتر", statTotal: "إجمالي المشاريع", statApps: "تطبيق APK",
      statEngines: "محرك وتقنية", statCats: "تصنيف متخصص", tabAll: "الكل", tabTrend: "تريند الأسبوع",
      tabApps: "تطبيقات APK", tabEngines: "محركات", tabFav: "المفضلة", viewGrid: "شبكة", viewList: "قائمة",
      suggest: "اقترح إضافة", allCats: "كل التصنيفات", allCatsBtn: "كل الأقسام", freshTitle: "نزل النهاردة",
      freshFilter: "تصفية الكل", bentoTitle: "تريند الأسبوع", altTitle: "أفضل بدائل التطبيقات الشهيرة",
      howTitle: "كيف يعمل الرادار؟", how1T: "1. جمع ذكي متعدد المصادر", how1D: "يفحص المحرك GitHub وCodeberg وGitLab وF-Droid وIzzyOnDroid كل 3 ساعات.",
      how2T: "2. تحليل أمني وتقني للـ APK", how2D: "يقرأ AndroidManifest.xml وشهادة التوقيع عن بُعد عبر HTTP Range بدون تحميل كامل.",
      how3T: "3. تقييم 3.0 وتوافق جهازك", how3D: "يقارن معمارية معالجك وإصدار أندرويد محليًا في متصفحك بدون إرسال أي بيانات.",
      cmdHint: "بحث سريع", updateReady: "تتوفر نسخة أحدث من الرادار", reloadBtn: "تحديث الآن",
      compareNow: "قارن الآن", clear: "مسح", loadMore: "عرض المزيد", toggleLang: "EN"
    },
    en: {
      brand: "Open Android Radar", heroEyebrow: "Open-source index refreshed every 3 hours",
      heroTitlePre: "Verified open-source", heroTitleAccent: "Android discovery",
      heroSub: "Indexes APK apps across GitHub, Codeberg, GitLab, F-Droid & IzzyOnDroid with remote manifest inspection, signing checks, tracker signals, and local device compatibility.",
      searchPlaceholder: "Search in English, Arabic or Arabizi: offline quran, whatsapp alternative...",
      liveSearch: "Live Search", filter: "Filters", statTotal: "Total Projects", statApps: "APK Apps",
      statEngines: "Engines & Tools", statCats: "Categories", tabAll: "All", tabTrend: "Trending",
      tabApps: "APK Apps", tabEngines: "Engines", tabFav: "Watchlist", viewGrid: "Grid", viewList: "List",
      suggest: "Suggest App", allCats: "All Categories", allCatsBtn: "Browse", freshTitle: "Released Today",
      freshFilter: "Filter all", bentoTitle: "Trending This Week", altTitle: "Best Open-Source Alternatives",
      howTitle: "How Open Android Radar Works", how1T: "1. Multi-Forge Discovery", how1D: "Go workers scan GitHub, Codeberg, GitLab, F-Droid and IzzyOnDroid every 3 hours.",
      how2T: "2. Remote APK Inspection", how2D: "Reads AndroidManifest.xml and signing certs via HTTP Range without full downloads.",
      how3T: "3. Score 3.0 & Device Fit", how3D: "Matches SDK and ABI against your local profile inside your browser with zero tracking.",
      cmdHint: "Search", updateReady: "A newer version of Radar is ready", reloadBtn: "Reload now",
      compareNow: "Compare now", clear: "Clear", loadMore: "Load more", toggleLang: "ع"
    }
  };
  let current = (() => {
    try {
      const q = new URLSearchParams(location.search).get("lang");
      if (q === "en" || q === "ar") { localStorage.setItem(LANG_KEY, q); return q; }
      const s = localStorage.getItem(LANG_KEY);
      if (s === "en" || s === "ar") return s;
    } catch {}
    return "ar";
  })();
  const t = (k) => (DICT[current] && DICT[current][k]) || DICT.ar[k] || k;
  function apply(lang) {
    current = lang === "en" ? "en" : "ar";
    try { localStorage.setItem(LANG_KEY, current); } catch {}
    document.documentElement.lang = current;
    document.documentElement.dir = current === "en" ? "ltr" : "rtl";
    document.querySelectorAll("[data-i18n]").forEach((el) => { el.textContent = t(el.dataset.i18n); });
    document.querySelectorAll("[data-i18n-placeholder]").forEach((el) => { el.placeholder = t(el.dataset.i18nPlaceholder); });
    const pill = document.getElementById("lang-toggle");
    if (pill) { pill.textContent = t("toggleLang"); }
    try {
      const u = new URL(location.href);
      if (current === "en") u.searchParams.set("lang", "en"); else u.searchParams.delete("lang");
      history.replaceState(null, "", u.pathname + u.search + u.hash);
    } catch {}
    return current;
  }
  global.RadarI18N = { getLang: () => current, t, apply, toggle: () => apply(current === "en" ? "ar" : "en") };
})(typeof window !== "undefined" ? window : globalThis);
