<a id="top"></a>

<div align="center">

<a href="https://ahmedx512.github.io/android-radar/">
  <img src="https://raw.githubusercontent.com/Ahmedx512/android-radar/main/icon.svg?sanitize=true&v=3" width="104" height="104" alt="شعار رادار المصادر المفتوحة" />
</a>

# رادار المصادر المفتوحة — Open Android Radar

**فهرس عربي حيّ ومؤتمت يرصد أحدث تطبيقات أندرويد المفتوحة (`APK`) ومحركات القرآن والهندسة العكسية والذكاء الاصطناعي من GitHub — بتقييم ذكي وتحديث تلقائي كل 3 ساعات، بدون سيرفر وبدون تلويث سجل التحديثات.**

<sub>Automated Arabic-first FOSS Android APK & Technical Engines Radar • Powered by pure Go & Zero-Commit GitHub Pages</sub>

<br />

<p>
  <a href="https://ahmedx512.github.io/android-radar/"><img src="https://img.shields.io/badge/Live_Radar-Online-0ea5e9?style=for-the-badge&logo=githubpages&logoColor=white" alt="Live Radar" /></a>
  <a href="#المعمارية-ونظام-النشر-النظيف"><img src="https://img.shields.io/badge/Engine-go--radar_7.0-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="go-radar 4.0" /></a>
  <a href="#المعمارية-ونظام-النشر-النظيف"><img src="https://img.shields.io/badge/Deploy-Zero_Commit_Pages-22c55e?style=for-the-badge&logo=githubactions&logoColor=white" alt="Zero Commit Deploy" /></a>
  <a href="#تجربة-الاستخدام-والثيمات"><img src="https://img.shields.io/badge/PWA-Offline_Ready-7c3aed?style=for-the-badge&logo=pwa&logoColor=white" alt="PWA Offline Ready" /></a>
  <a href="https://ahmedx512.github.io/android-radar/feed.xml"><img src="https://img.shields.io/badge/RSS_2.0-feed.xml-fb923c?style=for-the-badge&logo=rss&logoColor=white" alt="RSS Feed" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-64748b?style=for-the-badge" alt="MIT License" /></a>
</p>

<p>
  <a href="https://ahmedx512.github.io/android-radar/"><strong>افتح الرادار</strong></a> •
  <a href="https://ahmedx512.github.io/android-radar/?type=trending"><strong>تريند الأسبوع</strong></a> •
  <a href="https://ahmedx512.github.io/android-radar/?new24=1"><strong>نزل النهاردة</strong></a> •
  <a href="https://ahmedx512.github.io/android-radar/apps.json"><strong>JSON API</strong></a> •
  <a href="https://ahmedx512.github.io/android-radar/feed.xml"><strong>قناة RSS</strong></a> •
  <a href="https://github.com/Ahmedx512/android-radar/issues/new?title=%D8%A7%D9%82%D8%AA%D8%B1%D8%A7%D8%AD+%D8%A5%D8%B6%D8%A7%D9%81%D8%A9+%D9%85%D8%B4%D8%B1%D9%88%D8%B9%3A+"><strong>اقترح مشروعًا</strong></a>
</p>

<br />

| إجمالي المشاريع | تطبيق APK جاهز | محرك وأداة تقنية | تصنيف متخصص | دورة التحديث |
| :---: | :---: | :---: | :---: | :---: |
| **`385+`** | **`286+`** | **`99+`** | **`12`** | **`3h`** |

<sub>الأرقام أعلاه تمثّل لقطة من الفهرس وتتجدّد تلقائيًا داخل الموقع المباشر مع كل تشغيل لمحرك <code>go-radar/7.0</code>.</sub>

</div>

---

> [!TIP]
> **صُمّم الرادار ليختصر عليك البحث العشوائي في GitHub:** بدل التنقّل بين مشاريع مهجورة أو مستودعات بلا ملفات تثبيت، يجمع المحرك أحدث التطبيقات النشطة، يفرز معماريات `APK` (`arm64-v8a` / `universal` / `FOSS`)، ويحسب تقييم جودة موضوعي وتريند أسبوعي حقيقي — كل ذلك داخل واجهة عربية سريعة تعمل أوفلاين.

<!--
## معاينة من الموبايل

<p align="center">
  <img src="./screenshots/home.png" width="250" alt="الواجهة الرئيسية للرادار" />
  <img src="./screenshots/details.png" width="250" alt="صفحة تفاصيل التطبيق وملفات APK" />
  <img src="./screenshots/compare.png" width="250" alt="جدول المقارنة جنبًا إلى جنب" />
</p>
-->

<div dir="rtl">

## لماذا رادار المصادر المفتوحة؟

| البحث اليدوي في GitHub | رادار المصادر المفتوحة (`go-radar/7.0`) |
| :--- | :--- |
| مستودعات كثيرة متوقفة أو لا تحتوي على ملفات `APK` جاهزة | فرز تلقائي يميّز التطبيقات ذات الإصدارات الجاهزة عن المحركات والأدوات |
| صعوبة اختيار ملف التثبيت المناسب وسط عشرات الملفات | استخراج مباشر لوسوم `arm64-v8a` و`universal` ونسخ `FOSS` و`NoGMS` |
| لا توجد طريقة سريعة لمعرفة ما صدر اليوم أو ما يتصاعد هذا الأسبوع | شريط **«نزل النهاردة»** (آخر 24 ساعة) + تبويب **«تريند الأسبوع»** بلقطات نجوم يومية |
| المقارنة بين تطبيقين تتطلب فتح عدة تبويبات ومراجعة التفاصيل يدويًا | **منصة مقارنة فورية** حتى 3 مشاريع في جدول واحد مع تظليل الأفضل ورابط مشاركة |
| الاعتماد الدائم على الاتصال بالإنترنت | **تطبيق ويب تقدمي (`PWA`)** يحتفظ بآخر فهرس وملاحظات الإصدار للتصفح أوفلاين |

---

## القدرات الأساسية

### 1. محرك الفهرسة والتحليل (`go-radar/7.0`)

* **مكتبات Go القياسية فقط (`Go 1.23`):** صفر اعتماديات خارجية، بناء سريع وتنفيذ خفيف داخل GitHub Actions.
* **معالجة متوازية وكاش ذكي:** 8 عمال متوازيين (`Workers`) مع دعم `ETag / 304 Not Modified` ومحدّد معدل طلبات لتفادي سقف GitHub API.
* **رصد التريند الحقيقي (`Rising Stars`):** تخزين لقطات يومية للنجوم داخل كاش Actions لحساب الصعود الفعلي خلال 24 ساعة (`stars_24h`) و7 أيام (`stars_7d`).
* **تنظيف ملاحظات الإصدار (Offline Changelogs):** تنقيح تلقائي لنصوص Releases من الصور والروابط الطويلة لحفظ ملخص خفيف متاح أوفلاين.
* **توليد قنوات بيانات مفتوحة:** إنتاج `apps.json` (بـ Schema منظم) وقناة `feed.xml` (بمعيار RSS 2.0 لآخر 40 إصدارًا) في كل دورة.

### 2. الواجهة والتجربة العملية (`v7 UI`)

* **بحث عربي ذكي + بحث حي مباشر:** بحث محلي متعدد الكلمات يفهم المرادفات العربية ويكشف النتائج خارج التصنيف الحالي، مع زر **بحث حي** وفحص فوري لآخر إصدار مباشرة من GitHub API.
* **منصة مقارنة جنبًا إلى جنب:** اختر حتى 3 تطبيقات أو محركات لمقارنة التقييم، النجوم، الزيادة الأسبوعية، حجم الـ APK، والمعمارية مع إبراز الأفضل باللون الأخضر.
* **تكامل سلس مع Obtainium والتصدير:** نسخ رابط المشروع لـ **Obtainium** بضغطة واحدة، أو تصدير أي قائمة مفلترة إلى `Markdown (Awesome List)` أو `JSON` أو `.txt` أو نسخ رابط `Atom / RSS`.
* **أداء سلس على أندرويد بدون إطارات عمل:** `HTML / CSS / Vanilla JS` خفيف مصمم لتمرير ناعم على الهواتف (بما في ذلك Brave وChrome) بدون أي مكتبات ثقيلة.

</div>

---

## المعمارية ونظام النشر النظيف

```mermaid
flowchart LR
    subgraph Sources["1. Sources & Config"]
        CAT["categories.json<br/>Queries & Pinned Repos"]
        GH["GitHub REST API<br/>Search & Releases"]
    end

    subgraph Engine["2. Go Radar Engine (v7.0)"]
        GO["radar-engine<br/>8 Workers • ETag 304<br/>Score • ABI • Trend"]
        CACHE[("Actions Cache<br/>.radar-cache.json")]
    end

    subgraph Artifacts["3. Generated Data"]
        JSON["apps.json<br/>Full Index + Stats"]
        RSS["feed.xml<br/>RSS 2.0 (Latest 40)"]
    end

    subgraph Hosting["4. Zero-Commit Delivery"]
        PAGES["GitHub Pages Artifact<br/>actions/deploy-pages"]
        PWA["PWA Client (sw.js)<br/>Offline • 4 Themes"]
    end

    CAT --> GO
    GH <--> GO
    CACHE <--> GO
    GO --> JSON
    GO --> RSS
    JSON --> PAGES
    RSS --> PAGES
    PAGES --> PWA
```

> [!NOTE]
> **نشر نظيف بدون زحمة Commits (`Zero-Commit Pipeline`):** يعمل سير العمل `.github/workflows/go.yml` كل 3 ساعات (`0 */3 * * *`) أو يدويًا، ويحفظ الكاش وسجل النجوم داخل **GitHub Actions Cache**، ثم ينشر ملفات الموقع والبيانات مباشرة عبر **GitHub Pages Artifact** دون إضافة أي `git commit` آلي على الفرع الرئيسي `main`.

---

<div dir="rtl">

## خوارزمية التقييم الذكي (`Radar Score`)

يُقيّم كل مشروع تلقائيًا من **`0` إلى `100`** استنادًا إلى أربعة محاور متوازنة:

| المحور | الوزن | المقياس | ما يتم احتسابه |
| :--- | :---: | :--- | :--- |
| **حداثة الإصدار والنشاط** | **`30`** | `██████████` | قرب تاريخ آخر إصدار رسمي (أو آخر Push) من اليوم |
| **جاهزية الـ APK والإصدار** | **`25`** | `████████░░` | وجود إصدار مستقر وملف `APK` مباشر قابل للتثبيت |
| **الشعبية والتفاعل** | **`25`** | `████████░░` | توزيع لوغاريتمي للنجوم (`18`) والـ Forks (`7`) لعدالة الفرص |
| **التوثيق وجودة العرض** | **`20`** | `███████░░░` | توفر الوصف، الرخصة المفتوحة، الوسوم (`topics`)، وتعدد الأصول |

**تصنيف الدرجات:** `80–100` **ممتاز** • `65–79` **قوي** • `45–64` **جيد** • `<45` **ناشئ**

---

## فرز معمارية ونسخ الـ APK + دليل Obtainium

يحلّل المحرك أسماء ملفات الإصدارات تلقائيًا لترتيب أنسب ملف تثبيت وتمكينك من التصفية حسب جهازك:

| النوع | الوسوم المدعومة | الاستخدام الأنسب |
| :--- | :--- | :--- |
| **معماريات المعالج** | `arm64-v8a` • `universal` • `armeabi-v7a` • `x86_64` • `x86` | اختر `arm64-v8a` لمعظم الهواتف الحديثة، أو `universal` للنسخة الشاملة |
| **النسخ البديلة** | `FOSS` • `F-Droid` • `NoGMS` • `Izzy` • `Full` • `Lite` • `Beta` | لفلترة النسخ الحرة الخالية من خدمات جوجل أو التتبع |

**التحديث التلقائي عبر Obtainium في 3 خطوات:**
1. اضغط على أيقونة النسخ في كارت التطبيق (أو **تصدير القائمة** لملف `.txt`).
2. افتح تطبيق **Obtainium** على أندرويد ← **إضافة تطبيق (Add App)** والصق الرابط.
3. سيراقب Obtainium مستودع GitHub مباشرة ويحدّث التطبيق بأحدث `APK` تلقائيًا.

---

## تجربة الاستخدام والثيمات

* **4 ثيمات داكنة فورية (تُحفظ تلقائيًا بدون وميض):** `Obsidian` (أزرق أوبسيديان) • `Emerald` (زمردي) • `Violet` (بنفسجي سيبراني) • `Amber` (كهرماني تكتيكي).
* **اختصارات لوحة المفاتيح:** اضغط `/` للتركيز السريع على مربع البحث، و`Esc` لإغلاق أي نافذة منبثقة.
* **تثبيت كتطبيق (PWA):** يمكنك إضافته للشاشة الرئيسية في أندرويد وتصفّح آخر فهرس محفوظ حتى بدون إنترنت.

---

## مرجع المطورين والربط المباشر

</div>

<details>
<summary><strong>1. معاملات الروابط المباشرة (Deep Linking Reference)</strong></summary>

<br />

| المعامل | مثال مباشر | الوظيفة |
| :--- | :--- | :--- |
| `?type=` | [`?type=trending`](https://ahmedx512.github.io/android-radar/?type=trending) | التبديل بين `all` و`trending` و`app` و`engine` و`favorites` |
| `?cat=` | `?cat=<id>` | فتح تصنيف محدد مباشرة |
| `?q=` | [`?q=quran`](https://ahmedx512.github.io/android-radar/?q=quran) | تنفيذ بحث فوري عند فتح الصفحة |
| `?sort=` | `?sort=score` | الترتيب حسب `score` / `trend` / `release` / `stars` / `forks` / `pushed` / `size` |
| `?abi=` | [`?abi=arm64-v8a`](https://ahmedx512.github.io/android-radar/?abi=arm64-v8a) | الفلترة حسب معمارية المعالج أو `foss` |
| `?lang=` | `?lang=Kotlin` | الفلترة حسب لغة البرمجة |
| `?new24=1` | [`?new24=1`](https://ahmedx512.github.io/android-radar/?new24=1) | عرض إصدارات آخر 24 ساعة فقط |
| `?hot=1` | `?hot=1` | عرض المشاريع النشطة خلال آخر 30 يومًا |
| `?apk=1` | `?apk=1` | عرض التطبيقات التي تملك ملف `APK` جاهز فقط |
| `?score70=1` | `?score70=1` | عرض المشاريع بتقييم `70+` فقط |
| `?topic=` | `?topic=android` | التصفية حسب وسم GitHub محدد |
| `?repo=` | `?repo=owner/name` | فتح نافذة تفاصيل مشروع بعينه مباشرة |
| `?cmp=` | `?cmp=owner1/app1,owner2/app2` | فتح جدول مقارنة جاهز بين مشروعين أو 3 |

</details>

<details>
<summary><strong>2. واجهة البيانات المفتوحة (<code>apps.json</code> &amp; <code>feed.xml</code>)</strong></summary>

<br />

* **JSON API:** `https://ahmedx512.github.io/android-radar/apps.json`
* **RSS 2.0 Feed:** `https://ahmedx512.github.io/android-radar/feed.xml`

```bash
curl -s https://ahmedx512.github.io/android-radar/apps.json | jq '.stats'
```

```json
{
  "schema_version": 2,
  "generated_at": "2026-12-21T00:00:00Z",
  "engine": "go-radar/7.0",
  "feed_url": "https://ahmedx512.github.io/android-radar/feed.xml",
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
      "primary_url": "https://github.com/owner/ExampleApp/releases/download/v1.0/app-arm64-v8a.apk",
      "has_apk": true,
      "apk_abis": ["arm64-v8a", "universal"],
      "apk_variants": ["FOSS"],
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
<summary><strong>3. التشغيل المحلي والتطوير (Run Locally)</strong></summary>

<br />

```bash
# 1. استنساخ المستودع
git clone https://github.com/Ahmedx512/android-radar.git
cd android-radar

# 2. تشغيل محرك Go لتحديث apps.json و feed.xml (يفضّل تمرير GITHUB_TOKEN لرفع سقف الطلبات)
GITHUB_TOKEN=your_token go run .

# 3. معاينة الموقع محليًا
python3 -m http.server 8080
# ثم افتح http://localhost:8080
```

</details>

<details>
<summary><strong>4. هيكل المستودع (Project Structure)</strong></summary>

<br />

```text
android-radar/
├── .github/
│   └── workflows/
│       └── go.yml          # تشغيل المحرك كل 3 ساعات + كاش + نشر GitHub Pages Artifact
├── main.go                 # محرك الفهرسة والتريند والتقييم وتوليد apps.json و feed.xml
├── go.mod                  # وحدة Go (بدون اعتماديات خارجية)
├── categories.json         # تعريف الـ 12 تصنيفًا هرميًا واستعلامات البحث والمشاريع المثبّتة
├── index.html              # الهيكل الرئيسي وبيانات SEO وJSON-LD ومنصة المقارنة
├── style.css               # 4 ثيمات داكنة وتصميم RTL خفيف وسلس على الموبايل
├── app.js                  # البحث الذكي، التريند، المقارنة، الأوفلاين، والتصدير
├── sw.js                   # Service Worker لدعم العمل بدون إنترنت وإدارة الكاش
├── manifest.json           # إعدادات تطبيق الويب التقدمي (PWA)
├── icon.svg                # شعار وأيقونة الرادار
└── LICENSE                 # رخصة MIT
```

</details>

---

<div dir="rtl">

## المساهمة واقتراح المشاريع

تعرف تطبيق أندرويد مفتوح المصدر نشط، أو محرك في القرآن والتجويد أو الهندسة العكسية أو الذكاء الاصطناعي يستحق الإضافة؟

1. افتح **[Issue جديد لاقتراح إضافة](https://github.com/Ahmedx512/android-radar/issues/new?title=%D8%A7%D9%82%D8%AA%D8%B1%D8%A7%D8%AD+%D8%A5%D8%B6%D8%A7%D9%81%D8%A9+%D9%85%D8%B4%D8%B1%D9%88%D8%B9%3A+)**.
2. أرفق رابط مستودع GitHub، والتصنيف المقترح، وهل يتوفر له ملف `APK` جاهز أم أنه محرك/أداة تقنية.

</div>

---

<div align="center">

مرخّص تحت **[رخصة MIT](./LICENSE)** • مبني بـ **Go + Vanilla Web + GitHub Actions & Pages**

**[افتح رادار المصادر المفتوحة الآن](https://ahmedx512.github.io/android-radar/)** • **[العودة لأعلى](#top)**

</div>
