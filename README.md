<div align="center">

<a href="https://ahmedx512.github.io/android-radar/">
  <img src="https://ahmedx512.github.io/android-radar/icon.svg" alt="شعار رادار المصادر المفتوحة" width="96" height="96" />
</a>

# رادار المصادر المفتوحة — Open Android Radar

**رادار حي ومؤتمت يرصد أحدث تطبيقات أندرويد مفتوحة المصدر (APK) ومحركات القرآن والتجويد والهندسة العكسية والذكاء الاصطناعي من GitHub — بتقييم جودة `Radar Score` وتحديث تلقائي كل 3 ساعات.**

<p>
  <a href="https://ahmedx512.github.io/android-radar/">
    <img src="https://img.shields.io/badge/Live_Radar-GitHub_Pages-0284c7?style=for-the-badge&logo=githubpages&logoColor=white" alt="الموقع المباشر" />
  </a>
  <a href="https://github.com/Ahmedx512/android-radar/actions/workflows/go.yml">
    <img src="https://img.shields.io/github/actions/workflow/status/Ahmedx512/android-radar/go.yml?branch=main&style=for-the-badge&label=Go%20Engine&logo=githubactions&logoColor=white" alt="حالة محرك Go" />
  </a>
  <img src="https://img.shields.io/badge/Go-1.22%2B_Stdlib_Only-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="محرك Go" />
  <a href="https://github.com/Ahmedx512/android-radar/commits/main">
    <img src="https://img.shields.io/github/last-commit/Ahmedx512/android-radar?style=for-the-badge&color=10b981&label=Last%20Sync" alt="آخر تحديث" />
  </a>
  <a href="https://github.com/Ahmedx512/android-radar/blob/main/LICENSE">
    <img src="https://img.shields.io/badge/License-MIT-6366f1?style=for-the-badge" alt="رخصة MIT" />
  </a>
  <a href="https://github.com/Ahmedx512/android-radar/stargazers">
    <img src="https://img.shields.io/github/stars/Ahmedx512/android-radar?style=for-the-badge&color=f59e0b" alt="النجوم" />
  </a>
</p>

<p>
  <a href="https://ahmedx512.github.io/android-radar/"><strong>تصفّح الرادار مباشرة</strong></a>
  &nbsp;•&nbsp;
  <a href="#معمارية-النظام">المعمارية</a>
  &nbsp;•&nbsp;
  <a href="#نظام-التقييم-radar-score">Radar Score</a>
  &nbsp;•&nbsp;
  <a href="#خريطة-التصنيفات">التصنيفات</a>
  &nbsp;•&nbsp;
  <a href="#واجهة-البيانات-للمطورين-json-api">JSON API</a>
  &nbsp;•&nbsp;
  <a href="https://github.com/Ahmedx512/android-radar/issues/new">اقترح مشروعًا</a>
</p>

<table>
  <tr>
    <td align="center" width="160"><h3>345+</h3><sub>إجمالي المشاريع النشطة</sub></td>
    <td align="center" width="160"><h3>261+</h3><sub>تطبيق APK جاهز للتحميل</sub></td>
    <td align="center" width="160"><h3>84+</h3><sub>محرك وأداة تقنية</sub></td>
    <td align="center" width="160"><h3>11</h3><sub>تصنيفًا متخصصًا</sub></td>
    <td align="center" width="160"><h3>3h</h3><sub>دورة التحديث التلقائي</sub></td>
  </tr>
</table>

<sub>الأرقام أعلاه لقطة حديثة من الفهرس وتتجدد تلقائيًا في <a href="https://ahmedx512.github.io/android-radar/">الموقع المباشر</a> مع كل تشغيل للمحرك.</sub>

</div>

---

## لماذا رادار المصادر المفتوحة؟

البحث عن تطبيق أندرويد مفتوح المصدر نشط أو متابعة محركات القرآن والهندسة العكسية داخل GitHub يستهلك وقتًا بين مشاريع مهجورة، أو مستودعات بلا ملفات APK، أو نتائج بحث عشوائية.

| التحدّي | البحث اليدوي في GitHub | رادار المصادر المفتوحة (`go-radar/3.0`) |
| :--- | :--- | :--- |
| **التحقق من وجود APK** | تفتح كل مستودع ثم Releases يدويًا | يتحقق تلقائيًا ويختار أفضل ملف (`universal` / `arm64-v8a` / `foss`) |
| **فلترة المشاريع المهجورة** | نتائج قديمة ومؤرشفة تتصدّر البحث | يستبعد المؤرشف والـ Forks ويقيّم حداثة آخر إصدار بدقة |
| **الجودة قبل الضجيج** | الاعتماد على النجوم فقط | ترتيب ذكي عبر **`Radar Score` (0–100)** + قائمة **`pinned`** منتقاة |
| **متابعة التحديثات** | تفقد عشرات الصفحات المتفرقة | نسخ فوري لـ **Obtainium** و**Atom Feed** وتصدير `.txt` دفعة واحدة |
| **التجربة العربية للموبايل** | واجهة إنجليزية معقدة على الهاتف | واجهة عربية كاملة (RTL) بـ 3 ثيمات وشبكة تصنيفات سريعة |

> [!TIP]
> **لمستخدمي Obtainium:** افتح أي قسم يعجبك في الموقع ← اضغط أيقونة التصدير ⬇ بالأعلى ← اختار **روابط Obtainium (`.txt`)** أو انسخ رابط أي تطبيق بضغطة واحدة من زر **Obtainium** داخل الكارت.

---

## معمارية النظام

يعتمد المشروع على معمارية **Zero-Server / Zero-Dependencies**: محرك مبني بلغة **Go** (بمكتبات اللغة القياسية فقط) يعمل داخل GitHub Actions ويغذّي واجهة ساكنة فائقة السرعة على GitHub Pages.

```mermaid
flowchart LR
    A["GitHub Actions<br/>Cron Every 3 Hours"] --> B["Go Engine (go-radar/3.0)<br/>go vet + go build"]
    C["categories.json<br/>11 Categories + Pinned"] --> B
    D["actions/cache<br/>.radar-cache.json (ETag 304)"] <--> B
    B -->|"8 Parallel Workers"| E["GitHub REST & Search API"]
    E -->|"Releases + APK + Metadata"| B
    B -->|"Radar Score (0-100)"| F["apps.json<br/>Schema v2"]
    F --> G["GitHub Pages Web App<br/>HTML / CSS / JS"]
    F --> H["Obtainium & Atom Feeds"]
    F --> I["External Apps & Bots"]
```

### أبرز نقاط قوة محرك `go-radar/3.0`

* **توازي حقيقي (8 Workers):** فحص إصدارات مئات المستودعات بالتوازي باستخدام Goroutines بدل الفحص التسلسلي البطيء.
* **كاش ذكي (`ETag / 304 Not Modified`):** يحفظ الـ `ETag` في `actions/cache` (بصلاحية 30 يومًا)؛ المستودع الذي لم يتغير يرجع `304` دون استهلاك رصيد REST API.
* **حماية ضد Rate Limits:** تحكم آلي بمعدل استعلامات البحث واحترام ترويسة `Retry-After` مع الاحتفاظ بالبيانات المخزنة عند أي انقطاع مؤقت.
* **اعتماديات صفر (Zero Dependencies):** يعتمد على المكتبة القياسية للغة Go فقط، مع فحص `go vet ./...` وبناء تنفيذي مضغوط `-trimpath -ldflags="-s -w"`.

---

## نظام التقييم (`Radar Score`)

بدل الاعتماد على عدد النجوم وحده، يحسب محرك Go درجة من **0 إلى 100** لكل مشروع لضمان صعود المشاريع النشيطة والجاهزة للأعلى:

| المعيار | الوزن البصري | الحد الأقصى | كيف يُحسب؟ |
| :--- | :---: | :---: | :--- |
| **حداثة آخر إصدار** | `██████░░░░` | **30** | من `30` نقطة (آخر 7 أيام) وحتى `2` نقطة (أقدم من سنة) |
| **جاهزية APK / الإصدار** | `█████░░░░░` | **25** | أولوية لإصدارات APK المستقرة (`25`)، ثم التجريبية (`20`)، ثم المحركات |
| **الانتشار والمجتمع** | `█████░░░░░` | **25** | مقياس لوغاريتمي متوازن للنجوم (`18`) والـ Forks (`7`) |
| **جودة التوثيق والملفات** | `████░░░░░░` | **20** | وصف واضح (`6`) + رخصة معروفة (`6`) + وسوم (`4`) + تعدّد الملفات (`4`) |

<div align="center">

`80–100` **ممتاز** &nbsp;|&nbsp; `65–79` **قوي** &nbsp;|&nbsp; `45–64` **جيد** &nbsp;|&nbsp; `< 45` **ناشئ**

</div>

---

## مميزات الواجهة

<table>
  <tr>
    <th align="right" width="50%">التصميم وتجربة الموبايل</th>
    <th align="right" width="50%">الأدوات والبحث والتصدير</th>
  </tr>
  <tr>
    <td valign="top">
      <ul>
        <li><strong>3 ثيمات ليلية:</strong> أزرق أوبسيديان، زمردي فخم، وبنفسجي سيبراني بتحميل فوري بدون وميض.</li>
        <li><strong>لوحة تصنيفات شبكية (Category Hub):</strong> تعرض الـ 11 قسمًا بوضوح مع تصفية سريعة (الكل / APK / محركات).</li>
        <li><strong>شريط إحصائيات تفاعلي:</strong> ضغطة على أي رقم تنقلك فورًا للتصنيف أو النوع المطابق.</li>
        <li><strong>وضعان للعرض:</strong> شبكة كروت متكاملة أو قائمة مدمجة سريعة.</li>
        <li><strong>مُهيّأة كـ PWA:</strong> قابلة للتثبيت على الشاشة الرئيسية مع SEO وOpen Graph.</li>
      </ul>
    </td>
    <td valign="top">
      <ul>
        <li><strong>بحث محلي + بحث حي في GitHub:</strong> مع ترجمة تلقائية للمصطلحات العربية الشائعة.</li>
        <li><strong>فلاتر وترتيب متقدم:</strong> حسب <code>Radar Score</code>، الحجم، النجوم، اللغة، الوسوم، تقييم <code>70+</code>، أو النشط خلال 30 يومًا.</li>
        <li><strong>فحص لحظي لآخر إصدار:</strong> يجلب أحدث Release وملاحظاته وروابط الـ APK مباشرة من GitHub API.</li>
        <li><strong>مفضلة محلية (<code>localStorage</code>):</strong> حفظ التطبيقات بدون حساب.</li>
        <li><strong>مركز تصدير شامل:</strong> <code>Markdown</code>، و<code>JSON</code>، وملف <code>.txt</code> لـ Obtainium، ونسخ الكل.</li>
      </ul>
    </td>
  </tr>
</table>

---

## خريطة التصنيفات

يغطي الرادار **11 تصنيفًا** مقسمة بين **تطبيقات أندرويد APK جاهزة** و**محركات وأدوات تقنية**:

| القسم | المعرّف (`id`) | النوع | التركيز |
| :--- | :--- | :---: | :--- |
| 🛠️ هندسة عكسية APK | `reverse-engineering` | `APK` | فحص وتحليل وتعديل وتفكيك ملفات APK وSmali |
| ⚙️ محركات وأدوات RE | `re-tools` | `Engine` | محركات تفكيك وتحليل وأدوات CLI وملحقات |
| 📚 مانجا وروايات | `manga-novels` | `APK` | قارئات المانجا والمانهوا والروايات الخفيفة مفتوحة المصدر |
| 📁 مديرو ملفات | `file-managers` | `APK` | مديرو ملفات متقدمون بالأرشفة والشبكة وتخصيص الواجهة |
| 📖 تطبيقات القرآن | `quran-apps` | `APK` | مصاحف وتطبيقات قراءة وحفظ واستماع وتدبر |
| 🕌 برامج دينية شاملة | `islamic-apps` | `APK` | الأذكار والحديث ومواقيت الصلاة والقبلة والمكتبات |
| 🎙️ محركات القرآن والذكاء الاصطناعي | `quran-tech-engines` | `Engine` | التعرف على التلاوة ASR، التجويد، القراءات، والـ APIs |
| ⚡ إنتاجية وملاحظات | `productivity` | `APK` | ملاحظات Markdown، مهام، مذاكرة، وقراءة PDF |
| 🎬 ميديا وفيديو وصوت | `media-players` | `APK` | مشغلات فيديو وصوت وبودكاست بدون إعلانات |
| 🛡️ خصوصية وأمان | `privacy-security` | `APK` | مديرو كلمات مرور، جدران حماية، وتشفير للأندرويد |
| 📦 أدوات نظام ومطورين | `dev-android-tools` | `APK` | متتبعات التحديثات من GitHub، وتطبيقات Terminal والنظام |

---

## واجهة البيانات للمطورين (`JSON API`)

يمكنك استخدام `apps.json` كمصدر بيانات مباشر ومجاني في تطبيقاتك أو بوتاتك أو مشاريعك:

```text
[https://ahmedx512.github.io/android-radar/apps.json](https://ahmedx512.github.io/android-radar/apps.json)
```

```bash
curl -s [https://ahmedx512.github.io/android-radar/apps.json](https://ahmedx512.github.io/android-radar/apps.json) | jq '.stats'
```

<details>
<summary><strong>عرض نموذج لهيكل الاستجابة (<code>schema_version: 2</code>)</strong></summary>

```json
{
  "schema_version": 2,
  "generated_at": "2026-12-20T18:00:00Z",
  "engine": "go-radar/3.0",
  "stats": {
    "total": 345,
    "apps_count": 261,
    "engines_count": 84,
    "with_apk_count": 261,
    "categories_count": 11,
    "etag_hits": 190,
    "api_calls": 420,
    "duration_ms": 48200,
    "avg_score": 72.4
  },
  "categories": [
    {
      "id": "reverse-engineering",
      "label": "هندسة عكسية APK",
      "type": "app"
    }
  ],
  "apps": [
    {
      "id": "owner/repo",
      "name": "ExampleApp",
      "full_name": "owner/repo",
      "type": "app",
      "has_apk": true,
      "pinned": true,
      "stars": 4200,
      "tag": "v2.4.0",
      "apk_size_mb": 14.8,
      "radar_score": 91,
      "score_label": "ممتاز",
      "primary_url": "[https://github.com/owner/repo/releases/download/v2.4.0/app-arm64.apk](https://github.com/owner/repo/releases/download/v2.4.0/app-arm64.apk)"
    }
  ]
}
```

</details>

---

## التشغيل المحلي وهيكل المستودع

<details>
<summary><strong>كيفية تشغيل محرك Go محليًا على جهازك</strong></summary>

1. استنسخ المستودع:
   ```bash
   git clone [https://github.com/Ahmedx512/android-radar.git](https://github.com/Ahmedx512/android-radar.git)
   cd android-radar
   ```
2. شغّل المحرك مع `GITHUB_TOKEN` (اختياري لكنه يُنصح به لرفع حد الـ API إلى 5000 طلب/ساعة):
   ```bash
   export GITHUB_TOKEN="ghp_your_token_here"
   go vet ./...
   go run .
   ```
3. لمعاينة الواجهة محليًا، شغّل أي خادم ملفات ساكنة:
   ```bash
   python3 -m http.server 8080
   ```

</details>

<details>
<summary><strong>هيكل ملفات المشروع</strong></summary>

```text
android-radar/
├── .github/workflows/
│   └── go.yml              # بناء وتشغيل محرك Go وتحديث apps.json كل 3 ساعات
├── main.go                 # محرك الجمع المتوازي (Workers + ETag Cache + Radar Score)
├── go.mod                  # تعريف موديول Go (صفر اعتماديات خارجية)
├── categories.json         # تعريف الـ 11 تصنيفًا، كلمات البحث، وقوائم pinned
├── apps.json               # مخرجات الفهرس المباشرة (schema_version: 2)
├── index.html              # الواجهة الرئيسية + SEO و Open Graph و JSON-LD
├── style.css               # التصميم، 3 ثيمات، شريط الإحصائيات، وشبكة التصنيفات
├── app.js                  # منطق التصفية، البحث الحي، المفضلة، الفحص اللحظي، والتصدير
├── icon.svg                # شعار الرادار
├── manifest.json           # إعدادات PWA
├── update_radar.py         # النسخة السابقة بـ Python (مرجع احتياطي)
└── LICENSE                 # رخصة MIT
```

</details>

---

## خارطة الطريق (Roadmap)

* [x] ترقية محرك الجمع إلى **Go** مع فحص متوازي (`8 Workers`) وكاش `ETag / 304`.
* [x] إطلاق نظام التقييم **`Radar Score` (0–100)** وإحصائيات المحرك في الواجهة.
* [x] تصميم **لوحة التصنيفات الشبكية (Category Hub)** وشريط الإحصائيات التفاعلي.
* [x] تنقية الفهرس بـ **قوائم `pinned`** منتقاة للـ 11 تصنيفًا.
* [ ] إضافة **بحث عابر للأقسام** يقترح نتائج خارج القسم الحالي تلقائيًا.
* [ ] تحويل الموقع إلى **Offline PWA كامل** عبر `sw.js` للعمل بدون إنترنت على آخر فهرس محفوظ.
* [ ] دعم مصادر إضافية بجانب GitHub (مثل **Codeberg** و**IzzyOnDroid**).
* [ ] تتبّع نمو النجوم تاريخيًا (SQLite / Snapshots) لإطلاق قسم **تريند الأسبوع**.
* [ ] إضافة لقطات شاشة حديثة للواجهة داخل التوثيق.

---

## المساهمة

المشروع مفتوح للجميع — مساهمتك بتفرق جدًا في جودة الفهرس:

1. **اقتراح مشروع سريع:** افتح **[Issue جديدة](https://github.com/Ahmedx512/android-radar/issues/new)** واكتب رابط المستودع والتصنيف المناسب.
2. **إضافة مباشرة عبر Pull Request:** أضف اسم المستودع بصيغة `"owner/repo"` داخل مصفوفة `pinned` للقسم المناسب في `categories.json`.
3. **تطوير الكود أو الواجهة:** افتح PR بأي تحسين في محرك `main.go` أو تجربة المستخدم.

---

<div align="center">

مرخّص تحت **[رخصة MIT](LICENSE)** — صُمّم وطُوّر بحب لمجتمع المصادر المفتوحة.

<sub>إذا أفادك الرادار، لا تنسَ دعمه بنجمة ⭐ على GitHub ومشاركته مع المهتمين.</sub>

</div>
