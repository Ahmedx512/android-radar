<div align="center">

<img src="./icon.svg" width="96" height="96" alt="شعار رادار المصادر المفتوحة" />

# رادار المصادر المفتوحة

**فهرس عربي حيّ يرصد أحدث تطبيقات أندرويد (APK) ومحركات القرآن والهندسة العكسية والذكاء الاصطناعي من GitHub — بتحديث تلقائي كل 3 ساعات، من غير سيرفر، ومن غير زحمة في سجل التحديثات.**

<p>
  <a href="https://ahmedx512.github.io/android-radar/"><img src="https://img.shields.io/badge/Live_Radar-Online-0ea5e9?style=for-the-badge&logo=githubpages&logoColor=white" alt="Live Radar" /></a>
  <a href="#كيف-يعمل-المحرك"><img src="https://img.shields.io/badge/Engine-go--radar_4.0-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go Radar Engine 4.0" /></a>
  <a href="#النشر-النظيف"><img src="https://img.shields.io/badge/Deploy-Zero_Commit_Pages-22c55e?style=for-the-badge&logo=githubactions&logoColor=white" alt="Zero Commit Deploy" /></a>
  <a href="#أبرز-الميزات"><img src="https://img.shields.io/badge/PWA-Offline_Ready-7c3aed?style=for-the-badge&logo=pwa&logoColor=white" alt="PWA Offline Ready" /></a>
  <a href="https://ahmedx512.github.io/android-radar/feed.xml"><img src="https://img.shields.io/badge/RSS-feed.xml-fb923c?style=for-the-badge&logo=rss&logoColor=white" alt="RSS Feed" /></a>
  <a href="#الثيمات-والتجربة-على-الموبايل"><img src="https://img.shields.io/badge/Themes-4_Dark_Modes-f59e0b?style=for-the-badge" alt="4 Dark Themes" /></a>
</p>

**[افتح الرادار المباشر](https://ahmedx512.github.io/android-radar/)** • **[واجهة البيانات `apps.json`](https://ahmedx512.github.io/android-radar/apps.json)** • **[قناة RSS (`feed.xml`)](https://ahmedx512.github.io/android-radar/feed.xml)** • **[اقترح مشروعًا](https://github.com/Ahmedx512/android-radar/issues/new?title=%D8%A7%D9%82%D8%AA%D8%B1%D8%A7%D8%AD+%D8%A5%D8%B6%D8%A7%D9%81%D8%A9+%D9%85%D8%B4%D8%B1%D9%88%D8%B9%3A+)**

</div>

---

## أبرز الميزات

| الميزة | ما تقدمه لك عمليًا |
| :--- | :--- |
| **محرك `go-radar/4.0` (Go قياسي)** | مبني بالمكتبات القياسية فقط دون اعتماديات خارجية، مع 8 Workers متوازيين وكاش `ETag 304` ومحدّد معدل بحث ذكي |
| **تريند الأسبوع (Rising Stars)** | يحفظ لقطات يومية للنجوم داخل كاش Actions ويحسب الصعود الفعلي (`stars_7d` و`stars_24h`) لاكتشاف المشاريع المتصاعدة |
| **شريط «نزل النهاردة»** | صف أفقي سريع يعرض أحدث التطبيقات التي صدر لها تحديث خلال آخر 24 ساعة مع تصفية بضغطة واحدة |
| **تقييم ذكي (Radar Score)** | درجة من `0` إلى `100` لكل مشروع تقيس الحداثة وجاهزية الـ APK والشعبية وجودة التوثيق |
| **فرز معمارية ونسخ الـ APK** | استخراج تلقائي لوسوم `arm64-v8a` و`universal` و`armeabi-v7a` و`x86_64` ونسخ `FOSS` / `F-Droid` / `NoGMS` |
| **ملاحظات الإصدار أوفلاين** | تلخيص نظيف لأهم ما جاء في آخر إصدار (خالي من صور وروابط Markdown الطويلة) متاح حتى بدون إنترنت |
| **مقارنة سريعة جنبًا إلى جنب** | اختر حتى 3 مشاريع لمقارنتها في جدول واحد مع تظليل الأفضل بالأخضر وإمكانية مشاركة رابط المقارنة |
| **بحث عربي وذكي عابر للأقسام** | بحث محلي متعدد الكلمات يفهم العربية، يكشف النتائج خارج القسم الحالي، مع بحث حي مباشر من GitHub API |
| **تطبيق ويب تقدمي (PWA)** | يعمل أوفلاين عبر Service Worker بآخر فهرس محفوظ، قابل للتثبيت على الموبايل مع زر لمسح الكاش |
| **قناة RSS وتصدير فوري** | توليد تلقائي لـ `feed.xml` (آخر 40 إصدارًا)، وتصدير القائمة الحالية إلى Markdown أو JSON أو روابط Obtainium |

---

## كيف يعمل المحرك

```mermaid
flowchart LR
    A["categories.json"] --> B["go-radar/4.0<br/>Go Engine"]
    C["GitHub API"] <-->|"8 Workers + ETag 304"| B
    D[("Actions Cache<br/>.radar-cache.json")] <-->|"ETags + Star History"| B
    B --> E["apps.json"]
    B --> F["feed.xml (RSS 2.0)"]
    E --> G["GitHub Pages Artifact<br/>Zero main Commits"]
    F --> G
    G --> H["PWA Web App<br/>Offline sw.js"]
```

### النشر النظيف

تم فصل التحديثات الآلية تمامًا عن سجل الفرع الرئيسي `main`:

* يعمل سير العمل `.github/workflows/go.yml` تلقائيًا كل 3 ساعات (`0 */3 * * *`) أو يدويًا عبر `workflow_dispatch`.
* تُحفظ بيانات الكاش ولقطات النجوم التاريخية داخل **GitHub Actions Cache** عبر `.radar-cache.json`.
* تُنشر ملفات الموقع و`apps.json` و`feed.xml` مباشرةً كـ **GitHub Pages Artifact** (`deploy-pages`) بدون أي `git commit` آلي على `main`.
* يتجاهل الـ Workflow التعديلات النصية على `README.md` و`LICENSE` لتجنّب تشغيلات غير ضرورية.

---

## نظام التقييم (`Radar Score`) والتريند

يحصل كل مشروع داخل الفهرس على تقييم رقمي من **100 نقطة** موزع على 4 محاور:

| المحور | الوزن | ما يقيسه |
| :--- | :---: | :--- |
| **حداثة الإصدار والنشاط** | `30` | قرب تاريخ آخر إصدار رسمي (أو آخر Push) من اليوم |
| **جاهزية الـ APK / الإصدار** | `25` | أولوية للإصدارات المستقرة الجاهزة بملف APK مباشر |
| **الشعبية والتفاعل** | `25` | حساب لوغاريتمي للنجوم (`18`) والـ Forks (`7`) لضمان توازن الفرص |
| **التوثيق وجودة العرض** | `20` | توفر الوصف، الرخصة، الوسوم (`topics`)، وتعدّد ملفات الإصدار |

**تصنيف الدرجات:** `80–100` **ممتاز** • `65–79` **قوي** • `45–64` **جيد** • `<45` **ناشئ**

أما تبويب **«تريند الأسبوع»** فيعتمد على مقارنة نجوم اليوم مع لقطة سابقة محفوظة (أقرب لقطة من 5–10 أيام لحساب `stars_7d`، ومن 1–3 أيام لحساب `stars_24h`) مع عرض عدد أيام القياس الفعلية بدقة.

---

## فرز معمارية ونسخ الـ APK

يحلّل المحرك أسماء ملفات الـ APK المرفقة بكل إصدار ليرتّب أفضل رابط تحميل تلقائيًا ويمكّنك من التصفية حسب جهازك:

* **المعماريات:** `arm64-v8a` (معظم الهواتف الحديثة) • `universal` (نسخة شاملة) • `armeabi-v7a` (32-bit) • `x86_64` • `x86`
* **النسخ البديلة:** `FOSS` • `F-Droid` • `NoGMS` • `Izzy` • `Full` • `Lite` • `Beta`

---

## الثيمات والتجربة على الموبايل

* **4 ثيمات داكنة فورية (بدون وميض عند الفتح):** `obsidian` (أزرق أوبسيديان) • `emerald` (زمردي فخم) • `violet` (بنفسجي سيبراني) • `amber` (كهرماني تكتيكي)
* **أداء سلس على أندرويد:** واجهة عربية `RTL` خفيفة بدون مكتبات أو إطارات عمل، وتمرير ناعم مع عرض كامل للشاشة على الهواتف وشريط تنقل ثابت على سطح المكتب.
* **اختصارات لوحة المفاتيح:** اضغط `/` للتركيز السريع على البحث، و`Esc` لإغلاق أي نافذة منبثقة.
* **طرق التصدير:** `Markdown (Awesome List)` • `JSON` • روابط جاهزة لـ **Obtainium** (`.txt`) • نسخ جميع الروابط • نسخ رابط `feed.xml`.

---

## الربط المباشر والبيانات المفتوحة (`API` & `Deep Linking`)

* **ملف البيانات الرئيسي (JSON):** `https://ahmedx512.github.io/android-radar/apps.json`
* **قناة التحديثات (RSS 2.0):** `https://ahmedx512.github.io/android-radar/feed.xml`

<details>
<summary><strong>عرض معاملات الروابط المباشرة (Deep Linking)</strong></summary>

يمكنك مشاركة أي تصفية أو تطبيق أو مقارنة مباشرة عبر الرابط:

| المعامل | مثال | الوظيفة |
| :--- | :--- | :--- |
| `?type=` | `?type=trending` | التبديل بين `all` و`trending` و`app` و`engine` و`favorites` |
| `?cat=` | `?cat=<id>` | فتح تصنيف محدد مباشرة |
| `?q=` | `?q=quran` أو `?q=arm64` | تنفيذ بحث فوري عند فتح الصفحة |
| `?sort=` | `?sort=trend` | الترتيب حسب `score` / `trend` / `release` / `stars` / `forks` / `pushed` / `size` |
| `?abi=` | `?abi=arm64-v8a` | فلترة حسب المعمارية أو `foss` |
| `?lang=` | `?lang=Kotlin` | فلترة حسب لغة البرمجة |
| `?new24=1` | `?new24=1` | عرض إصدارات آخر 24 ساعة فقط |
| `?hot=1` | `?hot=1` | عرض المشاريع النشطة خلال 30 يومًا |
| `?apk=1` | `?apk=1` | عرض المشاريع ذات ملف APK جاهز فقط |
| `?score70=1` | `?score70=1` | عرض المشاريع بتقييم `70+` فقط |
| `?topic=` | `?topic=android` | تصفية بوسم GitHub محدد |
| `?repo=` | `?repo=owner/name` | فتح نافذة تفاصيل مشروع بعينه مباشرة |
| `?cmp=` | `?cmp=a/b,c/d` | فتح جدول مقارنة جاهز بين مشروعين أو 3 |

</details>

<details>
<summary><strong>عرض نموذج مختصر لهيكل <code>apps.json</code></strong></summary>

```json
{
  "schema_version": 2,
  "generated_at": "2026-12-20T00:00:00Z",
  "engine": "go-radar/4.0",
  "feed_url": "[https://ahmedx512.github.io/android-radar/feed.xml](https://ahmedx512.github.io/android-radar/feed.xml)",
  "stats": {
    "total": 345,
    "apps_count": 0,
    "engines_count": 0,
    "released_24h": 0,
    "rising_count": 0,
    "avg_score": 0.0
  },
  "categories": [
    { "id": "...", "label": "...", "description": "...", "type": "app" }
  ],
  "apps": [
    {
      "name": "ExampleApp",
      "full_name": "owner/ExampleApp",
      "primary_url": "[https://github.com/owner/ExampleApp/releases/download/](https://github.com/owner/ExampleApp/releases/download/)...",
      "has_apk": true,
      "apk_abis": ["arm64-v8a", "universal"],
      "apk_variants": ["FOSS"],
      "stars_7d": 120,
      "is_new_24h": true,
      "release_notes": "ملخص نظيف لأهم تغييرات آخر إصدار...",
      "radar_score": 92,
      "score_label": "ممتاز"
    }
  ]
}
```

</details>

---

## هيكل المشروع

```text
android-radar/
├── .github/
│   └── workflows/
│       └── go.yml          # تشغيل المحرك كل 3 ساعات + كاش + نشر Pages بدون commits على main
├── main.go                 # محرك الجمع والتحليل وتوليد apps.json و feed.xml (go-radar/4.0)
├── categories.json         # تعريف التصنيفات واستعلامات البحث والمستودعات المثبّتة
├── index.html              # الهيكل الرئيسي وبيانات SEO وJSON-LD ومنصة المقارنة
├── style.css               # 4 ثيمات داكنة وتصميم RTL سلس للهواتف
├── app.js                  # البحث الذكي، التريند، المقارنة، الأوفلاين، والتصدير
├── sw.js                   # Service Worker لدعم العمل بدون إنترنت وتخزين الكاش
├── manifest.json           # إعدادات تثبيت التطبيق (PWA)
└── icon.svg                # أيقونة وشعار الرادار
```

---

## المساهمة واقتراح المشاريع

تعرف تطبيق أندرويد مفتوح المصدر نشط، أو محرك في القرآن أو الهندسة العكسية أو الذكاء الاصطناعي يستحق الإضافة؟

1. افتح **[GitHub Issue جديد لاقتراح إضافة](https://github.com/Ahmedx512/android-radar/issues/new?title=%D8%A7%D9%82%D8%AA%D8%B1%D8%A7%D8%AD+%D8%A5%D8%B6%D8%A7%D9%81%D8%A9+%D9%85%D8%B4%D8%B1%D9%88%D8%B9%3A+)**.
2. اكتب رابط المستودع على GitHub، التصنيف المقترح، وهل هو تطبيق APK جاهز أم محرك/تقنية مع وصف مختصر.

---

<div align="center">

مبني بـ **Go + Vanilla Web + GitHub Actions + Pages** • **[افتح رادار المصادر المفتوحة الآن](https://ahmedx512.github.io/android-radar/)**

</div>
