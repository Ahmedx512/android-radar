<div align="center">

<a href="https://ahmedx512.github.io/android-radar/">
  <img src="./icon.svg" width="108" height="108" alt="Open Android Radar Logo" />
</a>

# رادار المصادر المفتوحة — Open Android Radar

**منصة ذكية مفتوحة المصدر لاكتشاف وتحليل ومقارنة آلاف تطبيقات أندرويد (`APK`) وبرامج ويندوز ومحركات التقنية — تعمل تلقائيًا كل 3 ساعات بمحرك Go قياسي بدون سيرفر أو قواعد بيانات خارجية.**

<p>
  <a href="https://github.com/Ahmedx512/android-radar/actions/workflows/go.yml">
    <img src="https://github.com/Ahmedx512/android-radar/actions/workflows/go.yml/badge.svg" alt="Go Radar Engine Status" />
  </a>
  <a href="https://ahmedx512.github.io/android-radar/apps.json">
    <img src="https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fahmedx512.github.io%2Fandroid-radar%2Fapps.json&query=%24.stats.total&label=Indexed%20Projects&color=0ea5e9&style=flat-square" alt="Live Indexed Projects" />
  </a>
  <a href="https://ahmedx512.github.io/android-radar/apps.json">
    <img src="https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fahmedx512.github.io%2Fandroid-radar%2Fapps.json&query=%24.stats.apk_inspected_count&label=APKs%20Inspected&color=10b981&style=flat-square" alt="Live APKs Inspected" />
  </a>
  <a href="https://ahmedx512.github.io/android-radar/apps.json">
    <img src="https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fahmedx512.github.io%2Fandroid-radar%2Fapps.json&query=%24.engine&label=Engine&color=6366f1&style=flat-square" alt="Engine Version" />
  </a>
  <img src="https://img.shields.io/badge/Schema-v8-38bdf8?style=flat-square" alt="Schema v8" />
  <img src="https://img.shields.io/badge/Go-1.23%20Stdlib-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.23 Zero Dependencies" />
  <img src="https://img.shields.io/badge/Frontend-Vanilla%20PWA-f59e0b?style=flat-square" alt="Vanilla JS PWA" />
  <img src="https://img.shields.io/badge/Deploy-Zero--Commit%20Pages-22c55e?style=flat-square" alt="Zero-Commit GitHub Pages" />
</p>

<p>
  <a href="https://ahmedx512.github.io/android-radar/"><strong>افتح الرادار (عربي)</strong></a> •
  <a href="https://ahmedx512.github.io/android-radar/en/"><strong>English Mode</strong></a> •
  <a href="https://ahmedx512.github.io/android-radar/app/">دليل التطبيقات (SEO)</a> •
  <a href="https://ahmedx512.github.io/android-radar/alternatives/">دليل البدائل</a> •
  <a href="https://ahmedx512.github.io/android-radar/apps.json">Open JSON API</a> •
  <a href="https://ahmedx512.github.io/android-radar/feed.xml">RSS Feed</a>
</p>

</div>

---

## لماذا Open Android Radar؟

| المحور | ما يقدّمه الرادار |
| :--- | :--- |
| **اكتشاف متعدد المصادر** | يجمع ويُطابق آلاف السجلات الحقيقية من **7 محوّلات مصادر مستقلة** (`F-Droid`، `F-Droid Archive`، `IzzyOnDroid`، `GitHub`، `GitLab`، `Codeberg`، وكتالوج المجتمع) + برامج **Windows** الحرة، بدون اشتراط عدد نجوم مرتفع. |
| **فحص APK عن بُعد بدون تنزيل كامل** | يستخدم طلبات **`HTTP Range`** الذكية لقراءة `AndroidManifest.xml` وفهرس الـ ZIP وبلوك التوقيع **`APK Signature Scheme v1/v2/v3`** خلال أجزاء من الثانية واستخراج الصلاحيات والمعماريات والتقنية وبصمة الشهادة. |
| **تقييم Radar Score 3.0 القابل للتفسير** | **6 بروفايلات تقييم** حسب نوع المشروع و**7 محاور مستقلة** (تشمل صحة الصيانة والخصوصية) مع فصل كامل لمؤشر **`data_confidence`** وشرح واضح لنقاط القوة والضعف والبيانات الناقصة. |
| **تصفّح فائق السرعة وأوفلاين (PWA)** | واجهة **Obsidian Radar** بـ Vanilla HTML/CSS/JS بدون إطارات عمل أو CDN، **5 ثيمات** (`Obsidian`, `Light`, `Emerald`, `Violet`, `Amber`)، لوحة أوامر `Ctrl+K`، بحث عربي/أرابيزي 3.0، وتقسيم ذكي للبيانات (`Category Shards`). |

---

## المعمارية وخط المعالجة (Pipeline)

يعمل النظام بالكامل مجانًا عبر **GitHub Actions** كل 3 ساعات (`17 */3 * * *`) وينشر المخرجات كـ **Artifact نظيف** على **GitHub Pages** دون إضافة أي `commit` آلي يلوّث سجل `main`:

```mermaid
flowchart LR
    subgraph Sources["7 Independent Source Adapters"]
        A1["Official F-Droid (index-v2)"]
        A2["F-Droid Archive (archived)"]
        A3["IzzyOnDroid (index-v2)"]
        A4["GitHub Search + GraphQL"]
        A5["GitLab REST v4"]
        A6["Codeberg / Forgejo v1"]
        A7["Community FOSS Catalog"]
    end

    subgraph Engine["Go 12.0 Intelligence Engine (16 Workers + HTTP/2)"]
        B1["Multi-Signal Dedup & Conflict Preservation"]
        B2["43-Category Auto Classifier + QC Gates"]
        B3["Remote APK Inspector (HTTP Range v1/v2/v3)"]
        B4["Exodus Privacy + Visuals + Issue Health 90d"]
        B5["Radar Score 3.0 (6 Profiles) + Data Confidence"]
    end

    subgraph Outputs["Zero-Commit GitHub Pages Artifact"]
        C1["apps.json (Schema v8) + 43 Category Shards"]
        C2["Bilingual SEO Pages (/app & /en/app + hreflang)"]
        C3["26 Alternatives Pages (/alternatives)"]
        C4["Obtainium Bulk Packs (/obtainium/*.json)"]
        C5["RSS feed.xml + sitemap.xml + diff_report.md"]
    end

    Sources --> B1 --> B2 --> B3 --> B4 --> B5 --> Outputs
```

---

## محوّلات المصادر والتوسع (`adapters.go` & `dedup_merge.go`)

| المحوّل | المصدر / البروتوكول | آلية العمل والعزل |
| :--- | :--- | :--- |
| **Official F-Droid** | `f-droid.org/repo/index-v2.json` | استيعاب كامل للفهرس الرسمي بالصلاحيات والأيقونات ولقطات الشاشة و`SHA-256` و`ETag / 304`. |
| **F-Droid Archive** | `f-droid.org/archive/index-v2.json` | استيعاب التطبيقات المؤرشفة مع وسمها بوضوح `maintenance_status: "archived"` دون خلطها بالنشطة. |
| **IzzyOnDroid** | `apt.izzysoft.de/fdroid/repo/index-v2.json` | استيعاب كامل لتطبيقات IzzyOnDroid وبياناتها وملفات الـ APK. |
| **GitHub** | REST API v3 + GraphQL API | مجدول Round-Robin يعطي الأولوية للتصنيفات الأقل تغطية (`per_page=100`) + فحص دفعي لصحة المشاكل (`closed90`/`opened90`) عبر GraphQL. |
| **GitLab & Codeberg** | GitLab v4 / Forgejo v1 | فحص مستودعات وإصدارات المنصات الحرة مع كاش `ETag` وإعادة محاولة تلقائية. |
| **Community Catalog** | `data/community_catalog.json` | قائمة مجتمعية منظّمة للمشاريع الموثّقة قابلة للتوسعة عبر Pull Requests. |
| **Windows FOSS** | `data/windows.json` | فهرس منسّق لأبرز برامج سطح المكتب مفتوحة المصدر لويندوز مع تبويب مستقل. |

> **عزل الأعطال وضبط الجودة:** فشل أي مصدر لا يوقف خط البناء، ويُحفظ الكاش السابق مع تسجيل حالة كل محوّل داخل `stats.adapters` وتقرير `diff_report.md`. كما ترفض بوابات الجودة (`validateQualityGate`) الروابط غير الآمنة (`non-HTTPS`) وأسماء الحزم المشوهة والتصنيفات غير المدعومة والتواريخ غير الصالحة.

### إزالة التكرار وحفظ التعارضات (`Source Provenance`)
* **لا يُدمج تطبيقان بناءً على الاسم وحده أبدًا.** يعتمد الدمج على إشارات متعددة: `PackageName`، معرف `GitHub ID`، رابط المستودع القانوني، أو الموقع الرسمي غير العام.
* عند تطابق تطبيق عبر أكثر من مصدر (مثلاً GitHub وF-Droid)، تُدمج المصادر مع حفظ `distribution_sources` و`source_repositories` بالكامل.
* عند اختلاف مصدرين في الترخيص أو `MinSDK` أو الإصدار أو اسم الحزمة، **لا يُطمس الاختلاف** بل تُسجّل القيمتان داخل `source_conflicts` وتقرير `data/shards/conflicts.json`.

---

## التصنيف الهرمي والتوازن (`43` تصنيفًا × `8` مجالات)

يغطي الفهرس **43 تصنيفًا هرميًا** (40 مجالًا عامًا + 3 تصنيفات تخصصية موروثة لضمان توافق الروابط القديمة) موزعة على **8 مجالات رئيسية**:

1. **الإنتاجية والملفات والأعمال:** الإنتاجية والملاحظات • إدارة الملفات • التخزين والنسخ الاحتياطي • المالية • الأعمال وإدارة المشاريع • أدوات التسوق والباركود.
2. **أدوات المطورين والنظام والبنية التحتية:** أدوات المطورين • هندسة عكسية وفحص APK • أدوات النظام والمراقبة • التخصيص واللانشرات والكيبورد • إمكانية الوصول • البنية التحتية المفتوحة وأدوات التحليل.
3. **الذكاء الاصطناعي وتعلّم الآلة:** تطبيقات الذكاء الاصطناعي المحلي (LLM/OCR/TTS) • محركات تعلّم الآلة والاستدلال.
4. **الخصوصية والأمان والشبكات:** الخصوصية • الأمان وكلمات المرور و2FA • الإنترنت والمتصفحات • الشبكات وVPN وتحليل الحزم.
5. **التواصل والشبكات الاجتماعية والأخبار:** التواصل والمراسلة والبريد • الشبكات الاجتماعية والـ Fediverse • الأخبار وقارئات RSS.
6. **التعليم والعلوم والرياضيات والطب:** التعليم وتعلّم اللغات • العلوم والفلك • الرياضيات والآلات الحاسبة • التعليم الطبي والتمريض والرعاية.
7. **الوسائط والكتب والتصوير والتصميم:** الكتب الإلكترونية والقراءة • مانجا ومانهوا وروايات • الوسائط المتعددة • الصوت والموسيقى والبودكاست • الفيديو والبث • التصوير والكاميرا • الجرافيك والتصميم.
8. **الإسلاميات والحياة والخرائط والألعاب:** القرآن والتجويد والحفظ • محركات القرآن واللغة العربية • التطبيقات الإسلامية والأذكار والصلاة • الخرائط والملاحة • السفر والمواصلات • الطقس والمناخ • الصحة واللياقة • أتمتة المنزل والسحابة الذاتية • الألعاب والمحاكيات • الألغاز والشطرنج • نمط الحياة.

* يجمع المصنّف التلقائي (`classifier.go`) بين تصنيفات F-Droid الأصلية والوسوم والوصف واسم الحزمة بعتبة ثقة (`>= 0.45`)، ويحوّل الحالات غير المؤكدة إلى `pending_review.json`.
* تحسب تحليلات التغطية (`data/shards/coverage.json`) اكتمال البيانات وتوزيع حالات الصيانة (`active` / `low_activity` / `archived` / `unknown`) وتوجّه دورة الاكتشاف التالية تلقائيًا نحو التصنيفات الأقل تغطية.

---

## خوارزمية Radar Score 3.0 (`scoring.go`)

صُمّمت المعادلة لتكون قابلة للشرح والاختبار، مع **6 بروفايلات تقييم** حتى لا يُعاقَب محرك برمجي لعدم امتلاكه APK، ولا يحصل تطبيق على درجة مرتفعة لمجرد كثرة النجوم:

| البروفايل | الصيانة | موثوقية الإصدار | جاهزية APK | التوثيق | صحة المجتمع | الشعبية (مقيدة) | الخصوصية |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **`android_app`** | `22%` | `18%` | `18%` | `10%` | `8%` | `10%` | `14%` |
| **`quran_islamic`** | `24%` | `20%` | `16%` | `12%` | `8%` | `8%` | `12%` |
| **`dev_tool`** | `26%` | `20%` | `12%` | `16%` | `10%` | `8%` | `8%` |
| **`ai_engine`** | `28%` | `18%` | `6%` | `20%` | `14%` | `10%` | `4%` |
| **`library_framework` / `other_tech`** | `28%` | `18%` | `0%` | `24%` | `16%` | `14%` | `0%` |

* **مقياس صحة الصيانة (`healthScore`):** يجمع بين حداثة الكود ومعدل إغلاق المشاكل خلال آخر 90 يومًا (`closed90 / opened90`) مع قاعدة عادلة للمشاريع الصغيرة (`+20`) ورفض صارم لأي تواريخ مستقبلية شاذة.
* **فصل الازدواجية:** لا تُحتسب الـ `Forks` مرتين بين المجتمع والشعبية، ولا تُمنح نقاط إيجابية عمياء لمجرد وجود `open_issues`.
* **شفافية كاملة (`score_explanation`):** يعرض كل مشروع داخل نافذة التفاصيل: البروفايل المستخدم، نقاط القوة، نقاط الضعف، الخصومات، والبيانات غير المتوفرة.

---

## مركز الثقة وفحص الـ APK وApp DNA (`apk_inspector.go` & `intelligence.go`)

* **فحص عن بُعد عبر `HTTP Range`:** يسحب ذيل الـ ZIP والفهرس المركزي و`AndroidManifest.xml` فقط، ويستخرج:
  * الهوية الكاملة: `packageName`، `versionName`، `versionCode`، `minSdk`، `targetSdk`.
  * **App DNA:** التقنية المستخدمة من مكتبات `.so` (`Flutter`, `React Native`, `Jetpack Compose`, `Unity`, `Godot`, `.NET MAUI`, `Rust + Android`) والمعماريات المؤكدة (`arm64-v8a`, `armeabi-v7a`, `x86_64`, `x86`).
  * **شارات بيئة التشغيل:** `Shizuku`، `LSPosed`، `Android TV`، و`Wear OS`.
  * **شهادات التوقيع (`v1` / `v2` / `v3`):** استخراج بصمة `X.509 SHA-256` من `META-INF/*.RSA/.DSA/.EC` أو من بلوك **`APK Sig Block 42`** للتطبيقات الحديثة الموقّعة بـ v2/v3 فقط.
* **كاشف التغييرات بين الإصدارات:** يرصد تلقائيًا تغيّر شهادة التوقيع، تغيّر اسم الحزمة، إضافة أذونات جديدة (`added_perms`)، تضخّم حجم الـ APK غير الطبيعي، إزالة ملف APK، أو التحوّل من `stable` إلى `prerelease`.
* **الخصوصية والمتتبّعات:** شارة **`بلا إنترنت`** عند ثبوت غياب صلاحية `INTERNET` من الـ Manifest، وتكامل اختياري مع **Exodus Privacy** بـ 4 حالات صريحة (`checked_clean`, `checked_trackers`, `not_found`, `unchecked`).

---

## تجربة الواجهة والبحث 3.0 والتوافق المحلي

* **Search Engine 3.0 (`js/search-engine.js`):** بحث هجين **BM25 + Exact + Phrase + Synonyms + Fuzzy (distance 1)** مع تطبيع عربي كامل (تشكيل، تطويل، همزات، ياء/ألف مقصورة، تاء مربوطة، أرقام هندية)، دعم **الأرابيزي** (`mos7af`, `3aksia`, `malafat`, `khsosia`)، وبحث مباشر بصيغة **«بديل لـ»** (`alternative_to`).
* **Compatibility Lab 2.0 (`js/obtainium-packs.js`):** ملف جهاز محلي 100% في `localStorage` (لا يُرسل لأي خادم) يضبط `ABI`، إصدار أندرويد (`SDK`)، وتفضيل `FOSS` / `NoGMS` / `Universal` — ويُظهر 3 حالات صادقة فقط: **`متوافق`** / **`غير متوافق`** / **`بيانات غير كافية`**.
* **Obsidian Radar UI:** رادار تفاعلي في الـ Hero بأيقونات قابلة للضغط، **44 أيقونة محلية** (`icons/*.png`) تعمل أوفلاين، مقارنة 2.0 حتى 3 مشاريع بروابط مشاركة `?cmp=`، قائمة متابعة مع رصد الإصدارات الجديدة وتصدير/استعادة JSON، و`lite-mode` تلقائي للأجهزة المتوسطة مع احترام `prefers-reduced-motion`.
* **SEO وباقات Obtainium:** صفحات ثابتة ثنائية اللغة (`AR + EN` مع `hreflang` وJSON-LD)، **26 صفحة «أفضل بدائل X»**، وباقات **Obtainium JSON** جاهزة لكل قسم (`15` تطبيقًا افتراضيًا آمنًا بدون GitHub Token + نسخة كاملة اختيارية).

---

## واجهة البيانات المفتوحة (Open Data API)

يمكن لأي مطور أو مشروع آخر استهلاك مخرجات الرادار مباشرة بدون مفاتيح API:

| الرابط النسبي | الوصف |
| :--- | :--- |
| `/apps.json` | الفهرس الموحّد (`Schema v8`) مع الإحصائيات وملخص التغطية. |
| `/schemas/apps.schema.json` | مخطط JSON Schema الرسمي (Draft 2020-12) للتحقق من البيانات. |
| `/data/shards/manifest.json` | فهرس شظايا التصنيفات الـ 43 ببصمات `SHA-256`. |
| `/data/shards/cat-<id>.json` | بيانات كل تصنيف كاملة ومفصّلة للتحميل الكسول (Lazy Loading). |
| `/data/shards/coverage.json` | تحليلات تغطية واكتمال البيانات لكل تصنيف. |
| `/data/shards/conflicts.json` | تقرير تعارضات البيانات المرصودة بين المصادر المختلفة. |
| `/obtainium/index.json` | فهرس باقات الاستيراد الجماعي لـ Obtainium لكل تصنيف. |
| `/pending_review.json` | قائمة المرشحين ذوي الثقة المنخفضة أو المعزولين للمراجعة البشرية. |
| `/feed.xml` و `/sitemap.xml` | قناة RSS 2.0 لأحدث الإصدارات وخريطة الموقع ثنائية اللغة (`hreflang`). |

---

<details>
<summary><strong>هيكل المشروع (اضغط للعرض)</strong></summary>

```text
android-radar/
├── main.go                     # المنسّق الرئيسي لمحرك go-radar/12.0
├── adapters.go                 # محوّلات F-Droid وArchive وIzzyOnDroid وCommunity
├── classifier.go               # المصنّف متعدد الإشارات وتحليلات تغطية التصنيفات
├── dedup_merge.go              # إزالة التكرار وحفظ التعارضات وبوابات الجودة والشظايا
├── scoring.go                  # Radar Score 3.0 (6 بروفايلات + healthScore)
├── intelligence.go             # Exodus Privacy + GraphQL Issue Health + Diff Report
├── apk_inspector.go            # فاحص APK عبر HTTP Range (AXML + v1/v2/v3 + Tech Stack)
├── forges.go                   # محوّلات Codeberg وGitLab ومحلّل الروابط
├── visual_enrich.go            # استخراج الأيقونات ولقطات الشاشة من Fastlane وREADME
├── static_gen.go               # مولّد صفحات SEO (AR/EN) والبدائل وباقات Obtainium
├── main_test.go                # اختبارات التقييم والـ AXML والتوقيع v1/v2 والصفحات
├── fixtures_test.go            # اختبارات httptest المعزولة عن الشبكة
├── expansion_test.go           # اختبارات المحوّلات وإزالة التكرار والمصنّف وبوابة الجودة
├── categories.json             # 43 تصنيفًا هرميًا في 8 مجالات رئيسية (v5)
├── index.html / style.css / app.js / sw.js
├── js/                         # icons, i18n, search-engine, watchlist, obtainium-packs
│   └── fx/                     # 10 وحدات مؤثرات خفيفة (lite-mode, radar-canvas, palette...)
├── data/                       # synonyms, alternatives, community_catalog, windows, curated_meta
├── icons/                      # 44 أيقونة PNG محلية عالية الدقة
├── schemas/apps.schema.json    # JSON Schema الرسمي (v8)
├── scripts/                    # telegram_notify.py, fetch_fonts.sh
├── tests/                      # frontend.test.mjs, search_benchmark.py, validate_artifacts.py, check_links.py
└── .github/workflows/          # go.yml (بناء ونشر كل 3 ساعات) + ci.yml (فحص PR فقط)
```

</details>

---

## التشغيل المحلي والاختبارات

```bash
# 1. فحص واختبار محرك Go (بما فيها اختبارات httptest وrace detector)
go vet ./...
go test -race -v ./...

# 2. اختبارات الواجهة (Node.js Built-in Test Runner — بدون اعتماديات)
for f in app.js sw.js js/*.js js/fx/*.js; do node --check "$f"; done
node --test tests/frontend.test.mjs

# 3. تشغيل المحرك محليًا والتحقق من المخرجات ومحرك البحث
GITHUB_TOKEN=your_token go run .
python3 tests/validate_artifacts.py
python3 tests/search_benchmark.py --unit --catalog apps.json

# 4. معاينة الموقع محليًا
python3 -m http.server 8080
```

### أسرار GitHub الاختيارية (Secrets — لا تُوضع في الكود أبدًا)

| السر (`Repository Secret`) | الوظيفة |
| :--- | :--- |
| `EXODUS_API_KEY` | اختياري لرفع موثوقية استعلامات Exodus Privacy API عند الحاجة لمصادقة. |
| `TELEGRAM_BOT_TOKEN` و `TELEGRAM_CHAT_ID` | اختياري لتفعيل نشر قائمة **«نزل النهاردة»** تلقائيًا في قناة تيليجرام عبر `scripts/telegram_notify.py`. |

---

## حدود التحقق الأمني والشفافية (ما لا يثبته النظام)

يفصل الرادار صراحةً بين **4 مفاهيم مستقلة** يجب عدم الخلط بينها:

1. **جودة المشروع (`radar_score`):** تقيس الصيانة وموثوقية الإصدار والتوثيق وجاهزية التثبيت — **وليست شهادة أمان أو مراجعة برمجية للـ APK**.
2. **جاهزية التثبيت (`install_readiness`):** تعكس توفر ملف APK والمعماريات وبيانات التثبيت.
3. **ثقة البيانات (`data_confidence`):** تقيس اكتمال وحداثة وتنوّع مصادر البيانات المجمّعة، ولا تعني أن المشروع أفضل أو أكثر أمانًا.
4. **إشارات السلامة والخصوصية (`integrity_status` & `exodus_status`):**
   * لا تُعرض حالة **`verified`** لمجرد نسخ بصمة `SHA-256` من وصف الإصدار (بل تُعرض `published_hash`)؛ وتُمنح `verified` فقط عند تطابق بصمة شهادة التوقيع المستخرجة مع الإصدار السابق.
   * غياب تقرير متتبّعات أو بيانات SDK يُعرض بوضوح كـ `unchecked` أو `unknown` ولا يُفسّر أبدًا كدليل براءة أو وجود مشكلة أمنية.
   * وجود إذن حساس (مثل الكاميرا أو التخزين) لا يعني أن التطبيق ضار، وإنما يُعرض مع سببه وتنبيه عند تغيّره بين الإصدارات.

---

## المساهمة والترخيص

* لاقتراح تطبيق جديد، الإبلاغ عن رابط معطوب، أو إضافة تصنيف، استخدم [نماذج Issues الجاهزة](https://github.com/Ahmedx512/android-radar/issues/new/choose) أو افتح Pull Request يضيف المشروع في `data/community_catalog.json` (تخضع كل الـ PRs تلقائيًا لفحص `.github/workflows/ci.yml` دون نشر غير معتمد).
* يُوزّع هذا المشروع بموجب رخصة **MIT**.
