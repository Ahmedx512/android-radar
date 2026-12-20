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
  items: [], categories: [], activeCat: "all", activeType: "all", activeLang: "all",
  activeTopic: "", hotOnly: false, apkOnly: false, compact: false,
  liveMode: false, liveQuery: "", liveUsedQuery: "", liveItems: [],
  filtered: [], visibleLimit: 24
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

function toast(msg) {
  const el = document.createElement("div");
  el.className = "toast";
  el.textContent = msg;
  $("toast-wrap").appendChild(el);
  setTimeout(() => { el.style.opacity = "0"; el.style.transition = "opacity 0.2s"; setTimeout(() => el.remove(), 220); }, 2200);
}

async function copyText(text, okMsg) {
  try { await navigator.clipboard.writeText(text); toast(okMsg || "اتنسخ بنجاح ✓"); }
  catch { prompt("انسخ النص يدويًا:", text); }
}

function applyTheme(name) {
  const chosen = THEMES.includes(name) ? name : "obsidian";
  document.documentElement.setAttribute("data-theme", chosen);
  $("meta-theme-color").setAttribute("content", THEME_COLORS[chosen]);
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
  if (!h.endsWith(".github.io")) return "";
  const seg = location.pathname.split("/").filter(Boolean)[0];
  return seg ? `${h.replace(".github.io", "")}/${seg}` : "";
}

function setupLinks() {
  const slug = getRepoSlug();
  $("api-url-box").textContent = new URL("./apps.json", location.href).href;
  const suggestIds = ["suggest-top", "info-suggest-link"];
  if (slug) {
    const t = encodeURIComponent("اقتراح إضافة مشروع: ");
    const b = encodeURIComponent("رابط المستودع على GitHub:\nالتصنيف المقترح:\nنوعه (تطبيق APK / محرك):\nوصف مختصر:");
    suggestIds.forEach((id) => ($(id).href = `https://github.com/${slug}/issues/new?title=${t}&body=${b}`));
    $("info-repo-link").href = `https://github.com/${slug}`;
  } else {
    [...suggestIds, "info-repo-link"].forEach((id) => $(id).addEventListener("click", (e) => {
      e.preventDefault(); toast("الرابط هيتفعّل تلقائي بعد النشر على GitHub Pages");
    }));
  }
}

function animateCounter(el, target) {
  const num = Number(target || 0);
  if (matchMedia("(prefers-reduced-motion: reduce)").matches) { el.textContent = num; return; }
  const start = performance.now();
  const tick = (now) => {
    const p = Math.min((now - start) / 480, 1);
    el.textContent = Math.round(num * (1 - Math.pow(1 - p, 3)));
    if (p < 1) requestAnimationFrame(tick);
  };
  requestAnimationFrame(tick);
}

function populateLanguages() {
  const counts = {};
  state.items.forEach((i) => { if (i.language) counts[i.language] = (counts[i.language] || 0) + 1; });
  const langs = Object.keys(counts).sort((a, b) => counts[b] - counts[a]);
  $("lang-filter").innerHTML = `<option value="all">اللغة: الكل</option>` + langs.map((l) => `<option value="${esc(l)}">${esc(l)} (${counts[l]})</option>`).join("");
}

const catCount = (cid) => (cid === "all" ? state.items.length : state.items.filter((i) => (i.categories || []).includes(cid)).length);
function renderCats() {
  const all = [{ id: "all", label: "الكل" }, ...state.categories];
  $("cats-rail").innerHTML = all.map((c) => `<button type="button" class="cat-pill ${!state.liveMode && c.id === state.activeCat ? "active" : ""}" data-cat="${esc(c.id)}"><span>${esc(c.label)}</span><span class="cnt">${catCount(c.id)}</span></button>`).join("");
}

function renderBanner() {
  const b = $("banner");
  if (state.liveMode) {
    const tr = state.liveUsedQuery !== state.liveQuery ? ` ← <span class="ltr">${esc(state.liveUsedQuery)}</span>` : "";
    b.hidden = false; b.className = "banner live";
    b.innerHTML = `<span>بحث حي من GitHub عن: <strong>${esc(state.liveQuery)}</strong>${tr} (${state.liveItems.length})</span><button type="button" class="chip-action" id="exit-live">رجوع للفهرس</button>`;
    $("exit-live").addEventListener("click", () => { state.liveMode = false; state.visibleLimit = 24; renderCats(); renderList(); });
    return;
  }
  if (state.activeTopic) {
    b.hidden = false; b.className = "banner topic";
    b.innerHTML = `<span>تصفية بالوسم: <strong class="ltr">#${esc(state.activeTopic)}</strong> (${state.filtered.length})</span><button type="button" class="chip-action" id="clear-topic">إلغاء</button>`;
    $("clear-topic").addEventListener("click", () => { state.activeTopic = ""; state.visibleLimit = 24; renderList(); });
    return;
  }
  const cat = state.categories.find((c) => c.id === state.activeCat);
  if (cat?.description) {
    b.hidden = false; b.className = "banner";
    b.innerHTML = `<span><strong>${esc(cat.label)}:</strong> ${esc(cat.description)}</span><span class="ltr" style="font-family:var(--mono);font-size:0.74rem;color:var(--accent)">${state.filtered.length}</span>`;
    return;
  }
  b.hidden = true;
}

function computeFiltered() {
  if (state.liveMode) {
    return state.liveItems.filter((a) => (!state.hotOnly || a.activity_status === "hot") && (state.activeLang === "all" || a.language === state.activeLang));
  }
  const q = $("search").value.trim().toLowerCase();
  const sortBy = $("sort").value;
  const base = state.activeType === "favorites" ? loadFavs() : state.items;
  const res = base.filter((a) => {
    if (state.activeType === "app" && a.type !== "app") return false;
    if (state.activeType === "engine" && a.type !== "engine") return false;
    if (state.activeType !== "favorites" && state.activeCat !== "all" && !(a.categories || []).includes(state.activeCat)) return false;
    if (state.activeLang !== "all" && a.language !== state.activeLang) return false;
    if (state.hotOnly && a.activity_status !== "hot") return false;
    if (state.apkOnly && !a.has_apk) return false;
    if (state.activeTopic && !(a.topics || []).includes(state.activeTopic)) return false;
    if (!q) return true;
    return `${a.name} ${a.full_name} ${a.description} ${a.language} ${(a.topics || []).join(" ")}`.toLowerCase().includes(q);
  });
  res.sort((a, b) => {
    if (sortBy === "stars") return (b.stars || 0) - (a.stars || 0);
    if (sortBy === "forks") return (b.forks || 0) - (a.forks || 0);
    if (sortBy === "pushed") return (b.pushed_at || "").localeCompare(a.pushed_at || "");
    if (sortBy === "size") return (a.apk_size_mb > 0 ? a.apk_size_mb : 9e5) - (b.apk_size_mb > 0 ? b.apk_size_mb : 9e5);
    return ((b.pinned ? 1 : 0) - (a.pinned ? 1 : 0)) || (b.release_date || b.pushed_at || "").localeCompare(a.release_date || a.pushed_at || "");
  });
  return res;
}

const actBadge = (s) => (s === "hot" ? { text: "نشط جدًا", cls: "hot" } : s === "active" ? { text: "نشط", cls: "active" } : { text: "مستقر", cls: "steady" });

function renderList() {
  state.filtered = computeFiltered();
  renderBanner();
  const list = $("list");
  list.classList.toggle("compact", state.compact);
  if (!state.filtered.length) {
    $("more-wrap").hidden = true;
    list.innerHTML = state.activeType === "favorites"
      ? `<div class="empty">المفضلة فاضية لسه.<br>اضغط النجمة على أي تطبيق أو محرك عشان تحفظه هنا.</div>`
      : `<div class="empty">مفيش نتائج مطابقة في الفهرس المحفوظ.<br>جرّب زرار <strong>بحث حي</strong> فوق وهيبحث فورًا في GitHub كله.</div>`;
    return;
  }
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
        <span class="badge ${act.cls}"><span class="dot"></span>${act.text}</span>
        ${a.type === "engine" ? `<span class="badge engine">محرك / تقنية</span>` : `<span class="badge active">APK جاهز</span>`}
        ${a.pinned ? `<span class="badge pin">مثبّت</span>` : ""}${a.prerelease ? `<span class="badge warn">تجريبي</span>` : ""}
      </div>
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
  const assets = Array.isArray(item.assets) ? item.assets : [];
  const assetsHtml = assets.length
    ? assets.map((v) => `<div class="asset-row"><span class="asset-name ltr">${esc(v.name)}</span><div class="asset-meta"><span class="asset-size ltr">${esc(v.size_mb)} MB</span><a class="btn btn-primary" style="height:30px;padding:0 10px" href="${esc(safeUrl(v.url))}" target="_blank" rel="noopener">تحميل</a></div></div>`).join("")
    : `<div style="font-size:0.8rem;color:var(--muted)">مفيش ملفات محفوظة حاليًا — جرّب الفحص اللحظي تحت.</div>`;
  const cats = (item.categories || []).map((cid) => `<span class="badge active">${esc((state.categories.find((c) => c.id === cid) || {}).label || cid)}</span>`).join("");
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
      <button type="button" class="btn" id="d-share">مشاركة المشروع</button>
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
    if (navigator.share) { try { await navigator.share({ title: item.name, text: item.description || item.full_name, url: baseUrl }); } catch {} }
    else copyText(baseUrl, "اتنسخ الرابط للمشاركة ✓");
  });
  $("d-check-live").addEventListener("click", () => checkLatestLive(item));
  openOverlay("detail-overlay");
}

async function checkLatestLive(item) {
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
        activity_status: days <= 30 ? "hot" : days <= 120 ? "active" : "steady", prerelease: false, apk_size_mb: 0, assets: []
      };
    });
    state.liveQuery = raw; state.liveUsedQuery = mapped; state.liveMode = true; state.visibleLimit = 24;
    renderCats(); renderList(); toast(`جابلك ${state.liveItems.length} نتيجة مباشرة`);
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
  searchEl.addEventListener("input", () => {
    clearBtn.classList.toggle("show", searchEl.value.length > 0);
    if (!state.liveMode) { state.visibleLimit = 24; renderList(); }
  });
  searchEl.addEventListener("keydown", (e) => { if (e.key === "Enter" && (state.liveMode || !computeFiltered().length)) runLiveSearch(); });
  clearBtn.addEventListener("click", () => {
    searchEl.value = ""; clearBtn.classList.remove("show");
    if (state.liveMode) { state.liveMode = false; renderCats(); }
    state.visibleLimit = 24; renderList();
  });
  $("live-btn").addEventListener("click", runLiveSearch);
  $("filter-toggle").addEventListener("click", (e) => {
    const open = $("filter-drawer").classList.toggle("open");
    e.currentTarget.classList.toggle("open", open);
    e.currentTarget.setAttribute("aria-expanded", String(open));
  });
  $("sort").addEventListener("change", () => { state.visibleLimit = 24; renderList(); });
  $("lang-filter").addEventListener("change", (e) => { state.activeLang = e.target.value; state.visibleLimit = 24; renderList(); });
  $("hot-only").addEventListener("click", (e) => { state.hotOnly = !state.hotOnly; e.currentTarget.classList.toggle("active", state.hotOnly); state.visibleLimit = 24; renderList(); });
  $("apk-only").addEventListener("click", (e) => { state.apkOnly = !state.apkOnly; e.currentTarget.classList.toggle("active", state.apkOnly); state.visibleLimit = 24; renderList(); });
  $("type-tabs").addEventListener("click", (e) => {
    const btn = e.target.closest(".seg-btn"); if (!btn) return;
    state.liveMode = false; state.activeType = btn.dataset.type; state.visibleLimit = 24;
    document.querySelectorAll("#type-tabs .seg-btn").forEach((b) => b.classList.toggle("active", b === btn));
    renderCats(); renderList();
  });
  $("cats-rail").addEventListener("click", (e) => {
    const btn = e.target.closest(".cat-pill"); if (!btn) return;
    state.liveMode = false; state.activeCat = btn.dataset.cat; state.visibleLimit = 24;
    renderCats(); renderList();
  });
  $("view-toggle").addEventListener("click", () => {
    state.compact = !state.compact;
    try { localStorage.setItem(VIEW_KEY, state.compact ? "compact" : "grid"); } catch {}
    $("view-label").textContent = state.compact ? "قائمة" : "شبكة"; renderList();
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
    if (tp) { state.liveMode = false; state.activeTopic = tp.dataset.topic; state.visibleLimit = 24; renderCats(); renderList(); scrollTo({ top: 0, behavior: "smooth" }); return; }
    const dt = e.target.closest("[data-detail]");
    if (dt) openDetail(state.filtered[Number(dt.dataset.detail)]);
  });
  $("more-btn").addEventListener("click", () => { state.visibleLimit += 24; renderList(); });
  $("export-open-btn").addEventListener("click", () => { $("export-subtitle").textContent = `${state.filtered.length} عنصر في القائمة الحالية`; openOverlay("export-overlay"); });
  $("info-open-btn").addEventListener("click", () => openOverlay("info-overlay"));
  $("copy-api-btn").addEventListener("click", () => copyText(new URL("./apps.json", location.href).href, "اتنسخ رابط apps.json ✓"));
  $("exp-md").addEventListener("click", () => {
    if (!state.filtered.length) return;
    const lines = ["# قائمة من رادار المصادر المفتوحة", "", `التاريخ: ${new Date().toISOString().slice(0, 10)} — العدد: ${state.filtered.length}`, ""];
    state.filtered.forEach((i) => lines.push(`- **[${i.name}](${safeUrl(i.html_url)})** — ★ ${i.stars || 0} • \`${i.tag || "source"}\`${i.has_apk ? ` • [APK](${safeUrl(i.primary_url)})` : ""}${i.description ? ` — ${i.description.replace(/\s+/g, " ").trim()}` : ""}`));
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
  document.addEventListener("keydown", (e) => { if (e.key === "Escape") document.querySelectorAll(".overlay.open").forEach((ov) => closeOverlay(ov.id)); });
}

async function loadData() {
  $("status-text").textContent = "جاري تحميل الفهرس...";
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), 12000);
  try {
    const res = await fetch(`./apps.json?t=${Date.now()}`, { cache: "no-store", signal: ctrl.signal });
    if (!res.ok) throw new Error(`HTTP ${res.status}`);
    const data = await res.json();
    state.items = Array.isArray(data.apps) ? data.apps : [];
    state.categories = Array.isArray(data.categories) ? data.categories : [];
    const st = data.stats || {};
    animateCounter($("st-total"), st.total ?? state.items.length);
    animateCounter($("st-apps"), st.apps_count ?? state.items.filter((i) => i.type === "app").length);
    animateCounter($("st-engines"), st.engines_count ?? state.items.filter((i) => i.type === "engine").length);
    animateCounter($("st-cats"), st.categories_count ?? state.categories.length);
    $("status-text").textContent = `محدّث: ${fmtDate(data.generated_at)}`;
    populateLanguages(); renderCats(); renderList();
  } catch (err) {
    $("status-text").textContent = "تعذّر تحميل الفهرس";
    const msg = err.name === "AbortError" ? "انتهت مهلة الاتصال بملف apps.json." : `الخطأ: ${esc(err.message || "غير معروف")}`;
    $("list").innerHTML = `<div class="empty">تعذّر تحميل ملف <strong>apps.json</strong> حاليًا.<br>${msg}<br><button type="button" class="more-btn" id="retry-load" style="margin-top:12px">إعادة المحاولة</button></div>`;
    $("retry-load")?.addEventListener("click", loadData);
  } finally { clearTimeout(timer); }
}

function init() {
  try { applyTheme(localStorage.getItem(THEME_KEY) || "obsidian"); } catch { applyTheme("obsidian"); }
  try { state.compact = localStorage.getItem(VIEW_KEY) === "compact"; $("view-label").textContent = state.compact ? "قائمة" : "شبكة"; } catch {}
  saveFavs(loadFavs()); setupLinks(); bindEvents(); loadData();
}

init();
