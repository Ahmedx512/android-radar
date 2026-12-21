(function (global) {
  "use strict";
  const LANG_KEY = "open_radar_ui_lang_v1";
  const DICT = {
    ar: {
      brand: "رادار",
      navExplore: "استكشاف",
      navCats: "التصنيفات",
      navSaved: "المفضلة",
      navCompare: "المقارنة",
      heroEyebrow: "تحديث تلقائي كل 3 ساعات",
      heroTitlePre: "اكتشف تطبيقات",
      heroTitleAccent: "مفتوحة المصدر",
      heroSub: "استكشف، قارن، وحمّل أفضل تطبيقات أندرويد وويندوز — مع فحص الصلاحيات والمتتبّعات والتوقيع والتوافق مع جهازك.",
      searchPlaceholder: "ابحث عن تطبيق، مطوّر، أرابيزي (mos7af)، أو بديل واتساب...",
      liveSearch: "بحث حي",
      filter: "تصفية",
      statTotal: "إجمالي",
      statApps: "Android APK",
      statWin: "Windows",
      statEngines: "محرك وتقنية",
      statCats: "تصنيف",
      tabAll: "الكل",
      tabAndroid: "Android",
      tabWindows: "Windows",
      tabTrend: "تريند",
      tabEngines: "محركات",
      tabFav: "المفضلة",
      viewGrid: "شبكة",
      viewList: "قائمة",
      suggest: "اقترح إضافة",
      allCats: "كل التصنيفات",
      allCatsBtn: "كل الأقسام",
      freshTitle: "نزل النهاردة",
      freshFilter: "تصفية الكل",
      bentoTitle: "تريند الأسبوع",
      covTitle: "تغطية التصنيفات وجودة البيانات",
      altTitle: "أفضل بدائل التطبيقات الشهيرة",
      howTitle: "كيف يعمل الرادار؟",
      how1T: "1. جمع ذكي متعدد المصادر",
      how1D: "يفحص المحرك GitHub وCodeberg وGitLab وF-Droid وIzzyOnDroid كل 3 ساعات بجانب أبرز برامج ويندوز الحرة.",
      how2T: "2. تحليل أمني وتقني للـ APK",
      how2D: "يقرأ AndroidManifest.xml وشهادة التوقيع عن بُعد عبر HTTP Range بدون تنزيل الحزمة كاملة.",
      how3T: "3. تقييم 3.0 وتوافق جهازك",
      how3D: "يقارن معمارية معالجك وإصدار أندرويد محليًا في متصفحك بدون إرسال أي بيانات لأي خادم.",
      updateReady: "تتوفر نسخة أحدث من الرادار",
      reloadBtn: "تحديث الآن",
      compareNow: "قارن الآن",
      clear: "مسح",
      loadMore: "عرض المزيد",
      toggleLang: "EN"
    },
    en: {
      brand: "Radar",
      navExplore: "Explore",
      navCats: "Categories",
      navSaved: "Saved",
      navCompare: "Compare",
      heroEyebrow: "Auto-updated every 3 hours",
      heroTitlePre: "Discover",
      heroTitleAccent: "open-source apps",
      heroSub: "Explore, compare, and download Android & Windows apps — with remote APK inspection, tracker checks, signing identity, and device fit.",
      searchPlaceholder: "Search apps, developers, Arabizi, or alternatives...",
      liveSearch: "Live",
      filter: "Filter",
      statTotal: "Total",
      statApps: "Android APK",
      statWin: "Windows",
      statEngines: "Engines",
      statCats: "Categories",
      tabAll: "All",
      tabAndroid: "Android",
      tabWindows: "Windows",
      tabTrend: "Trending",
      tabEngines: "Engines",
      tabFav: "Saved",
      viewGrid: "Grid",
      viewList: "List",
      suggest: "Suggest",
      allCats: "All Categories",
      allCatsBtn: "Browse",
      freshTitle: "Released Today",
      freshFilter: "Filter all",
      bentoTitle: "Trending This Week",
      covTitle: "Category Coverage & Completeness",
      altTitle: "Best Open-Source Alternatives",
      howTitle: "How Radar Works",
      how1T: "1. Multi-Forge Discovery",
      how1D: "Go workers scan GitHub, Codeberg, GitLab, F-Droid & IzzyOnDroid every 3 hours alongside top open-source Windows apps.",
      how2T: "2. Remote APK Inspection",
      how2D: "Reads AndroidManifest.xml and signing certs via HTTP Range without downloading full APKs.",
      how3T: "3. Score 3.0 & Device Fit",
      how3D: "Matches ABI and Android SDK against your local profile inside your browser with zero tracking.",
      updateReady: "A newer version of Radar is ready",
      reloadBtn: "Reload now",
      compareNow: "Compare now",
      clear: "Clear",
      loadMore: "Show more",
      toggleLang: "عربي"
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
    if (pill) pill.textContent = t("toggleLang");
    try {
      const u = new URL(location.href);
      if (current === "en") u.searchParams.set("lang", "en"); else u.searchParams.delete("lang");
      history.replaceState(null, "", u.pathname + u.search + u.hash);
    } catch {}
    return current;
  }
  global.RadarI18N = { getLang: () => current, t, apply, toggle: () => apply(current === "en" ? "ar" : "en") };
})(typeof window !== "undefined" ? window : globalThis);
