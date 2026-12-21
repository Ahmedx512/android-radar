<a id="top"></a>

<div align="center">

<a href="https://ahmedx512.github.io/android-radar/">
  <img src="https://raw.githubusercontent.com/Ahmedx512/android-radar/main/icon.svg?sanitize=true&v=4" width="112" height="112" alt="Open Android Radar Logo" />
</a>

# رادار المصادر المفتوحة • Open Android Radar

**فهرس عربي حيّ ومؤتمت يرصد أحدث تطبيقات أندرويد المفتوحة (`APK`) ومحركات القرآن والهندسة العكسية والذكاء الاصطناعي من GitHub — بتقييم ذكي وتحديث تلقائي كل 3 ساعات، بدون سيرفر وبدون تلويث سجل التحديثات.**

<sub>An automated, zero-server FOSS Android APK & technical engines radar — powered by pure Go, smart scoring, star-velocity tracking, and an offline-ready Arabic-first PWA.</sub>

<br />

<p>
  <a href="https://ahmedx512.github.io/android-radar/"><img src="https://img.shields.io/badge/Live_Radar-Online-0ea5e9?style=for-the-badge&logo=githubpages&logoColor=white" alt="Live Radar" /></a>
  <a href="#architecture"><img src="https://img.shields.io/badge/Engine-go--radar_4.0-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="go-radar 4.0" /></a>
  <a href="#architecture"><img src="https://img.shields.io/badge/Deploy-Zero_Commit_Pages-22c55e?style=for-the-badge&logo=githubactions&logoColor=white" alt="Zero-Commit GitHub Pages" /></a>
  <a href="#themes-and-pwa"><img src="https://img.shields.io/badge/PWA-Offline_Ready-7c3aed?style=for-the-badge&logo=pwa&logoColor=white" alt="Offline PWA" /></a>
  <a href="https://ahmedx512.github.io/android-radar/feed.xml"><img src="https://img.shields.io/badge/RSS_2.0-feed.xml-fb923c?style=for-the-badge&logo=rss&logoColor=white" alt="RSS 2.0 Feed" /></a>
  <a href="https://github.com/Ahmedx512/android-radar/stargazers"><img src="https://img.shields.io/github/stars/Ahmedx512/android-radar?style=for-the-badge&color=f59e0b&logo=github" alt="GitHub Stars" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-64748b?style=for-the-badge" alt="MIT License" /></a>
</p>

<p>
  <a href="#arabic-version"><img src="https://img.shields.io/badge/Language-Arabic_Docs-0284c7?style=flat-square" alt="Arabic Documentation" /></a>
  <a href="#english-version"><img src="https://img.shields.io/badge/Language-English_Docs-4f46e5?style=flat-square" alt="English Documentation" /></a>
  <a href="#developer-reference"><img src="https://img.shields.io/badge/API-JSON_%26_Deep_Links-0f766e?style=flat-square" alt="API & Deep Links" /></a>
</p>

<p>
  <a href="https://ahmedx512.github.io/android-radar/"><strong>🚀 افتح الرادار / Launch Radar</strong></a> •
  <a href="https://ahmedx512.github.io/android-radar/?type=trending"><strong>🔥 تريند الأسبوع / Trending</strong></a> •
  <a href="https://ahmedx512.github.io/android-radar/?new24=1"><strong>⚡ نزل النهاردة / New 24h</strong></a> •
  <a href="https://ahmedx512.github.io/android-radar/apps.json"><strong>📦 JSON API</strong></a> •
  <a href="https://ahmedx512.github.io/android-radar/feed.xml"><strong>📡 RSS Feed</strong></a>
</p>

<br />

| Projects / المشاريع | Ready APKs / تطبيقات | Engines / محركات وأدوات | Categories / التصنيفات | Sync Cycle / التحديث | Backend Cost / التكلفة |
| :---: | :---: | :---: | :---: | :---: | :---: |
| **`345+`** | **`261+`** | **`84+`** | **`11`** | **`3h`** | **`$0` Serverless** |

<sub>Live figures refresh automatically on the web app on every <code>go-radar/4.0</code> run.</sub>

</div>

---

<!--
<div align="center">

### Mobile Showcase • معاينة من الموبايل

<p>
  <img src="./screenshots/home.png" width="250" alt="Home View" />
  <img src="./screenshots/details.png" width="250" alt="App Details & APKs" />
  <img src="./screenshots/compare.png" width="250" alt="Side-by-Side Compare" />
</p>

</div>

---
-->

<a id="architecture"></a>

## Architecture & Zero-Commit Pipeline • المعمارية والنشر النظيف

```mermaid
flowchart LR
    subgraph S1["1. Discovery & Config"]
        CAT["categories.json<br/>11 Domains & Pinned Repos"]
        GH["GitHub REST API<br/>Search & Releases"]
    end

    subgraph S2["2. go-radar/4.0 Engine (Pure Go 1.23)"]
        ENG["radar-engine<br/>8 Workers • ETag 304<br/>Radar Score • ABI Parser • Trend"]
        CACHE[("GitHub Actions Cache<br/>.radar-cache.json")]
    end

    subgraph S3["3. Generated Open Data"]
        JSON["apps.json<br/>Full Index + Metrics"]
        RSS["feed.xml<br/>RSS 2.0 (Latest 40)"]
    end

    subgraph S4["4. Zero-Commit Delivery"]
        PAGES["GitHub Pages Artifact<br/>actions/deploy-pages"]
        PWA["Offline-First PWA (v6)<br/>sw.js • 4 Themes • Compare"]
    end

    CAT --> ENG
    GH <--> ENG
    CACHE <--> ENG
    ENG --> JSON
    ENG --> RSS
    JSON --> PAGES
    RSS --> PAGES
    PAGES --> PWA
```

> [!NOTE]
> **Zero-Commit Automation:** `.github/workflows/go.yml` runs every 3 hours (`0 */3 * * *`) or on demand, persists ETags and daily star snapshots inside **GitHub Actions Cache**, and publishes directly via **GitHub Pages Artifacts** (`actions/deploy-pages`) — keeping the `main` branch commit history completely clean.

---

<a id="arabic-version"></a>

<div dir="rtl">

# 🇸🇦 النسخة العربية

> [!TIP]
> **لماذا بُني هذا المشروع؟** البحث اليدوي في GitHub عن تطبيقات أندرويد مفتوحة المصدر يضيع وقتك بين مستودعات متوقفة، مشاريع بلا ملفات `APK`، وملفات تثبيت متشعبة يصعب اختيار الأنسب منها لهاتفك. **رادار المصادر المفتوحة** يحوّل هذه الفوضى إلى دليل عربي حيّ، مقيّم بالأرقام، ويعمل حتى بدون إنترنت.

## الفرق العملي (قبل وبعد الرادار)

| البحث اليدوي في GitHub | رادار المصادر المفتوحة (`go-radar/4.0`) |
| :--- | :--- |
| مستودعات مهجورة أو بدون إصدارات جاهزة للتثبيت | فرز تلقائي يفصل **تطبيقات `APK` الجاهزة** عن **المحركات والأدوات التقنية** |
| صعوبة تمييز نسخة المعالج المناسبة وسط عشرات الملفات | تحليل تلقائي لوسوم **`arm64-v8a`** و**`universal`** ونسخ **`FOSS` / `NoGMS`** |
| لا تعرف ما صدر اليوم أو ما ينفجر شعبيًا هذا الأسبوع | شريط **«نزل النهاردة»** (آخر 24 ساعة) + تبويب **«تريند الأسبوع»** بحساب صعود النجوم الفعلي |
| مقارنة تطبيقين تتطلب فتح تبويبات متعددة يدويًا | **منصة مقارنة جنبًا إلى جنب** حتى 3 مشاريع مع تظليل الأفضل بالأخضر ورابط مشاركة |
| توقّف كامل عند انقطاع الشبكة | **تطبيق ويب تقدمي (`PWA`)** يحفظ آخر فهرس وملاحظات الإصدار للتصفح أوفلاين |

---

## ماذا يرصد الرادار؟

يجمع المحرك بين **التطبيقات اليومية عالية الجودة** و**المحركات التقنية المتخصصة** عبر **11 تصنيفًا**، من أبرزها:

* **تطبيقات أندرويد المفتوحة (`APK`):** الخصوصية، مديري الملفات، قارئات المانجا والروايات، الوسائط، الأدوات، والإنتاجية.
* **محركات وتقنيات متخصصة:** تقنيات **القرآن الكريم والتجويد**، أدوات **الهندسة العكسية (`Reverse Engineering`)**، ومشاريع **الذكاء الاصطناعي المحلي (`AI`)**.

---

## القدرات الهندسية والواجهة

### 1. محرك `go-radar/4.0` (Go قياسي بالكامل)
* **صفر اعتماديات خارجية (`Go 1.23 Stdlib`):** بناء خفيف وفائق السرعة داخل GitHub Actions.
* **توازي ذكي وكاش `ETag 304`:** 8 عمال متوازيين (`Workers`) مع محدّد معدل طلبات لتفادي سقف GitHub API وتقليل استهلاك الحصة.
* **رصد التريند الحقيقي (`Rising Stars`):** مقارنة نجوم اليوم بلقطات محفوظة في الكاش لحساب `stars_24h` و`stars_7d` بدقة.
* **ملاحظات إصدار نظيفة أوفلاين:** تنقية تلقائية لنصوص الـ Releases من الصور والروابط الطويلة لحفظ ملخص خفيف داخل `apps.json`.
* **بيانات مفتوحة وقناة RSS:** توليد `apps.json` وقناة `feed.xml` (آخر 40 إصدارًا) تلقائيًا في كل دورة.

### 2. واجهة `v6` السلسة على الموبايل
* **بحث عربي ذكي + بحث حي مباشر:** بحث محلي متعدد الكلمات يفهم المرادفات العربية ويكشف النتائج خارج التصنيف الحالي، مع **بحث حي** وفحص لحظي لآخر إصدار من GitHub API.
* **تكامل مباشر مع Obtainium والتصدير:** نسخ رابط المشروع لـ **Obtainium** بضغطة واحدة، أو تصدير أي قائمة مفلترة إلى `Markdown` أو `JSON` أو `.txt` أو نسخ رابط `RSS / Atom`.
* **أداء فائق بدون مكتبات ثقيلة:** `HTML / CSS / Vanilla JS` نقي ومصمم للتمرير الناعم على أندرويد (بما في ذلك Brave وChrome).
* **اختصارات سريعة:** اضغط <kbd>/</kbd> للبحث الفوري، و<kbd>Esc</kbd> لإغلاق أي نافذة.

---

## خوارزمية التقييم الذكي (`Radar Score`)

يحصل كل مشروع على درجة موضوعية من **`0` إلى `100`** موزعة على أربعة محاور:

| المحور | الوزن | التمثيل البصري | ما يقيسه |
| :--- | :---: | :--- | :--- |
| **حداثة الإصدار والنشاط** | **`30`** | `██████████` | قرب تاريخ آخر إصدار رسمي (أو آخر Push) من اليوم |
| **جاهزية الـ APK والإصدار** | **`25`** | `████████░░` | وجود إصدار مستقر وملف `APK` مباشر قابل للتثبيت |
| **الشعبية والتفاعل** | **`25`** | `████████░░` | معادلة لوغاريتمية للنجوم (`18`) والـ Forks (`7`) لضمان عدالة الفرص |
| **التوثيق وجودة العرض** | **`20`** | `███████░░░` | الوصف، الرخصة المفتوحة، الوسوم (`topics`)، وتعدد ملفات الإصدار |

**تصنيف المستويات:** `80–100` **ممتاز** • `65–79` **قوي** • `45–64` **جيد** • `<45` **ناشئ**

---

## فرز معماريات `APK` ودليل Obtainium

| النوع | الوسوم المستخرجة تلقائيًا | لمن تُناسب؟ |
| :--- | :--- | :--- |
| **المعمارية (`ABI`)** | `arm64-v8a` • `universal` • `armeabi-v7a` • `x86_64` • `x86` | اختر `arm64-v8a` لمعظم الهواتف الحديثة، أو `universal` للنسخة الشاملة |
| **النسخ (`Variants`)** | `FOSS` • `F-Droid` • `NoGMS` • `Izzy` • `Full` • `Lite` • `Beta` | لفرز النسخ الحرة الخالية من خدمات جوجل أو التتبع |

**التحديث التلقائي عبر Obtainium في 3 خطوات:**
1. اضغط أيقونة النسخ في كارت التطبيق (أو **تصدير القائمة** كملف `.txt`).
2. افتح تطبيق **Obtainium** على أندرويد ← **إضافة تطبيق (`Add App`)** ← الصق الرابط.
3. سيراقب Obtainium مستودع GitHub مباشرة ويجلب لك أحدث `APK` تلقائيًا.

<p><a href="#top">⬆️ العودة لأعلى</a> • <a href="#english-version">🇬🇧 الانتقال للنسخة الإنجليزية</a></p>

</div>

---

<a id="english-version"></a>

<div dir="ltr">

# 🇬🇧 English Version

> [!TIP]
> **Why Open Android Radar?** Discovering active FOSS Android apps on GitHub usually means wading through archived repos, source-only projects without APKs, and confusing release assets. **Open Android Radar** turns GitHub into a fast, curated, score-ranked Android & technical engines index — updating automatically every 3 hours with zero servers.

## At a Glance: GitHub Search vs. Open Android Radar

| Manual GitHub Search | Open Android Radar (`go-radar/4.0`) |
| :--- | :--- |
| Mixed with stale repos and non-installable codebases | Automatically separates **install-ready APK apps** from **technical engines & tools** |
| Hard to spot the right binary across dozens of release files | Auto-parses **`arm64-v8a`**, **`universal`**, **`armeabi-v7a`**, **`x86_64`**, plus **`FOSS` / `NoGMS`** variants |
| No quick way to spot today's drops or weekly breakout repos | Dedicated **"New Today" (24h)** strip + **"Trending This Week"** powered by daily star snapshots |
| Comparing alternatives requires juggling multiple tabs | Built-in **Side-by-Side Comparison Matrix** (up to 3 items) with best-metric highlighting & shareable links |
| Useless without an internet connection | **Installable Offline PWA** caching the latest index and cleaned release notes locally |

---

## Core Capabilities

### 1. Pure Go Indexing Engine (`go-radar/4.0`)
* **Zero External Dependencies (`Go 1.23`):** Built strictly on the Go standard library for fast compilation and reliable execution in GitHub Actions.
* **Concurrent & Rate-Limit Aware:** 8 parallel workers with `ETag / 304 Not Modified` caching and smart request throttling.
* **True Star-Velocity Tracking:** Persists daily star snapshots in GitHub Actions Cache to calculate real `stars_24h` and `stars_7d` momentum.
* **Offline-Friendly Changelogs:** Strips heavy markdown imagery and noisy links from GitHub release bodies to ship clean, readable summaries inside `apps.json`.
* **Open Feeds Out of the Box:** Generates a structured `apps.json` API and an **RSS 2.0** feed (`feed.xml`, latest 40 releases) on every cycle.

### 2. Zero-Framework Mobile-First UI (`v6`)
* **Arabic-First Smart Search + Live GitHub Fallback:** Multi-token instant local search with Arabic-to-English query mapping, cross-category match hints, live GitHub search, and on-demand latest-release inspection.
* **One-Tap Obtainium & Multi-Format Export:** Copy Obtainium-ready repository URLs directly from any card, or export filtered views to **Markdown (Awesome List)**, **JSON**, **Obtainium `.txt`**, or **RSS / Atom**.
* **Silky Mobile Performance:** Pure `HTML / CSS / Vanilla JS` tuned specifically for zero-jank scrolling on Android browsers (Brave, Chrome, Firefox) with keyboard shortcuts (<kbd>/</kbd> to search, <kbd>Esc</kbd> to dismiss).

---

## Radar Score Formula (`0–100`)

Every indexed repository receives a transparent composite score across four weighted pillars:

| Pillar | Weight | Visual | Signals Evaluated |
| :--- | :---: | :--- | :--- |
| **Release & Activity Freshness** | **`30`** | `██████████` | Recency of the latest official release or repository push |
| **APK & Release Readiness** | **`25`** | `████████░░` | Presence of stable releases with direct, installable `.apk` assets |
| **Community Traction** | **`25`** | `████████░░` | Logarithmic weighting of stars (`18`) and forks (`7`) to keep rising projects visible |
| **Documentation & Metadata** | **`20`** | `███████░░░` | Description clarity, OSI license, GitHub topics, and multi-asset support |

**Tiers:** `80–100` **Excellent** • `65–79` **Strong** • `45–64` **Good** • `<45` **Emerging**

<p><a href="#top">⬆️ Back to Top</a> • <a href="#arabic-version">🇸🇦 Switch to Arabic</a></p>

</div>

---

<a id="themes-and-pwa"></a>

## Themes & Offline PWA • الثيمات وتطبيق الويب

Four instant, flicker-free dark themes persisted in `localStorage` — paired with an offline-capable Service Worker (`sw.js`) and one-tap cache reset:

| Theme | Accent Palette | Style Vibe |
| :--- | :--- | :--- |
| **Obsidian** | ![Obsidian](https://img.shields.io/badge/Obsidian-%2338bdf8-0b152a?style=for-the-badge&labelColor=0284c7) | Deep space navy with crisp cyan & indigo accents (Default) |
| **Emerald** | ![Emerald](https://img.shields.io/badge/Emerald-%2334d399-06140f?style=for-the-badge&labelColor=059669) | Dark forest slate with emerald & subtle gold highlights |
| **Violet** | ![Violet](https://img.shields.io/badge/Violet-%23a78bfa-0f091f?style=for-the-badge&labelColor=7c3aed) | Midnight purple with cyber violet & magenta glow |
| **Amber** | ![Amber](https://img.shields.io/badge/Amber-%23fbbf24-160f07?style=for-the-badge&labelColor=d97706) | Tactical obsidian-brown with warm amber-gold contrast |

---

<a id="developer-reference"></a>

## Developer Reference & Open Data • مرجع المطورين والبيانات المفتوحة

<details>
<summary><strong>1. Deep Linking URL Parameters • معاملات الروابط المباشرة</strong></summary>

<br />

Share any filtered view, search query, app detail sheet, or live comparison matrix via URL:

| Parameter | Live Example | Description |
| :--- | :--- | :--- |
| `?type=` | [`?type=trending`](https://ahmedx512.github.io/android-radar/?type=trending) | Switch view: `all`, `trending`, `app`, `engine`, `favorites` |
| `?cat=` | `?cat=<category_id>` | Open a specific category directly |
| `?q=` | [`?q=quran`](https://ahmedx512.github.io/android-radar/?q=quran) | Pre-fill and execute an instant search |
| `?sort=` | `?sort=score` | Sort by `score`, `trend`, `release`, `stars`, `forks`, `pushed`, `size` |
| `?abi=` | [`?abi=arm64-v8a`](https://ahmedx512.github.io/android-radar/?abi=arm64-v8a) | Filter by CPU architecture or `foss` |
| `?lang=` | `?lang=Kotlin` | Filter by primary programming language |
| `?new24=1` | [`?new24=1`](https://ahmedx512.github.io/android-radar/?new24=1) | Show releases published within the last 24 hours |
| `?hot=1` | `?hot=1` | Show projects active within the last 30 days |
| `?apk=1` | `?apk=1` | Show projects with ready `.apk` downloads only |
| `?score70=1` | `?score70=1` | Show high-scoring projects (`70+`) only |
| `?topic=` | `?topic=android` | Filter by a specific GitHub topic |
| `?repo=` | `?repo=owner/name` | Open a project's detail sheet immediately |
| `?cmp=` | `?cmp=owner1/app1,owner2/app2` | Launch a pre-populated comparison matrix (2–3 repos) |

</details>

<details>
<summary><strong>2. Open JSON API &amp; RSS Feed • واجهة البيانات المفتوحة</strong></summary>

<br />

* **JSON Endpoint:** `https://ahmedx512.github.io/android-radar/apps.json`
* **RSS 2.0 Feed:** `https://ahmedx512.github.io/android-radar/feed.xml`

```bash
# Quick stats check via curl + jq
curl -s [https://ahmedx512.github.io/android-radar/apps.json](https://ahmedx512.github.io/android-radar/apps.json) | jq '.stats'
```

```json
{
  "schema_version": 2,
  "generated_at": "2026-12-21T00:00:00Z",
  "engine": "go-radar/4.0",
  "feed_url": "[https://ahmedx512.github.io/android-radar/feed.xml](https://ahmedx512.github.io/android-radar/feed.xml)",
  "stats": {
    "total": 345,
    "apps_count": 261,
    "engines_count": 84,
    "released_24h": 12,
    "rising_count": 28,
    "avg_score": 74.5
  },
  "apps": [
    {
      "name": "ExampleApp",
      "full_name": "owner/ExampleApp",
      "primary_url": "[https://github.com/owner/ExampleApp/releases/download/v1.0/app-arm64-v8a.apk](https://github.com/owner/ExampleApp/releases/download/v1.0/app-arm64-v8a.apk)",
      "has_apk": true,
      "apk_abis": ["arm64-v8a", "universal"],
      "apk_variants": ["FOSS"],
      "stars_24h": 18,
      "stars_7d": 120,
      "is_new_24h": true,
      "release_notes": "Clean release summary available offline...",
      "radar_score": 92,
      "score_label": "ممتاز"
    }
  ]
}
```

</details>

<details>
<summary><strong>3. Run Locally &amp; Development • التشغيل المحلي والتطوير</strong></summary>

<br />

```bash
# 1. Clone the repository
git clone [https://github.com/Ahmedx512/android-radar.git](https://github.com/Ahmedx512/android-radar.git)
cd android-radar

# 2. Run the Go engine to generate apps.json & feed.xml
#    (Passing GITHUB_TOKEN raises the GitHub API rate limit)
GITHUB_TOKEN=your_github_token go run .

# 3. Serve the web app locally
python3 -m http.server 8080
# Open http://localhost:8080
```

</details>

<details>
<summary><strong>4. Project Structure • هيكل المستودع</strong></summary>

<br />

```text
android-radar/
├── .github/
│   └── workflows/
│       └── go.yml          # 3-hour schedule + Actions Cache + Zero-Commit Pages deploy
├── main.go                 # go-radar/4.0 engine (fetch, score, ABI parse, trend, RSS)
├── go.mod                  # Zero-dependency Go module
├── categories.json         # 11 categories, search queries & curated pinned repos
├── index.html              # Semantic HTML, SEO/JSON-LD & comparison modal markup
├── style.css               # 4 dark themes + mobile-optimized smooth RTL layout
├── app.js                  # Search, trending, comparison dock, offline & exporters
├── sw.js                   # Offline-first PWA Service Worker
├── manifest.json           # Web App Manifest (PWA)
├── icon.svg                # Vector Radar logo
└── LICENSE                 # MIT License
```

</details>

---

## Contributing • المساهمة واقتراح المشاريع

Know an active open-source Android app or a standout engine in **Quran/Tajweed**, **Reverse Engineering**, or **Edge AI**?

* Open a **[New Project Suggestion Issue](https://github.com/Ahmedx512/android-radar/issues/new?title=%D8%A7%D9%82%D8%AA%D8%B1%D8%A7%D8%AD+%D8%A5%D8%B6%D8%A7%D9%81%D8%A9+%D9%85%D8%B4%D8%B1%D9%88%D8%B9%3A+)** with the GitHub repository URL, suggested category, and whether it ships ready `APK` builds or is a technical engine/library.

---

<div align="center">

If this radar saved you time, consider leaving a **⭐ Star** on the repository!

Built with **Pure Go + Vanilla Web + GitHub Actions & Pages** • Licensed under **[MIT](./LICENSE)**

**[🚀 Launch Open Android Radar](https://ahmedx512.github.io/android-radar/)** • **[⬆️ Back to Top](#top)**

</div>
