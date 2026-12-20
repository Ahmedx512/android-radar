<div align="center">

<img src="https://raw.githubusercontent.com/Ahmedx512/android-radar/main/icon.svg?sanitize=true" width="96" height="96" alt="شعار رادار المصادر المفتوحة" />

# رادار المصادر المفتوحة

**فهرس عربي حيّ يرصد أحدث تطبيقات أندرويد (APK) ومحركات القرآن والهندسة العكسية والذكاء الاصطناعي من GitHub — بتحديث تلقائي كل 3 ساعات، من غير سيرفر، ومن غير زحمة تحديثات آلية على `main`.**

<p>
  <a href="https://ahmedx512.github.io/android-radar/"><img src="https://img.shields.io/badge/Live_Radar-Online-0ea5e9?style=for-the-badge&logo=githubpages&logoColor=white" alt="Live Radar" /></a>
  <a href="#كيف-يعمل-المحرك"><img src="https://img.shields.io/badge/Engine-go--radar_4.0-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go Radar Engine 4.0" /></a>
  <a href="#النشر-النظيف"><img src="https://img.shields.io/badge/Deploy-GitHub_Pages-22c55e?style=for-the-badge&logo=githubactions&logoColor=white" alt="Pages Deploy" /></a>
  <a href="#أبرز-الميزات"><img src="https://img.shields.io/badge/PWA-Offline_Ready-7c3aed?style=for-the-badge&logo=pwa&logoColor=white" alt="PWA Offline Ready" /></a>
  <a href="https://ahmedx512.github.io/android-radar/feed.xml"><img src="https://img.shields.io/badge/RSS-feed.xml-fb923c?style=for-the-badge&logo=rss&logoColor=white" alt="RSS Feed" /></a>
  <a href="#الثيمات-والتجربة-على-الموبايل"><img src="https://img.shields.io/badge/Themes-4_Dark_Modes-f59e0b?style=for-the-badge" alt="4 Dark Themes" /></a>
</p>

**[افتح الرادار المباشر](https://ahmedx512.github.io/android-radar/)** • **[واجهة البيانات `apps.json`](https://ahmedx512.github.io/android-radar/apps.json)** • **[قناة RSS (`feed.xml`)](https://ahmedx512.github.io/android-radar/feed.xml)** • **[اقترح مشروعًا](https://github.com/Ahmedx512/android-radar/issues/new?title=%D8%A7%D9%82%D8%AA%D8%B1%D8%A7%D8%AD+%D8%A5%D8%B6%D8%A7%D9%81%D8%A9+%D9%85%D8%B4%D8%B1%D9%88%D8%B9%3A+)**

</div>

---

| إجمالي المشاريع | تطبيق APK جاهز | محرك وأداة تقنية | تصنيف متخصص | دورة التحديث |
| :---: | :---: | :---: | :---: | :---: |
| **345+** | **261+** | **84+** | **11** | **كل 3 ساعات** |

<sub>الأرقام أعلاه تقريبية من آخر لقطة مسجلة للفهرس، وتُحدّث تلقائيًا في الموقع المباشر مع كل تشغيل للمحرك.</sub>

---

<!--
## معاينة من الموبايل

<p align="center">
  <img src="./screenshots/home.png" width="260" alt="الواجهة الرئيسية" />
  <img src="./screenshots/details.png" width="260" alt="تفاصيل التطبيق" />
  <img src="./screenshots/compare.png" width="260" alt="جدول المقارنة" />
</p>
-->

## أبرز الميزات

| الميزة | ما تقدمه لك عمليًا |
| :--- | :--- |
| **محرك `go-radar/4.0` (Go قياسي)** | مبني بالمكتبات القياسية فقط دون اعتماديات خارجية، مع 8 Workers متوازيين وكاش `ETag 304` ومحدّد معدل بحث |
| **تريند الأسبوع (Rising Stars)** | يحفظ لقطات يومية للنجوم داخل كاش Actions ويحسب الصعود الفعلي (`stars_7d` و`stars_24h`) |
| **شريط «نزل النهاردة»** | صف أفقي سريع يعرض أحدث التطبيقات التي صدر لها تحديث خلال آخر 24 ساعة مع تصفية فورية |
| **تقييم ذكي (Radar Score)** | درجة من `0` إلى `100` تقيس الحداثة وجاهزية الـ APK والشعبية وجودة التوثيق |
| **فرز معمارية ونسخ الـ APK** | استخراج تلقائي لوسوم `arm64-v8a` و`universal` و`armeabi-v7a` و`x86_64` ونسخ `FOSS` / `F-Droid` / `NoGMS` |
| **ملاحظات الإصدار أوفلاين** | ملخص نظيف لأهم تغييرات آخر إصدار متاح حتى بدون إنترنت |
| **مقارنة سريعة جنبًا إلى جنب** | اختر حتى 3 مشاريع لمقارنتها في جدول واحد مع تظليل الأفضل بالأخضر ومشاركة رابط المقارنة |
| **بحث عربي ذكي عابر للأقسام** | بحث محلي متعدد الكلمات يفهم العربية، يكشف النتائج خارج القسم الحالي، مع بحث حي من GitHub API |
| **تطبيق ويب تقدمي (PWA)** | يعمل أوفلاين عبر Service Worker بآخر فهرس محفوظ وقابل للتثبيت على الموبايل مع زر لمسح الكاش |
| **قناة RSS وتصدير فوري** | توليد تلقائي لـ `feed.xml` (آخر 40 إصدارًا)، وتصدير القائمة إلى Markdown أو JSON أو روابط Obtainium |

---

## كيف يعمل المحرك

```mermaid
flowchart LR
    A["categories.json"] --> B["go-radar/4.0<br/>Go Engine"]
    C["GitHub API"] <-->|"8 Workers + ETag 304"| B
    D[("Actions Cache<br/>.radar-cache.json")] <-->|"ETags + Star History"| B
    B --> E["apps.json"]
    B --> F["feed.xml (RSS 2.0)"]
    E --> G["GitHub Pages Artifact<br/>No main Commits"]
    F --> G
    G --> H["PWA Web App<br/>Offline sw.js"]
```

### النشر النظيف

* يعمل `.github/workflows/go.yml` كل 3 ساعات (`0 */3 * * *`) أو يدويًا عبر `workflow_dispatch`.
* تُحفظ بيانات الكاش وسجل النجوم داخل **GitHub Actions Cache** عبر `.radar-cache.json`.
* تُنشر ملفات الموقع و`apps.json` و`feed.xml` عبر **GitHub Pages Artifact** (`deploy-pages`) بدون عمل commits آلية على `main`.
* يتجاهل الـ Workflow التعديلات النصية على `README.md` و`LICENSE` لتجنّب تشغيلات غير ضرورية.

---

## نظام التقييم (`Radar Score`) والتريند

| المحور | الوزن | ما يقيسه |
| :--- | :---: | :--- |
| **حداثة الإصدار والنشاط** | `30` | قرب تاريخ آخر إصدار رسمي (أو آخر Push) من اليوم |
| **جاهزية الـ APK / الإصدار** | `25` | أولوية للإصدارات المستقرة الجاهزة بملف APK مباشر |
| **الشعبية والتفاعل** | `25` | حساب لوغاريتمي للنجوم (`18`) والـ Forks (`7`) |
| **التوثيق وجودة العرض** | `20` | توفر الوصف، الرخصة، الوسوم (`topics`)، وتعدّد ملفات الإصدار |

**تصنيف الدرجات:** `80–100` **ممتاز** • `65–79` **قوي** • `45–64` **جيد** • `<45` **ناشئ**

---

## فرز معمارية ونسخ الـ APK

* **المعماريات:** `arm64-v8a` • `universal` • `armeabi-v7a` • `x86_64` • `x86`
* **النسخ البديلة:** `FOSS` • `F-Droid` • `NoGMS` • `Izzy` • `Full` • `Lite` • `Beta`

---

## الثيمات والتجربة على الموبايل

* **4 ثيمات داكنة:** `obsidian` • `emerald` • `violet` • `amber`
* **أداء سلس:** واجهة عربية `RTL` خفيفة بدون مكتبات خارجية، ومصممة للتمرير السريع على أندرويد.
* **اختصارات:** `/` للبحث السريع، و`Esc` لإغلاق النوافذ المنبثقة.
* **التصدير:** `Markdown` • `JSON` • روابط **Obtainium** (`.txt`) • نسخ الروابط • رابط `feed.xml`.

---

## الربط المباشر (`API` & `Deep Linking`)

* **البيانات (JSON):** `https://ahmedx512.github.io/android-radar/apps.json`
* **القناة (RSS 2.0):** `https://ahmedx512.github.io/android-radar/feed.xml`

<details>
<summary><strong>معاملات الروابط المباشرة (Deep Linking)</strong></summary>

| المعامل | مثال | الوظيفة |
| :--- | :--- | :--- |
| `?type=` | `?type=trending` | `all` / `trending` / `app` / `engine` / `favorites` |
| `?cat=` | `?cat=<id>` | فتح تصنيف محدد مباشرة |
| `?q=` | `?q=quran` | تنفيذ بحث فوري |
| `?sort=` | `?sort=trend` | `score` / `trend` / `release` / `stars` / `forks` / `pushed` / `size` |
| `?abi=` | `?abi=arm64-v8a` | فلترة حسب المعمارية أو `foss` |
| `?lang=` | `?lang=Kotlin` | فلترة حسب اللغة |
| `?new24=1` | `?new24=1` | إصدارات آخر 24 ساعة فقط |
| `?hot=1` | `?hot=1` | النشطة خلال 30 يومًا |
| `?apk=1` | `?apk=1` | APK جاهز فقط |
| `?score70=1` | `?score70=1` | تقييم `70+` فقط |
| `?repo=` | `?repo=owner/name` | فتح تفاصيل مشروع مباشرة |
| `?cmp=` | `?cmp=a/b,c/d` | فتح جدول مقارنة جاهز |

</details>

---

## هيكل المشروع

```text
android-radar/
├── .github/workflows/go.yml   # تشغيل المحرك كل 3 ساعات + نشر GitHub Pages
├── main.go                    # محرك الجمع وتوليد apps.json و feed.xml (go-radar/4.0)
├── categories.json            # التصنيفات واستعلامات البحث والمستودعات المثبّتة
├── index.html                 # الهيكل الرئيسي وبيانات SEO
├── style.css                  # 4 ثيمات داكنة وتصميم RTL سلس للهواتف
├── app.js                     # البحث، التريند، المقارنة، الأوفلاين، والتصدير
├── sw.js                      # Service Worker لدعم العمل بدون إنترنت
├── manifest.json              # إعدادات PWA
└── icon.svg                   # أيقونة وشعار الرادار
```

---

<div align="center">

مبني بـ **Go + Vanilla Web + GitHub Actions + Pages** • **[افتح رادار المصادر المفتوحة الآن](https://ahmedx512.github.io/android-radar/)**

</div>
