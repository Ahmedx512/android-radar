const FAV_KEY = "open_radar_favorites_v2";
const THEME_KEY = "open_radar_theme_v1";
const VIEW_KEY = "open_radar_view_v1";
const THEMES = ["obsidian", "emerald", "violet"];
const THEME_LABELS = { obsidian: "أزرق أوبسيديان", emerald: "زمردي فخم", violet: "بنفسجي سيبراني" };
const THEME_COLORS = { obsidian: "#050811", emerald: "#040d0a", violet: "#090612" };
const LANG_COLORS = {
  Kotlin: "#A97BFF", Java: "#B07219", Python: "#3572A5", Dart: "#00B4AB",
  Rust: "#DEA584", "C++": "#F34B7D", C: "#94a3b8", JavaScript: "#F1E05A",
  TypeScript: "#3178C6", Go: "#00ADD8", Shell: "#89E051", HTML: "#E34C26",
  CSS: "#8b5cf6", Smali: "#10B981", "Jupyter Notebook": "#DA5B0B", Swift: "#F05138"
};
const AR_LIVE_MAP = [
  ["هندسة عكسية", "android reverse engineering apk"],
  ["هندسه عكسيه", "android reverse engineering apk"],
  ["تفكيك تطبيقات", "apk decompiler smali"],
  ["مدير ملفات", "android file manager"],
  ["ذكاء اصطناعي", "android edge ai llm"],
  ["كلمات مرور", "android password manager"],
  ["قراءات", "quran qiraat"], ["تجويد", "quran tajweed"],
  ["تلاوة", "quran speech recognition asr"], ["قرآن", "quran android"], ["قران", "quran android"],
  ["مانهوا", "android manhwa reader"], ["مانجا", "android manga reader"],
  ["روايات", "android light novel reader"], ["ملفات", "android file manager"],
  ["أذكار", "adhkar muslim android"], ["اذكار", "adhkar muslim android"],
  ["حديث", "hadith android"], ["صلاة", "muslim prayer times android"], ["ديني", "islamic android"],
  ["إنتاجية", "android productivity app"], ["انتاجية", "android productivity app"],
  ["ملاحظات", "android markdown notes"], ["فيديو", "android video player open source"],
  ["صوت", "android music player open source"], ["خصوصية", "android privacy firewall"],
  ["أمان", "android security open source"], ["تحديثات", "android app updater github"],
  ["تفكيك", "apk decompiler"]
];

const state = {
  items: [], categories: [], catMap: new Map(), engine: "", stats: null,
  activeCat: "all", catModalType: "all", activeType: "all", activeLang: "all",
  activeTopic: "", hotOnly: false, apkOnly: false, scoreOnly: false, compact: false,
  liveMode: false, liveQuery: "", liveUsedQuery: "", liveItems: [],
  filtered: [], visibleLimit: 24,
  offline: !navigator.onLine, swReady: false, installPrompt: null, pendingRepo: ""
};

const $ = (id) => document.getElementById(id);
const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const safeUrl = (u) => (typeof u === "string" && u.startsWith("https://") ? u : "#");
const fmtNum = (n) => {
  const v = Number(n || 0);
  return v >= 1000 ? `${(v / 1000).toFixed(v >= 10000 ? 0 : 1).replace(/\.0$/, "")}k` : String(v);
};
const fmtDate = (iso) => {
  if (!iso) return "غير معروف";
  const d = new Date(iso);
  if (isNaN(d)) return "غير معروف";
  const days = Math.floor((Date.now() - d.getTime()) / 86400000);
  if (days <= 0) return "اليوم";
  if (days === 1) return "أمس";
  if (days < 30) return `منذ ${days} يوم`;
  return d.toLocaleDateString("ar-EG", { year: "numeric", month: "short", day: "numeric" });
};

function catIcon(cat) {
  if (!cat || cat.id === "all") return "🧭";
  const s = `${cat.id || ""} ${cat.label || ""}`.toLowerCase();
  if (/reverse|decomp|smali|هندسة|تفكيك/.test(s)) return "🛠️";
  if (/tajweed|qiraat|تجويد|قراءات/.test(s)) return "🎙️";
  if (/quran|قرآن|قران/.test(s)) return "📖";
  if (/islam|muslim|hadith|adhkar|إسلام|أذكار|ديني/.test(s)) return "🕌";
  if (/manga|manhwa|novel|comic|مانجا|مانهوا|روايات/.test(s)) return "📚";
  if (/file|storage|ملفات/.test(s)) return "📁";
  if (/ai|llm|ml|nlp|ذكاء/.test(s)) return "🤖";
  if (/privac|secur|fire|vpn|net|خصوصية|أمان/.test(s)) return "🛡️";
  if (/media|video|music|audio|فيديو|صوت|وسائط/.test(s)) return "🎬";
  if (/prod|note|task|إنتاجية|ملاحظات/.test(s)) return "⚡";
  if (/store|update|foss|متجر|تحديث/.test(s)) return "📦";
  return cat.type === "engine" ? "⚙️" : "📱";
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
  return `<div class="score-track" aria-label="تقييم الرادار ${s} من 100"><div class="score-fill ${scoreTier(s)}" style="width:${s}%"></div></div>`;
}

function toast(msg) {
  const el = document.createElement("div");
  el.className = "toast";
  el.textContent = msg;
  $("toast-wrap").appendChild(el);
  setTimeout(() => { el.style.opacity = "0"; el.style.transition = "opacity 0.2s"; setTimeout(() => el.remove(), 220); }, 2300);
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

function loadFavs() {
  try { const p = JSON.parse(localStorage.getItem(FAV_KEY) || "[]"); return Array.isArray(p) ? p : []; }
  catch { return []; }
}
function saveFavs(list) {
  try { localStorage.setItem(FAV_KEY, JSON.stringify(list)); } catch {}
  $("fav-count").textContent = list.length;
}
const isFav = (fn) => loadFavs().some((f) => f.full_name === fn);
function toggleFav(item) {
  if (!item?.full_name) return;
  const favs = loadFavs();
  const idx = favs.findIndex((f) => f.full_name === item.full_name);
  if (idx >= 0) { favs.splice(idx, 1); toast("اتشال من المفضلة"); }
  else { favs.unshift(item); toast("اتحفظ في المفضلة ★"); }
  saveFavs(favs);
  renderList();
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
  const t = encodeURIComponent("اقتراح إضافة مشروع: ");
  const b = encodeURIComponent("رابط المستودع على GitHub:\nالتصنيف المقترح:\nنوعه (تطبيق APK / محرك):\nوصف مختصر:");
  ["suggest-top", "info-suggest-link"].forEach((id) => ($(id).href = `https://github.com/${slug}/issues/new?title=${t}&body=${b}`));
  $("info-repo-link").href = `https://github.com/${slug}`;
}

/* URL Deep Linking */
function readUrlState() {
  try {
    const sp = new URLSearchParams(location.search);
    const cat = sp.get("cat");
    const type = sp.get("type");
    const q = sp.get("q");
    const sort = sp.get("sort");
    const lang = sp.get("lang");
    const topic = sp.get("topic");
    const repo = sp.get("repo");
    if (cat) state.activeCat = cat;
    if (type && ["all", "app", "engine", "favorites"].includes(type)) state.activeType = type;
    if (q) { $("search").value = q; $("clear-search").classList.add("show"); }
    if (sort && $("sort")?.querySelector(`option[value="${CSS.escape(sort)}"]`)) $("sort").value = sort;
    if (lang) state.activeLang = lang;
    if (topic) state.activeTopic = topic;
    if (repo) state.pendingRepo = repo.toLowerCase();
  } catch {}
}

function syncUrlState() {
  try {
    const sp = new URLSearchParams();
    const q = $("search").value.trim();
    const sort = $("sort")?.value || "score";
    if (state.activeCat !== "all") sp.set("cat", state.activeCat);
    if (state.activeType !== "all") sp.set("type", state.activeType);
    if (q) sp.set("q", q);
    if (sort !== "score") sp.set("sort", sort);
    if (state.activeLang !== "all") sp.set("lang", state.activeLang);
    if (state.activeTopic) sp.set("topic", state.activeTopic);
    const qs = sp.toString();
    const next = `${location.pathname}${qs ? `?${qs}` : ""}${location.hash}`;
    if (`${location.pathname}${location.search}${location.hash}` !== next) {
      history.replaceState(null, "", next);
    }
  } catch {}
}

/* Offline PWA & Service Worker */
function registerSW() {
  window.addEventListener("beforeinstallprompt", (e) => {
    e.preventDefault();
    state.installPrompt = e;
    renderEngineInfo();
  });
  window.addEventListener("appinstalled", () => {
    state.installPrompt = null;
    renderEngineInfo();
    toast("تم تثبيت رادار المصادر المفتوحة على جهازك ✓");
  });
  window.addEventListener("offline", () => {
    state.offline = true;
    renderBanner();
    toast("انقطع الإنترنت — شغال على النسخة المحفوظة");
  });
  window.addEventListener("online", () => {
    state.offline = false;
    toast("رجع الإنترنت — جاري تحديث الفهرس...");
    loadData(true);
  });

  if (!("serviceWorker" in navigator)) return;
  navigator.serviceWorker.register("./sw.js", { scope: "./" }).then((reg) => {
    state.swReady = true;
    renderEngineInfo();
    reg.addEventListener("updatefound", () => {
      const nw = reg.installing;
      nw?.addEventListener("statechange", () => {
        if (nw.state === "installed" && navigator.serviceWorker.controller) {
          toast("تم تجهيز تحديث جديد للرادار ✓");
        }
      });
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
  } catch {
    location.reload();
  }
}

function renderEngineInfo() {
  const sheet = $("info-overlay")?.querySelector(".sheet");
  if (!sheet) return;
  const st = state.stats || {};
  const sec = Number(st.duration_ms || 0) > 0 ? `${(Number(st.duration_ms) / 1000).toFixed(1)}s` : "-";
  let zone = $("engine-info-zone");
  if (!zone) {
    zone = document.createElement("div");
    zone.className = "sheet-section";
    zone.id = "engine-info-zone";
    sheet.appendChild(zone);
  }
  const pwaText = state.swReady ? (state.offline ? "وضع أوفلاين نشط" : "جاهز للعمل بدون إنترنت ✓") : "جاري التجهيز...";
  zone.innerHTML = `
    <h3>محرك الجمع والوضع الأوفلاين (${esc(state.engine || "radar")})</h3>
    <div class="sheet-stats">
      <div class="mini-stat"><strong class="ltr">${esc(st.avg_score ?? "-")}</strong><span>متوسط التقييم</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(sec)}</strong><span>زمن المسح</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(st.etag_hits ?? 0)} / ${esc(st.api_calls ?? 0)}</strong><span>ETag 304 / API</span></div>
    </div>
    <div style="font-size:0.78rem;color:var(--text-soft);margin:8px 0">حالة PWA: <strong style="color:var(--hot)">${pwaText}</strong></div>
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

const catCount = (cid) => (cid === "all" ? state.items.length : state.items.filter((i) => (i.categories || []).includes(cid)).length);

function renderCatTrigger() {
  const ico = $("cat-trigger-ico"), title = $("cat-trigger-title"), sub = $("cat-trigger-sub");
  if (state.liveMode) {
    ico.textContent = "⚡";
    title.textContent = `بحث حي: ${state.liveQuery}`;
    sub.textContent = `${state.liveItems.length} نتيجة مباشرة من GitHub — اضغط للتصنيفات`;
    return;
  }
  if (state.activeCat === "all") {
    ico.textContent = "🧭";
    title.textContent = `كل التصنيفات (${state.categories.length})`;
    sub.textContent = "اضغط لعرض كل الأقسام في شبكة واضحة";
    return;
  }
  const c = state.catMap.get(state.activeCat);
  ico.textContent = catIcon(c);
  title.textContent = c ? `${c.label} (${catCount(c.id)})` : state.activeCat;
  sub.textContent = c?.description || "اضغط لتغيير القسم";
}

function renderCatsHub() {
  const filtered = state.categories.filter((c) => state.catModalType === "all" || c.type === state.catModalType);
  const cards = [];
  if (state.catModalType === "all") {
    cards.push({ id: "all", label: "كل التصنيفات", description: "عرض جميع التطبيقات والمحركات في الفهرس", type: "all" });
  }
  cards.push(...filtered);
  $("cats-subtitle").textContent = `${filtered.length} قسم متاح — اختار أي قسم لعرض مشاريعه`;
  $("cats-grid").innerHTML = cards.map((c) => {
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
  }).join("");
}

function updateFilterUI() {
  const n = (state.activeLang !== "all" ? 1 : 0) + (state.hotOnly ? 1 : 0) + (state.apkOnly ? 1 : 0) + (state.scoreOnly ? 1 : 0) + (state.activeTopic ? 1 : 0);
  const badge = $("filter-count");
  if (badge) { badge.hidden = n === 0; badge.textContent = n ? `(${n})` : ""; }
  const rst = $("reset-filters");
  if (rst) rst.hidden = n === 0 && ($("sort")?.value || "score") === "score";
}

function resetFilters(silent = false) {
  state.activeLang = "all"; state.hotOnly = false; state.apkOnly = false; state.scoreOnly = false; state.activeTopic = "";
  $("lang-filter").value = "all";
  $("sort").value = "score";
  ["hot-only", "apk-only", "score-only"].forEach((id) => $(id)?.classList.remove("active"));
  state.visibleLimit = 24;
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
  if (!skipRender) { renderCatTrigger(); renderList(); }
}

/* Smart Local Multi-Token + Arabic Search */
function buildSearchIndex(items) {
  items.forEach((a) => {
    const catLabels = (a.categories || []).map((cid) => state.catMap.get(cid)?.label || cid).join(" ");
    a._hay = `${a.name} ${a.full_name} ${a.description} ${a.language} ${(a.topics || []).join(" ")} ${catLabels}`.toLowerCase();
  });
}

function matchesQuery(item, rawQuery) {
  const q = rawQuery.trim().toLowerCase();
  if (!q) return true;
  const hay = item._hay || `${item.name} ${item.full_name} ${item.description} ${item.language} ${(item.topics || []).join(" ")}`.toLowerCase();
  const tokens = q.split(/\s+/).filter(Boolean);
  if (tokens.every((t) => hay.includes(t))) return true;
  const translated = translateArabicQuery(q).toLowerCase();
  if (translated !== q) {
    const enTokens = translated.split(/\s+/).filter((t) => t.length > 2 && t !== "android" && t !== "open" && t !== "source" && t !== "app");
    if (enTokens.length && enTokens.some((t) => hay.includes(t))) return true;
  }
  return false;
}

function countGlobalMatches(q) {
  if (!q) return 0;
  let c = 0;
  for (const item of state.items) {
    if (matchesQuery(item, q)) c++;
  }
  return c;
}

function searchEverywhere() {
  state.liveMode = false;
  state.activeCat = "all";
  setActiveType("all", true);
  resetFilters(true);
  renderCatTrigger();
  renderCatsHub();
  renderList();
  toast("تم عرض النتائج من كل الأقسام ✓");
}

function renderBanner() {
  const b = $("banner");
  if (state.offline) {
    b.hidden = false; b.className = "banner live";
    b.innerHTML = `<span>وضع أوفلاين — تتصفح آخر فهرس محفوظ (${state.items.length} مشروع)</span><button type="button" class="chip-action" id="offline-retry">تحديث</button>`;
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
  if (state.activeTopic) {
    b.hidden = false; b.className = "banner topic";
    b.innerHTML = `<span>تصفية بالوسم: <strong class="ltr">#${esc(state.activeTopic)}</strong> (${state.filtered.length})</span><button type="button" class="chip-action" id="clear-topic">إلغاء</button>`;
    $("clear-topic").addEventListener("click", () => { state.activeTopic = ""; state.visibleLimit = 24; updateFilterUI(); renderList(); });
    return;
  }
  if (state.activeCat !== "all" && state.activeType !== "favorites") {
    const c = state.catMap.get(state.activeCat);
    b.hidden = false; b.className = "banner";
    b.innerHTML = `<span><strong>${esc(c?.label || state.activeCat)}</strong> — ${state.filtered.length} نتيجة</span><button type="button" class="chip-action" id="clear-cat">عرض كل الأقسام</button>`;
    $("clear-cat").addEventListener("click", () => { state.activeCat = "all"; state.visibleLimit = 24; renderCatTrigger(); renderCatsHub(); renderList(); });
    return;
  }
  const st = state.stats;
  if (state.activeType !== "favorites" && st && (Number(st.avg_score) > 0 || Number(st.duration_ms) > 0)) {
    const sec = Number(st.duration_ms || 0) > 0 ? `${(Number(st.duration_ms) / 1000).toFixed(1)}s` : "";
    b.hidden = false; b.className = "banner engine-bar";
    b.innerHTML = `<span>محرك <strong class="ltr">${esc(state.engine || "radar")}</strong></span><div class="engine-pills">${Number(st.avg_score) > 0 ? `<span class="engine-pill">avg ${esc(st.avg_score)}/100</span>` : ""}${sec ? `<span class="engine-pill">${esc(sec)}</span>` : ""}<span class="engine-pill">304: ${esc(st.etag_hits ?? 0)}</span></div>`;
    return;
  }
  b.hidden = true;
}

function computeFiltered() {
  if (state.liveMode) {
    return state.liveItems.filter((a) => (!state.hotOnly || a.activity_status === "hot") && (state.activeLang === "all" || a.language === state.activeLang));
  }
  const q = $("search").value.trim();
  const sortBy = $("sort")?.value || "score";
  const base = state.activeType === "favorites" ? loadFavs() : state.items;
  const res = base.filter((a) => {
    if (state.activeType === "app" && a.type !== "app") return false;
    if (state.activeType === "engine" && a.type !== "engine") return false;
    if (state.activeType !== "favorites" && state.activeCat !== "all" && !(a.categories || []).includes(state.activeCat)) return false;
    if (state.activeLang !== "all" && a.language !== state.activeLang) return false;
    if (state.hotOnly && a.activity_status !== "hot") return false;
    if (state.apkOnly && !a.has_apk) return false;
    if (state.scoreOnly && Number(a.radar_score || 0) < 70) return false;
    if (state.activeTopic && !(a.topics || []).includes(state.activeTopic)) return false;
    return matchesQuery(a, q);
  });
  res.sort((a, b) => {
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
    return ((b.pinned ? 1 : 0) - (a.pinned ? 1 : 0)) || (b.release_date || b.pushed_at || "").localeCompare(a.release_date || a.pushed_at || "");
  });
  return res;
}

const actBadge = (s) => (s === "hot" ? { text: "نشط جدًا", cls: "hot" } : s === "active" ? { text: "نشط", cls: "active" } : { text: "مستقر", cls: "steady" });

function renderEmptyState() {
  const list = $("list");
  $("more-wrap").hidden = true;
  if (state.activeType === "favorites") {
    list.innerHTML = `<div class="empty">المفضلة فاضية لسه.<br>اضغط النجمة على أي تطبيق أو محرك عشان تحفظه هنا.</div>`;
    return;
  }
  const q = $("search").value.trim();
  const isScoped = state.activeCat !== "all" || state.activeType !== "all" || state.activeLang !== "all" || state.hotOnly || state.apkOnly || state.scoreOnly || Boolean(state.activeTopic);
  const globalHits = !state.liveMode && q && isScoped ? countGlobalMatches(q) : 0;

  let actions = "";
  if (globalHits > 0) {
    actions += `<button type="button" class="btn btn-primary" id="search-everywhere">عرض ${globalHits} نتيجة في كل الأقسام</button>`;
  } else if (isScoped && !q) {
    actions += `<button type="button" class="btn btn-primary" id="search-everywhere">إعادة ضبط الأقسام والفلاتر</button>`;
  }
  if (q && !state.offline) {
    actions += `<button type="button" class="btn ${globalHits > 0 ? "" : "btn-primary"}" id="empty-live-btn">بحث حي في GitHub عن "${esc(q.slice(0, 22))}"</button>`;
  }

  list.innerHTML = `<div class="empty">
    ${globalHits > 0
      ? `مفيش نتائج لـ <strong>${esc(q)}</strong> داخل القسم أو الفلتر الحالي — لكن لقينا <strong>${globalHits}</strong> نتيجة مطابقة في باقي الفهرس!`
      : `مفيش نتائج مطابقة في الفهرس المحفوظ${q ? ` لـ <strong>${esc(q)}</strong>` : ""}.`}
    ${actions ? `<div style="display:flex;flex-wrap:wrap;gap:8px;justify-content:center;margin-top:14px">${actions}</div>` : ""}
  </div>`;
  $("search-everywhere")?.addEventListener("click", searchEverywhere);
  $("empty-live-btn")?.addEventListener("click", runLiveSearch);
}

function renderList() {
  state.filtered = computeFiltered();
  syncUrlState();
  renderBanner();
  const list = $("list");
  list.classList.toggle("compact", state.compact);
  if (!state.filtered.length) { renderEmptyState(); return; }

  const slice = state.filtered.slice(0, state.visibleLimit);
  list.innerHTML = slice.map((a, idx) => {
    const act = actBadge(a.activity_status);
    const saved = isFav(a.full_name);
    const owner = a.owner || (a.full_name || "G").split("/")[0];
    const init = (a.name || owner || "R").charAt(0).toUpperCase();
    const avatar = `https://github.com/${encodeURIComponent(owner)}.png?size=84`;
    const color = LANG_COLORS[a.language] || "var(--accent)";
    const pText = a.has_apk ? "تحميل APK" : a.has_release ? "آخر إصدار" : "فتح المشروع";
    const topics = (a.topics || []).slice(0, 3).map((t) => `<button type="button" class="topic-chip ltr" data-topic="${esc(t)}">#${esc(t)}</button>`).join("");
    return `<article class="card"><div>
      <div class="card-top">
        <div class="card-identity" data-detail="${idx}">
          <div class="avatar-box" data-initial="${esc(init)}"><img src="${esc(avatar)}" alt="" loading="lazy" referrerpolicy="no-referrer" /></div>
          <div class="title-group"><h2 class="app-title ltr">${esc(a.name)}</h2><div class="repo-sub ltr">${esc(a.full_name)}</div></div>
        </div>
        <button type="button" class="fav-btn ${saved ? "saved" : ""}" data-fav="${idx}" aria-label="حفظ في المفضلة">
          <svg viewBox="0 0 24 24" fill="${saved ? "currentColor" : "none"}" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>
        </button>
      </div>
      <div class="badges">
        ${scoreBadge(a)}
        <span class="badge ${act.cls}"><span class="dot"></span>${act.text}</span>
        ${a.type === "engine" ? `<span class="badge engine">محرك / تقنية</span>` : `<span class="badge active">APK جاهز</span>`}
        ${a.pinned ? `<span class="badge pin">مثبّت</span>` : ""}${a.prerelease ? `<span class="badge warn">تجريبي</span>` : ""}
      </div>
      ${scoreBar(a)}
      <p class="desc" dir="auto">${esc(a.description || "لا يوجد وصف متاح على GitHub.")}</p>
    </div><div>
      <div class="meta-strip">
        <span class="meta-chip ltr">★ ${fmtNum(a.stars)}</span>
        <span class="meta-chip ltr">${esc(a.tag || "source")}</span>
        <span class="meta-chip">${esc(fmtDate(a.release_date || a.pushed_at))}</span>
        ${a.language ? `<span class="meta-chip ltr"><span class="lang-dot" style="background:${color}"></span>${esc(a.language)}</span>` : ""}
        ${a.apk_size_mb > 0 ? `<span class="meta-chip ltr">${esc(a.apk_size_mb)} MB</span>` : ""}
      </div>
      ${topics ? `<div class="topics-row">${topics}</div>` : ""}
      <div class="card-actions">
        <a class="btn btn-primary" href="${esc(safeUrl(a.primary_url || a.html_url))}" target="_blank" rel="noopener">${pText}</a>
        <button type="button" class="btn" data-copy="${idx}">${a.has_apk ? "Obtainium" : "نسخ الرابط"}</button>
        <button type="button" class="btn btn-icon" data-detail="${idx}" aria-label="التفاصيل">•••</button>
      </div>
    </div></article>`;
  }).join("");

  list.querySelectorAll(".avatar-box img").forEach((img) => {
    img.addEventListener("error", () => { if (img.parentElement) img.parentElement.textContent = img.parentElement.dataset.initial || "R"; }, { once: true });
  });
  const rem = state.filtered.length - slice.length;
  $("more-wrap").hidden = rem <= 0;
  if (rem > 0) $("more-btn").textContent = `عرض المزيد (${rem} متبقي)`;
}

function openOverlay(id) { $(id).classList.add("open"); document.body.classList.add("modal-open"); }
function closeOverlay(id) { $(id).classList.remove("open"); if (!document.querySelector(".overlay.open")) document.body.classList.remove("modal-open"); }

function openDetail(item) {
  if (!item) return;
  const owner = item.owner || (item.full_name || "G").split("/")[0];
  const init = (item.name || owner || "R").charAt(0).toUpperCase();
  const baseUrl = safeUrl(item.html_url);
  const atomUrl = baseUrl === "#" ? "#" : `${baseUrl}/releases.atom`;
  const radarShareUrl = `${location.origin}${location.pathname}?repo=${encodeURIComponent(item.full_name || "")}`;
  const assets = Array.isArray(item.assets) ? item.assets : [];
  const sc = Math.min(100, Math.max(0, Number(item.radar_score || 0)));
  const scoreHtml = sc > 0 ? `
    <div class="score-box">
      <div class="score-box-head">
        <span>تقييم الرادار (Radar Score)</span>
        <span class="score-box-num ltr">${sc}/100${item.score_label ? ` • ${esc(item.score_label)}` : ""}</span>
      </div>
      <div class="score-track" style="margin:0 0 6px"><div class="score-fill ${scoreTier(sc)}" style="width:${sc}%"></div></div>
      <div class="score-box-note">حداثة الإصدار (30) • جاهزية APK/الإصدار (25) • النجوم والـ Forks (25) • الوصف والرخصة والوسوم (20)</div>
    </div>` : "";
  const assetsHtml = assets.length
    ? assets.map((v) => `<div class="asset-row"><span class="asset-name ltr">${esc(v.name)}</span><div class="asset-meta"><span class="asset-size ltr">${esc(v.size_mb)} MB</span><a class="btn btn-primary" style="height:30px;padding:0 10px" href="${esc(safeUrl(v.url))}" target="_blank" rel="noopener">تحميل</a></div></div>`).join("")
    : `<div style="font-size:0.8rem;color:var(--muted)">مفيش ملفات محفوظة حاليًا — جرّب الفحص اللحظي تحت.</div>`;
  const cats = (item.categories || []).map((cid) => `<span class="badge active">${esc(state.catMap.get(cid)?.label || cid)}</span>`).join("");
  const box = $("detail-content");
  box.innerHTML = `
    <div class="sheet-head">
      <div style="display:flex;gap:12px;align-items:center;min-width:0">
        <div class="avatar-box" style="width:52px;height:52px;border-radius:14px" data-initial="${esc(init)}"><img src="https://github.com/${encodeURIComponent(owner)}.png?size=96" alt="" referrerpolicy="no-referrer" /></div>
        <div style="min-width:0"><h2 class="sheet-title ltr" id="sheet-title">${esc(item.name)}</h2><div class="repo-sub ltr">${esc(item.full_name)}</div></div>
      </div>
      <button type="button" class="icon-btn" id="detail-close" aria-label="إغلاق">×</button>
    </div>
    <div class="badges">${cats || `<span class="badge steady">نتيجة بحث حي</span>`}${item.license ? `<span class="badge pin ltr">${esc(item.license)}</span>` : ""}</div>
    <p style="font-size:0.86rem;line-height:1.7;color:var(--text-soft);margin:8px 0 0" dir="auto">${esc(item.description || "لا يوجد وصف متاح.")}</p>
    ${scoreHtml}
    <div class="sheet-stats">
      <div class="mini-stat"><strong class="ltr">★ ${Number(item.stars || 0).toLocaleString("en-US")}</strong><span>نجوم</span></div>
      <div class="mini-stat"><strong class="ltr">${Number(item.forks || 0).toLocaleString("en-US")}</strong><span>Forks</span></div>
      <div class="mini-stat"><strong class="ltr">${esc(item.tag || "source")}</strong><span>آخر إصدار</span></div>
    </div>
    <div class="btn-grid">
      <a class="btn btn-primary" href="${esc(safeUrl(item.primary_url || item.html_url))}" target="_blank" rel="noopener">${item.has_apk ? "تحميل أفضل APK" : "فتح الإصدار"}</a>
      <a class="btn" href="${esc(baseUrl)}" target="_blank" rel="noopener">صفحة GitHub</a>
      <button type="button" class="btn" id="d-copy-obt">نسخ لـ Obtainium</button>
      <button type="button" class="btn" id="d-copy-atom">نسخ Atom Feed</button>
      <button type="button" class="btn" id="d-share">مشاركة رابط الرادار</button>
      <button type="button" class="btn" id="d-check-live">فحص آخر إصدار الآن</button>
    </div>
    <div id="live-release-zone"></div>
    <div class="sheet-section"><h3>ملفات الإصدار (${assets.length})</h3>${assetsHtml}</div>
    <div class="sheet-section"><h3>معلومات النشاط</h3><div style="font-size:0.79rem;color:var(--muted);display:flex;justify-content:space-between;flex-wrap:wrap;gap:6px">
      <span>آخر إصدار: <strong style="color:var(--text)">${esc(fmtDate(item.release_date))}</strong></span>
      <span>تحديث الكود: <strong style="color:var(--text)">${esc(fmtDate(item.pushed_at))}</strong></span>
      <span>Issues: <strong class="ltr" style="color:var(--text)">${esc(item.open_issues ?? 0)}</strong></span>
    </div></div>`;
  const img = box.querySelector(".avatar-box img");
  img?.addEventListener("error", () => { img.parentElement.textContent = img.parentElement.dataset.initial || "R"; }, { once: true });
  $("detail-close").addEventListener("click", () => closeOverlay("detail-overlay"));
  $("d-copy-obt").addEventListener("click", () => copyText(baseUrl, "اتنسخ رابط Obtainium ✓"));
  $("d-copy-atom").addEventListener("click", () => copyText(atomUrl, "اتنسخ رابط Atom Feed ✓"));
  $("d-share").addEventListener("click", async () => {
    const shareUrl = item.full_name ? radarShareUrl : baseUrl;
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
    const apkHtml = apks.slice(0, 4).map((a) => `<div class="asset-row" style="margin-top:6px"><span class="asset-name ltr">${esc(a.name)}</span><div class="asset-meta"><span class="asset-size ltr">${((a.size || 0) / 1048576).toFixed(1)} MB</span><a class="btn btn-primary" style="height:28px;padding:0 9px" href="${esc(safeUrl(a.browser_download_url))}" target="_blank" rel="noopener">APK</a></div></div>`).join("");
    zone.innerHTML = `<div class="live-box"><strong style="color:var(--hot)">أحدث إصدار حي: <span class="ltr">${esc(rel.tag_name || "latest")}</span></strong> (${esc(fmtDate(rel.published_at))})${apkHtml}<div style="margin-top:8px" dir="auto">${esc((rel.body || "لا توجد ملاحظات إصدار.").slice(0, 700))}</div></div>`;
  } catch { zone.innerHTML = `<div class="live-box">تعذّر الفحص اللحظي حاليًا. تأكد من الإنترنت وجرّب تاني.</div>`; }
  finally { btn.disabled = false; btn.textContent = "فحص آخر إصدار الآن"; }
}

function translateArabicQuery(raw) {
  let out = raw, changed = false;
  for (const [ar, en] of AR_LIVE_MAP) {
    if (out.includes(ar)) { out = out.replaceAll(ar, ` ${en} `); changed = true; }
  }
  return changed ? out.replace(/\s+/g, " ").trim() : raw;
}

async function runLiveSearch() {
  if (!navigator.onLine) { toast("البحث الحي يحتاج اتصال بالإنترنت"); return; }
  const raw = $("search").value.trim();
  if (!raw) { toast("اكتب كلمة البحث الأول فوق"); $("search").focus(); return; }
  const mapped = translateArabicQuery(raw);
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
        id: (r.full_name || "").toLowerCase(), name: r.name || "", full_name: r.full_name || "",
        owner: (r.full_name || "").split("/")[0] || "", description: r.description || "",
        html_url: r.html_url || "", primary_url: r.html_url ? `${r.html_url}/releases` : "",
        type: "engine", has_release: false, has_apk: false, pinned: false,
        stars: r.stargazers_count || 0, forks: r.forks_count || 0, open_issues: r.open_issues_count || 0,
        language: r.language || "", license: r.license && r.license.spdx_id !== "NOASSERTION" ? r.license.spdx_id : "",
        topics: (r.topics || []).slice(0, 8), categories: [], tag: "حي", release_date: p, pushed_at: p,
        activity_status: days <= 30 ? "hot" : days <= 120 ? "active" : "steady", prerelease: false, apk_size_mb: 0, assets: [],
        radar_score: 0, score_label: ""
      };
    });
    state.liveQuery = raw; state.liveUsedQuery = mapped; state.liveMode = true; state.visibleLimit = 24;
    renderCatTrigger(); renderCatsHub(); renderList(); toast(`جابلك ${state.liveItems.length} نتيجة مباشرة`);
  } catch { toast("تعذّر الاتصال بـ GitHub حاليًا"); }
  finally { btn.disabled = false; lbl.textContent = "بحث حي"; }
}

function downloadFile(name, content, mime) {
  const url = URL.createObjectURL(new Blob([content], { type: mime }));
  const a = document.createElement("a");
  a.href = url; a.download = name; document.body.appendChild(a); a.click(); a.remove();
  URL.revokeObjectURL(url); toast(`تم تنزيل ${name} ✓`);
}

function bindEvents() {
  $("theme-btn").addEventListener("click", () => {
    const cur = document.documentElement.getAttribute("data-theme") || "obsidian";
    const next = THEMES[(THEMES.indexOf(cur) + 1) % THEMES.length];
    applyTheme(next); toast(`الثيم: ${THEME_LABELS[next]}`);
  });

  const searchEl = $("search"), clearBtn = $("clear-search");
  let debounceTimer = null;
  $("search-form")?.addEventListener("submit", (e) => {
    e.preventDefault();
    clearTimeout(debounceTimer);
    if (state.liveMode) { runLiveSearch(); return; }
    renderList();
    if (!state.filtered.length && !countGlobalMatches(searchEl.value.trim())) runLiveSearch();
    else searchEl.blur();
  });
  searchEl.addEventListener("input", () => {
    clearBtn.classList.toggle("show", searchEl.value.length > 0);
    if (state.liveMode) return;
    clearTimeout(debounceTimer);
    debounceTimer = setTimeout(() => { state.visibleLimit = 24; renderList(); }, 110);
  });
  clearBtn.addEventListener("click", () => {
    clearTimeout(debounceTimer);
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
  $("lang-filter").addEventListener("change", (e) => { state.activeLang = e.target.value; state.visibleLimit = 24; updateFilterUI(); renderList(); });
  $("hot-only").addEventListener("click", (e) => { state.hotOnly = !state.hotOnly; e.currentTarget.classList.toggle("active", state.hotOnly); state.visibleLimit = 24; updateFilterUI(); renderList(); });
  $("apk-only").addEventListener("click", (e) => { state.apkOnly = !state.apkOnly; e.currentTarget.classList.toggle("active", state.apkOnly); state.visibleLimit = 24; updateFilterUI(); renderList(); });
  $("score-only")?.addEventListener("click", (e) => { state.scoreOnly = !state.scoreOnly; e.currentTarget.classList.toggle("active", state.scoreOnly); state.visibleLimit = 24; updateFilterUI(); renderList(); });
  $("reset-filters")?.addEventListener("click", () => resetFilters(false));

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
    state.visibleLimit = 24;
    if (state.activeType === "favorites") setActiveType("all", true);
    renderCatTrigger(); renderCatsHub(); renderList();
    closeOverlay("cats-overlay");
  });

  $("view-toggle").addEventListener("click", () => {
    state.compact = !state.compact;
    try { localStorage.setItem(VIEW_KEY, state.compact ? "compact" : "grid"); } catch {}
    $("view-label").textContent = state.compact ? "قائمة" : "شبكة";
    renderList();
  });

  $("list").addEventListener("click", (e) => {
    const fav = e.target.closest("[data-fav]");
    if (fav) { toggleFav(state.filtered[Number(fav.dataset.fav)]); return; }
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

  $("more-btn").addEventListener("click", () => { state.visibleLimit += 24; renderList(); });
  $("export-open-btn").addEventListener("click", () => { $("export-subtitle").textContent = `${state.filtered.length} عنصر في القائمة الحالية`; openOverlay("export-overlay"); });
  $("info-open-btn").addEventListener("click", () => { renderEngineInfo(); openOverlay("info-overlay"); });
  $("copy-api-btn").addEventListener("click", () => copyText(new URL("./apps.json", location.href).href, "اتنسخ رابط apps.json ✓"));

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

  document.querySelectorAll("[data-close]").forEach((b) => b.addEventListener("click", () => closeOverlay(b.dataset.close)));
  document.querySelectorAll(".overlay").forEach((ov) => ov.addEventListener("click", (e) => { if (e.target === ov) closeOverlay(ov.id); }));
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") { document.querySelectorAll(".overlay.open").forEach((ov) => closeOverlay(ov.id)); return; }
    if (e.key === "/" && !/INPUT|TEXTAREA|SELECT/.test(document.activeElement?.tagName || "")) {
      e.preventDefault(); searchEl.focus();
    }
  });
}

async function loadData(silent = false) {
  if (!silent) $("status-text").textContent = "جاري تحميل الفهرس...";
  $("list").setAttribute("aria-busy", "true");
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), 12000);
  try {
    const res = await fetch(`./apps.json?t=${Date.now()}`, { cache: "no-store", signal: ctrl.signal });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    state.offline = res.headers.get("X-Radar-Offline") === "1" || !navigator.onLine;
    const data = await res.json();
    state.items = Array.isArray(data.apps) ? data.apps : [];
    state.categories = Array.isArray(data.categories) ? data.categories : [];
    state.catMap = new Map(state.categories.map((c) => [c.id, c]));
    state.engine = data.engine || "";
    state.stats = data.stats || null;
    if (state.activeCat !== "all" && !state.catMap.has(state.activeCat)) state.activeCat = "all";
    buildSearchIndex(state.items);

    const st = data.stats || {};
    animateCounter($("st-total"), st.total ?? state.items.length);
    animateCounter($("st-apps"), st.apps_count ?? state.items.filter((i) => i.type === "app").length);
    animateCounter($("st-engines"), st.engines_count ?? state.items.filter((i) => i.type === "engine").length);
    animateCounter($("st-cats"), st.categories_count ?? state.categories.length);
    $("status-text").textContent = state.offline
      ? `وضع أوفلاين • نسخة ${fmtDate(data.generated_at)}`
      : `محدّث: ${fmtDate(data.generated_at)}${state.engine ? ` • ${state.engine}` : ""}`;

    populateLanguages();
    setActiveType(state.activeType, true);
    renderEngineInfo();
    renderCatTrigger();
    renderCatsHub();
    updateFilterUI();
    renderList();

    if (state.pendingRepo) {
      const target = state.items.find((i) => (i.full_name || "").toLowerCase() === state.pendingRepo);
      state.pendingRepo = "";
      if (target) openDetail(target);
    }
    if (silent) toast("تم تحديث الفهرس بأحدث بيانات ✓");
  } catch (err) {
    $("status-text").textContent = "تعذّر تحميل الفهرس";
    if (!state.items.length) {
      const msg = err.name === "AbortError" ? "انتهت مهلة الاتصال بملف apps.json." : `الخطأ: ${esc(err.message || "غير معروف")}`;
      $("list").innerHTML = `<div class="empty">تعذّر تحميل ملف <strong>apps.json</strong> حاليًا.<br>${msg}<br><button type="button" class="more-btn" id="retry-load" style="margin-top:12px">إعادة المحاولة</button></div>`;
      $("retry-load")?.addEventListener("click", () => loadData(false));
    } else {
      toast("تعذّر التحديث حاليًا — شغال على النسخة المحفوظة");
    }
  } finally {
    clearTimeout(timer);
    $("list").setAttribute("aria-busy", "false");
  }
}

function init() {
  try { applyTheme(localStorage.getItem(THEME_KEY) || "obsidian"); } catch { applyTheme("obsidian"); }
  try { state.compact = localStorage.getItem(VIEW_KEY) === "compact"; $("view-label").textContent = state.compact ? "قائمة" : "شبكة"; } catch {}
  readUrlState();
  saveFavs(loadFavs());
  setupLinks();
  bindEvents();
  registerSW();
  loadData(false);
}

init();
