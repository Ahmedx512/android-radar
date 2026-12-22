/* ==========================================================================
   Android Radar 2.0 — Main UI Orchestrator (app.js v6)
   Delegates Search Intelligence to js/search-engine.js (data/synonyms.json)
   and Personal Watchlist + Version Diffs to js/watchlist.js
   ========================================================================== */

const CMP_KEY = "open_radar_compare_v1";
const THEME_KEY = "open_radar_theme_v1";
const VIEW_KEY = "open_radar_view_v1";

const THEMES = ["obsidian", "light", "emerald", "violet", "amber"];
const THEME_LABELS = {
  obsidian: "أزرق أوبسيديان",
  emerald: "زمردي فخم",
  violet: "بنفسجي سيبراني",
  amber: "كهرماني تكتيكي",
  light: "نهاري نقي"
};
const THEME_COLORS = {
  obsidian: "#070b14",
  emerald: "#030b08",
  violet: "#080512",
  amber: "#0a0703",
  light: "#f6f9ff"
};

const LANG_COLORS = {
  Kotlin: "#A97BFF", Java: "#B07219", Python: "#3572A5", Dart: "#00B4AB",
  Rust: "#DEA584", "C++": "#F34B7D", C: "#94a3b8", JavaScript: "#F1E05A",
  TypeScript: "#3178C6", Go: "#00ADD8", Shell: "#89E051", HTML: "#E34C26",
  CSS: "#8b5cf6", Smali: "#10B981", "Jupyter Notebook": "#DA5B0B", Swift: "#F05138"
};

const ANTI_FEATURE_AR = {
  Tracking: "تتبّع للمستخدم",
  Ads: "إعلانات",
  NonFreeNet: "خدمات شبكة غير حرة",
  NonFreeDep: "اعتماديات غير حرة",
  NonFreeAdd: "إضافات غير حرة",
  NonFreeAssets: "وسائط غير حرة",
  UpstreamNonFree: "مصدر غير حر بالكامل",
  NSFW: "محتوى للكبار",
  KnownVuln: "ثغرة أمنية معروفة",
  NoSourceSince: "المصدر متوقف التحديث",
  TetheredNet: "مرتبط بخدمة محددة",
  DisabledAlgorithm: "خوارزمية معطّلة"
};

const FRESHNESS_LABELS = {
  fresh: { text: "بيانات حديثة", cls: "fresh-ok" },
  needs_check: { text: "تحتاج فحصًا قريبًا", cls: "fresh-warn" },
  stale: { text: "بيانات قديمة (كاش)", cls: "fresh-stale" },
  error: { text: "تعذّر آخر فحص", cls: "fresh-err" }
};

const SDK_TO_ANDROID = {
  21: "Android 5.0", 22: "Android 5.1", 23: "Android 6.0", 24: "Android 7.0",
  25: "Android 7.1", 26: "Android 8.0", 27: "Android 8.1", 28: "Android 9",
  29: "Android 10", 30: "Android 11", 31: "Android 12", 32: "Android 12L",
  33: "Android 13", 34: "Android 14", 35: "Android 15", 36: "Android 16"
};

const FOSS_VARIANTS = new Set(["FOSS", "F-Droid", "NoGMS", "Izzy"]);

const PERM_AR = {
  INTERNET: "الاتصال بالإنترنت",
  ACCESS_NETWORK_STATE: "معرفة حالة الشبكة",
  ACCESS_WIFI_STATE: "معرفة حالة الواي فاي",
  CAMERA: "الكاميرا",
  RECORD_AUDIO: "الميكروفون وتسجيل الصوت",
  ACCESS_FINE_LOCATION: "الموقع الجغرافي الدقيق",
  ACCESS_COARSE_LOCATION: "الموقع الجغرافي التقريبي",
  ACCESS_BACKGROUND_LOCATION: "الموقع في الخلفية",
  READ_CONTACTS: "قراءة جهات الاتصال",
  WRITE_CONTACTS: "تعديل جهات الاتصال",
  READ_SMS: "قراءة الرسائل SMS",
  SEND_SMS: "إرسال رسائل SMS",
  READ_CALL_LOG: "سجل المكالمات",
  READ_PHONE_STATE: "قراءة حالة الهاتف",
  MANAGE_EXTERNAL_STORAGE: "الوصول الكامل لجميع الملفات",
  READ_EXTERNAL_STORAGE: "قراءة التخزين",
  WRITE_EXTERNAL_STORAGE: "الكتابة على التخزين",
  REQUEST_INSTALL_PACKAGES: "تثبيت تطبيقات APK",
  QUERY_ALL_PACKAGES: "معرفة جميع التطبيقات المثبتة",
  SYSTEM_ALERT_WINDOW: "الظهور فوق التطبيقات",
  BIND_ACCESSIBILITY_SERVICE: "خدمات إمكانية الوصول",
  POST_NOTIFICATIONS: "إرسال إشعارات",
  WAKE_LOCK: "منع سكون الشاشة",
  FOREGROUND_SERVICE: "العمل في الخلفية",
  RECEIVE_BOOT_COMPLETED: "التشغيل التلقائي مع الجهاز",
  VIBRATE: "الاهتزاز",
  USE_BIOMETRIC: "البصمة والقياسات الحيوية",
  NFC: "تقنية NFC",
  BLUETOOTH_CONNECT: "الاتصال بالبلوتوث",
  READ_MEDIA_IMAGES: "قراءة الصور",
  READ_MEDIA_VIDEO: "قراءة الفيديوهات",
  READ_MEDIA_AUDIO: "قراءة الملفات الصوتية",
  READ_MEDIA_VISUAL_USER_SELECTED: "قراءة الوسائط المختارة فقط",
  FOREGROUND_SERVICE_MEDIA_PLAYBACK: "خدمة تشغيل الوسائط بالخلفية",
  FOREGROUND_SERVICE_DATA_SYNC: "خدمة مزامنة البيانات بالخلفية",
  FOREGROUND_SERVICE_LOCATION: "خدمة الموقع بالخلفية",
  FOREGROUND_SERVICE_MICROPHONE: "خدمة الميكروفون بالخلفية",
  FOREGROUND_SERVICE_CAMERA: "خدمة الكاميرا بالخلفية",
  FOREGROUND_SERVICE_SPECIAL_USE: "خدمة خلفية لاستخدام خاص",
  FOREGROUND_SERVICE_CONNECTED_DEVICE: "خدمة الأجهزة المتصلة بالخلفية",
  ACCESS_LOCAL_NETWORK: "الوصول للشبكة المحلية",
  NEARBY_WIFI_DEVICES: "اكتشاف أجهزة Wi-Fi القريبة",
  MODIFY_AUDIO_SETTINGS: "تعديل إعدادات الصوت",
  USE_FINGERPRINT: "استخدام مستشعر البصمة",
  REQUEST_DELETE_PACKAGES: "طلب إزالة التطبيقات",
  UPDATE_PACKAGES_WITHOUT_USER_ACTION: "تحديث التطبيقات تلقائيًا بدون تدخل",
  ENFORCE_UPDATE_OWNERSHIP: "تأكيد ملكية تحديث التطبيق"
};

const FORGE_LABELS = {
  codeberg: { label: "Codeberg", cls: "forge-cb" },
  gitlab: { label: "GitLab", cls: "forge-gl" }
};

const searchEngine = window.RadarSearch ? new window.RadarSearch.RadarSearchEngine() : null;
const watchlist = window.RadarWatchlist ? new window.RadarWatchlist() : null;
const myStack = window.RadarMyStack ? new window.RadarMyStack() : null;
const deviceProfile = window.RadarExtras ? new window.RadarExtras.RadarDeviceProfile() : null;

const state = {
  items: [], androidItems: [], windowsItems: [], curated: null, localIconSet: new Set(),
  categories: [], groups: [], catMap: new Map(), subcatMap: new Map(),
  engine: "", stats: null, generatedAt: "",
  activeCat: "all", activeSubcat: "all", catModalType: "all", activeType: "all",
  activeLang: "all", activeAbi: "all", activeMaint: "all", activeSource: "all", activeTopic: "",
  coverage: [], loadedShards: new Set(),
  new24Only: false, hotOnly: false, apkOnly: false, scoreOnly: false, compatOnly: false, noAntiFeaturesOnly: false, trackerFreeOnly: false, compact: false,
  appOfTheWeek: null, digestUrl: "", exodusActive: false, detailCache: new Map(),
  alternatives: [], waitingSW: null,
  liveMode: false, liveQuery: "", liveUsedQuery: "", liveItems: [],
  filtered: [], matchMeta: new Map(), searchSuggestions: [], searchAnalysis: null,
  freshItems: [], watchUpdates: [], compare: [], visibleLimit: 24,
  offline: !navigator.onLine, swReady: false, installPrompt: null,
  pendingRepo: "", pendingCompare: [],
  lightboxUrls: [], lightboxIdx: 0,
  lastFetchAt: 0, isFetching: false
};

const $ = (id) => document.getElementById(id);
const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const safeUrl = (u) => (typeof u === "string" && u.startsWith("https://") ? u : "#");
const fmtNum = (n) => {
  const v = Number(n || 0);
  return v >= 1000 ? `${(v / 1000).toFixed(v >= 10000 ? 0 : 1).replace(/\.0$/, "")}k` : String(v);
};

const fmtDate = (iso) => {
  if (!iso) return "غير متاح";
  const d = new Date(iso);
  if (isNaN(d)) return "غير متاح";
  const hrs = Math.floor((Date.now() - d.getTime()) / 3600000);
  if (hrs >= 0 && hrs < 1) return "الآن";
  if (hrs >= 1 && hrs < 24) return `منذ ${hrs} س`;
  const days = Math.floor(hrs / 24);
  if (days <= 0) return "اليوم";
  if (days === 1) return "أمس";
  if (days < 30) return `منذ ${days} يوم`;
  return d.toLocaleDateString("ar-EG", { year: "numeric", month: "short", day: "numeric" });
};

function sdkLabel(sdk) {
  const n = Number(sdk || 0);
  if (!n) return "غير متاح";
  return SDK_TO_ANDROID[n] ? `${SDK_TO_ANDROID[n]} (API ${n})` : `API ${n}`;
}

function injectRadar2Styles() {
  return; // Handled by Obsidian Radar style.css v9
  const st = document.createElement("style");
  st.id = "radar-v2-styles";
  st.textContent = `
    .avatar-box.has-app-icon{background:rgba(255,255,255,0.06);padding:3px}
    .avatar-box.has-app-icon img,.fresh-item-ico.has-app-icon img{object-fit:contain;border-radius:8px}
    .fresh-item-ico.has-app-icon{background:rgba(255,255,255,0.07);padding:2px}
    .badge.store-badge{color:#38bdf8;border-color:rgba(56,189,248,0.44);background:rgba(14,165,233,0.14)}
    .badge.store-fdroid{color:#4ade80;border-color:rgba(74,222,128,0.46);background:rgba(34,197,94,0.14)}
    .badge.anti-warn{color:#fbbf24;border-color:rgba(245,158,11,0.48);background:rgba(245,158,11,0.14)}
    .badge.update-diff{color:#34d399;border-color:rgba(52,211,153,0.52);background:rgba(16,185,129,0.16)}
    .badge.fresh-stale,.badge.fresh-err{color:#fca5a5;border-color:rgba(248,113,113,0.45);background:rgba(239,68,68,0.14)}
    .badge.fresh-warn{color:#fcd34d;border-color:rgba(251,191,36,0.42);background:rgba(245,158,11,0.12)}
    .badge.health-ok{color:#6ee7b7;border-color:rgba(16,185,129,0.35);background:rgba(16,185,129,0.1)}
    .match-reasons{display:flex;flex-wrap:wrap;gap:4px;margin:5px 0 2px}
    .reason-pill{font-size:0.66rem;font-weight:700;padding:2px 7px;border-radius:7px;background:rgba(56,189,248,0.11);border:1px solid rgba(56,189,248,0.28);color:#bae6fd}
    mark.search-hl{background:rgba(56,189,248,0.28);color:#fff;padding:0 2px;border-radius:4px}
    .search-wrap{position:relative}
    .ac-menu{position:absolute;top:calc(100% + 6px);left:0;right:0;z-index:85;background:#0a1224;border:1px solid var(--border-strong);border-radius:12px;overflow:hidden;box-shadow:0 14px 32px rgba(0,0,0,0.55)}
    .ac-item{width:100%;display:flex;align-items:center;justify-content:space-between;gap:10px;padding:9px 12px;border:0;border-bottom:1px solid rgba(255,255,255,0.06);background:transparent;color:var(--text);font-family:var(--sans);font-size:0.82rem;cursor:pointer;text-align:right}
    .ac-item:last-child{border-bottom:0}
    .ac-item:hover,.ac-item:focus{background:rgba(56,189,248,0.14);outline:none}
    .ac-sub{font-size:0.7rem;color:var(--muted);max-width:52%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
    .pkg-chip{display:inline-flex;align-items:center;gap:5px;margin-top:4px;padding:2px 8px;border-radius:7px;border:1px solid var(--border);background:rgba(56,189,248,0.08);color:var(--accent);font-family:var(--mono);font-size:0.67rem;cursor:pointer;max-width:100%;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
    .clean-box{margin-top:10px;padding:8px 11px;border-radius:11px;background:rgba(34,197,94,0.11);border:1px solid rgba(34,197,94,0.34);color:#86efac;font-size:0.76rem;font-weight:700;display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap}
    .anti-box{margin-top:10px;padding:10px 12px;border-radius:12px;background:rgba(245,158,11,0.1);border:1px solid rgba(245,158,11,0.38);border-right:3px solid #f59e0b}
    .anti-box-head{font-size:0.77rem;font-weight:800;color:#fbbf24;margin-bottom:6px}
    .anti-list{display:flex;flex-wrap:wrap;gap:5px}
    .anti-tag{font-size:0.7rem;font-weight:700;padding:3px 8px;border-radius:8px;background:rgba(15,23,42,0.75);border:1px solid rgba(245,158,11,0.34);color:#fde68a}
    .shot-rail{display:flex;gap:9px;overflow-x:auto;padding:4px 0 6px;scrollbar-width:none;overscroll-behavior-x:contain;-webkit-overflow-scrolling:touch}
    .shot-rail::-webkit-scrollbar{display:none}
    .shot-btn{flex:0 0 auto;padding:0;border:1px solid var(--border);border-radius:12px;overflow:hidden;background:#070d1d;cursor:pointer;height:208px;display:block}
    .shot-btn img{height:100%;width:auto;max-width:260px;object-fit:cover;display:block}
    .bd-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px;margin-top:8px}
    .bd-item{background:rgba(255,255,255,0.03);border:1px solid var(--border);border-radius:10px;padding:7px 9px}
    .bd-head{display:flex;justify-content:space-between;font-size:0.72rem;margin-bottom:4px;color:var(--text-soft)}
    .bd-bar{height:5px;border-radius:999px;background:rgba(255,255,255,0.08);overflow:hidden}
    .bd-fill{height:100%;border-radius:999px;background:var(--accent)}
    .intel-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:7px;margin-top:8px;font-size:0.75rem}
    .intel-cell{background:rgba(255,255,255,0.025);border:1px solid var(--border);border-radius:9px;padding:7px 9px}
    .intel-k{color:var(--muted);font-size:0.67rem;margin-bottom:2px}
    .intel-v{color:var(--text);font-weight:700;word-break:break-word}
    .obt-box{margin-top:10px;padding:10px 12px;border-radius:12px;background:rgba(56,189,248,0.08);border:1px solid rgba(56,189,248,0.28);font-size:0.77rem;line-height:1.65;color:var(--text-soft)}
    .radar-lightbox{position:fixed;inset:0;z-index:110;background:rgba(2,5,14,0.95);display:none;flex-direction:column;align-items:center;justify-content:center;padding:16px}
    .radar-lightbox.open{display:flex}
    .lb-top{position:absolute;top:calc(12px + env(safe-area-inset-top));left:14px;right:14px;display:flex;justify-content:space-between;align-items:center;gap:10px;z-index:2}
    .lb-counter{font-family:var(--mono);font-size:0.8rem;font-weight:700;color:#e2e8f0;background:rgba(15,23,42,0.88);border:1px solid var(--border);padding:5px 11px;border-radius:999px}
    .lb-img{max-width:94vw;max-height:78vh;border-radius:14px;border:1px solid var(--border-strong);object-fit:contain;background:#050914}
    .lb-nav{display:flex;gap:10px;margin-top:14px}
    .lb-btn{height:38px;padding:0 16px;border-radius:10px;border:1px solid var(--border-strong);background:#0d1629;color:#f8fafc;font-family:var(--sans);font-size:0.82rem;font-weight:700;cursor:pointer}
    .fab-stack{position:fixed;bottom:calc(18px + env(safe-area-inset-bottom));left:14px;z-index:45;display:flex;flex-direction:column;gap:8px}
    body.has-compare-dock .fab-stack{bottom:calc(88px + env(safe-area-inset-bottom))}
    .fab-btn{width:42px;height:42px;border-radius:50%;border:1px solid var(--border-strong);background:rgba(9,16,32,0.92);color:#f8fafc;font-size:1rem;font-weight:800;display:grid;place-items:center;cursor:pointer;box-shadow:0 8px 22px rgba(0,0,0,0.45)}
    .cat-group-hdr{grid-column:1/-1;font-size:0.78rem;font-weight:800;color:var(--accent);padding:8px 2px 2px;border-bottom:1px solid var(--border)}
    .badge.offline-ok{color:#34d399;border-color:rgba(52,211,153,0.45);background:rgba(16,185,129,0.14)}
    .badge.cert-alert{color:#fca5a5;border-color:rgba(248,113,113,0.55);background:rgba(239,68,68,0.18)}
    .badge.forge-cb{color:#60a5fa;border-color:rgba(96,165,250,0.45);background:rgba(59,130,246,0.14)}
    .badge.forge-gl{color:#fb923c;border-color:rgba(251,146,60,0.45);background:rgba(249,115,22,0.14)}
    .badge.compat-ok{color:#86efac;border-color:rgba(74,222,128,0.38);background:rgba(34,197,94,0.1)}
    .badge.compat-no{color:#fca5a5;border-color:rgba(248,113,113,0.45);background:rgba(239,68,68,0.14)}
    .perm-list{display:flex;flex-wrap:wrap;gap:5px;margin-top:6px}
    .perm-chip{font-size:0.68rem;font-weight:700;padding:3px 8px;border-radius:8px;background:rgba(255,255,255,0.04);border:1px solid var(--border);color:var(--text-soft)}
    .perm-chip.sens{background:rgba(245,158,11,0.12);border-color:rgba(245,158,11,0.42);color:#fde68a}
    .sim-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px;margin-top:8px}
    .sim-card{display:flex;align-items:center;gap:9px;padding:8px 10px;border-radius:12px;border:1px solid var(--border);background:rgba(255,255,255,0.025);cursor:pointer;text-align:right;color:var(--text);font-family:var(--sans);transition:border-color .15s}
    .sim-card:hover{border-color:var(--accent)}
    .sim-meta{min-width:0;flex:1}
    .sim-name{font-size:0.8rem;font-weight:800;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
    .sim-sub{font-size:0.68rem;color:var(--muted);margin-top:2px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
    .pack-list{display:flex;flex-direction:column;gap:10px;margin-top:8px}
    .pack-card{padding:11px 12px;border-radius:13px;border:1px solid var(--border);background:rgba(255,255,255,0.03)}
    .pack-head{display:flex;justify-content:space-between;align-items:center;gap:8px;margin-bottom:5px}
    .pack-title{font-size:0.86rem;font-weight:800;color:var(--text)}
    .pack-desc{font-size:0.75rem;color:var(--text-soft);line-height:1.55;margin-bottom:8px}
    .pack-apps{font-size:0.7rem;color:var(--muted);margin-bottom:8px;line-height:1.5}
    .dev-form{display:flex;flex-direction:column;gap:11px;margin-top:8px}
    .dev-field label{display:block;font-size:0.77rem;font-weight:700;color:var(--text-soft);margin-bottom:5px}
    .dev-field select{width:100%;height:38px;border-radius:10px;border:1px solid var(--border-strong);background:#0a1224;color:var(--text);padding:0 10px;font-family:var(--sans);font-size:0.82rem}
    .dev-check{display:flex;align-items:center;gap:9px;font-size:0.8rem;color:var(--text);cursor:pointer;padding:8px 10px;border-radius:10px;border:1px solid var(--border);background:rgba(255,255,255,0.025)}
    .icon-btn.dev-active{border-color:var(--accent);color:var(--accent);background:rgba(56,189,248,0.12)}
    .banner-actions{display:flex;flex-wrap:wrap;gap:6px;align-items:center}
    .packs-sec-title{font-size:0.8rem;font-weight:800;color:var(--accent);margin:14px 0 6px;padding-top:10px;border-top:1px solid var(--border)}
    .cat-pack-row{display:flex;justify-content:space-between;align-items:center;gap:8px;flex-wrap:wrap;padding:8px 10px;border-radius:10px;border:1px solid var(--border);background:rgba(255,255,255,0.025);margin-bottom:6px;font-size:0.78rem}
    .cat-pack-btns{display:flex;gap:6px;flex-wrap:wrap}
  `;
  document.head.appendChild(st);
}


function unpackMinRecord(raw) {
  if (!raw || typeof raw !== "object") return raw;
  const fl = Number(raw.flags || 0);
  if (fl === 0 && typeof raw.has_apk === "boolean") return raw; // already full record
  return {
    ...raw,
    display_name: raw.display_name || raw.name,
    has_apk: Boolean(fl & 1) || Boolean(raw.has_apk),
    pinned: Boolean(fl & 2) || Boolean(raw.pinned),
    is_new_24h: Boolean(fl & 4) || Boolean(raw.is_new_24h),
    no_internet_verified: Boolean(fl & 8) || Boolean(raw.no_internet_verified),
    signature_changed_alert: Boolean(fl & 16) || Boolean(raw.signature_changed_alert),
    exodus_status: (fl & 32) ? "checked_clean" : (raw.exodus_status || "unchecked"),
    added_perms: (fl & 64) ? (raw.added_perms || ["new"]) : (raw.added_perms || []),
    prerelease: Boolean(fl & 128) || Boolean(raw.prerelease),
    has_release: Boolean(raw.tag || raw.release_date || (fl & 1)),
    activity_status: raw.activity_status || (raw.maintenance_status === "active" ? "active" : "steady"),
    assets: Array.isArray(raw.assets) ? raw.assets : []
  };
}

function groupAndClassifyPermissions(perms) {
  const standard = [], fgTypes = [], other = [];
  for (const p of Array.isArray(perms) ? perms : []) {
    if (!p) continue;
    if (p.includes("DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION") || (p.includes(".") && !p.startsWith("android.permission."))) {
      other.push(p);
    } else if (p.startsWith("FOREGROUND_SERVICE_")) {
      fgTypes.push(p);
    } else {
      standard.push(p);
    }
  }
  return { standard, fgTypes, other };
}

function updateStackCounter() {
  const el = $("stack-count");
  if (el && myStack) el.textContent = String(myStack.count());
}

function platformSvg(isWin = false) {
  return isWin
    ? `<svg width="14" height="14" viewBox="0 0 20 20" fill="#32a5ff" aria-hidden="true"><path d="M1 1h8.4v8.4H1zm9.6 0H19v8.4h-8.4zM1 10.6h8.4V19H1zm9.6 0H19V19h-8.4z"/></svg>`
    : `<svg width="16" height="15" viewBox="0 0 24 24" fill="#3ddc84" aria-hidden="true"><path d="M17.6 9.5l1.84-3.18a.63.63 0 00-1.09-.63l-1.86 3.22a11.6 11.6 0 00-8.98 0L5.65 5.69a.63.63 0 00-1.09.63L6.4 9.5A10.85 10.85 0 001 18h22a10.85 10.85 0 00-5.4-8.5M7 15a1 1 0 110-2 1 1 0 010 2m10 0a1 1 0 110-2 1 1 0 010 2"/></svg>`;
}

function resolveLocalIcon(item) {
  if (!item) return "";
  if (item.local_icon && state.localIconSet.has(item.local_icon)) return `./icons/${item.local_icon}.png`;
  const cands = [item.id === "bitwarden/android" ? "bitwarden" : "", item.name, item._origName].filter(Boolean);
  for (const c of cands) {
    if (state.localIconSet.has(c)) return `./icons/${c}.png`;
  }
  return "";
}

function getIconSources(item, size = 84) {
  const localSrc = resolveLocalIcon(item);
  const owner = item?.owner || (item?.full_name || "G").split("/")[0];
  const forge = item?.source_forge || "github";
  const gh = forge === "github" ? `https://github.com/${encodeURIComponent(owner)}.png?size=${size}` : "";
  const remoteReal = typeof item?.icon_url === "string" && item.icon_url.startsWith("https://") ? item.icon_url : "";
  if (localSrc) {
    return {
      src: localSrc,
      fallback: remoteReal || gh || "",
      isReal: true,
      init: (item?.name || owner || "R").charAt(0).toUpperCase()
    };
  }
  return {
    src: remoteReal || gh || "./icon.svg",
    fallback: remoteReal && gh ? gh : "",
    isReal: Boolean(remoteReal),
    init: (item?.name || owner || "R").charAt(0).toUpperCase()
  };
}

function forgeBadgeHtml(item) {
  const f = item?.source_forge;
  if (!f || f === "github" || !FORGE_LABELS[f]) return "";
  return `<span class="badge ${FORGE_LABELS[f].cls} ltr">${FORGE_LABELS[f].label}</span>`;
}

function bindImageFallbacks(root) {
  if (!root) return;
  root.querySelectorAll("img[data-init]").forEach((img) => {
    img.addEventListener("error", () => {
      const fb = img.dataset.fallback || "";
      if (fb) {
        img.dataset.fallback = "";
        img.src = fb;
        return;
      }
      const div = document.createElement("div");
      div.className = img.classList.contains("art") ? "art fallback" : "avatar-box";
      div.textContent = img.dataset.init || "R";
      img.replaceWith(div);
    }, { once: false });
  });
}

function storeBadgeHtml(item) {
  if (!item?.store_source) return "";
  const isFD = item.store_source.includes("F-Droid");
  return `<span class="badge ${isFD ? "store-fdroid" : "store-badge"} ltr">✓ ${esc(item.store_source)}</span>`;
}

function antiFeatureBadgeHtml(item) {
  const af = Array.isArray(item?.anti_features) ? item.anti_features : [];
  if (!af.length) return "";
  const labels = af.map((k) => ANTI_FEATURE_AR[k] || k).join(" • ");
  return `<span class="badge anti-warn" title="${esc(labels)}">⚠️ خصوصية (${af.length})</span>`;
}

/* Lightbox for Screenshots */
function ensureLightbox() {
  let lb = $("radar-lightbox");
  if (lb) return lb;
  lb = document.createElement("div");
  lb.id = "radar-lightbox";
  lb.className = "radar-lightbox";
  lb.setAttribute("role", "dialog");
  lb.setAttribute("aria-modal", "true");
  lb.innerHTML = `
    <div class="lb-top">
      <span class="lb-counter ltr" id="lb-counter">1 / 1</span>
      <button type="button" class="icon-btn" id="lb-close" aria-label="إغلاق">×</button>
    </div>
    <img class="lb-img" id="lb-img" alt="لقطة شاشة للتطبيق" referrerpolicy="no-referrer" />
    <div class="lb-nav" id="lb-nav">
      <button type="button" class="lb-btn" id="lb-prev">السابق</button>
      <button type="button" class="lb-btn" id="lb-next">التالي</button>
    </div>`;
  document.body.appendChild(lb);
  lb.addEventListener("click", (e) => { if (e.target === lb) closeLightbox(); });
  $("lb-close").addEventListener("click", closeLightbox);
  $("lb-prev").addEventListener("click", () => stepLightbox(-1));
  $("lb-next").addEventListener("click", () => stepLightbox(1));
  return lb;
}
function renderLightbox() {
  const urls = state.lightboxUrls;
  if (!urls.length) return;
  $("lb-img").src = safeUrl(urls[state.lightboxIdx]);
  $("lb-counter").textContent = `${state.lightboxIdx + 1} / ${urls.length}`;
  $("lb-nav").hidden = urls.length <= 1;
}
function openLightbox(urls, idx = 0) {
  if (!Array.isArray(urls) || !urls.length) return;
  const lb = ensureLightbox();
  state.lightboxUrls = urls;
  state.lightboxIdx = Math.max(0, Math.min(idx, urls.length - 1));
  renderLightbox();
  lb.classList.add("open");
}
function stepLightbox(delta) {
  const n = state.lightboxUrls.length;
  if (n <= 1) return;
  state.lightboxIdx = (state.lightboxIdx + delta + n) % n;
  renderLightbox();
}
function closeLightbox() { $("radar-lightbox")?.classList.remove("open"); }

function isItemNew24h(item) {
  if (!item) return false;
  if (item.is_new_24h === true) return true;
  if (!item.has_release || !item.release_date) return false;
  const ts = new Date(item.release_date).getTime();
  if (isNaN(ts)) return false;
  const diff = Date.now() - ts;
  return diff >= 0 && diff <= 86400000;
}

function ico(name, size = 15) {
  return window.RadarIcons ? window.RadarIcons.svg(name, size) : "";
}
function catIcon(cat) {
  if (!cat || cat.id === "all") return ico("compass", 18);
  const s = `${cat.id || ""} ${cat.label || ""}`.toLowerCase();
  if (/reverse|decomp|smali|هندسة|تفكيك/.test(s)) return ico("code", 18);
  if (/quran|tajweed|islam|قرآن|تجويد|ديني/.test(s)) return ico("book", 18);
  if (/manga|manhwa|novel|مانجا|روايات/.test(s)) return ico("layers", 18);
  if (/file|storage|ملفات/.test(s)) return ico("folder", 18);
  if (/ai|llm|ml|ذكاء/.test(s)) return ico("cpu", 18);
  if (/privac|secur|vpn|خصوصية|أمان/.test(s)) return ico("shield", 18);
  if (/media|video|music|فيديو|صوت/.test(s)) return ico("play", 18);
  if (/prod|note|إنتاجية|ملاحظات/.test(s)) return ico("bolt", 18);
  if (/store|dev|متجر|مطور/.test(s)) return ico("package", 18);
  return cat.type === "engine" ? ico("cpu", 18) : ico("phone", 18);
}

const scoreTier = (s) => (s >= 80 ? "s-top" : s >= 65 ? "s-good" : s >= 45 ? "s-mid" : "s-low");
function scoreBadge(item) {
  const s = Number(item?.radar_score || 0);
  if (s <= 0) return "";
  const lbl = item.score_label ? ` • ${esc(item.score_label)}` : "";
  return `<span class="badge ${scoreTier(s)} ltr"><span class="dot"></span>${s}/100${lbl}</span>`;
}
function scoreBar(item) {
  const s = Math.min(100, Math.max(0, Number(item?.radar_score || 0)));
  if (s <= 0) return "";
  const r = 14, circ = 2 * Math.PI * r;
  const targetOff = (circ * (1 - s / 100)).toFixed(2);
  const conf = Number(item?.data_confidence || 0);
  const tier = scoreTier(s);
  return `<div class="score-row">
    <svg class="score-ring ${tier}" viewBox="0 0 36 36" aria-label="Radar Score ${s}/100">
      <circle class="track" cx="18" cy="18" r="${r}"/>
      <circle class="val" cx="18" cy="18" r="${r}" stroke-dasharray="${circ.toFixed(2)}" style="stroke-dashoffset:${circ.toFixed(2)}" data-target-offset="${targetOff}"/>
      <text x="18" y="21.5" text-anchor="middle">${s}</text>
    </svg>
    <div style="flex:1;min-inline-size:0">
      <div class="score-track"><div class="score-fill ${tier}" style="width:${s}%"></div></div>
      <div style="display:flex;justify-content:space-between;font-size:0.67rem;color:var(--muted);margin-block-start:3px">
        <span>${esc(item.health_label || item.score_label || "")}</span>
        ${conf > 0 ? `<span class="ltr">Conf ${conf}%</span>` : ""}
      </div>
    </div>
  </div>`;
}

function trendBadge(item) {
  if (item?.trend_status === "insufficient_history" || (item?.stars_7d == null && item?.stars_24h == null)) return "";
  const d7 = Number(item?.stars_7d || 0);
  const d24 = Number(item?.stars_24h || 0);
  const d24Days = Number(item?.stars_24h_days || 0);
  if (d7 <= 0 && (d24 <= 0 || d24Days !== 1)) return "";
  const gain = d7 > 0 ? d7 : d24;
  const days = Number(item?.stars_delta_days || 0);
  const period = d7 > 0 ? (days > 0 ? `${days}ي` : "7ي") : "24س";
  const cls = item.trend_label === "تريند ساخن" || gain >= 50 ? "trend-hot" : "trend-up";
  return `<span class="badge ${cls} ltr">🔥 +${fmtNum(gain)} ★ / ${period}</span>`;
}

function abiChipsHtml(item, maxTotal = 4) {
  const abis = Array.isArray(item?.apk_abis) ? item.apk_abis : [];
  const vars = Array.isArray(item?.apk_variants) ? item.apk_variants : [];
  if (!abis.length && !vars.length) return "";
  const chips = [
    ...abis.slice(0, 3).map((x) => `<span class="abi-chip abi ltr">${esc(x)}</span>`),
    ...vars.slice(0, 2).map((x) => `<span class="abi-chip variant ltr">${esc(x)}</span>`)
  ].slice(0, maxTotal);
  return `<div class="abi-row">${chips.join("")}</div>`;
}

function toast(msg) {
  const el = document.createElement("div");
  el.className = "toast";
  el.textContent = msg;
  $("toast-wrap").appendChild(el);
  setTimeout(() => { el.style.opacity = "0"; el.style.transition = "opacity 0.2s"; setTimeout(() => el.remove(), 220); }, 2400);
}

async function copyText(text, okMsg) {
  try { await navigator.clipboard.writeText(text); toast(okMsg || "اتنسخ بنجاح ✓"); }
  catch { prompt("انسخ النص يدويًا:", text); }
}

function applyTheme(name) {
  const chosen = THEMES.includes(name) ? name : "obsidian";
  document.documentElement.setAttribute("data-theme", chosen);
  $("meta-theme-color")?.setAttribute("content", THEME_COLORS[chosen]);
  try { localStorage.setItem(THEME_KEY, chosen); } catch {}
}

/* Watchlist / Favorites Helpers */
function updateFavCounter() {
  const n = watchlist ? watchlist.count() : 0;
  const upd = watchlist ? watchlist.getUpdates().length : 0;
  if ($("fav-count")) $("fav-count").textContent = upd > 0 ? `${n} • ${upd}` : String(n);
  const navF = $("nav-fav-cnt");
  if (navF) { navF.textContent = String(n); navF.hidden = n === 0; }
}
const isFav = (item) => (watchlist ? watchlist.has(item?.full_name, item?.github_id) : false);
function toggleFav(item) {
  if (!watchlist || !item?.full_name) return;
  const res = watchlist.toggle(item);
  toast(res.added ? "اتحفظ في قائمة المتابعة ★" : "اتشال من قائمة المتابعة");
  updateFavCounter();
  renderList();
}

/* Side-by-Side Comparison */
function loadCompare() {
  try { const p = JSON.parse(localStorage.getItem(CMP_KEY) || "[]"); return Array.isArray(p) ? p.slice(0, 3) : []; }
  catch { return []; }
}
function saveCompare() {
  try { localStorage.setItem(CMP_KEY, JSON.stringify(state.compare)); } catch {}
  renderCompareDock();
}
const isCompared = (fn) => state.compare.some((c) => c.full_name === fn);
function toggleCompare(item) {
  if (!item?.full_name) return;
  const idx = state.compare.findIndex((c) => c.full_name === item.full_name);
  if (idx >= 0) {
    state.compare.splice(idx, 1);
    toast(`اتشال ${item.name} من المقارنة`);
  } else {
    if (state.compare.length >= 3) { toast("أقصى عدد للمقارنة 3 مشاريع — شيل واحد الأول"); return; }
    state.compare.push(item);
    toast(`اتضاف ${item.name} للمقارنة (${state.compare.length}/3)`);
  }
  saveCompare();
  renderList();
}
function clearCompare(silent = false) {
  state.compare = [];
  saveCompare();
  closeOverlay("compare-overlay");
  renderList();
  if (!silent) toast("تم مسح قائمة المقارنة");
}
function renderCompareDock() {
  const dock = $("compare-dock");
  if (!dock) return;
  const n = state.compare.length;
  dock.classList.toggle("open", n > 0);
  document.body.classList.toggle("has-compare-dock", n > 0);
  $("cmp-count").textContent = n;
  const navC = $("nav-cmp-cnt");
  if (navC) { navC.textContent = String(n); navC.hidden = n === 0; }
  $("cmp-names").textContent = n ? state.compare.map((i) => i.name).join("  vs  ") : "اختار تطبيقين أو 3 للمقارنة";
  const openBtn = $("cmp-open-btn");
  if (openBtn) openBtn.textContent = n >= 2 ? "قارن الآن" : "اختار تاني";
}

function openCompareModal() {
  if (state.compare.length < 2) { toast("اختار تطبيقين على الأقل للمقارنة"); return; }
  const list = state.compare;
  const maxScore = Math.max(...list.map((i) => Number(i.radar_score || 0)));
  const maxMaint = Math.max(...list.map((i) => Number(i.score_breakdown?.maintenance || 0)));
  const maxStars = Math.max(...list.map((i) => Number(i.stars || 0)));
  const maxTrend = Math.max(...list.map((i) => Number(i.stars_7d || 0)));
  const sizes = list.map((i) => Number(i.apk_size_mb || 0)).filter((v) => v > 0);
  const minSize = sizes.length ? Math.min(...sizes) : 0;
  const dates = list.map((i) => { const t = new Date(i.release_date || i.pushed_at || 0).getTime(); return isNaN(t) ? 0 : t; });
  const newestTs = Math.max(...dates);

  const headCols = list.map((i) => {
    const ic = getIconSources(i, 72);
    return `<th><div class="cmp-head-cell">
      <div class="avatar-box${ic.isReal ? " has-app-icon" : ""}" style="width:38px;height:38px;border-radius:10px"><img src="${esc(ic.src)}" data-fallback="${esc(ic.fallback)}" data-init="${esc(ic.init)}" alt="" referrerpolicy="no-referrer" /></div>
      <div class="cmp-app-name ltr">${esc(i.name)}</div>
      <button type="button" class="cmp-remove" data-cmp-remove="${esc(i.full_name)}">إزالة ×</button>
    </div></th>`;
  }).join("");

  const row = (label, cells) => `<tr><td class="cmp-lbl">${label}</td>${cells.join("")}</tr>`;
  const hasTrendAny = maxTrend > 0;
  const hasStoreAny = list.some((i) => Boolean(i.store_source));
  const hasMaintAny = maxMaint > 0;

  const rows = [
    row("تقييم الرادار", list.map((i) => {
      const s = Number(i.radar_score || 0);
      return `<td class="${s > 0 && s === maxScore ? "win" : ""} ltr">${s > 0 ? `${s}/100` : "—"}${i.score_label ? ` (${esc(i.score_label)})` : ""}</td>`;
    })),
    hasMaintAny ? row("الصيانة والصحة", list.map((i) => {
      const m = Number(i.score_breakdown?.maintenance || 0);
      return `<td class="${m > 0 && m === maxMaint ? "win" : ""}">${esc(i.health_label || "—")}<div class="ltr" style="font-size:0.68rem;color:var(--muted)">${m > 0 ? `${m}/100` : ""}</div></td>`;
    })) : "",
    row("النجوم", list.map((i) => {
      const s = Number(i.stars || 0);
      return `<td class="${s > 0 && s === maxStars ? "win" : ""} ltr">★ ${s.toLocaleString("en-US")}</td>`;
    })),
    hasTrendAny ? row("نمو النجوم", list.map((i) => {
      const t = Number(i.stars_7d || 0);
      return `<td class="${t > 0 && t === maxTrend ? "win" : ""} ltr">${t > 0 ? `+${fmtNum(t)} ★ (${i.stars_delta_days || 7}d)` : "—"}</td>`;
    })) : "",
    hasStoreAny ? row("المتجر والخصوصية", list.map((i) => {
      if (!i.store_source) return `<td>GitHub فقط</td>`;
      const af = Array.isArray(i.anti_features) ? i.anti_features : [];
      const clean = af.length === 0;
      return `<td class="${clean ? "win" : ""}"><div class="ltr">${esc(i.store_source)}</div><div style="font-size:0.68rem">${clean ? "✓ بدون تنبيهات" : `⚠️ ${af.length} تنبيه`}</div></td>`;
    })) : "",
    row("حجم APK", list.map((i) => {
      const sz = Number(i.apk_size_mb || 0);
      return `<td class="${sz > 0 && sz === minSize ? "win" : ""} ltr">${sz > 0 ? `${sz} MB` : "—"}</td>`;
    })),
    row("آخر إصدار", list.map((i, idx) => {
      const ts = dates[idx];
      return `<td class="${ts > 0 && ts === newestTs ? "win" : ""}">${esc(fmtDate(i.release_date || i.pushed_at))}<div class="ltr" style="font-size:0.68rem;color:var(--muted)">${esc(i.tag || "source")}</div></td>`;
    })),
    row("المعمارية / Min SDK", list.map((i) => {
      const abis = (i.apk_abis || []).join(", ");
      const sdk = i.min_sdk ? sdkLabel(i.min_sdk) : "";
      return `<td class="ltr" style="font-size:0.71rem">${abis ? esc(abis) : "—"}${sdk ? `<div style="color:var(--accent)">${esc(sdk)}</div>` : ""}</td>`;
    })),
    row("توافق جهازك", list.map((i) => {
      const c = deviceProfile ? deviceProfile.checkCompatibility(i, window.RadarI18N?.getLang() || "ar") : { status: "unknown", text: "—", reasons: [] };
      return `<td class="${c.status === "compatible" ? "win" : ""}">${esc(c.text)}<div style="font-size:0.68rem;color:var(--muted)">${esc((c.reasons || []).slice(0, 1).join(""))}</div></td>`;
    })),
    row("المتتبّعات والخصوصية", list.map((i) => {
      const ex = i.exodus_status === "checked_clean" ? "0 متتبّعات (Exodus)" : i.exodus_status === "checked_trackers" ? `${i.trackers_count} متتبّع` : "غير مفحوص";
      const sp = Array.isArray(i.sensitive_perms) ? i.sensitive_perms.length : 0;
      return `<td class="${i.exodus_status === "checked_clean" || i.no_internet_verified ? "win" : ""}">${esc(ex)}<div style="font-size:0.68rem;color:var(--muted)">أذونات حساسة: ${sp}${i.no_internet_verified ? " • بلا إنترنت" : ""}</div></td>`;
    })),
    row("ثقة البيانات وسلامة الملف", list.map((i) => `<td>${esc(i.data_confidence || 0)}/100<div class="ltr" style="font-size:0.68rem;color:var(--muted)">${esc(i.integrity_status || "unknown")}</div></td>`)),
    row("إجراء سريع", list.map((i) => `<td><a class="btn btn-primary" style="min-block-size:32px;padding-inline:10px;font-size:0.72rem" href="${esc(safeUrl(i.primary_url || i.html_url))}" target="_blank" rel="noopener noreferrer">${i.has_apk ? "تحميل APK" : "فتح"}</a></td>`))
  ].filter(Boolean).join("");

  const box = $("compare-content");
  $("compare-subtitle").textContent = `مقارنة ${list.length} مشاريع — الأفضل في كل صف مظلّل بالأخضر`;
  box.innerHTML = `<div class="compare-wrap"><table class="compare-table"><thead><tr><th class="cmp-lbl">المعيار</th>${headCols}</tr></thead><tbody>${rows}</tbody></table></div>
    <div style="margin-top:10px;display:flex;justify-content:flex-end">
      <button type="button" class="chip-action" id="cmp-share-btn">نسخ رابط المقارنة المباشر</button>
    </div>`;

  bindImageFallbacks(box);
  box.querySelectorAll("[data-cmp-remove]").forEach((btn) => {
    btn.addEventListener("click", () => {
      state.compare = state.compare.filter((x) => x.full_name !== btn.dataset.cmpRemove);
      saveCompare(); renderList();
      if (state.compare.length < 2) closeOverlay("compare-overlay");
      else openCompareModal();
    });
  });
  $("cmp-share-btn")?.addEventListener("click", () => {
    const u = `${location.origin}${location.pathname}?cmp=${encodeURIComponent(list.map((i) => i.full_name).join(","))}`;
    copyText(u, "اتنسخ رابط المقارنة المباشر ✓");
  });
  openOverlay("compare-overlay");
}

function getRepoSlug() {
  const h = location.hostname;
  if (h.endsWith(".github.io")) {
    const seg = location.pathname.split("/").filter(Boolean)[0];
    if (seg) return `${h.replace(".github.io", "")}/${seg}`;
  }
  return "Ahmedx512/android-radar";
}

function setupLinks() {
  const slug = getRepoSlug();
  $("api-url-box").textContent = new URL("./apps.json", location.href).href;
  const rssBox = $("rss-url-box");
  if (rssBox) rssBox.textContent = new URL("./feed.xml", location.href).href;
  const issueUrl = `https://github.com/${slug}/issues/new/choose`;
  ["suggest-top", "info-suggest-link"].forEach((id) => { if ($(id)) $(id).href = issueUrl; });
  if ($("info-repo-link")) $("info-repo-link").href = `https://github.com/${slug}`;
}

/* URL Deep Linking */
function readUrlState() {
  try {
    const sp = new URLSearchParams(location.search);
    if (sp.get("cat")) state.activeCat = sp.get("cat");
    if (sp.get("subcat")) state.activeSubcat = sp.get("subcat");
    const type = sp.get("type");
    if (type && ["all", "app", "windows", "trending", "engine", "favorites", "stack"].includes(type)) state.activeType = type;
    if (sp.get("q")) { $("search").value = sp.get("q"); $("clear-search").classList.add("show"); }
    const sort = sp.get("sort");
    if (sort && $("sort") && Array.from($("sort").options).some((o) => o.value === sort)) $("sort").value = sort;
    if (sp.get("lang")) state.activeLang = sp.get("lang");
    if (sp.get("maint")) { state.activeMaint = sp.get("maint"); if ($("maint-filter")) $("maint-filter").value = state.activeMaint; }
    if (sp.get("src")) { state.activeSource = sp.get("src"); if ($("source-filter")) $("source-filter").value = state.activeSource; }
    const abi = sp.get("abi");
    if (abi && $("abi-filter") && Array.from($("abi-filter").options).some((o) => o.value === abi)) {
      state.activeAbi = abi; $("abi-filter").value = abi;
    }
    if (sp.get("new24") === "1") { state.new24Only = true; $("new24-only")?.classList.add("active"); }
    if (sp.get("hot") === "1") { state.hotOnly = true; $("hot-only")?.classList.add("active"); }
    if (sp.get("apk") === "1") { state.apkOnly = true; $("apk-only")?.classList.add("active"); }
    if (sp.get("score70") === "1") { state.scoreOnly = true; $("score-only")?.classList.add("active"); }
    if (sp.get("topic")) state.activeTopic = sp.get("topic");
    if (sp.get("repo")) state.pendingRepo = sp.get("repo").toLowerCase();
    if (sp.get("cmp")) state.pendingCompare = sp.get("cmp").split(",").map((s) => s.trim().toLowerCase()).filter(Boolean).slice(0, 3);
  } catch {}
}

function syncUrlState() {
  try {
    const sp = new URLSearchParams();
    const q = $("search").value.trim();
    const sort = $("sort")?.value || "featured";
    if (state.activeCat !== "all") sp.set("cat", state.activeCat);
    if (state.activeSubcat !== "all") sp.set("subcat", state.activeSubcat);
    if (state.activeType !== "all") sp.set("type", state.activeType);
    if (q) sp.set("q", q);
    if (sort !== "featured") sp.set("sort", sort);
    if (state.activeLang !== "all") sp.set("lang", state.activeLang);
    if (state.activeMaint !== "all") sp.set("maint", state.activeMaint);
    if (state.activeSource !== "all") sp.set("src", state.activeSource);
    if (state.activeAbi !== "all") sp.set("abi", state.activeAbi);
    if (state.new24Only) sp.set("new24", "1");
    if (state.hotOnly) sp.set("hot", "1");
    if (state.apkOnly) sp.set("apk", "1");
    if (state.scoreOnly) sp.set("score70", "1");
    if (state.activeTopic) sp.set("topic", state.activeTopic);
    const qs = sp.toString();
    const next = `${location.pathname}${qs ? `?${qs}` : ""}${location.hash}`;
    if (`${location.pathname}${location.search}${location.hash}` !== next) history.replaceState(null, "", next);
  } catch {}
}

/* Offline PWA & Service Worker */
function registerSW() {
  window.addEventListener("beforeinstallprompt", (e) => { e.preventDefault(); state.installPrompt = e; renderEngineInfo(); });
  window.addEventListener("appinstalled", () => { state.installPrompt = null; renderEngineInfo(); toast("تم تثبيت رادار المصادر المفتوحة على جهازك ✓"); });
  window.addEventListener("offline", () => { state.offline = true; renderBanner(); toast("انقطع الإنترنت — شغال على النسخة المحفوظة"); });
  window.addEventListener("online", () => { state.offline = false; toast("رجع الإنترنت — جاري تحديث الفهرس..."); loadData(true); });
  if (!("serviceWorker" in navigator)) return;
  navigator.serviceWorker.register("./sw.js", { scope: "./" }).then((reg) => {
    state.swReady = true;
    renderEngineInfo();
    const showUpdatePrompt = (worker) => {
      state.waitingSW = worker;
      const bar = $("sw-update-banner");
      if (bar) bar.hidden = false;
    };
    if (reg.waiting) showUpdatePrompt(reg.waiting);
    reg.addEventListener("updatefound", () => {
      const nw = reg.installing;
      nw?.addEventListener("statechange", () => {
        if (nw.state === "installed" && navigator.serviceWorker.controller) showUpdatePrompt(nw);
      });
    });
    navigator.serviceWorker.addEventListener("controllerchange", () => {
      if (state._reloadingSW) location.reload();
    });
  }).catch(() => {});
}

async function clearAppCache() {
  try {
    navigator.serviceWorker?.controller?.postMessage({ type: "CLEAR_CACHE" });
    if ("caches" in window) {
      const keys = await caches.keys();
      await Promise.all(keys.filter((k) => k.startsWith("open-radar-")).map((k) => caches.delete(k)));
    }
    toast("تم مسح الكاش — جاري إعادة التحميل...");
    setTimeout(() => location.reload(), 650);
  } catch { location.reload(); }
}

/* Monitoring & Engine Health Dashboard (Phase 19) */
function renderEngineInfo() {
  const sheet = $("info-overlay")?.querySelector(".sheet");
  if (!sheet) return;
  const st = state.stats || {};
  const sec = Number(st.duration_ms || 0) > 0 ? `${(Number(st.duration_ms) / 1000).toFixed(1)}s` : "-";
  const fd = st.freshness_dist || {};
  let zone = $("engine-info-zone");
  if (!zone) {
    zone = document.createElement("div");
    zone.className = "sheet-section";
    zone.id = "engine-info-zone";
    sheet.appendChild(zone);
  }
  const pwaText = state.swReady ? (state.offline ? "وضع أوفلاين نشط" : "جاهز للعمل بدون إنترنت ✓") : "جاري التجهيز...";
  const rateText = st.rate_limit_remaining >= 0 ? String(st.rate_limit_remaining) : "—";
  zone.innerHTML = `
    <h3>لوحة صحة محرك الرادار (${esc(state.engine || "radar")})</h3>
    <div class="sheet-stats">
      <div class="mini-stat"><strong class="ltr">${esc(st.avg_score ?? "-")}</strong><span>متوسط التقييم</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(sec)}</strong><span>زمن المسح</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(st.etag_hits ?? 0)} / ${esc(st.api_calls ?? 0)}</strong><span>ETag 304 / API</span></div>
    </div>
    <div class="sheet-stats">
      <div class="mini-stat"><strong class="ltr">${esc(st.store_enriched ?? 0)}</strong><span>F-Droid / Izzy</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(st.visual_enriched ?? 0)}</strong><span>صور Fastlane/README</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(st.with_screenshots ?? 0)}</strong><span>بلقطات شاشة</span></div>
    </div>
    <div class="sheet-stats">
      <div class="mini-stat"><strong class="ltr">${esc(st.apk_inspected_count ?? 0)}</strong><span>APK مفحوصة</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(st.no_internet_count ?? 0)}</strong><span>أوفلاين حقيقي</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(st.external_forge_count ?? 0)}</strong><span>Codeberg/GitLab</span></div>
    </div>
    <div class="sheet-stats">
      <div class="mini-stat"><strong class="ltr">${esc(fd.fresh ?? st.total ?? 0)}</strong><span>بيانات حديثة</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(st.static_pages ?? 0)}</strong><span>صفحات SEO</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(st.obtainium_packs ?? 0)}</strong><span>باقات Obtainium</span></div>
    </div>
    <div class="sheet-stats">
      <div class="mini-stat"><strong class="ltr">${esc(st.failed_checks ?? 0)}</strong><span>فحوصات فاشلة</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(rateText)}</strong><span>حصة API المتبقية</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(st.shards_count ?? 0)}</strong><span>شظايا التصنيف</span></div>
    </div>
    <div class="sheet-stats">
      <div class="mini-stat"><strong class="ltr">${esc(st.active_count ?? 0)}</strong><span>نشط</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(st.archived_count ?? 0)}</strong><span>مؤرشف</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(st.conflicts_count ?? 0)}</strong><span>تعارض مصادر</span></div>
    </div>
    <div style="font-size:0.76rem;color:var(--text-soft);margin:8px 0;line-height:1.6">
      آخر تحديث ناجح: <strong>${esc(fmtDate(state.generatedAt))}</strong> • محرك البحث: <strong class="ltr">${esc(st.search_index_version || searchEngine?.version || "2.0")}</strong><br/>
      حالة PWA: <strong style="color:var(--hot)">${pwaText}</strong> • سجل التريند: <strong class="ltr">${esc(st.history_days ?? 0)}d</strong>
    </div>
    <div class="btn-grid">
      <button type="button" class="btn btn-primary" id="info-refresh-btn">تحديث الفهرس الآن</button>
      <button type="button" class="btn" id="info-clear-cache">مسح الكاش</button>
      ${state.installPrompt ? `<button type="button" class="btn btn-primary" id="pwa-install-btn" style="grid-column:1/-1">تثبيت الرادار كتطبيق على الجهاز</button>` : ""}
    </div>`;
  $("info-refresh-btn")?.addEventListener("click", () => { closeOverlay("info-overlay"); loadData(true); });
  $("info-clear-cache")?.addEventListener("click", clearAppCache);
  $("pwa-install-btn")?.addEventListener("click", async () => {
    if (!state.installPrompt) return;
    state.installPrompt.prompt();
    await state.installPrompt.userChoice;
    state.installPrompt = null;
    renderEngineInfo();
  });
}

function animateCounter(el, target) {
  if (window.RadarCounters) { window.RadarCounters.animate(el, target); return; }
  const num = Number(target || 0);
  if (matchMedia("(prefers-reduced-motion: reduce)").matches) { el.textContent = num; return; }
  const start = performance.now();
  const tick = (now) => {
    const p = Math.min((now - start) / 420, 1);
    el.textContent = Math.round(num * (1 - Math.pow(1 - p, 3)));
    if (p < 1) requestAnimationFrame(tick);
  };
  requestAnimationFrame(tick);
}

function populateLanguages() {
  const counts = {};
  state.items.forEach((i) => { if (i.language) counts[i.language] = (counts[i.language] || 0) + 1; });
  const langs = Object.keys(counts).sort((a, b) => counts[b] - counts[a]);
  const sel = $("lang-filter");
  sel.innerHTML = `<option value="all">اللغة: الكل</option>` + langs.map((l) => `<option value="${esc(l)}">${esc(l)} (${counts[l]})</option>`).join("");
  if (state.activeLang !== "all" && counts[state.activeLang]) sel.value = state.activeLang;
  else state.activeLang = "all";
}

function populateSubcategories() {
  const sel = $("subcat-filter");
  if (!sel) return;
  const cat = state.catMap.get(state.activeCat);
  const subs = Array.isArray(cat?.subcategories) ? cat.subcategories : [];
  if (!subs.length || state.activeCat === "all") {
    sel.hidden = true;
    state.activeSubcat = "all";
    sel.innerHTML = `<option value="all">التصنيف الفرعي: الكل</option>`;
    return;
  }
  const counts = {};
  state.items.forEach((it) => {
    if (!(it.categories || []).includes(state.activeCat)) return;
    (it.subcategories || []).forEach((s) => { counts[s] = (counts[s] || 0) + 1; });
  });
  sel.hidden = false;
  sel.innerHTML = `<option value="all">التصنيف الفرعي: الكل</option>` + subs.map((s) => `<option value="${esc(s.id)}">${esc(s.label)} (${counts[s.id] || 0})</option>`).join("");
  if (state.activeSubcat !== "all" && subs.some((s) => s.id === state.activeSubcat)) sel.value = state.activeSubcat;
  else state.activeSubcat = "all";
}

/* Today's Fresh Strip */
function renderFreshStrip() {
  const strip = $("fresh-strip");
  if (!strip) return;
  const fresh = state.items
    .filter((i) => isItemNew24h(i))
    .sort((a, b) => (b.release_date || "").localeCompare(a.release_date || "") || (b.radar_score || 0) - (a.radar_score || 0));
  state.freshItems = fresh;
  if (!fresh.length) { strip.hidden = true; return; }
  strip.hidden = false;
  $("fresh-count").textContent = fresh.length;
  $("fresh-filter-btn").textContent = state.new24Only ? "عرض الكل ✕" : "تصفية الكل ◂";

  const rail = $("fresh-rail");
  rail.innerHTML = fresh.slice(0, 14).map((a, idx) => {
    const ic = getIconSources(a, 64);
    return `<button type="button" class="fresh-item" data-fresh="${idx}">
      <div class="fresh-item-top">
        <div class="fresh-item-ico${ic.isReal ? " has-app-icon" : ""}"><img src="${esc(ic.src)}" data-fallback="${esc(ic.fallback)}" data-init="${esc(ic.init)}" alt="" loading="lazy" referrerpolicy="no-referrer" /></div>
        <div class="fresh-item-name ltr">${esc(a.name)}</div>
      </div>
      <div class="fresh-item-meta">
        <span class="fresh-item-tag ltr">${esc(a.tag || "جديد")}</span>
        <span>${esc(fmtDate(a.release_date))}</span>
      </div>
    </button>`;
  }).join("");
  if (fresh.length >= 5 && !window.RadarFX?.isLite && !window.RadarFX?.reducedMotion()) {
    rail.innerHTML += rail.innerHTML;
    rail.classList.add("marquee-active");
  } else {
    rail.classList.remove("marquee-active");
  }
  bindImageFallbacks(rail);
}

function renderBentoTrending() {
  const sec = $("bento-section"), grid = $("bento-grid");
  if (!sec || !grid) return;
  const picks = [...state.items]
    .sort((a, b) => (Number(b.stars_7d || 0) - Number(a.stars_7d || 0)) || (Number(b.radar_score || 0) - Number(a.radar_score || 0)))
    .slice(0, 5);
  if (picks.length < 3) { sec.hidden = true; return; }
  sec.hidden = false;
  grid.innerHTML = picks.map((a, i) => {
    const ic = getIconSources(a, 72);
    const feat = i === 0 ? " is-featured" : "";
    const delta = Number(a.stars_7d || 0) > 0 ? `+${fmtNum(a.stars_7d)} ★` : `★ ${fmtNum(a.stars)}`;
    return `<button type="button" class="bento-card${feat}" data-bento="${i}">
      <div style="display:flex;align-items:center;gap:10px;min-inline-size:0">
        <div class="avatar-box${ic.isReal ? " has-app-icon" : ""}" style="inline-size:${i === 0 ? 52 : 40}px;block-size:${i === 0 ? 52 : 40}px;min-inline-size:${i === 0 ? 52 : 40}px;flex-shrink:0;overflow:hidden"><img src="${esc(ic.src)}" data-fallback="${esc(ic.fallback)}" data-init="${esc(ic.init)}" alt="" loading="lazy" referrerpolicy="no-referrer"/></div>
        <div style="min-inline-size:0">
          <div style="font-weight:700;font-size:${i === 0 ? "1.08rem" : "0.88rem"};overflow:hidden;text-overflow:ellipsis;white-space:nowrap" class="ltr">${esc(a.name)}</div>
          <div class="repo-sub ltr">${esc(a.full_name)}</div>
        </div>
      </div>
      ${i === 0 ? `<p class="desc" style="-webkit-line-clamp:3">${esc(a.description || "")}</p>` : ""}
      <div class="bento-card-foot">
        <span class="badge ${scoreTier(a.radar_score || 0)} ltr">${a.radar_score || 0}/100</span>
        <span class="ltr" style="color:var(--ok);font-weight:700">${esc(delta)}</span>
      </div>
    </button>`;
  }).join("");
  bindImageFallbacks(grid);
  grid.querySelectorAll("[data-bento]").forEach((btn) => {
    btn.addEventListener("click", () => openDetail(picks[Number(btn.dataset.bento)]));
  });
}


async function ensureCategoryShardLoaded(catId) {
  if (!catId || catId === "all" || state.loadedShards.has(catId)) return;
  state.loadedShards.add(catId);
  try {
    const res = await fetch(`./data/shards/cat-${encodeURIComponent(catId)}.json`, { cache: "default" });
    if (!res.ok) return;
    const shard = await res.json();
    if (!Array.isArray(shard.apps) || !shard.apps.length) return;
    const byId = new Map(state.androidItems.map((x, idx) => [String(x.id || "").toLowerCase(), idx]));
    let enriched = 0;
    for (const full of shard.apps) {
      const k = String(full.id || "").toLowerCase();
      if (byId.has(k)) {
        state.androidItems[byId.get(k)] = applyCuratedMeta(full);
        enriched++;
      } else {
        state.androidItems.push(applyCuratedMeta(full));
        enriched++;
      }
    }
    if (enriched > 0) {
      state.items = [...state.androidItems, ...state.windowsItems];
      if (searchEngine) searchEngine.indexItems(state.items, state.catMap);
      renderList();
    }
  } catch {}
}


function renderAppOfTheWeek() {
  const sec = $("aotw-section"), box = $("aotw-card");
  if (!sec || !box) return;
  const a = state.appOfTheWeek;
  if (!a) { sec.hidden = true; return; }
  sec.hidden = false;
  if ($("digest-home-link") && state.digestUrl) $("digest-home-link").href = state.digestUrl;
  const ic = getIconSources({ name: a.display_name, icon_url: a.icon_url, full_name: a.full_name }, 84);
  box.innerHTML = `<div class="aotw-box">
    <img class="art" src="${esc(ic.src)}" data-fallback="${esc(ic.fallback)}" data-init="${esc(ic.init)}" alt="" referrerpolicy="no-referrer"/>
    <div class="aotw-meta">
      <div style="font-size:11.5px;color:var(--accent);font-weight:700">${esc(a.week)} • Score ${a.radar_score}/100 • ثقة ${a.data_confidence}%</div>
      <div style="font-size:18px;font-weight:800" class="ltr">${esc(a.display_name)}</div>
      <div style="font-size:13px;color:var(--text-soft);margin-block-start:4px">${esc(a.description || "")}</div>
    </div>
    <button type="button" class="btn btn-primary" id="aotw-open-btn">عرض التفاصيل</button>
  </div>`;
  bindImageFallbacks(box);
  $("aotw-open-btn")?.addEventListener("click", () => {
    const found = state.items.find((x) => x.id === a.id || x.slug === a.slug);
    if (found) openDetail(found);
  });
}

function renderQuranSpotlight() {
  const sec = $("quran-spotlight-section"), grid = $("quran-spotlight-grid");
  if (!sec || !grid) return;
  const qItems = state.items.filter((i) => (i.categories || []).some((c) => c === "quran-apps" || c === "quran-tech-engines" || c === "islamic-apps")).slice(0, 8);
  if (!qItems.length) { sec.hidden = true; return; }
  sec.hidden = false;
  grid.innerHTML = qItems.map((it, idx) => `<button type="button" class="alt-chip" data-qspot="${idx}" style="text-align:start;cursor:pointer">
    <strong class="ltr">${esc(it.display_name || it.name)}</strong>
    <span>${it.has_apk ? "APK" : "محرك / مكتبة"} • ${it.radar_score || 0}/100</span>
  </button>`).join("");
  grid.querySelectorAll("[data-qspot]").forEach((b) => b.addEventListener("click", () => openDetail(qItems[Number(b.dataset.qspot)])));
}

function renderCoverageAnalytics() {
  const sec = $("coverage-section"), grid = $("coverage-grid");
  if (!sec || !grid) return;
  const cov = Array.isArray(state.coverage) ? state.coverage : [];
  if (!cov.length) { sec.hidden = true; return; }
  sec.hidden = false;
  if ($("review-cnt")) $("review-cnt").textContent = String(state.stats?.pending_discoveries ?? 0);
  const isEN = window.RadarI18N?.getLang() === "en";
  const sorted = [...cov].sort((a, b) => (b.total_discovered || 0) - (a.total_discovered || 0));
  grid.innerHTML = sorted.slice(0, 16).map((c) => {
    const lbl = isEN ? (c.label_en || c.label) : c.label;
    const comp = Math.round(Number(c.data_completeness || 0));
    const lowCls = comp < 65 ? " low" : "";
    return `<button type="button" class="cov-card" data-cov-cat="${esc(c.id)}">
      <div class="cov-top"><span>${esc(lbl)}</span><span class="ltr" style="color:var(--accent)">${c.total_discovered}</span></div>
      <div class="cov-bar"><div class="cov-fill${lowCls}" style="width:${Math.min(100, comp)}%"></div></div>
      <div class="cov-meta">
        <span>APK: ${c.with_apk} • ${isEN ? "Active" : "نشط"}: ${c.active_projects}</span>
        <span class="ltr">${comp}%</span>
      </div>
    </button>`;
  }).join("");
  grid.querySelectorAll("[data-cov-cat]").forEach((btn) => {
    btn.addEventListener("click", () => {
      state.liveMode = false;
      state.activeCat = btn.dataset.covCat;
      state.activeSubcat = "all";
      populateSubcategories();
      ensureCategoryShardLoaded(state.activeCat);
      state.visibleLimit = 24;
      renderCatTrigger(); renderCatsHub(); updateFilterUI(); renderList();
      $("results-section")?.scrollIntoView({ behavior: "smooth" });
    });
  });
}

function renderAlternativesShowcase() {
  const sec = $("alt-showcase"), grid = $("alt-grid");
  if (!sec || !grid || !state.alternatives.length) return;
  const isEN = window.RadarI18N?.getLang() === "en";
  sec.hidden = false;
  grid.innerHTML = state.alternatives.slice(0, 12).map((t) => {
    const href = isEN ? `./en/alternatives/${encodeURIComponent(t.slug)}/` : `./alternatives/${encodeURIComponent(t.slug)}/`;
    const title = isEN ? t.name : t.name_ar;
    return `<a class="alt-chip" href="${href}"><strong>${esc(title)}</strong><span>${esc(isEN ? "Open-source alternatives" : "بدائل مفتوحة المصدر")}</span></a>`;
  }).join("");
}

const catCount = (cid) => (cid === "all" ? state.items.length : state.items.filter((i) => (i.categories || []).includes(cid)).length);

function renderCatTrigger() {
  const icoEl = $("cat-trigger-ico"), title = $("cat-trigger-title"), sub = $("cat-trigger-sub");
  if (state.liveMode) {
    icoEl.innerHTML = ico("bolt", 18);
    title.textContent = `بحث حي: ${state.liveQuery}`;
    sub.textContent = `${state.liveItems.length} نتيجة مباشرة من GitHub — اضغط للتصنيفات`;
    return;
  }
  if (state.activeCat === "all") {
    icoEl.innerHTML = ico("compass", 18);
    title.textContent = `كل التصنيفات (${state.categories.length})`;
    sub.textContent = "اضغط لعرض كل الأقسام الهرمية في شبكة واضحة";
    return;
  }
  const c = state.catMap.get(state.activeCat);
  icoEl.innerHTML = catIcon(c);
  const subLabel = state.activeSubcat !== "all" && state.subcatMap.get(state.activeSubcat) ? ` / ${state.subcatMap.get(state.activeSubcat)}` : "";
  title.textContent = c ? `${c.label}${subLabel} (${catCount(c.id)})` : state.activeCat;
  sub.textContent = c?.description || "اضغط لتغيير القسم";
}

function renderCatsHub() {
  const filtered = state.categories.filter((c) => state.catModalType === "all" || c.type === state.catModalType);
  $("cats-subtitle").textContent = `${filtered.length} قسم منظم في ${state.groups.length || 4} مجالات رئيسية`;
  const cardHtml = (c) => {
    const active = !state.liveMode && state.activeCat === c.id;
    const typeLabel = c.type === "all" ? "شامل" : c.type === "engine" ? "محركات وتقنيات" : "تطبيقات APK";
    return `<button type="button" class="cat-card ${active ? "active" : ""}" data-cat="${esc(c.id)}">
      <div>
        <div class="cat-card-top">
          <span class="cat-card-ico" aria-hidden="true">${catIcon(c)}</span>
          <span class="cat-card-cnt">${catCount(c.id)}</span>
        </div>
        <div class="cat-card-name">${esc(c.label)}</div>
        ${c.description ? `<div class="cat-card-desc">${esc(c.description)}</div>` : ""}
      </div>
      <div class="cat-card-type ${c.type === "engine" ? "eng" : ""}">${typeLabel}</div>
    </button>`;
  };

  let html = "";
  if (state.catModalType === "all") {
    html += cardHtml({ id: "all", label: "كل التصنيفات", description: "عرض جميع التطبيقات والمحركات في الفهرس", type: "all" });
  }
  const hasGroups = filtered.some((c) => c.group_label);
  if (hasGroups) {
    const byGroup = new Map();
    for (const c of filtered) {
      const g = c.group_label || "أخرى";
      if (!byGroup.has(g)) byGroup.set(g, []);
      byGroup.get(g).push(c);
    }
    for (const [gLabel, list] of byGroup.entries()) {
      html += `<div class="cat-group-hdr">${esc(gLabel)}</div>`;
      html += list.map(cardHtml).join("");
    }
  } else {
    html += filtered.map(cardHtml).join("");
  }
  $("cats-grid").innerHTML = html;
}

function updateFilterUI() {
  const n =
    (state.activeSubcat !== "all" ? 1 : 0) +
    (state.activeLang !== "all" ? 1 : 0) +
    (state.activeAbi !== "all" ? 1 : 0) +
    (state.activeMaint !== "all" ? 1 : 0) +
    (state.activeSource !== "all" ? 1 : 0) +
    (state.new24Only ? 1 : 0) +
    (state.hotOnly ? 1 : 0) +
    (state.apkOnly ? 1 : 0) +
    (state.scoreOnly ? 1 : 0) +
    (state.compatOnly ? 1 : 0) +
    (state.noAntiFeaturesOnly ? 1 : 0) +
    (state.trackerFreeOnly ? 1 : 0) +
    (state.activeTopic ? 1 : 0);
  const badge = $("filter-count");
  if (badge) { badge.hidden = n === 0; badge.textContent = n ? `${n}` : ""; }
  const rst = $("reset-filters");
  if (rst) rst.hidden = n === 0 && ($("sort")?.value || "featured") === "featured";
}

function resetFilters(silent = false) {
  state.activeSubcat = "all"; state.activeLang = "all"; state.activeAbi = "all"; state.activeMaint = "all"; state.activeSource = "all"; state.activeTopic = "";
  state.new24Only = false; state.hotOnly = false; state.apkOnly = false; state.scoreOnly = false; state.compatOnly = false; state.noAntiFeaturesOnly = false; state.trackerFreeOnly = false;
  if ($("subcat-filter")) $("subcat-filter").value = "all";
  if ($("lang-filter")) $("lang-filter").value = "all";
  if ($("abi-filter")) $("abi-filter").value = "all";
  if ($("maint-filter")) $("maint-filter").value = "all";
  if ($("source-filter")) $("source-filter").value = "all";
  if ($("sort")) $("sort").value = "featured";
  ["new24-only", "hot-only", "apk-only", "score-only", "compat-only", "no-antifeatures-only", "tracker-free-only"].forEach((id) => { $(id)?.classList.remove("active"); $(id)?.setAttribute("aria-pressed", "false"); });
  state.visibleLimit = 24;
  renderFreshStrip();
  updateFilterUI();
  if (!silent) { renderList(); toast("تمت إعادة ضبط الفلاتر"); }
}

function setActiveType(type, skipRender = false) {
  state.liveMode = false;
  state.activeType = type;
  state.visibleLimit = 24;
  document.querySelectorAll("#type-tabs .seg-btn").forEach((b) => {
    const on = b.dataset.type === type;
    b.classList.toggle("active", on);
    b.setAttribute("aria-selected", String(on));
  });
  document.querySelectorAll("#center-nav button").forEach((nb) => {
    const k = nb.dataset.nav;
    nb.classList.toggle("active", (k === "saved" && type === "favorites") || (k === "explore" && type !== "favorites"));
  });
  if (!skipRender) { renderCatTrigger(); renderList(); }
}

function countGlobalMatches(q) {
  if (!q) return 0;
  if (searchEngine) return searchEngine.search(q).results.length;
  const low = q.toLowerCase();
  return state.items.filter((a) => `${a.name} ${a.full_name} ${a.ar || ""} ${a.description || ""} ${a.win ? "windows ويندوز" : "android أندرويد"}`.toLowerCase().includes(low)).length;
}

function searchEverywhere() {
  state.liveMode = false;
  state.activeCat = "all";
  state.activeSubcat = "all";
  populateSubcategories();
  setActiveType("all", true);
  resetFilters(true);
  renderCatTrigger();
  renderCatsHub();
  renderList();
  toast("تم عرض النتائج من كل الأقسام ✓");
}

function hasTrendHistory() {
  return state.items.some((i) => Number(i.stars_7d || 0) > 0 || (Number(i.stars_24h || 0) > 0 && Number(i.stars_24h_days || 0) === 1));
}

function renderBanner() {
  const b = $("banner");
  if (state.offline) {
    b.hidden = false; b.className = "banner live";
    b.innerHTML = `<span>وضع أوفلاين — تتصفح آخر فهرس محفوظ (${state.items.length} مشروع • نسخة ${esc(fmtDate(state.generatedAt))})</span><button type="button" class="chip-action" id="offline-retry">تحديث</button>`;
    $("offline-retry").addEventListener("click", () => loadData(true));
    return;
  }
  if (state.liveMode) {
    const tr = state.liveUsedQuery !== state.liveQuery ? ` ← <span class="ltr">${esc(state.liveUsedQuery)}</span>` : "";
    b.hidden = false; b.className = "banner live";
    b.innerHTML = `<span>بحث حي من GitHub: <strong>${esc(state.liveQuery)}</strong>${tr} (${state.liveItems.length})</span><button type="button" class="chip-action" id="exit-live">رجوع للفهرس</button>`;
    $("exit-live").addEventListener("click", () => { state.liveMode = false; state.visibleLimit = 24; renderCatTrigger(); renderCatsHub(); renderList(); });
    return;
  }
  if (state.activeType === "favorites" && state.watchUpdates.length > 0) {
    b.hidden = false; b.className = "banner trend";
    b.innerHTML = `<span><strong>تحديثات في قائمة متابعتك:</strong> ${state.watchUpdates.length} تطبيق صدر له إصدار جديد</span><div class="banner-actions"><button type="button" class="chip-action" id="notify-optin-btn">تفعيل إشعارات المتصفح</button><button type="button" class="chip-action" id="mark-all-seen">تأكيد الكل كمقروء</button></div>`;
    $("notify-optin-btn")?.addEventListener("click", async () => { const r = await watchlist?.requestAndNotifyUpdates(state.watchUpdates); toast(r?.granted ? "تم تفعيل إشعارات المتصفح" : "تعذّر تفعيل الإشعارات"); });
    $("mark-all-seen").addEventListener("click", () => {
      watchlist?.markAllSeen();
      state.watchUpdates = [];
      updateFavCounter();
      renderList();
      toast("تم تحديث حالة المشاهدة ✓");
    });
    return;
  }
  const q = $("search").value.trim();
  if (q && state.searchAnalysis) {
    const intents = (state.searchAnalysis.intents || []).map((i) => i.label_ar);
    const concepts = (state.searchAnalysis.concepts || []).map((c) => c.label_ar);
    const pills = [...concepts, ...intents].slice(0, 4).map((t) => `<span class="engine-pill">${esc(t)}</span>`).join("");
    b.hidden = false; b.className = "banner engine-bar";
    b.innerHTML = `<span>نتائج ذكية لـ <strong>${esc(q)}</strong> (${state.filtered.length} مرتبة حسب الصلة)</span><div class="engine-pills">${pills}</div>`;
    return;
  }
  if (state.activeTopic) {
    b.hidden = false; b.className = "banner topic";
    b.innerHTML = `<span>تصفية بالوسم: <strong class="ltr">#${esc(state.activeTopic)}</strong> (${state.filtered.length})</span><button type="button" class="chip-action" id="clear-topic">إلغاء</button>`;
    $("clear-topic").addEventListener("click", () => { state.activeTopic = ""; state.visibleLimit = 24; updateFilterUI(); renderList(); });
    return;
  }
  if (state.activeType === "trending") {
    b.hidden = false; b.className = "banner trend";
    const hasHist = hasTrendHistory();
    const hDays = Number(state.stats?.history_days || 0);
    b.innerHTML = hasHist
      ? `<span>🔥 <strong>تريند الأسبوع:</strong> أسرع المشاريع صعودًا (${state.filtered.length} مشروع • سجل ${hDays || 2} يوم)</span><button type="button" class="chip-action" id="exit-trend">كل الفهرس</button>`
      : `<span>🔥 <strong>بيانات تاريخية غير كافية بعد (Insufficient Historical Data):</strong> تم حفظ اللقطة الأولى — أرقام النمو تبدأ تلقائيًا بعد مرور 24 ساعة.</span><button type="button" class="chip-action" id="exit-trend">كل الفهرس</button>`;
    $("exit-trend").addEventListener("click", () => setActiveType("all"));
    return;
  }
  if (state.activeCat !== "all" && state.activeType !== "favorites") {
    const c = state.catMap.get(state.activeCat);
    const catId = state.activeCat;
    const catApkCnt = state.items.filter((i) => i.has_apk && (i.categories || []).includes(catId)).length;
    const safeCnt = Math.min(15, catApkCnt);
    const obtBtns = catApkCnt > 0
      ? `<a class="chip-action" href="./obtainium/${encodeURIComponent(catId)}.json" download="obtainium-${esc(catId)}.json" title="باقة آمنة بدون GitHub Token">📦 Obtainium (${safeCnt})</a>${catApkCnt > 15 ? `<a class="chip-action" href="./obtainium/${encodeURIComponent(catId)}-full.json" download="obtainium-${esc(catId)}-full.json" title="تحتاج GitHub Token داخل Obtainium">الكل (${catApkCnt})</a>` : ""}`
      : "";
    b.hidden = false; b.className = "banner";
    b.innerHTML = `<span><strong>${esc(c?.label || catId)}</strong> — ${state.filtered.length} نتيجة</span><div class="banner-actions">${obtBtns}<button type="button" class="chip-action" id="clear-cat">عرض كل الأقسام</button></div>`;
    $("clear-cat").addEventListener("click", () => { state.activeCat = "all"; state.activeSubcat = "all"; populateSubcategories(); state.visibleLimit = 24; renderCatTrigger(); renderCatsHub(); renderList(); });
    return;
  }
  const st = state.stats;
  if (state.activeType !== "favorites" && st && (Number(st.avg_score) > 0 || Number(st.duration_ms) > 0)) {
    const sec = Number(st.duration_ms || 0) > 0 ? `${(Number(st.duration_ms) / 1000).toFixed(1)}s` : "";
    b.hidden = false; b.className = "banner engine-bar";
    const devPill = deviceProfile?.isActive() ? `<span class="engine-pill">📱 ${esc(deviceProfile.summaryLabel())}</span>` : "";
    b.innerHTML = `<span>محرك <strong class="ltr">${esc(state.engine || "radar")}</strong></span><div class="engine-pills">${devPill}${Number(st.apk_inspected_count) > 0 ? `<span class="engine-pill">APK مفحوصة: ${esc(st.apk_inspected_count)}</span>` : ""}${Number(st.store_enriched) > 0 ? `<span class="engine-pill">F-Droid/Izzy: ${esc(st.store_enriched)}</span>` : ""}${Number(st.avg_score) > 0 ? `<span class="engine-pill">avg ${esc(st.avg_score)}/100</span>` : ""}${sec ? `<span class="engine-pill">${esc(sec)}</span>` : ""}</div>`;
    return;
  }
  b.hidden = true;
}

function matchesAbiFilter(item) {
  if (state.activeAbi === "all") return true;
  if (state.activeAbi === "foss") {
    return (item.apk_variants || []).some((v) => FOSS_VARIANTS.has(v)) || Boolean(item.store_source);
  }
  return (item.apk_abis || []).includes(state.activeAbi);
}

function computeFiltered() {
  state.matchMeta = new Map();
  state.searchSuggestions = [];
  state.searchAnalysis = null;

  if (state.liveMode) {
    return state.liveItems.filter((a) => (!state.hotOnly || a.activity_status === "hot") && (state.activeLang === "all" || a.language === state.activeLang));
  }
  const q = $("search").value.trim();
  const userSort = $("sort")?.value || "featured";
  const sortBy = state.activeType === "trending" ? "trend" : (q && (userSort === "featured" || userSort === "score") ? "relevance" : userSort);
  const base = state.activeType === "favorites" ? (watchlist ? watchlist.getItems() : []) : state.activeType === "stack" ? (myStack ? myStack.resolveAll(state.items).map((x) => ({ ...x.item, _stack_upd: x.hasUpdate, _stack_tag: x.installedTag })) : []) : state.items;
  const hasHist = hasTrendHistory();

  const scoped = base.filter((a) => {
    if (state.activeType === "app" && (a.type !== "app" || a.win)) return false;
    if (state.activeType === "windows" && !a.win) return false;
    if (state.activeType === "engine" && (a.type !== "engine" || a.win)) return false;
    if (state.activeType === "trending") {
      if (hasHist && Number(a.stars_7d || 0) <= 0 && Number(a.stars_24h || 0) <= 0) return false;
      if (!hasHist && a.activity_status !== "hot") return false;
    }
    if (state.activeType !== "favorites" && state.activeCat !== "all" && !(a.categories || []).includes(state.activeCat)) return false;
    if (state.activeType !== "favorites" && state.activeSubcat !== "all" && !(a.subcategories || []).includes(state.activeSubcat)) return false;
    if (state.activeLang !== "all" && a.language !== state.activeLang) return false;
    if (!matchesAbiFilter(a)) return false;
    if (state.activeMaint !== "all" && (a.maintenance_status || "unknown") !== state.activeMaint) return false;
    if (state.activeSource !== "all") {
      const ds = Array.isArray(a.distribution_sources) ? a.distribution_sources : [a.store_source || (a.win ? "Windows" : "GitHub")];
      if (!ds.some((s) => String(s || "").toLowerCase().includes(state.activeSource.toLowerCase()))) return false;
    }
    if (state.new24Only && !isItemNew24h(a)) return false;
    if (state.hotOnly && a.activity_status !== "hot") return false;
    if (state.apkOnly && !a.has_apk) return false;
    if (state.scoreOnly && Number(a.radar_score || 0) < 70) return false;
    if (state.compatOnly && deviceProfile && deviceProfile.checkCompatibility(a).status !== "compatible") return false;
    if (state.noAntiFeaturesOnly && Array.isArray(a.anti_features) && a.anti_features.length > 0) return false;
    if (state.trackerFreeOnly && !((state.exodusActive && a.exodus_status === "checked_clean") || a.no_internet_verified)) return false;
    if (state.activeTopic && !(a.topics || []).includes(state.activeTopic)) return false;
    return true;
  });

  let res = scoped;
  if (q && searchEngine) {
    const out = searchEngine.search(q, state.activeType === "favorites" ? null : scoped);
    state.searchAnalysis = out.analysis;
    state.searchSuggestions = out.suggestions;
    if (state.activeType === "favorites") {
      const allowed = new Set(scoped.map((x) => (x.full_name || "").toLowerCase()));
      res = out.results.filter((r) => allowed.has((r.item.full_name || "").toLowerCase())).map((r) => {
        state.matchMeta.set(r.item.full_name, { relevance: r.relevance, reasons: r.reasons });
        return scoped.find((s) => (s.full_name || "").toLowerCase() === (r.item.full_name || "").toLowerCase()) || r.item;
      });
    } else {
      res = out.results.map((r) => {
        state.matchMeta.set(r.item.full_name, { relevance: r.relevance, reasons: r.reasons });
        return r.item;
      });
    }
  } else if (q) {
    const low = q.toLowerCase();
    res = scoped.filter((a) => `${a.name} ${a.full_name} ${a.description}`.toLowerCase().includes(low));
  }

  res.sort((a, b) => {
    if (sortBy === "relevance" && q) {
      const ra = state.matchMeta.get(a.full_name)?.relevance || 0;
      const rb = state.matchMeta.get(b.full_name)?.relevance || 0;
      if (rb !== ra) return rb - ra;
      return (Number(b.radar_score || 0) - Number(a.radar_score || 0)) || ((b.stars || 0) - (a.stars || 0));
    }
    if (sortBy === "health") {
      const ha = Number(a.score_breakdown?.maintenance || a.radar_score || 0) + Number(a.score_breakdown?.release_reliability || 0);
      const hb = Number(b.score_breakdown?.maintenance || b.radar_score || 0) + Number(b.score_breakdown?.release_reliability || 0);
      return (hb - ha) || (b.release_date || b.pushed_at || "").localeCompare(a.release_date || a.pushed_at || "");
    }
    if (sortBy === "trend") {
      return (Number(b.stars_7d || 0) - Number(a.stars_7d || 0))
        || (Number(b.stars_24h || 0) - Number(a.stars_24h || 0))
        || ((isItemNew24h(b) ? 1 : 0) - (isItemNew24h(a) ? 1 : 0))
        || (Number(b.radar_score || 0) - Number(a.radar_score || 0));
    }
    if (sortBy === "featured") {
      const order = state.curated?.featured_order || [];
      const ra = order.indexOf(a.name);
      const rb = order.indexOf(b.name);
      const rankA = ra >= 0 ? ra : 999;
      const rankB = rb >= 0 ? rb : 999;
      if (rankA !== rankB) return rankA - rankB;
      return ((b.pinned ? 1 : 0) - (a.pinned ? 1 : 0))
        || (Number(b.radar_score || 0) - Number(a.radar_score || 0))
        || ((b.stars || 0) - (a.stars || 0));
    }
    if (sortBy === "score") {
      return ((b.pinned ? 1 : 0) - (a.pinned ? 1 : 0))
        || (Number(b.radar_score || 0) - Number(a.radar_score || 0))
        || ((b.stars || 0) - (a.stars || 0))
        || (b.release_date || b.pushed_at || "").localeCompare(a.release_date || a.pushed_at || "");
    }
    if (sortBy === "stars") return (b.stars || 0) - (a.stars || 0);
    if (sortBy === "forks") return (b.forks || 0) - (a.forks || 0);
    if (sortBy === "pushed") return (b.pushed_at || "").localeCompare(a.pushed_at || "");
    if (sortBy === "size") return (a.apk_size_mb > 0 ? a.apk_size_mb : 9e5) - (b.apk_size_mb > 0 ? b.apk_size_mb : 9e5);
    return (b.release_date || b.pushed_at || "").localeCompare(a.release_date || a.pushed_at || "");
  });
  return res;
}

const actBadge = (s) => (s === "hot" ? { text: "نشط جدًا", cls: "hot" } : s === "active" ? { text: "نشط", cls: "active" } : { text: "مستقر", cls: "steady" });

function renderEmptyState() {
  const list = $("list");
  $("more-wrap").hidden = true;
  if (state.activeType === "favorites") {
    list.innerHTML = `<div class="empty">قائمة المتابعة والمفضلة فاضية لسه.<br>اضغط النجمة على أي تطبيق لحفظه ومتابعة تغيّر إصداراته تلقائيًا عند فتح الرادار.</div>`;
    return;
  }
  const q = $("search").value.trim();
  const isScoped = state.activeCat !== "all" || state.activeSubcat !== "all" || state.activeType !== "all" || state.activeLang !== "all" || state.activeAbi !== "all" || state.new24Only || state.hotOnly || state.apkOnly || state.scoreOnly || Boolean(state.activeTopic);
  const globalHits = !state.liveMode && q && isScoped ? countGlobalMatches(q) : 0;

  let actions = "";
  if (globalHits > 0) actions += `<button type="button" class="btn btn-primary" id="search-everywhere">عرض ${globalHits} نتيجة في كل الأقسام</button>`;
  else if (isScoped && !q) actions += `<button type="button" class="btn btn-primary" id="search-everywhere">إعادة ضبط الأقسام والفلاتر</button>`;
  if (q && !state.offline) actions += `<button type="button" class="btn ${globalHits > 0 ? "" : "btn-primary"}" id="empty-live-btn">بحث حي في GitHub عن "${esc(q.slice(0, 22))}"</button>`;

  const altHtml = state.searchSuggestions.length
    ? `<div style="margin-top:12px;font-size:0.78rem;color:var(--muted)">جرّب مصطلحات قريبة: <div style="display:flex;flex-wrap:wrap;gap:6px;justify-content:center;margin-top:6px">${state.searchSuggestions.map((s) => `<button type="button" class="chip-action ltr" data-alt-q="${esc(s)}">${esc(s)}</button>`).join("")}</div></div>`
    : "";

  list.innerHTML = `<div class="empty">
    ${globalHits > 0
      ? `مفيش نتائج لـ <strong>${esc(q)}</strong> داخل القسم أو الفلتر الحالي — لكن لقينا <strong>${globalHits}</strong> نتيجة مطابقة في باقي الفهرس!`
      : `مفيش نتائج مطابقة في الفهرس المحفوظ${q ? ` لـ <strong>${esc(q)}</strong>` : ""}.`}
    ${altHtml}
    ${actions ? `<div style="display:flex;flex-wrap:wrap;gap:8px;justify-content:center;margin-top:14px">${actions}</div>` : ""}
  </div>`;
  $("search-everywhere")?.addEventListener("click", searchEverywhere);
  $("empty-live-btn")?.addEventListener("click", runLiveSearch);
  list.querySelectorAll("[data-alt-q]").forEach((btn) => {
    btn.addEventListener("click", () => {
      $("search").value = btn.dataset.altQ;
      $("clear-search").classList.add("show");
      renderList();
    });
  });
}

function renderList() {
  state.filtered = computeFiltered();
  syncUrlState();
  renderBanner();
  const list = $("list");
  list.classList.toggle("compact", state.compact);
  if (!state.filtered.length) { renderEmptyState(); return; }

  const q = $("search").value.trim();
  const isEN = window.RadarI18N?.getLang() === "en";
  const slice = state.filtered.slice(0, state.visibleLimit);
  list.innerHTML = slice.map((a, idx) => {
    const saved = isFav(a);
    const compared = isCompared(a.full_name || a.id);
    const isNew = !a.win && isItemNew24h(a);
    const ic = getIconSources(a, 96);
    const primaryCat = (a.categories && a.categories[0]) || "";
    const catObj = state.catMap.get(primaryCat);
    const catLabel = isEN ? primaryCat.replace(/-/g, " ") : (catObj?.label || primaryCat || "تطبيق");
    const rawDesc = !isEN && a.ar ? a.ar : (a.description || (isEN ? "Open-source project" : "مشروع مفتوح المصدر"));
    const shownName = a.display_name || a.name;
    const titleHtml = q && searchEngine ? searchEngine.highlightSafe(shownName, q) : esc(shownName);
    const descHtml = q && searchEngine ? searchEngine.highlightSafe(rawDesc, q) : esc(rawDesc);
    const sc = Number(a.radar_score || 0);
    const compat = !a.win && deviceProfile ? deviceProfile.checkCompatibility(a, isEN ? "en" : "ar") : null;

    // Keep card super airy: only show high-signal badges when genuinely meaningful!
    const signals = [];
    if (a._watch_has_update) signals.push(`<span class="sig-pill ok">تحديث: ${esc(a.tag)}</span>`);
    if (isNew) signals.push(`<span class="sig-pill ok">${ico("bolt", 11)} ${isEN ? "New 24h" : "جديد 24س"}</span>`);
    if (a.no_internet_verified) signals.push(`<span class="sig-pill ok">${ico("lock", 11)} ${isEN ? "Offline" : "بلا إنترنت"}</span>`);
    if (state.exodusActive && a.exodus_status === "checked_clean") signals.push(`<span class="sig-pill ok">${ico("shield", 11)} ${isEN ? "0 Trackers" : "0 متتبّعات"}</span>`);
    if (Array.isArray(a.anti_features) && a.anti_features.length) signals.push(`<span class="sig-pill warn">${ico("alert", 11)} Anti-Features (${a.anti_features.length})</span>`);
    if (a._stack_upd) signals.push(`<span class="sig-pill ok">${isEN ? "Update" : "تحديث متاح"}: ${esc(a.tag)}</span>`);
    if (!a.win && !a.has_apk) signals.push(`<span class="sig-pill">${isEN ? "Engine / Lib" : "محرك / مكتبة"}</span>`);
    if (a.signature_changed_alert) signals.push(`<span class="sig-pill bad">${ico("alert", 11)} ${isEN ? "Cert changed" : "تغيّر التوقيع"}</span>`);
    if (Array.isArray(a.added_perms) && a.added_perms.length) signals.push(`<span class="sig-pill warn">+${a.added_perms.length} ${isEN ? "perms" : "أذونات"}</span>`);
    if (compat && compat.status === "incompatible") signals.push(`<span class="sig-pill bad">${esc(compat.text)}</span>`);
    else if (compat && compat.status === "compatible" && deviceProfile?.isActive()) signals.push(`<span class="sig-pill ok">${esc(compat.text)}</span>`);
    if (a.maintenance_status === "archived") signals.push(`<span class="badge maint-archived">${isEN ? "Archived" : "مؤرشف"}</span>`);
    else if (a.maintenance_status === "low_activity") signals.push(`<span class="badge maint-low">${isEN ? "Low activity" : "نشاط منخفض"}</span>`);
    if (a.tech_stack) signals.push(`<span class="badge tech-pill ltr">${esc(a.tech_stack)}</span>`);
    if (Array.isArray(a.runtime_badges) && a.runtime_badges.length) signals.push(`<span class="badge runtime-pill ltr">${esc(a.runtime_badges[0])}</span>`);
    if (a.source_forge === "codeberg" || a.source_forge === "gitlab") signals.push(`<span class="sig-pill ltr">${a.source_forge === "codeberg" ? "Codeberg" : "GitLab"}</span>`);

    const starTxt = Number(a.stars || 0) > 0 ? fmtNum(a.stars) : "—";
    const imgHtml = ic.isReal || ic.src.startsWith("./icons/")
      ? `<img class="art" src="${esc(ic.src)}" data-fallback="${esc(ic.fallback)}" data-init="${esc(ic.init)}" alt="" loading="lazy" referrerpolicy="no-referrer" />`
      : `<div class="art fallback">${esc(ic.init)}</div>`;

    return `<article class="card${isNew ? " is-new" : ""}">
      <div>
        <div class="card-head">
          <div data-detail="${idx}" style="flex-shrink:0">${imgHtml}</div>
          <div class="card-name" data-detail="${idx}">
            <h2 class="card-title ltr">${titleHtml}</h2>
            <div class="os-row">
              ${platformSvg(Boolean(a.win))}
              <span>${a.win ? "Windows" : (a.type === "engine" ? (isEN ? "Engine / Tool" : "محرك / أداة") : "Android")}</span>
              ${a.tag ? `<span class="tag-mini ltr">• ${esc(a.tag)}</span>` : ""}
            </div>
          </div>
          <button type="button" class="mark-btn${saved ? " saved" : ""}" data-fav="${idx}" aria-label="حفظ في المفضلة" title="حفظ في المفضلة">
            <svg viewBox="0 0 24 24" width="19" height="19" fill="${saved ? "currentColor" : "none"}" stroke="currentColor" stroke-width="1.9" stroke-linejoin="round"><path d="M19 21l-7-5-7 5V5a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2z"/></svg>
          </button>
        </div>
        <p class="card-desc" dir="auto" data-detail="${idx}">${descHtml}</p>
        ${signals.length ? `<div class="signal-pills">${signals.slice(0, 3).join("")}</div>` : ""}
      </div>
      <div class="card-meta">
        <span class="chip">${esc(catLabel)}</span>
        <span class="stars-chip ltr"><svg viewBox="0 0 24 24" width="15" height="15" fill="currentColor" aria-hidden="true"><polygon points="12 2 15.1 8.3 22 9.3 17 14.1 18.2 21 12 17.8 5.8 21 7 14.1 2 9.3 8.9 8.3 12 2"/></svg>${esc(starTxt)}</span>
        ${sc > 0 ? `<span class="score-mini ${scoreTier(sc)} ltr" title="Score 4.0 • Confidence ${Number(a.data_confidence || 0)}%">${sc}${a.data_confidence ? ` <small style="opacity:.65;font-weight:500">(${a.data_confidence}%)</small>` : ""}</span>` : ""}
        ${!a.win && a.has_apk && safeUrl(a.html_url) !== "#" ? `<a class="obt-mini-btn" href="obtainium://add/${encodeURIComponent(safeUrl(a.html_url))}" title="فتح في Obtainium" aria-label="Obtainium">${ico("download", 14)}</a>` : ""}
        <button type="button" class="stack-btn${myStack && myStack.has(a) ? " in-stack" : ""}" data-stack="${idx}" title="أضف إلى حزمتي (My Stack)" aria-label="My Stack">${ico("layers", 15)}</button>
        <button type="button" class="cmp-icon-btn${compared ? " selected" : ""}" data-cmp="${idx}" aria-label="إضافة للمقارنة" title="مقارنة">
          <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linejoin="round"><rect x="3" y="4" width="7" height="16" rx="1.5"/><rect x="14" y="4" width="7" height="16" rx="1.5"/></svg>
        </button>
      </div>
    </article>`;
  }).join("");

  bindImageFallbacks(list);
  window.RadarCardsFX?.observeRings(list);
  const rem = state.filtered.length - slice.length;
  $("more-wrap").hidden = rem <= 0;
  if (rem > 0) $("more-btn").textContent = `عرض المزيد (${rem} متبقي)`;
}

function openOverlay(id) { $(id).classList.add("open"); document.body.classList.add("modal-open"); }
function closeOverlay(id) { $(id).classList.remove("open"); if (!document.querySelector(".overlay.open")) document.body.classList.remove("modal-open"); }

/* Rich Application Intelligence Detail Sheet (Phases 4, 5, 6, 7) */
async function fetchFullDetailIfNeeded(item) {
  if (!item || item.win || !item.slug) return item;
  if (item.score_explanation && Array.isArray(item.assets) && item.assets.length > 0) return item;
  if (state.detailCache.has(item.slug)) return state.detailCache.get(item.slug);
  try {
    const res = await fetch(`./api/v1/apps/${encodeURIComponent(item.slug)}.json`, { cache: "default" });
    if (res.ok) {
      const full = await res.json();
      const merged = applyCuratedMeta({ ...item, ...full });
      state.detailCache.set(item.slug, merged);
      return merged;
    }
  } catch {}
  return item;
}

async function openDetail(item) {
  if (!item) return;
  item = await fetchFullDetailIfNeeded(item);
  if (myStack && myStack.has(item)) myStack.markUpdated(item);
  if (watchlist && isFav(item)) {
    watchlist.markSeen(item);
    state.watchUpdates = watchlist.getUpdates();
    updateFavCounter();
  }
  const ic = getIconSources(item, 96);
  const baseUrl = safeUrl(item.html_url);
  const obtainiumUri = baseUrl !== "#" ? `obtainium://add/${encodeURIComponent(baseUrl)}` : "#";
  const atomUrl = baseUrl === "#" ? "#" : `${baseUrl}/releases.atom`;
  const radarShareUrl = `${location.origin}${location.pathname}?repo=${encodeURIComponent(item.full_name || "")}`;
  const staticAppUrl = item.slug
    ? new URL(`./app/${encodeURIComponent(item.slug)}/`, location.href).href
    : (typeof item.static_url === "string" && item.static_url.startsWith("https://") ? item.static_url : "");
  const assets = Array.isArray(item.assets) ? item.assets : [];
  const shots = Array.isArray(item.screenshots) ? item.screenshots.filter((u) => typeof u === "string" && u.startsWith("https://")) : [];
  const antiList = Array.isArray(item.anti_features) ? item.anti_features : [];
  const sc = Math.min(100, Math.max(0, Number(item.radar_score || 0)));
  const bd = item.score_breakdown || null;
  const compared = isCompared(item.full_name);

  const pkgHtml = item.package_name
    ? `<button type="button" class="pkg-chip ltr" id="d-copy-pkg" title="اضغط لنسخ اسم الحزمة">${esc(item.package_name)}</button>`
    : "";

  const privacyHtml = antiList.length
    ? `<div class="anti-box">
        <div class="anti-box-head">⚠️ تنبيهات الخصوصية (Anti-Features من ${esc(item.store_source || "F-Droid")})</div>
        <div class="anti-list">${antiList.map((k) => `<span class="anti-tag">${esc(ANTI_FEATURE_AR[k] || k)} <span class="ltr" style="opacity:0.75">(${esc(k)})</span></span>`).join("")}</div>
      </div>`
    : item.store_source
      ? `<div class="clean-box"><span>✓ مفهرس في ${esc(item.store_source)} — لا توجد Anti-Features مسجلة</span></div>`
      : "";

  const shotsHtml = shots.length
    ? `<div class="sheet-section" style="margin-top:12px">
        <h3>معاينة التطبيق (${shots.length} لقطات شاشة — اضغط للتكبير)</h3>
        <div class="shot-rail">${shots.map((u, i) => `<button type="button" class="shot-btn" data-shot="${i}" aria-label="تكبير اللقطة ${i + 1}"><img src="${esc(u)}" alt="" loading="lazy" referrerpolicy="no-referrer" /></button>`).join("")}</div>
      </div>`
    : "";

  const bdPillar = (label, val) => {
    const v = Math.min(100, Math.max(0, Number(val || 0)));
    return `<div class="bd-item"><div class="bd-head"><span>${label}</span><strong class="ltr">${v}/100</strong></div><div class="bd-bar"><div class="bd-fill" style="width:${v}%"></div></div></div>`;
  };
  const scoreHtml = sc > 0 ? `
    <div class="score-box">
      <div class="score-box-head">
        <span>تقييم الرادار 2.0 (${esc(item.health_label || "مؤشر تجميعي")})</span>
        <span class="score-box-num ltr">${sc}/100${item.score_label ? ` • ${esc(item.score_label)}` : ""}</span>
      </div>
      <div class="score-track" style="margin:0 0 6px"><div class="score-fill ${scoreTier(sc)}" style="width:${sc}%"></div></div>
      ${bd ? `<div class="bd-grid">
        ${bdPillar("الصيانة والنشاط", bd.maintenance)}
        ${bdPillar("موثوقية الإصدارات", bd.release_reliability)}
        ${bdPillar("جاهزية التثبيت APK", bd.install_readiness)}
        ${bdPillar("جودة التوثيق", bd.documentation)}
        ${bdPillar("المجتمع والتفاعل", bd.community)}
        ${bdPillar("الشعبية (منفصلة)", bd.popularity)}
      </div>` : `<div class="score-box-note">حداثة الإصدار • جاهزية APK • التوثيق • الشعبية</div>`}
    </div>` : "";

  const freshInfo = FRESHNESS_LABELS[item.data_freshness] || { text: "متاح", cls: "fresh-ok" };
  const channelLabel = item.release_channel === "stable" ? "مستقر (Stable)" : item.release_channel === "prerelease" ? "تجريبي (Pre-release)" : "مصدر فقط (No Release)";
  const sigLabel = item.signature_status === "cert_changed_alert"
    ? "⚠️ تحذير: تغيّرت شهادة التوقيع عن الإصدار السابق!"
    : item.signature_status === "cert_verified_consistent"
      ? "✓ شهادة التوقيع مطابقة للإصدار السابق"
      : item.signature_status === "cert_extracted"
        ? "✓ تم استخراج بصمة شهادة APK (قيد المراقبة)"
        : item.signature_status === "store_indexed"
          ? `مفهرس في ${item.store_source}`
          : "غير متاح حاليًا";
  const forgeName = item.source_forge === "codeberg" ? "Codeberg" : item.source_forge === "gitlab" ? "GitLab" : "GitHub";
  const apkSrcLabel = item.apk_source === "github_release" ? `${forgeName} Release رسمي` : item.apk_source === "github_prerelease" ? `${forgeName} Pre-release` : "لا يوجد APK مباشر";
  const compatDet = deviceProfile ? deviceProfile.checkCompatibility(item) : { status: "unknown", text: "" };
  const pickedDet = deviceProfile && item.has_apk ? deviceProfile.pickBestAsset(item) : { url: item.primary_url || item.html_url, abi: "", matchedDevice: false };

  const perms = Array.isArray(item.permissions) ? item.permissions : [];
  const sensSet = new Set(Array.isArray(item.sensitive_perms) ? item.sensitive_perms : []);
  const grpP = groupAndClassifyPermissions(perms);
  const renderPermChip = (p) => {
    const isSens = sensSet.has(p);
    const ar = PERM_AR[p] ? `${PERM_AR[p]} (${p})` : p;
    return `<span class="perm-chip${isSens ? " sens" : ""}">${esc(ar)}</span>`;
  };
  const fgChip = grpP.fgTypes.length
    ? `<span class="perm-chip" title="${esc(grpP.fgTypes.join(", "))}">خدمات الخلفية (${grpP.fgTypes.length})</span>`
    : "";
  const permsHtml = item.apk_inspected ? `
    <div class="sheet-section">
      <h3>صلاحيات التطبيق (AndroidManifest.xml)</h3>
      ${item.no_internet_verified ? `<div class="clean-box"><span>أوفلاين حقيقي: التطبيق لا يطلب صلاحية الاتصال بالإنترنت (INTERNET)</span></div>` : ""}
      ${(grpP.standard.length || fgChip)
        ? `<div class="perm-list">${grpP.standard.map(renderPermChip).join("")}${fgChip}</div>`
        : `<div style="font-size:0.78rem;color:var(--ok);margin-block-start:6px">لا توجد صلاحيات قياسية مسجلة.</div>`}
      ${grpP.other.length ? `<details class="perm-other-toggle"><summary class="chip-action">صلاحيات مخصّصة وأخرى (${grpP.other.length})</summary><div class="perm-list">${grpP.other.map(renderPermChip).join("")}</div></details>` : ""}
    </div>` : "";

  const certAlertHtml = item.signature_changed_alert
    ? `<div class="anti-box" style="border-color:#ef4444;border-right-color:#ef4444;background:rgba(239,68,68,0.14)"><div class="anti-box-head" style="color:#fca5a5">⚠️ تنبيه أمني: بصمة شهادة توقيع الـ APK تغيّرت عن الإصدار السابق! تأكد من إعلان المطور الرسمي قبل التحديث.</div></div>`
    : "";

  const similarList = window.RadarExtras ? window.RadarExtras.findSimilarApps(item, state.items, 4) : [];
  const similarHtml = similarList.length ? `
    <div class="sheet-section">
      <h3>بدائل مشابهة (${similarList.length})</h3>
      <div class="sim-grid">${similarList.map((s, si) => {
        const sic = getIconSources(s.item, 64);
        return `<button type="button" class="sim-card" data-sim="${si}">
          <div class="avatar-box${sic.isReal ? " has-app-icon" : ""}" style="width:36px;height:36px;border-radius:10px;flex-shrink:0"><img src="${esc(sic.src)}" data-fallback="${esc(sic.fallback)}" data-init="${esc(sic.init)}" alt="" loading="lazy" referrerpolicy="no-referrer" /></div>
          <div class="sim-meta">
            <div class="sim-name ltr">${esc(s.item.name)}</div>
            <div class="sim-sub">${esc(s.reason)} • ${s.item.apk_size_mb > 0 ? `${s.item.apk_size_mb}MB` : `★ ${fmtNum(s.item.stars)}`}${s.item.no_internet_verified ? " • أوفلاين" : ""}</div>
          </div>
        </button>`;
      }).join("")}</div>
    </div>` : "";

  const intelHtml = `
    <div class="sheet-section">
      <h3>ذكاء التحديثات والثقة (Update &amp; APK Intelligence)</h3>
      <div class="intel-grid">
        <div class="intel-cell"><div class="intel-k">حالة الفحص وحداثة البيانات</div><div class="intel-v">${esc(freshInfo.text)} (${esc(fmtDate(item.last_checked_at || state.generatedAt))})</div></div>
        <div class="intel-cell"><div class="intel-k">قناة الإصدار / مصدر APK</div><div class="intel-v">${esc(channelLabel)} • ${esc(apkSrcLabel)}</div></div>
        <div class="intel-cell"><div class="intel-k">أقل إصدار أندرويد (Min SDK)</div><div class="intel-v ltr">${esc(sdkLabel(item.min_sdk))}${compatDet.text ? ` <span style="color:${compatDet.status === "compatible" ? "#4ade80" : "#f87171"}">(${esc(compatDet.text)})</span>` : ""}</div></div>
        <div class="intel-cell"><div class="intel-k">حالة التوقيع (Signature)</div><div class="intel-v">${esc(sigLabel)}</div></div>
        ${item.tech_stack || (item.runtime_badges || []).length ? `<div class="intel-cell"><div class="intel-k">التقنية وبيئة التشغيل</div><div class="intel-v ltr">${esc([item.tech_stack, ...(item.runtime_badges || [])].filter(Boolean).join(" • "))}</div></div>` : ""}
        ${item.cert_sha256 ? `<div class="intel-cell" style="grid-column:1/-1"><div class="intel-k">بصمة شهادة توقيع APK (X.509 SHA-256${item.sig_scheme ? ` • ${esc(item.sig_scheme)}` : ""}${item.cert_subject ? ` • ${esc(item.cert_subject)}` : ""})</div><div class="intel-v ltr" style="font-family:var(--mono);font-size:0.68rem">${esc(item.cert_sha256)}</div></div>` : ""}
        ${item.primary_sha256 ? `<div class="intel-cell" style="grid-column:1/-1"><div class="intel-k">بصمة سلامة الملف SHA-256</div><div class="intel-v ltr" style="font-family:var(--mono);font-size:0.68rem">${esc(item.primary_sha256)}</div></div>` : ""}
      </div>
    </div>`;

  const obtainiumGuideHtml = `
    <div class="obt-box">
      <strong style="color:var(--accent)">متابعة التحديثات عبر Obtainium:</strong>
      اضغط <strong>«فتح في Obtainium»</strong> للاستيراد المباشر (بالصيغة الرسمية <span class="ltr">obtainium://add/</span>)، أو اضغط <strong>«نسخ لـ Obtainium»</strong> ← افتح Obtainium ← <em>إضافة تطبيق (Add App)</em> ← الصق الرابط.
    </div>`;

  const notesHtml = item.release_notes ? `
    <div class="notes-box">
      <div class="notes-box-head">
        <span>إيه الجديد في ${esc(item.tag || "آخر إصدار")}؟</span>
        <span style="font-size:0.68rem;color:var(--muted)">متاح أوفلاين ✓</span>
      </div>
      <div class="notes-body" dir="auto">${esc(item.release_notes)}</div>
    </div>` : "";

  const assetsHtml = assets.length
    ? assets.map((v) => {
        const tags = [
          v.abi ? `<span class="abi-chip abi ltr">${esc(v.abi)}</span>` : "",
          v.variant ? `<span class="abi-chip variant ltr">${esc(v.variant)}</span>` : "",
          v.sha256 ? `<span class="abi-chip ltr" title="SHA-256: ${esc(v.sha256)}">SHA-256</span>` : ""
        ].filter(Boolean).join("");
        return `<div class="asset-row">
          <div class="asset-main">
            <span class="asset-name ltr">${esc(v.name)}</span>
            ${tags ? `<div class="asset-tags">${tags}</div>` : ""}
          </div>
          <div class="asset-meta">
            <span class="asset-size ltr">${esc(v.size_mb)} MB</span>
            <a class="btn btn-primary" style="height:30px;padding:0 10px" href="${esc(safeUrl(v.url))}" target="_blank" rel="noopener noreferrer">تحميل</a>
          </div>
        </div>`;
      }).join("")
    : `<div style="font-size:0.8rem;color:var(--muted)">مفيش ملفات محفوظة حاليًا — جرّب الفحص اللحظي تحت.</div>`;

  const cats = (item.categories || []).map((cid) => `<span class="badge active">${esc(state.catMap.get(cid)?.label || cid)}</span>`).join("");
  const subBadges = (item.subcategories || []).map((sid) => `<span class="badge steady">${esc(state.subcatMap.get(sid) || sid)}</span>`).join("");
  const starDeltaNote = Number(item.stars_7d || 0) > 0 ? ` (+${fmtNum(item.stars_7d)}/${item.stars_delta_days || 7}d)` : "";
  const storeBtnHtml = item.store_url && item.store_url.startsWith("https://")
    ? `<a class="btn" href="${esc(safeUrl(item.store_url))}" target="_blank" rel="noopener noreferrer">صفحة ${esc(item.store_source?.includes("F-Droid") ? "F-Droid" : "IzzyOnDroid")}</a>`
    : "";
  const exodusBtnHtml = state.exodusActive && item.package_name
    ? `<a class="btn" href="https://reports.exodus-privacy.eu.org/en/reports/search/${encodeURIComponent(item.package_name)}/" target="_blank" rel="noopener noreferrer">فحص Exodus Privacy</a>`
    : "";
  const homepageBtnHtml = item.homepage && item.homepage.startsWith("https://")
    ? `<a class="btn" href="${esc(safeUrl(item.homepage))}" target="_blank" rel="noopener noreferrer">الموقع الرسمي</a>`
    : "";

  const box = $("detail-content");
  if (item.win) {
    const isEN = window.RadarI18N?.getLang() === "en";
    const winDesc = !isEN && item.ar ? item.ar : (item.description || "");
    const simWin = state.windowsItems.filter((w) => w.id !== item.id && (w.categories || []).some((c) => (item.categories || []).includes(c))).slice(0, 4);
    box.innerHTML = `
      <div class="sheet-head">
        <div style="display:flex;gap:12px;align-items:center;min-inline-size:0">
          <img class="art" src="${esc(ic.src)}" data-init="${esc(ic.init)}" alt="" referrerpolicy="no-referrer" />
          <div style="min-inline-size:0">
            <h2 class="sheet-title ltr" id="sheet-title">${esc(item.name)}</h2>
            <div class="os-row">${platformSvg(true)}<span>Windows • <span class="ltr">${esc(item.full_name || item.id)}</span></span></div>
          </div>
        </div>
        <button type="button" class="icon-btn" id="detail-close" aria-label="إغلاق">×</button>
      </div>
      <p style="font-size:0.9rem;line-height:1.75;color:var(--text-soft)" dir="auto">${esc(winDesc)}</p>
      <div class="anti-box"><strong>تنبيه Windows SmartScreen:</strong> العديد من البرامج مفتوحة المصدر لا تحمل شهادة توقيع مدفوعة من Microsoft، لذا قد يظهر تحذير SmartScreen عند التثبيت؛ تحقّق دائمًا من الرابط الرسمي وبصمة SHA-256 قبل التشغيل.</div>
      <div class="sheet-stats">
        <div class="mini-stat"><strong class="ltr">★ ${Number(item.stars || 0) > 0 ? Number(item.stars).toLocaleString("en-US") : "—"}</strong><span>نجوم</span></div>
        <div class="mini-stat"><strong class="ltr">${esc(item.license || "FOSS")}</strong><span>الترخيص</span></div>
        <div class="mini-stat"><strong class="ltr">${esc(item.language || "—")}</strong><span>اللغة</span></div>
      </div>
      <div class="btn-grid">
        <a class="btn btn-primary" href="${esc(safeUrl(item.primary_url || item.html_url))}" target="_blank" rel="noopener noreferrer">صفحة التحميل الرسمية</a>
        <a class="btn" href="${esc(baseUrl)}" target="_blank" rel="noopener noreferrer">المصدر (${esc(forgeName)})</a>
        <button type="button" class="btn" id="d-cmp-toggle">${compared ? "في المقارنة" : "أضف للمقارنة"}</button>
        <button type="button" class="btn" id="d-share">مشاركة الرابط</button>
      </div>
      ${simWin.length ? `<div class="sheet-section"><h3>برامج ويندوز مشابهة</h3><div class="sim-grid">${simWin.map((s, si) => `<button type="button" class="sim-card" data-wsim="${si}"><img class="art" style="inline-size:34px;block-size:34px;border-radius:8px" src="${esc(getIconSources(s).src)}" alt=""/><div class="sim-meta"><div class="sim-name ltr">${esc(s.name)}</div><div class="sim-sub">★ ${fmtNum(s.stars)}</div></div></button>`).join("")}</div></div>` : ""}`;
    bindImageFallbacks(box);
    box.querySelectorAll("[data-wsim]").forEach((b) => b.addEventListener("click", () => openDetail(simWin[Number(b.dataset.wsim)])));
    $("detail-close").addEventListener("click", () => closeOverlay("detail-overlay"));
    $("d-cmp-toggle").addEventListener("click", () => { toggleCompare(item); $("d-cmp-toggle").textContent = isCompared(item.full_name || item.id) ? "في المقارنة" : "أضف للمقارنة"; });
    $("d-share").addEventListener("click", () => copyText(safeUrl(item.primary_url || baseUrl), "اتنسخ رابط البرنامج"));
    openOverlay("detail-overlay");
    return;
  }
  box.innerHTML = `
    <div class="sheet-head">
      <div style="display:flex;gap:12px;align-items:center;min-width:0">
        <div class="avatar-box${ic.isReal ? " has-app-icon" : ""}" style="width:52px;height:52px;border-radius:14px"><img src="${esc(ic.src)}" data-fallback="${esc(ic.fallback)}" data-init="${esc(ic.init)}" alt="" referrerpolicy="no-referrer" /></div>
        <div style="min-width:0">
          <h2 class="sheet-title ltr" id="sheet-title">${esc(item.name)}</h2>
          <div class="repo-sub ltr">${esc(item.full_name)}</div>
          ${pkgHtml}
        </div>
      </div>
      <button type="button" class="icon-btn" id="detail-close" aria-label="إغلاق">×</button>
    </div>
    <div class="badges">
      ${isItemNew24h(item) ? `<span class="badge new-24h">⚡ جديد 24س</span>` : ""}
      ${trendBadge(item)}
      ${storeBadgeHtml(item)}
      ${antiFeatureBadgeHtml(item)}
      ${cats || `<span class="badge steady">نتيجة بحث حي</span>`}
      ${subBadges}
      ${item.license ? `<span class="badge pin ltr">${esc(item.license)}</span>` : ""}
    </div>
    <p style="font-size:0.86rem;line-height:1.7;color:var(--text-soft);margin:8px 0 0" dir="auto">${esc(item.description || "لا يوجد وصف متاح.")}</p>
    ${certAlertHtml}
    <div class="sheet-stats">
      <div class="mini-stat"><strong class="ltr">★ ${Number(item.stars || 0).toLocaleString("en-US")}${starDeltaNote}</strong><span>نجوم</span></div>
      <div class="mini-stat"><strong class="ltr">${Number(item.radar_score || 0)}/100</strong><span>Score 3.0</span></div>
      <div class="mini-stat"><strong class="ltr">${Number(item.data_confidence || 0)}/100</strong><span>ثقة البيانات</span></div>
    </div>
    <div class="btn-grid">
      <a class="btn btn-primary" href="${esc(safeUrl(pickedDet.url || item.primary_url || item.html_url))}" target="_blank" rel="noopener noreferrer">${item.has_apk ? (pickedDet.matchedDevice && pickedDet.abi ? `تحميل ${esc(pickedDet.abi)}` : "تحميل أفضل APK") : "فتح الإصدار"}</a>
      <a class="btn" href="${esc(obtainiumUri)}" rel="noopener noreferrer">فتح في Obtainium</a>
      <button type="button" class="btn" id="d-copy-obt">نسخ لـ Obtainium</button>
      <a class="btn" href="${esc(baseUrl)}" target="_blank" rel="noopener noreferrer">صفحة ${esc(forgeName)}</a>
      ${homepageBtnHtml}${storeBtnHtml}${exodusBtnHtml}
      <button type="button" class="btn" id="d-cmp-toggle">${compared ? "في المقارنة" : "أضف للمقارنة"}</button>
      ${staticAppUrl ? `<a class="btn" href="${esc(safeUrl(staticAppUrl))}">صفحة التطبيق (SEO)</a>` : ""}
      <button type="button" class="btn" id="d-share">مشاركة الرابط</button>
      <button type="button" class="btn" id="d-check-live">فحص آخر إصدار</button>
      <button type="button" class="btn" id="d-copy-atom" style="grid-column:1/-1">نسخ رابط Atom Feed</button>
    </div>

    <div class="detail-tabs" role="tablist">
      <button type="button" class="d-tab active" role="tab" aria-selected="true" data-dtab="notes">نظرة عامة والتقييم</button>
      <button type="button" class="d-tab" role="tab" aria-selected="false" data-dtab="apk">ملفات APK (${assets.length})</button>
      <button type="button" class="d-tab" role="tab" aria-selected="false" data-dtab="privacy">الخصوصية والثقة</button>
    </div>

    <div class="d-panel" data-dpanel="notes">
      ${shotsHtml}
      ${scoreHtml}
      ${item.score_explanation ? `<div class="notes-box"><strong>تفسير التقييم (${esc(item.score_explanation.profile_label_ar || item.scoring_profile || "")}):</strong>
        ${(item.score_explanation.strengths || []).length ? `<ul class="expl-list">${item.score_explanation.strengths.map((s) => `<li>+ ${esc(s)}</li>`).join("")}</ul>` : ""}
        ${(item.score_explanation.weaknesses || []).length ? `<ul class="expl-list" style="color:var(--warn)">${item.score_explanation.weaknesses.map((s) => `<li>- ${esc(s)}</li>`).join("")}</ul>` : ""}
        ${(item.score_explanation.missing_data || []).length ? `<div style="font-size:0.72rem;color:var(--muted);margin-block-start:6px">بيانات غير متوفرة: ${esc(item.score_explanation.missing_data.join(" • "))}</div>` : ""}
      </div>` : ""}
      ${notesHtml}
      ${Array.isArray(item.release_history) && item.release_history.length > 1 ? `<div class="sheet-section"><h3>الخط الزمني للإصدارات</h3>${item.release_history.map((rh) => `<div class="asset-row"><span class="asset-name ltr">${esc(rh.tag)}</span><span class="asset-size ltr">${esc(fmtDate(rh.date))}${rh.apk_size_mb > 0 ? ` • ${rh.apk_size_mb} MB` : ""}</span></div>`).join("")}</div>` : ""}
      <div id="live-release-zone"></div>
      ${similarHtml}
    </div>

    <div class="d-panel" data-dpanel="apk" hidden>
      ${abiChipsHtml(item, 6)}
      <div class="clean-box" style="margin-block-end:10px"><span>حالة التوافق مع جهازك: <strong>${esc(compatDet.text || "غير محدد")}</strong>${(compatDet.reasons || []).length ? ` — ${esc(compatDet.reasons.join(" • "))}` : ""}</span></div>
      ${obtainiumGuideHtml}
      <div class="sheet-section"><h3>ملفات الإصدار (${assets.length})</h3>${assetsHtml}</div>
    </div>

    <div class="d-panel" data-dpanel="privacy" hidden>
      ${privacyHtml}
      ${state.exodusActive
        ? (item.exodus_status === "checked_clean" ? `<div class="clean-box"><span>Exodus Privacy: 0 متتبّعات</span></div>` : item.exodus_status === "checked_trackers" ? `<div class="anti-box"><strong>Exodus Privacy: ${esc(item.trackers_count)} متتبّع</strong><div style="font-size:0.74rem;margin-block-start:4px">${esc((item.trackers || []).join(" • "))}</div></div>` : "")
        : ""}
      <div class="notes-box"><strong>حالة سلامة الملف:</strong> ${esc(item.integrity_label_ar || item.integrity_status || "غير متاح حاليًا")}${item.hash_source ? ` <span class="ltr">(${esc(item.hash_source)})</span>` : ""}<br/><span style="font-size:0.73rem;color:var(--muted)">تنبيه: رادار المصادر المفتوحة يحلّل بيانات الإصدارات والـ Manifest والشهادات فقط، ولا يفحص ملفات APK ضد البرمجيات الخبيثة.</span></div>
      ${Array.isArray(item.source_conflicts) && item.source_conflicts.length ? `<div class="conflict-box"><strong>تعارضات بين المصادر (${item.source_conflicts.length}) — تم حفظ القيمتين للشفافية:</strong><ul class="expl-list">${item.source_conflicts.map((cf) => `<li class="ltr"><strong>${esc(cf.field)}</strong>: ${esc(cf.source_a)} (${esc(cf.value_a)}) ≠ ${esc(cf.source_b)} (${esc(cf.value_b)})</li>`).join("")}</ul></div>` : ""}
      ${Array.isArray(item.distribution_sources) && item.distribution_sources.length ? `<div class="notes-box"><strong>App DNA ومصادر التوزيع:</strong><div class="dna-grid"><div class="intel-cell"><div class="intel-k">مصادر التوزيع</div><div class="intel-v ltr">${esc(item.distribution_sources.join(" • "))}</div></div><div class="intel-cell"><div class="intel-k">حالة الصيانة</div><div class="intel-v ltr">${esc(item.maintenance_status || "unknown")}</div></div>${item.language ? `<div class="intel-cell"><div class="intel-k">لغة البرمجة</div><div class="intel-v ltr">${esc(item.language)}</div></div>` : ""}${item.classification_confidence ? `<div class="intel-cell"><div class="intel-k">ثقة التصنيف</div><div class="intel-v ltr">${Math.round(item.classification_confidence * 100)}%</div></div>` : ""}</div></div>` : ""}
      ${Array.isArray(item.integrity_warnings) && item.integrity_warnings.length ? `<div class="anti-box"><strong>تنبيهات سلامة البيانات (${item.integrity_warnings.length}):</strong><ul class="expl-list">${item.integrity_warnings.map((w) => `<li>${esc(w.message_ar)}</li>`).join("")}</ul></div>` : ""}
      ${permsHtml}
      ${intelHtml}
      ${item.source_confidence?.reasons?.length ? `<div class="notes-box"><strong>ثقة المصدر (${esc(item.source_confidence.score)}/100 — ${esc(item.source_confidence.label_ar)}):</strong><ul class="expl-list">${item.source_confidence.reasons.map((r) => `<li>${esc(r)}</li>`).join("")}</ul></div>` : ""}
    </div>
    <div class="sheet-section"><h3>تواريخ النشاط</h3><div style="font-size:0.79rem;color:var(--muted);display:flex;justify-content:space-between;flex-wrap:wrap;gap:6px">
      <span>آخر إصدار: <strong style="color:var(--text)">${esc(fmtDate(item.release_date))}</strong></span>
      <span>آخر Commit: <strong style="color:var(--text)">${esc(fmtDate(item.pushed_at))}</strong></span>
      <span>Issues: <strong class="ltr" style="color:var(--text)">${esc(item.open_issues ?? 0)}</strong></span>
    </div></div>`;

  bindImageFallbacks(box);
  window.RadarSheetFX?.bindDetailTabs(box);
  box.querySelectorAll("[data-sim]").forEach((btn) => {
    btn.addEventListener("click", () => {
      const s = similarList[Number(btn.dataset.sim)];
      if (s?.item) openDetail(s.item);
    });
  });
  box.querySelectorAll("[data-shot]").forEach((btn) => {
    btn.addEventListener("click", () => openLightbox(shots, Number(btn.dataset.shot)));
    btn.querySelector("img")?.addEventListener("error", () => { btn.remove(); }, { once: true });
  });
  $("d-copy-pkg")?.addEventListener("click", () => copyText(item.package_name, "اتنسخ اسم الحزمة ✓"));
  $("detail-close").addEventListener("click", () => closeOverlay("detail-overlay"));
  $("d-copy-obt").addEventListener("click", () => copyText(baseUrl, "اتنسخ رابط Obtainium ✓"));
  $("d-copy-atom").addEventListener("click", () => copyText(atomUrl, "اتنسخ رابط Atom Feed ✓"));
  $("d-cmp-toggle").addEventListener("click", () => {
    toggleCompare(item);
    $("d-cmp-toggle").textContent = isCompared(item.full_name) ? "في المقارنة ✓" : "أضف للمقارنة";
  });
  $("d-share").addEventListener("click", async () => {
    const shareUrl = staticAppUrl || (item.full_name ? radarShareUrl : baseUrl);
    if (navigator.share) { try { await navigator.share({ title: `${item.name} — رادار المصادر المفتوحة`, text: item.description || item.full_name, url: shareUrl }); } catch {} }
    else copyText(shareUrl, "اتنسخ رابط التطبيق المباشر ✓");
  });
  $("d-check-live").addEventListener("click", () => checkLatestLive(item));
  openOverlay("detail-overlay");
}

async function checkLatestLive(item) {
  if (!navigator.onLine) { toast("الفحص اللحظي يحتاج اتصال بالإنترنت"); return; }
  const parts = (item.full_name || "").split("/");
  if (parts.length !== 2) return;
  const btn = $("d-check-live"), zone = $("live-release-zone");
  btn.disabled = true; btn.textContent = "جاري الفحص...";
  zone.innerHTML = `<div class="live-box">جاري الاتصال مباشر بـ GitHub API...</div>`;
  try {
    const res = await fetch(`https://api.github.com/repos/${encodeURIComponent(parts[0])}/${encodeURIComponent(parts[1])}/releases/latest`, { headers: { Accept: "application/vnd.github+json" } });
    if (res.status === 404) { zone.innerHTML = `<div class="live-box">مفيش إصدار رسمي منشور (Latest Release) حاليًا للمشروع ده.</div>`; return; }
    if (res.status === 403 || res.status === 429) { zone.innerHTML = `<div class="live-box">وصلت لحد الفحص اللحظي المؤقت من GitHub — استنى شوية وجرّب تاني.</div>`; return; }
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const rel = await res.json();
    const apks = (rel.assets || []).filter((a) => (a.name || "").toLowerCase().endsWith(".apk") && (a.browser_download_url || "").startsWith("https://"));
    const apkHtml = apks.slice(0, 4).map((a) => `<div class="asset-row" style="margin-top:6px"><span class="asset-name ltr">${esc(a.name)}</span><div class="asset-meta"><span class="asset-size ltr">${((a.size || 0) / 1048576).toFixed(1)} MB</span><a class="btn btn-primary" style="height:28px;padding:0 9px" href="${esc(safeUrl(a.browser_download_url))}" target="_blank" rel="noopener noreferrer">APK</a></div></div>`).join("");
    zone.innerHTML = `<div class="live-box"><strong style="color:var(--hot)">أحدث إصدار حي: <span class="ltr">${esc(rel.tag_name || "latest")}</span></strong> (${esc(fmtDate(rel.published_at))})${apkHtml}<div style="margin-top:8px" dir="auto">${esc((rel.body || "لا توجد ملاحظات إصدار.").slice(0, 700))}</div></div>`;
  } catch { zone.innerHTML = `<div class="live-box">تعذّر الفحص اللحظي حاليًا. تأكد من الإنترنت وجرّب تاني.</div>`; }
  finally { btn.disabled = false; btn.textContent = "فحص آخر إصدار الآن"; }
}

function mapQueryForGitHubLive(raw) {
  if (!searchEngine) return raw;
  const an = searchEngine.analyzeQuery(raw);
  const enTerms = [];
  for (const c of an.concepts) {
    if (c.en.length) enTerms.push(c.en[0]);
  }
  for (const t of an.tokens) {
    if (/^[a-z0-9._+-]+$/i.test(t.raw)) enTerms.push(t.raw);
  }
  if (!enTerms.length) return raw;
  return `android ${Array.from(new Set(enTerms)).slice(0, 4).join(" ")}`;
}

async function runLiveSearch() {
  if (!navigator.onLine) { toast("البحث الحي يحتاج اتصال بالإنترنت"); return; }
  const raw = $("search").value.trim();
  if (!raw) { toast("اكتب كلمة البحث الأول فوق"); $("search").focus(); return; }
  hideAutocomplete();
  const mapped = mapQueryForGitHubLive(raw);
  const btn = $("live-btn"), lbl = btn.querySelector("span") || btn;
  btn.disabled = true; lbl.textContent = "جاري...";
  try {
    const res = await fetch(`https://api.github.com/search/repositories?q=${encodeURIComponent(`${mapped} archived:false`)}&sort=stars&order=desc&per_page=18`, { headers: { Accept: "application/vnd.github+json" } });
    if (res.status === 403 || res.status === 429) { toast("وصلت لحد البحث الحي المؤقت (حوالي 10/دقيقة)"); return; }
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const data = await res.json();
    state.liveItems = (data.items || []).map((r) => {
      const p = r.pushed_at || "";
      const days = p ? (Date.now() - new Date(p).getTime()) / 86400000 : 999;
      return {
        id: (r.full_name || "").toLowerCase(), github_id: r.id || 0, name: r.name || "", full_name: r.full_name || "",
        owner: (r.full_name || "").split("/")[0] || "", description: r.description || "",
        html_url: r.html_url || "", homepage: r.homepage && r.homepage.startsWith("https://") ? r.homepage : "",
        primary_url: r.html_url ? `${r.html_url}/releases` : "",
        type: "engine", has_release: false, has_apk: false, pinned: false,
        stars: r.stargazers_count || 0, stars_24h: 0, stars_7d: 0, stars_delta_days: 0, trend_status: "insufficient_history", trend_label: "", is_new_24h: false,
        forks: r.forks_count || 0, open_issues: r.open_issues_count || 0,
        language: r.language || "", license: r.license && r.license.spdx_id !== "NOASSERTION" ? r.license.spdx_id : "",
        topics: (r.topics || []).slice(0, 8), categories: [], tag: "حي", release_date: p, release_notes: "", pushed_at: p,
        activity_status: days <= 30 ? "hot" : days <= 120 ? "active" : "steady", prerelease: false, apk_size_mb: 0,
        apk_abis: [], apk_variants: [], assets: [], radar_score: 0, score_label: ""
      };
    });
    state.liveQuery = raw; state.liveUsedQuery = mapped; state.liveMode = true; state.visibleLimit = 24;
    renderCatTrigger(); renderCatsHub(); renderList(); toast(`جابلك ${state.liveItems.length} نتيجة مباشرة`);
  } catch { toast("تعذّر الاتصال بـ GitHub حاليًا"); }
  finally { btn.disabled = false; lbl.textContent = "بحث حي"; }
}

/* Autocomplete Dropdown */
function hideAutocomplete() {
  const menu = $("ac-menu");
  if (menu) menu.hidden = true;
}

function renderAutocomplete(prefix) {
  const menu = $("ac-menu");
  if (!menu || !searchEngine) return;
  const items = searchEngine.autocomplete(prefix, 6);
  if (!items.length) { menu.hidden = true; return; }
  menu.innerHTML = items.map((it) => `
    <button type="button" class="ac-item" role="option" data-ac="${esc(it.label)}">
      <span>${it.kind === "concept" ? "🔎 " : "📱 "}${esc(it.label)}</span>
      <span class="ac-sub ltr">${esc(it.sub)}</span>
    </button>`).join("");
  menu.hidden = false;
}

function downloadFile(name, content, mime) {
  const url = URL.createObjectURL(new Blob([content], { type: mime }));
  const a = document.createElement("a");
  a.href = url; a.download = name; document.body.appendChild(a); a.click(); a.remove();
  URL.revokeObjectURL(url); toast(`تم تنزيل ${name} ✓`);
}

function bindEvents() {
  $("brand-home-btn")?.addEventListener("click", () => { state.activeCat = "all"; resetFilters(true); setActiveType("all"); window.scrollTo({ top: 0, behavior: "smooth" }); });
  $("mobile-menu-btn")?.addEventListener("click", () => $("center-nav")?.classList.toggle("open"));
  document.querySelectorAll("[data-proxy-click]").forEach((b) => {
    b.addEventListener("click", () => {
      $("center-nav")?.classList.remove("open");
      $(b.dataset.proxyClick)?.click();
    });
  });
  document.querySelectorAll("#center-nav button").forEach((btn) => {
    btn.addEventListener("click", () => {
      $("center-nav")?.classList.remove("open");
      const k = btn.dataset.nav;
      if (k === "explore") { setActiveType("all"); $("results-section")?.scrollIntoView({ behavior: "smooth" }); }
      else if (k === "cats") { renderCatsHub(); openOverlay("cats-overlay"); }
      else if (k === "saved") { setActiveType("favorites"); $("results-section")?.scrollIntoView({ behavior: "smooth" }); }
      else if (k === "compare") { if (state.compare.length >= 2) openCompareModal(); else toast("اختار تطبيقين على الأقل من زر المقارنة على الكروت"); }
    });
  });
  $("theme-btn").addEventListener("click", (e) => {
    const cur = document.documentElement.getAttribute("data-theme") || "obsidian";
    const next = THEMES[(THEMES.indexOf(cur) + 1) % THEMES.length];
    const run = () => { applyTheme(next); toast(`الثيم: ${THEME_LABELS[next]}`); };
    if (window.RadarTransitions) window.RadarTransitions.withThemeTransition(e.currentTarget, run);
    else run();
  });
  $("lang-toggle")?.addEventListener("click", () => {
    window.RadarI18N?.toggle();
    renderAlternativesShowcase();
    renderCoverageAnalytics();
    renderAppOfTheWeek();
    renderQuranSpotlight();
    updateStackCounter();
    renderList();
  });
  $("sw-reload-btn")?.addEventListener("click", () => {
    state._reloadingSW = true;
    if (state.waitingSW) state.waitingSW.postMessage({ type: "SKIP_WAITING" });
    else location.reload();
  });
  $("compat-only")?.addEventListener("click", (e) => {
    state.compatOnly = !state.compatOnly;
    e.currentTarget.classList.toggle("active", state.compatOnly);
    e.currentTarget.setAttribute("aria-pressed", String(state.compatOnly));
    if (state.compatOnly && !deviceProfile?.isActive()) { openOverlay("device-overlay"); toast("حدّد مواصفات جهازك أولًا"); }
    state.visibleLimit = 24; updateFilterUI(); renderList();
  });
  $("no-antifeatures-only")?.addEventListener("click", (e) => {
    state.noAntiFeaturesOnly = !state.noAntiFeaturesOnly;
    e.currentTarget.classList.toggle("active", state.noAntiFeaturesOnly);
    e.currentTarget.setAttribute("aria-pressed", String(state.noAntiFeaturesOnly));
    state.visibleLimit = 24; updateFilterUI(); renderList();
  });
  $("quran-browse-btn")?.addEventListener("click", () => {
    state.liveMode = false; state.activeCat = "quran-apps"; state.activeSubcat = "all";
    populateSubcategories(); ensureCategoryShardLoaded("quran-apps"); state.visibleLimit = 24;
    renderCatTrigger(); renderCatsHub(); updateFilterUI(); renderList();
    $("results-section")?.scrollIntoView({ behavior: "smooth" });
  });
  $("tracker-free-only")?.addEventListener("click", (e) => {
    state.trackerFreeOnly = !state.trackerFreeOnly;
    e.currentTarget.classList.toggle("active", state.trackerFreeOnly);
    e.currentTarget.setAttribute("aria-pressed", String(state.trackerFreeOnly));
    state.visibleLimit = 24; updateFilterUI(); renderList();
  });

  const searchEl = $("search"), clearBtn = $("clear-search");
  let debounceTimer = null;
  $("search-form")?.addEventListener("submit", (e) => {
    e.preventDefault();
    clearTimeout(debounceTimer);
    hideAutocomplete();
    if (state.liveMode) { runLiveSearch(); return; }
    renderList();
    if (!state.filtered.length && !countGlobalMatches(searchEl.value.trim())) runLiveSearch();
    else searchEl.blur();
  });
  searchEl.addEventListener("input", () => {
    const v = searchEl.value;
    clearBtn.classList.toggle("show", v.length > 0);
    if (v.trim().length >= 2) renderAutocomplete(v);
    else hideAutocomplete();
    if (state.liveMode) return;
    clearTimeout(debounceTimer);
    debounceTimer = setTimeout(() => { state.visibleLimit = 24; renderList(); }, 110);
  });
  $("ac-menu")?.addEventListener("click", (e) => {
    const opt = e.target.closest("[data-ac]");
    if (!opt) return;
    searchEl.value = opt.dataset.ac;
    clearBtn.classList.add("show");
    hideAutocomplete();
    state.liveMode = false;
    state.visibleLimit = 24;
    renderList();
  });
  document.addEventListener("click", (e) => {
    if (!e.target.closest(".search-wrap")) hideAutocomplete();
  });

  clearBtn.addEventListener("click", () => {
    clearTimeout(debounceTimer);
    hideAutocomplete();
    searchEl.value = ""; clearBtn.classList.remove("show");
    if (state.liveMode) { state.liveMode = false; renderCatTrigger(); renderCatsHub(); }
    state.visibleLimit = 24; renderList();
  });
  $("live-btn").addEventListener("click", runLiveSearch);

  $("filter-toggle").addEventListener("click", (e) => {
    const open = $("filter-drawer").classList.toggle("open");
    e.currentTarget.classList.toggle("open", open);
    e.currentTarget.setAttribute("aria-expanded", String(open));
  });
  $("sort").addEventListener("change", () => { state.visibleLimit = 24; updateFilterUI(); renderList(); });
  $("subcat-filter")?.addEventListener("change", (e) => { state.activeSubcat = e.target.value; state.visibleLimit = 24; renderCatTrigger(); updateFilterUI(); renderList(); });
  $("lang-filter").addEventListener("change", (e) => { state.activeLang = e.target.value; state.visibleLimit = 24; updateFilterUI(); renderList(); });
  $("abi-filter")?.addEventListener("change", (e) => { state.activeAbi = e.target.value; state.visibleLimit = 24; updateFilterUI(); renderList(); });
  $("maint-filter")?.addEventListener("change", (e) => { state.activeMaint = e.target.value; state.visibleLimit = 24; updateFilterUI(); renderList(); });
  $("source-filter")?.addEventListener("change", (e) => { state.activeSource = e.target.value; state.visibleLimit = 24; updateFilterUI(); renderList(); });

  $("new24-only")?.addEventListener("click", (e) => { state.new24Only = !state.new24Only; e.currentTarget.classList.toggle("active", state.new24Only); state.visibleLimit = 24; renderFreshStrip(); updateFilterUI(); renderList(); });
  $("hot-only").addEventListener("click", (e) => { state.hotOnly = !state.hotOnly; e.currentTarget.classList.toggle("active", state.hotOnly); state.visibleLimit = 24; updateFilterUI(); renderList(); });
  $("apk-only").addEventListener("click", (e) => { state.apkOnly = !state.apkOnly; e.currentTarget.classList.toggle("active", state.apkOnly); state.visibleLimit = 24; updateFilterUI(); renderList(); });
  $("score-only")?.addEventListener("click", (e) => { state.scoreOnly = !state.scoreOnly; e.currentTarget.classList.toggle("active", state.scoreOnly); state.visibleLimit = 24; updateFilterUI(); renderList(); });
  $("reset-filters")?.addEventListener("click", () => resetFilters(false));

  $("fresh-filter-btn")?.addEventListener("click", () => {
    state.liveMode = false;
    state.new24Only = !state.new24Only;
    $("new24-only")?.classList.toggle("active", state.new24Only);
    if (state.new24Only && state.activeType === "favorites") setActiveType("all", true);
    state.visibleLimit = 24;
    renderFreshStrip(); updateFilterUI(); renderList();
  });
  $("fresh-rail")?.addEventListener("click", (e) => {
    const card = e.target.closest("[data-fresh]");
    if (card) openDetail(state.freshItems[Number(card.dataset.fresh)]);
  });

  document.querySelectorAll("[data-stat-action]").forEach((el) => {
    const act = () => {
      const a = el.dataset.statAction;
      if (a === "cats") { renderCatsHub(); openOverlay("cats-overlay"); }
      else setActiveType(a);
    };
    el.addEventListener("click", act);
    el.addEventListener("keydown", (e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); act(); } });
  });

  $("type-tabs").addEventListener("click", (e) => {
    const btn = e.target.closest(".seg-btn"); if (!btn) return;
    setActiveType(btn.dataset.type);
  });

  $("cat-trigger").addEventListener("click", () => { renderCatsHub(); openOverlay("cats-overlay"); });
  $("cats-type-tabs")?.addEventListener("click", (e) => {
    const btn = e.target.closest(".seg-btn"); if (!btn) return;
    state.catModalType = btn.dataset.ctype;
    document.querySelectorAll("#cats-type-tabs .seg-btn").forEach((b) => b.classList.toggle("active", b === btn));
    renderCatsHub();
  });
  $("cats-grid").addEventListener("click", (e) => {
    const card = e.target.closest(".cat-card"); if (!card) return;
    state.liveMode = false;
    state.activeCat = card.dataset.cat;
    state.activeSubcat = "all";
    populateSubcategories();
    ensureCategoryShardLoaded(state.activeCat);
    state.visibleLimit = 24;
    if (state.activeType === "favorites") setActiveType("all", true);
    renderCatTrigger(); renderCatsHub(); updateFilterUI(); renderList();
    closeOverlay("cats-overlay");
  });

  $("view-toggle").addEventListener("click", () => {
    state.compact = !state.compact;
    try { localStorage.setItem(VIEW_KEY, state.compact ? "compact" : "grid"); } catch {}
    $("view-label").textContent = state.compact ? "قائمة" : "شبكة";
    $("view-toggle")?.classList.toggle("on", !state.compact);
    renderList();
  });

  $("list").addEventListener("click", (e) => {
    const fav = e.target.closest("[data-fav]");
    if (fav) { toggleFav(state.filtered[Number(fav.dataset.fav)]); return; }
    const stk = e.target.closest("[data-stack]");
    if (stk && myStack) {
      const it = state.filtered[Number(stk.dataset.stack)];
      if (it) {
        const r = myStack.toggle(it);
        updateStackCounter();
        toast(r.added ? "تمت الإضافة إلى حزمتي (My Stack)" : "تمت الإزالة من حزمتي");
        renderList();
      }
      return;
    }
    const cmp = e.target.closest("[data-cmp]");
    if (cmp) { toggleCompare(state.filtered[Number(cmp.dataset.cmp)]); return; }
    const cp = e.target.closest("[data-copy]");
    if (cp) {
      const it = state.filtered[Number(cp.dataset.copy)];
      if (it) copyText(safeUrl(it.html_url), it.has_apk ? "اتنسخ رابط Obtainium ✓" : "اتنسخ رابط المشروع ✓");
      return;
    }
    const tp = e.target.closest("[data-topic]");
    if (tp) { state.liveMode = false; state.activeTopic = tp.dataset.topic; state.visibleLimit = 24; updateFilterUI(); renderCatTrigger(); renderList(); scrollTo({ top: 0, behavior: "smooth" }); return; }
    const dt = e.target.closest("[data-detail]");
    if (dt) openDetail(state.filtered[Number(dt.dataset.detail)]);
  });

  /* Floating Quick-Top & Search FAB */
  const fab = $("fab-stack");
  if (fab) {
    let ticking = false;
    window.addEventListener("scroll", () => {
      if (ticking) return;
      ticking = true;
      requestAnimationFrame(() => {
        fab.hidden = window.scrollY < 420;
        ticking = false;
      });
    }, { passive: true });
    $("fab-top")?.addEventListener("click", () => window.scrollTo({ top: 0, behavior: "smooth" }));
    $("fab-search")?.addEventListener("click", () => {
      window.scrollTo({ top: 0, behavior: "smooth" });
      setTimeout(() => $("search")?.focus(), 250);
    });
  }

  $("cmp-open-btn")?.addEventListener("click", openCompareModal);
  $("cmp-clear-btn")?.addEventListener("click", () => clearCompare(false));
  $("cmp-modal-clear")?.addEventListener("click", () => clearCompare(false));

  $("more-btn").addEventListener("click", () => { state.visibleLimit += 24; renderList(); });
  $("export-open-btn").addEventListener("click", () => { $("export-subtitle").textContent = `${state.filtered.length} عنصر في القائمة الحالية`; openOverlay("export-overlay"); });
  $("info-open-btn").addEventListener("click", () => { renderEngineInfo(); openOverlay("info-overlay"); });
  $("copy-api-btn").addEventListener("click", () => copyText(new URL("./apps.json", location.href).href, "اتنسخ رابط apps.json ✓"));
  $("copy-rss-btn")?.addEventListener("click", () => copyText(new URL("./feed.xml", location.href).href, "اتنسخ رابط قناة RSS ✓"));

  $("exp-md").addEventListener("click", () => {
    if (!state.filtered.length) return;
    const lines = ["# قائمة من رادار المصادر المفتوحة", "", `التاريخ: ${new Date().toISOString().slice(0, 10)} — العدد: ${state.filtered.length}`, ""];
    state.filtered.forEach((i) => {
      const sc = Number(i.radar_score || 0) > 0 ? ` • Score ${i.radar_score}/100` : "";
      lines.push(`- **[${i.name}](${safeUrl(i.html_url)})** — ★ ${i.stars || 0}${sc} • \`${i.tag || "source"}\`${i.has_apk ? ` • [APK](${safeUrl(i.primary_url)})` : ""}${i.description ? ` — ${i.description.replace(/\s+/g, " ").trim()}` : ""}`);
    });
    downloadFile("radar-awesome-list.md", lines.join("\n"), "text/markdown;charset=utf-8");
  });
  $("exp-json").addEventListener("click", () => {
    if (!state.filtered.length) return;
    downloadFile("radar-export.json", JSON.stringify({ exported_at: new Date().toISOString(), count: state.filtered.length, items: state.filtered }, null, 2), "application/json;charset=utf-8");
  });
  $("exp-txt").addEventListener("click", () => {
    if (!state.filtered.length) return;
    downloadFile("radar-links.txt", state.filtered.map((i) => safeUrl(i.html_url)).join("\n"), "text/plain;charset=utf-8");
  });
  $("exp-copy").addEventListener("click", () => {
    if (!state.filtered.length) return;
    copyText(state.filtered.map((i) => safeUrl(i.html_url)).join("\n"), `اتنسخ ${state.filtered.length} رابط ✓`);
  });
  $("exp-rss")?.addEventListener("click", () => copyText(new URL("./feed.xml", location.href).href, "اتنسخ رابط قناة RSS ✓"));

  /* Official Obtainium (.json) Export for current filtered list */
  $("exp-obt-json")?.addEventListener("click", () => {
    if (!window.RadarExtras || !state.filtered.length) return;
    const payload = window.RadarExtras.buildObtainiumExport(state.filtered, deviceProfile, "Android Radar");
    if (!payload.apps.length) { toast("القائمة الحالية مفيهاش تطبيقات APK قابلة للاستيراد في Obtainium"); return; }
    downloadFile("obtainium-radar-import.json", JSON.stringify(payload, null, 2), "application/json;charset=utf-8");
  });

  /* Curated Obtainium Packs Modal */
  const openPacksModal = () => {
    if (!window.RadarExtras) return;
    const listEl = $("packs-list");
    if (!listEl) return;
    const packs = window.RadarExtras.CURATED_PACKS;
    const catPackRows = state.categories.map((c) => {
      const cnt = state.items.filter((i) => i.has_apk && (i.categories || []).includes(c.id)).length;
      if (!cnt) return "";
      const safeCnt = Math.min(15, cnt);
      return `<div class="cat-pack-row">
        <span><strong>${esc(c.label)}</strong> <span style="color:var(--muted)">(${cnt} APK)</span></span>
        <div class="cat-pack-btns">
          <a class="chip-action" href="./obtainium/${encodeURIComponent(c.id)}.json" download="obtainium-${esc(c.id)}.json">أفضل ${safeCnt}</a>
          ${cnt > 15 ? `<a class="chip-action" href="./obtainium/${encodeURIComponent(c.id)}-full.json" download="obtainium-${esc(c.id)}-full.json">الكل (${cnt})</a>` : ""}
        </div>
      </div>`;
    }).filter(Boolean).join("");
    const catPacksSection = catPackRows
      ? `<div class="packs-sec-title">باقات الأقسام التلقائية (روابط مباشرة من Go)</div>
         <div style="font-size:0.72rem;color:var(--muted);margin-bottom:8px;line-height:1.55">باقة «أفضل 15» آمنة لأي مستخدم بدون GitHub Token. الباقة الكاملة يُفضّل لها تفعيل Token داخل Obtainium لتجنّب سقف 60 طلب/ساعة.</div>
         ${catPackRows}`
      : "";
    listEl.innerHTML = packs.map((p, idx) => {
      const resolved = window.RadarExtras.resolvePackItems(p, state.items);
      const names = resolved.map((x) => x.name).join(" • ");
      return `<div class="pack-card">
        <div class="pack-head">
          <div class="pack-title">${p.icon} ${esc(p.title)}</div>
          <span class="badge active">${resolved.length} تطبيق</span>
        </div>
        <div class="pack-desc">${esc(p.desc)}</div>
        <div class="pack-apps ltr">${esc(names || "جاري تحميل الفهرس...")}</div>
        <button type="button" class="btn btn-primary" data-pack-dl="${idx}" style="width:100%">تنزيل ملف Obtainium (.json) للباقة</button>
      </div>`;
    }).join("") + catPacksSection;
    listEl.querySelectorAll("[data-pack-dl]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const p = packs[Number(btn.dataset.packDl)];
        const resolved = window.RadarExtras.resolvePackItems(p, state.items);
        if (!resolved.length) { toast("انتظر اكتمال تحميل الفهرس أولًا"); return; }
        const payload = window.RadarExtras.buildObtainiumExport(resolved, deviceProfile, p.title);
        downloadFile(`obtainium-${p.id}.json`, JSON.stringify(payload, null, 2), "application/json;charset=utf-8");
      });
    });
    closeOverlay("export-overlay");
    openOverlay("packs-overlay");
  };
  $("exp-packs-btn")?.addEventListener("click", openPacksModal);

  /* Device Profile Modal ("ملف جهازي") */
  const syncDeviceBtnUI = () => {
    const btn = $("device-open-btn");
    if (!btn || !deviceProfile) return;
    btn.classList.toggle("dev-active", deviceProfile.isActive());
    btn.title = `ملف جهازي (${deviceProfile.summaryLabel()})`;
  };
  syncDeviceBtnUI();
  $("device-open-btn")?.addEventListener("click", () => {
    if (!deviceProfile) return;
    const p = deviceProfile.profile;
    if ($("dev-abi")) $("dev-abi").value = p.abi;
    if ($("dev-sdk")) $("dev-sdk").value = String(p.androidSdk || 0);
    if ($("dev-foss")) $("dev-foss").checked = Boolean(p.preferFoss);
    if ($("dev-nogms")) $("dev-nogms").checked = Boolean(p.preferNoGms);
    if ($("dev-universal")) $("dev-universal").checked = Boolean(p.preferUniversal);
    openOverlay("device-overlay");
  });
  $("dev-save-btn")?.addEventListener("click", () => {
    if (!deviceProfile) return;
    deviceProfile.save({
      abi: $("dev-abi")?.value || "auto",
      androidSdk: Number($("dev-sdk")?.value || 0),
      preferFoss: Boolean($("dev-foss")?.checked),
      preferNoGms: Boolean($("dev-nogms")?.checked),
      preferUniversal: Boolean($("dev-universal")?.checked)
    });
    syncDeviceBtnUI();
    closeOverlay("device-overlay");
    renderList();
    toast(`تم حفظ ملف جهازك (${deviceProfile.summaryLabel()}) ✓`);
  });
  $("dev-reset-btn")?.addEventListener("click", () => {
    if (!deviceProfile) return;
    deviceProfile.save({ abi: "auto", androidSdk: 0, preferFoss: true, preferNoGms: false, preferUniversal: false });
    syncDeviceBtnUI();
    closeOverlay("device-overlay");
    renderList();
    toast("تمت إعادة ضبط ملف الجهاز للتلقائي");
  });

  /* Watchlist Backup & Restore */
  $("exp-watch-backup")?.addEventListener("click", () => {
    if (!watchlist || !watchlist.count()) { toast("قائمة المتابعة فاضية حاليًا"); return; }
    downloadFile("radar-watchlist-backup.json", watchlist.exportBackup(), "application/json;charset=utf-8");
  });
  $("imp-watch-backup")?.addEventListener("click", () => $("imp-watch-file")?.click());
  $("imp-watch-file")?.addEventListener("change", async (e) => {
    const file = e.target.files?.[0];
    if (!file || !watchlist) return;
    try {
      const txt = await file.text();
      const res = watchlist.importBackup(txt);
      state.watchUpdates = watchlist.syncWithCatalog(state.items);
      updateFavCounter();
      renderList();
      toast(`تم استيراد ${res.added} تطبيق (الإجمالي ${res.total}) ✓`);
    } catch (err) {
      toast(err.message || "تعذّر قراءة ملف النسخة الاحتياطية");
    } finally {
      e.target.value = "";
    }
  });

  document.querySelectorAll("[data-close]").forEach((b) => b.addEventListener("click", () => closeOverlay(b.dataset.close)));
  document.querySelectorAll(".overlay").forEach((ov) => ov.addEventListener("click", (e) => { if (e.target === ov) closeOverlay(ov.id); }));
  document.addEventListener("keydown", (e) => {
    const lb = $("radar-lightbox");
    if (lb?.classList.contains("open")) {
      if (e.key === "Escape") { closeLightbox(); return; }
      if (e.key === "ArrowLeft") { stepLightbox(1); return; }
      if (e.key === "ArrowRight") { stepLightbox(-1); return; }
    }
    if (e.key === "Escape") { hideAutocomplete(); document.querySelectorAll(".overlay.open").forEach((ov) => closeOverlay(ov.id)); return; }
    // "/" and Ctrl/Cmd+K handled by RadarPalette command palette
  });
}

async function loadSynonyms() {
  if (!searchEngine) return;
  try {
    const res = await fetch("./data/synonyms.json", { cache: "default" });
    if (res.ok) {
      const cfg = await res.json();
      searchEngine.loadSynonyms(cfg);
    }
  } catch {}
}

function updateStatusTimestamp() {
  if (!state.generatedAt) return;
  const el = $("status-text");
  if (!el) return;
  el.textContent = state.offline
    ? `وضع أوفلاين • نسخة ${fmtDate(state.generatedAt)}`
    : `محدّث: ${fmtDate(state.generatedAt)}${state.engine ? ` • ${state.engine}` : ""}`;
}

async function loadData(silent = false, autoMode = false) {
  if (state.isFetching) return;
  state.isFetching = true;
  if (!silent) $("status-text").textContent = "جاري تحميل الفهرس...";
  if (!autoMode) $("list").setAttribute("aria-busy", "true");
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), 12000);
  try {
    let res = await fetch(`./index.min.json?t=${Date.now()}`, { cache: "default", signal: ctrl.signal }).catch(() => null);
    if (!res || !res.ok) res = await fetch(`./apps.json?t=${Date.now()}`, { cache: "no-store", signal: ctrl.signal });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    state.offline = res.headers.get("X-Radar-Offline") === "1" || !navigator.onLine;
    const data = await res.json();
    state.lastFetchAt = Date.now();
    const nextGen = data.generated_at || "";
    if (autoMode && state.generatedAt && nextGen && nextGen === state.generatedAt && state.items.length > 0) {
      updateStatusTimestamp();
      return;
    }
    const rawAndroid = Array.isArray(data.apps) ? data.apps : [];
    state.androidItems = rawAndroid.map((a) => applyCuratedMeta(unpackMinRecord(a)));
    state.appOfTheWeek = data.app_of_the_week || null;
    state.digestUrl = data.digest_url || "./digest/";
    state.exodusActive = Number(data.stats?.exodus_checked_count || 0) > 0;
    if ($("tracker-free-only")) $("tracker-free-only").textContent = state.exodusActive ? "0 متتبّعات / بلا إنترنت" : "بلا صلاحية إنترنت";
    state.items = [...state.androidItems, ...state.windowsItems];
    state.categories = Array.isArray(data.categories) ? data.categories : [];
    state.groups = Array.isArray(data.groups) ? data.groups : [];
    const extraCats = state.curated?.extra_categories || {};
    state.catMap = new Map(state.categories.map((c) => [c.id, c]));
    for (const [k, v] of Object.entries(extraCats)) {
      if (!state.catMap.has(k)) {
        const obj = { id: k, label: v.ar || k, description: v.en || "", type: "app", group_label: "برامج ويندوز وإبداع" };
        state.categories.push(obj);
        state.catMap.set(k, obj);
      }
    }
    state.subcatMap = new Map();
    state.categories.forEach((c) => (c.subcategories || []).forEach((s) => state.subcatMap.set(s.id, s.label)));
    state.engine = data.engine || "";
    state.stats = data.stats || null;
    state.coverage = Array.isArray(data.category_coverage) ? data.category_coverage : [];
    state.generatedAt = data.generated_at || "";
    if (state.activeCat !== "all" && !state.catMap.has(state.activeCat)) state.activeCat = "all";

    if (searchEngine) searchEngine.indexItems(state.items, state.catMap);
    if (watchlist) {
      state.watchUpdates = watchlist.syncWithCatalog(state.items);
      updateFavCounter();
    }

    const itemBySlug = new Map(state.items.map((i) => [(i.full_name || "").toLowerCase(), i]));
    if (state.compare.length) {
      state.compare = state.compare.map((c) => itemBySlug.get((c.full_name || "").toLowerCase()) || c);
      saveCompare();
    }

    const st = data.stats || {};
    animateCounter($("st-total"), state.items.length || st.total || 0);
    animateCounter($("st-apps"), st.apps_count ?? state.androidItems.filter((i) => i.type === "app").length);
    animateCounter($("st-engines"), st.engines_count ?? state.items.filter((i) => i.type === "engine").length);
    animateCounter($("st-cats"), st.categories_count ?? state.categories.length);
    $("status-text").textContent = state.offline
      ? `وضع أوفلاين • نسخة ${fmtDate(data.generated_at)}`
      : `محدّث: ${fmtDate(data.generated_at)}${state.engine ? ` • ${state.engine}` : ""}`;

    populateLanguages();
    populateSubcategories();
    renderFreshStrip();
    renderBentoTrending();
    renderCoverageAnalytics();
    window.RadarCanvas?.updateItems(state.items);
    setActiveType(state.activeType, true);
    renderEngineInfo();
    renderCatTrigger();
    renderCatsHub();
    updateFilterUI();
    renderList();

    if (state.pendingCompare.length >= 2) {
      const found = state.pendingCompare.map((s) => itemBySlug.get(s)).filter(Boolean);
      state.pendingCompare = [];
      if (found.length >= 2) { state.compare = found.slice(0, 3); saveCompare(); renderList(); openCompareModal(); }
    }
    if (state.pendingRepo) {
      const target = itemBySlug.get(state.pendingRepo);
      state.pendingRepo = "";
      if (target) openDetail(target);
    }
    if (silent) toast(autoMode ? "تم تحديث الفهرس تلقائيًا بأحدث بيانات ✓" : "تم تحديث الفهرس بأحدث بيانات ✓");
  } catch (err) {
    if (!autoMode) $("status-text").textContent = "تعذّر تحميل الفهرس";
    if (!state.items.length) {
      const msg = err.name === "AbortError" ? "انتهت مهلة الاتصال بملف apps.json." : `الخطأ: ${esc(err.message || "غير معروف")}`;
      $("list").innerHTML = `<div class="empty">تعذّر تحميل ملف <strong>apps.json</strong> حاليًا.<br>${msg}<br><button type="button" class="more-btn" id="retry-load" style="margin-top:12px">إعادة المحاولة</button></div>`;
      $("retry-load")?.addEventListener("click", () => loadData(false));
    } else if (!autoMode) {
      toast("تعذّر التحديث حاليًا — شغال على النسخة المحفوظة");
    }
  } finally {
    clearTimeout(timer);
    state.isFetching = false;
    $("list").setAttribute("aria-busy", "false");
  }
}

function setupAutoRefresh() {
  const CHECK_INTERVAL_MS = 15 * 60 * 1000;
  const STALE_RETRY_MS = 5 * 60 * 1000;
  const maybeRefresh = () => {
    if (document.hidden || !navigator.onLine || state.isFetching) return;
    const sinceFetch = Date.now() - (state.lastFetchAt || 0);
    const genTs = state.generatedAt ? new Date(state.generatedAt).getTime() : 0;
    const isIndexDue = genTs > 0 && (Date.now() - genTs) > 3 * 3600 * 1000;
    const waitMs = isIndexDue ? STALE_RETRY_MS : CHECK_INTERVAL_MS;
    if (sinceFetch >= waitMs) loadData(true, true);
  };
  document.addEventListener("visibilitychange", () => {
    if (!document.hidden) { updateStatusTimestamp(); maybeRefresh(); }
  });
  window.addEventListener("focus", () => {
    updateStatusTimestamp(); maybeRefresh();
  });
  setInterval(() => {
    if (!document.hidden) { updateStatusTimestamp(); maybeRefresh(); }
  }, 60 * 1000);
}

function applyCuratedMeta(a) {
  const cm = state.curated;
  if (!cm || !a) return a;
  const origName = a.name || "";
  const dispName = cm.display_names?.[a.id] || origName;
  const arDesc = cm.arabic_descriptions?.[dispName] || cm.arabic_descriptions?.[origName] || a.ar || "";
  return { ...a, _origName: origName, name: dispName, ar: arDesc };
}

async function loadCuratedAndWindows() {
  try {
    const [cRes, wRes] = await Promise.all([
      fetch("./data/curated_meta.json", { cache: "default" }).catch(() => null),
      fetch("./data/windows.json", { cache: "default" }).catch(() => null)
    ]);
    if (cRes && cRes.ok) {
      state.curated = await cRes.json();
      state.localIconSet = new Set(Array.isArray(state.curated.local_icons) ? state.curated.local_icons : []);
    }
    if (wRes && wRes.ok) {
      const wd = await wRes.json();
      state.windowsItems = Array.isArray(wd.apps) ? wd.apps : [];
    }
  } catch {}
}

async function loadAlternativesData() {
  try {
    const res = await fetch("./data/alternatives.json", { cache: "default" });
    if (res.ok) {
      const cfg = await res.json();
      state.alternatives = Array.isArray(cfg.targets) ? cfg.targets : [];
      renderAlternativesShowcase();
    }
  } catch {}
}

async function init() {
  injectRadar2Styles();
  window.RadarI18N?.apply(window.RadarI18N.getLang());
  try { applyTheme(localStorage.getItem(THEME_KEY) || "obsidian"); } catch { applyTheme("obsidian"); }
  try { state.compact = localStorage.getItem(VIEW_KEY) === "compact"; $("view-label").textContent = state.compact ? "قائمة" : "شبكة"; } catch {}
  state.compare = loadCompare();
  readUrlState();
  updateFavCounter();
  renderCompareDock();
  setupLinks();
  bindEvents();
  registerSW();
  await Promise.all([loadSynonyms(), loadAlternativesData(), loadCuratedAndWindows()]);
  window.RadarSpotlight?.init();
  window.RadarCardsFX?.initTilt();
  window.RadarScrollFX?.init();
  window.RadarMagnetic?.init();
  window.RadarCanvas?.init(state.items, openDetail);
  window.RadarSheetFX?.bindDragDismiss("detail-overlay", () => closeOverlay("detail-overlay"));
  window.RadarSheetFX?.bindDragDismiss("cats-overlay", () => closeOverlay("cats-overlay"));
  window.RadarSheetFX?.bindDragDismiss("compare-overlay", () => closeOverlay("compare-overlay"));
  window.RadarPalette?.init({
    esc, searchEngine, getItems: () => state.items, openDetail,
    applyQuery: (q) => { $("search").value = q; $("clear-search").classList.add("show"); state.liveMode = false; state.visibleLimit = 24; renderList(); }
  });
  setupAutoRefresh();
  loadData(false);
}

init();
