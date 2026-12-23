<div align="center" dir="rtl">

# 🛰️ رادار المصادر المفتوحة — Open Android Radar (`v14.0`)

**منصّة استخبارات هندسية وإحصائية وتحقق جنائي مفتوحة المصدر لتطبيقات أندرويد (APK) وبرامج ويندوز ومحركات التقنية — تعمل تلقائيًا 100% بلا سيرفرات وبلا قواعد بيانات خارجية وبلا مكتبات خارجية.**

[![Engine](https://img.shields.io/badge/Engine-go--radar%2F14.0-499bff?style=for-the-badge)](https://ahmedx512.github.io/android-radar/status.json)
[![Schema](https://img.shields.io/badge/Schema-v9%20%2B%20API%20v1-34e4a4?style=for-the-badge)](https://ahmedx512.github.io/android-radar/schemas/apps.schema.json)
[![Observatory](https://img.shields.io/badge/FOSS%20Observatory-2.0%20Math%20Core-a78bfa?style=for-the-badge)](https://ahmedx512.github.io/android-radar/observatory/)
[![Local APK Lab](https://img.shields.io/badge/APK%20Forensic%20Lab-Zero--Upload%20Client--Side-ffbc43?style=for-the-badge)](https://ahmedx512.github.io/android-radar/inspect/)
[![Go Stdlib](https://img.shields.io/badge/Go-1.23%2B%20Zero--Deps-00add8?style=for-the-badge)](./go.mod)
[![CSP](https://img.shields.io/badge/Security-Strict%20CSP%20%2B%20Zero--CDN-34e4a4?style=for-the-badge)](./SECURITY.md)

<br/>

<a href="https://ahmedx512.github.io/android-radar/"><strong>🚀 افتح الرادار (عربي)</strong></a> •
<a href="https://ahmedx512.github.io/android-radar/en/"><strong>🌐 English Mode</strong></a> •
<a href="https://ahmedx512.github.io/android-radar/observatory/"><strong>📊 مرصد المصادر المفتوحة 2.0</strong></a> •
<a href="https://ahmedx512.github.io/android-radar/inspect/"><strong>🔬 فاحص APK الجنائي المحلي</strong></a> •
<a href="https://ahmedx512.github.io/android-radar/app/">دليل التطبيقات (SEO)</a> •
<a href="https://ahmedx512.github.io/android-radar/alternatives/">دليل البدائل</a> •
<a href="https://ahmedx512.github.io/android-radar/digest/">النشرة الأسبوعية</a> •
<a href="https://ahmedx512.github.io/android-radar/api/v1/search-index.json">Static API v1</a> •
<a href="https://ahmedx512.github.io/android-radar/feed.xml">RSS</a>

<br/><br/>

[![Open Android Radar FOSS Observatory](https://ahmedx512.github.io/android-radar/observatory/card.svg)](https://ahmedx512.github.io/android-radar/observatory/)

</div>

---

## 🎯 لماذا Open Android Radar `v14.0`؟ (نقلة أواخر 2026)

مع نهاية **2026**، شهد عالم تطبيقات أندرويد مفتوحة المصدر تحوّلات عميقة: تشديد متطلبات **Android 15/16** حول محاذاة صفحات الذاكرة **`16 KB Page Size`** للمكتبات الثنائية `.so`، وتعدّد قنوات التوزيع (`Official F-Droid`، `IzzyOnDroid`، `GitHub`، `GitLab`، `Codeberg`) مع تضارب مفاتيح التوقيع بينها، وصعود أدوات التحديث المباشر مثل `Obtainium`، وتزايد الحاجة للشفافية الجنائية بدون الاعتماد على خوادم مغلقة أو أطراف ثالثة.

صُمّم **Open Android Radar `v14.0`** ليجمع **4 محرّكات متكاملة** داخل مستودع واحد يعمل مجانًا عبر **GitHub Actions + GitHub Pages (Zero-Commit Deployment)** بصفر مكتبات خارجية (`Go Stdlib` + `Vanilla JS/CSS`):

| المحرّك / الوحدة | المسار / الملف | التقنية | الدور الأساسي |
| :--- | :--- | :--- | :--- |
| **1. محرّك الاستيعاب والفحص السحابي** | `main.go`, `adapters.go`, `forges.go`, `dedup_merge.go`, `apk_inspector.go` | **Go 1.23+ (Stdlib فقط)** | يجمع ويطابق آلاف المشاريع من 7 محوّلات مصادر مستقلة، ويفحص الـ APK عن بُعد عبر طلبات **`HTTP Range`** الذكية بدون تنزيل الملف كاملًا. |
| **2. نظام التقييم والثقة `Score 4.0`** | `scoring.go`, `engine_v13.go`, `intelligence.go`, `classifier.go` | **Go 1.23+** | 6 بروفايلات تقييم × 7 محاور قابلة للتفسير مع فصل كامل لمؤشر **`data_confidence`**، وتتبع مصدر كل حقل (`Provenance`) وتاريخ شهادات التوقيع (`cert_history`). |
| **3. مرصد المصادر المفتوحة `2.0`** | `observatory.go`, `js/observatory.js`, `observatory.css` | **Go Math Core + HiDPI Canvas + SVG** | محرّك رياضيات وإحصاء متقدم (15+ خوارزمية علمية: `Jacobi-PCA`, `Power-Law MLE`, `Benford`, `Kaplan-Meier`, `Spearman`, `K-Means++`, `JSD`, `Bootstrap CI`, `PageRank + Modularity Q`, `Pareto Skyline`) يولّد `/observatory/` و`card.svg` و`og.png` و`observatory.json`. |
| **4. فاحص APK الجنائي المحلي (صفر رفع)** | `inspect_gen.go`, `js/apk-inspector.js` | **DataView + DecompressionStream + WebCrypto** | يحلّل أي ملف `.apk` محليًا داخل متصفحك (بدون رفع بايت واحد): `ZIP EOCD`، `AXML` + المكونات المصدّرة، رؤوس `DEX` ومقياس الـ `64K`، تقوية `ELF64` (`16KB`/`NX`/`RELRO`/`PIE`)، إنتروبيا **Shannon** للبايتات، **مقارنة ثنائية بين ملفّين (`APK A vs B`)**، ومطابقة `SHA-256` مع سجل الرادار الرسمي. |

---

## 🏗️ المعمارية وخط المعالجة (Zero-Server Pipeline)

يعمل النظام تلقائيًا كل 3 ساعات (`17 */3 * * *`) عبر GitHub Actions وينشر مخرجاته كـ Artifact نظيف على **GitHub Pages** دون تلويث سجل `main` بـ commits آلية:

```mermaid
flowchart LR
  subgraph S["1. Ingestion & Hardening (Go Stdlib)"]
    FD["F-Droid + Archive"] --> DM["dedup_merge.go\nConflict Resolution"]
    IZ["IzzyOnDroid"] --> DM
    FG["GitHub REST+GraphQL\nGitLab • Codeberg"] --> DM
    WN["Windows & Community\nCatalogs"] --> DM
  end

  subgraph I["2. Remote Forensics & Score 4.0"]
    DM --> APK["apk_inspector.go\nHTTP Range ZIP/AXML/Sig"]
    APK --> SC["scoring.go + engine_v13.go\nScore 4.0 + Provenance + Cert History"]
  end

  subgraph M["3. FOSS Observatory 2.0 (Pure Go Math)"]
    SC --> OBS["observatory.go\nJacobi-PCA • CSN MLE • Benford\nKaplan-Meier • K-Means++ • JSD\nBootstrap CI • PageRank+Q • Pareto"]
  end

  subgraph G["4. Static Artifacts & Client Lab"]
    SC --> API["Static API v1 + Shards\nSEO Pages + RSS + Obtainium"]
    OBS --> OUI["/observatory/ + card.svg + og.png"]
    G2["inspect_gen.go"] --> LAB["/inspect/ Zero-Upload Lab\nELF64 16KB/NX/RELRO/PIE\nDEX 64K • Entropy • A vs B Diff"]
  end

  API --> GP["GitHub Pages Artifact\n(Zero-Commit Deploy)"]
  OUI --> GP
  LAB --> GP
```

---

## 🧮 المواصفات الرياضية والخوارزمية — مرصد المصادر المفتوحة `2.0` (`observatory.go`)

صُمّم `observatory.go` كمحرّك تحليل علمي كامل مكتوب **من الصفر بلغة Go القياسية (صفر تبعيات خارجية)**، وتخضع كل معادلة لاختبارات وحدات صارمة في `observatory_test.go`:

| الخوارزمية / النموذج | الصيغة الرياضية / المنهجية | المخرجات والدلالة الهندسية |
| :--- | :--- | :--- |
| **Exact Jacobi $5 \times 5$ Eigen-PCA** | $A' = G^\top A G$ حتى $\max_{p\neq q}\lvert a_{pq}\rvert < 10^{-11}$ | استخراج دقيق لكل القيم الذاتية $\lambda_1 \dots \lambda_5$ وإسقاط الـ 43 تصنيفًا في الفضاء الذاتي `(PC1, PC2)` مع حفظ أثر المصفوفة وتعامل تام بدون فقدان دقة. |
| **Power-Law Tail MLE (Clauset–Shalizi–Newman)** | $\hat{\alpha} = 1 + n\left[\sum_{i=1}^n \ln\frac{x_i}{x_{\min}-0.5}\right]^{-1}$ مع اختيار $x_{\min}$ الأقل في $\text{KS } D$ | يحدد هل توزيع النجوم في منظومة أندرويد مفتوحة المصدر يتبع شبكات `Scale-Free` أم حالة التطرّف الفائق `Winner-Take-All` ($\alpha < 2$). |
| **Newcomb–Benford Forensics** | $P(d) = \log_{10}(1 + 1/d)$, اختبار $\chi^2$ + `MAD` | اختبار طب شرعي إحصائي للرقم الأول في نجوم المشاريع لقياس النمو العضوي مقابل أثر عتبات التصفية. |
| **Kaplan–Meier Survival + Nelson–Aalen** | $\hat{S}(t) = \prod_{t_i \le t}\left(1-\frac{d_i}{n_i}\right)$, تباين Greenwood 95%، و$\hat{H}(t) = \sum \frac{d_i}{n_i}$ | منحنى بقاء مشاريع FOSS عند `6m..10y` مع معالجة المشاريع النشطة كـ `right-censored` وحساب العمر الوسيط. |
| **Spearman $6 \times 6$ Rank Matrix** | $\rho = \text{corr}(\text{rank}(X), \text{rank}(Y))$ + تقريب $p$-value ذي الذيلين (`*`, `**`, `***`) | كشف الارتباطات غير الخطية بين `[التقييم، النجوم، حجم APK، MinSDK، الثقة، الحداثة]` مع معالجة الرتب المتساوية. |
| **Gaussian KDE (Silverman)** | $\hat{f}(x) = \frac{1}{nh}\sum K\!\left(\frac{x-x_i}{h}\right)$, $h = 0.9\min(\hat{\sigma},\text{IQR}/1.34)n^{-1/5}$ | منحنى كثافة احتمالي مستمر واكتشاف تلقائي للقمم متعددة الأنماط (`Modes`) فوق توزيع التقييمات. |
| **Jensen–Shannon Divergence & Hellinger** | $\text{JSD}(P\parallel Q) = \frac{1}{2}D_{\text{KL}}(P\parallel M)+\frac{1}{2}D_{\text{KL}}(Q\parallel M) \in [0,1]$ بت | قياس التباعد البنيوي المتماثل بين توزيعات الجودة في `F-Droid` و`IzzyOnDroid` و`GitHub / Forges`. |
| **Deterministic Bootstrap 95% CI** | `Xorshift64*` PRNG ببذور ثابتة ($B = 500$ إعادة معاينة) | فترات ثقة 95% حتمية وقابلة للتكرار لوسيط التقييم ومتوسط التقييم ونسبة التطبيقات الأوفلاين. |
| **Deterministic K-Means++ + Silhouette** | توحيد Z-Score على 5 أبعاد + تهيئة farthest-first + $s_i = \frac{b_i-a_i}{\max(a_i,b_i)}$ | تقسيم الكتالوج آليًا إلى 5 أنماط سلوكية (*العمالقة، جواهر الأوفلاين، أدوات متخصصة، تطبيقات ضخمة، إرثية*) مع تقييم جودة العناقيد. |
| **Multi-Objective 3D Pareto Frontier** | مجموعة `Skyline` غير المهيمن عليها لـ $\max(\text{Score}), \min(\text{MB}), \min(\text{Perms})$ | استخراج النخبة المثلى رياضيًا التي لا يتفوق عليها أي تطبيق آخر في الجودة وخفة الحجم وقلة الصلاحيات معًا. |
| **Permission Genome Graph** | `PageRank` ($d=0.85$) + Label Propagation + **Modularity $Q$** + Clustering $C$ + `PMI` + `Jaccard` + `Lift` | رسم شبكة فيزيائية تفاعلية (Fruchterman–Reingold) لأعلى 20 صلاحية مع تلوين حسب المجتمعات أو الحساسية وسحب العقد باليد. |
| **Diversity, Inequality & Outliers** | Shannon $H$ (bits), $N_{\text{eff}} = 2^H$, `HHI`, `Gini + Lorenz`, و`Robust MAD` ($M_i \ge 4.5$) | قياس التنوع مقابل الاحتكار في اللغات والرخص والمنظمات، وكشف التطبيقات المتضخمة حجميًا داخل كل إطار. |
| **Exact 4D Phone Compatibility Cube** | مصفوفة مضغوطة `[minSDKBucket, abiMask, sizeBucket, flagsMask, count]` | محاكي توافق فوري ودقيق في المتصفح بدون الحاجة لتحميل ملف `apps.json` الكامل. |

---

## 🔬 فاحص الـ APK الجنائي المحلي — Zero-Upload Lab (`/inspect/` & `/en/inspect/`)

يعمل بالكامل داخل متصفحك عبر **`DataView`** و**`DecompressionStream('deflate-raw')`** و**`WebCrypto`** — **لا يغادر بايت واحد من ملفاتك جهازك**:

1. **فك الأرشيف والـ Manifest الثنائي (`AXML`):** استخراج `packageName`, `versionName`, `versionCode`, `minSdk`, `targetSdk`, الصلاحيات، مؤشرات الأمان (`debuggable`, `allowBackup`, `usesCleartextTraffic`)، وعدّاد **المكونات المصدّرة (`exported="true"` activities/services/receivers/providers)**.
2. **محلّل رؤوس `DEX` الثنائية (`dex\n035..041`):** فحص كل ملف `classes*.dex` لاستخراج عدد الكلاسات والدوال والخيوط النصية ومقياس استهلاك حد الـ **`64K Methods` (`methods / 65536`)**.
3. **فاحص تقوية الثنائيات `ELF64/ELF32` لأندرويد 15/16:** يفحص مكتبات `lib/arm64-v8a/*.so` للتحقق من:
   * **`16 KB Page Size`** (`PT_LOAD p_align >= 16384`)
   * **`NX Stack`** (`PT_GNU_STACK` بدون بت التنفيذ `PF_X`)
   * **`RELRO`** (`PT_GNU_RELRO`) و**`PIE`** (`ET_DYN`)
4. **ماسح إنتروبيا Shannon للبايتات (`Sliding-Window Byte-Entropy`):** يحسب $H(B) \in [0, 8]$ بت/بايت عبر 48 نافذة لكل `.dex` و`.so` مع شريط حراري SVG فوري لكشف التعبئة والتشفير (`> 7.2` بت/بايت).
5. **المقارنة الثنائية المحلية (`Side-by-Side APK Diff: A vs B`):** اسحب نسختين من أي APK (قديمة مقابل جديدة، أو نسخة GitHub مقابل F-Droid) لاستخراج فرق الحجم، فرق دوال DEX، الصلاحيات المضافة والمحذوفة، المكتبات `.so` الجديدة، وحالة توافق `16 KB`.
6. **المطابقة الحية مع سجل الرادار:** يحسب `SHA-256` للملف عبر `WebCrypto` ويطابقه تلقائيًا مع `/index.min.json` و`/api/v1/apps/<slug>.json`.

---

## 🛠️ طريقة البناء، التطوير المحلي، والاختبار الشامل

### المتطلبات
* **Go `1.23+`** (بدون أي حزم خارجية — `go.mod` صافي تمامًا).
* **Node.js `20+`** (لتشغيل اختبارات الواجهة `node --test`).
* **Python `3.10+`** (لـ `validate_artifacts.py` و`search_benchmark.py` و`apply_v14.py`).

### 1. تطبيق حزمة `v14.0` على ويندوز + GitHub Desktop
1. افتح مستودع `android-radar` في **GitHub Desktop** وتأكد أنك على فرع `v13` (أو الفرع المستهدف).
2. فك ضغط **`android-radar-14.0-masterpiece.zip`** مباشرةً داخل مجلد المستودع ووافق على استبدال الملفات.
3. اضغط ضغطتين على **`APPLY_V14.bat`** — سيقوم تلقائيًا بتشغيل `scripts/apply_v14.py` (أو `scripts/apply_v14.ps1` عبر PowerShell المدمج في ويندوز إذا لم تكن Python مثبّتة)، وربط كل الملفات، وإصلاح محاذاة `gofmt`.
4. ارجع إلى **GitHub Desktop** ← راجع التغييرات ← اضغط **Commit** ثم **Push origin**.

### 2. أوامر الفحص والبناء المحلي (Linux / Windows / Termux)

```bash
# 1) فحص التنسيق، التحليل الساكن، واختبارات السباق (بما فيها كل معادلات Observatory 2.0)
gofmt -d . && test -z "$(gofmt -l .)"
go vet ./...
go test -race -count=1 ./...

# 2) بناء المحرّك وتشغيله محليًا (يستفيد من GITHUB_TOKEN اختياريًا لرفع حد API)
go build -o radar-engine .
./radar-engine

# 3) اختبارات الواجهة الأمامية والبحث والتحقق من سلامة المخرجات
node --test tests/frontend.test.mjs
python3 tests/search_benchmark.py --unit --synonyms data/synonyms.json
python3 tests/validate_artifacts.py
```

### 3. خط CI/CD في GitHub Actions
* **`.github/workflows/ci.yml` (`PR CI Verification`):** يعمل على كل Pull Request ويفرض نجاح `gofmt`, `go vet`, `go test -race`, `Fuzz` seeds, فحص صيغة JS, `node --test`, و`search_benchmark.py`.
* **`.github/workflows/go.yml` (`Go Radar Engine`):** يعمل كل 3 ساعات على `main` (أو يدويًا عبر `workflow_dispatch`)، يستعيد الكاش وسجل التاريخ `history.json` و`observatory/history.json`، يبني البيانات والمرصد وصفحات SEO وفاحص APK، يتحقق عبر `validate_artifacts.py`، ثم ينشر المخرجات مباشرة على **GitHub Pages** كـ Artifact نظيف.

---

## 📂 هيكل المستودع ونقاط النهاية المفتوحة (Static API v1)

```text
android-radar/
├── main.go                 # المنسّق الرئيسي للمحرك (go-radar/14.0)
├── adapters.go / forges.go # محوّلات F-Droid, Archive, IzzyOnDroid, GitHub, GitLab, Codeberg
├── dedup_merge.go          # المطابقة المتعددة وحل التعارضات وتتبع المصادر
├── apk_inspector.go        # فاحص APK عن بُعد بـ HTTP Range (ZIP/AXML/Sig/Tech)
├── scoring.go / engine_v13.go # Score 4.0 + Provenance + Cert History + Circuit Breakers
├── observatory.go          # محرّك FOSS Observatory 2.0 الرياضي والإحصائي (45 دالة)
├── inspect_gen.go          # مولّد صفحات /inspect/ و /en/inspect/
├── static_gen.go / media_api_gen.go # مولّد صفحات SEO, Static API v1, SVG Badges, OG PNG, RSS
├── observatory_test.go     # اختبارات المعادلات الرياضية (Jacobi, JSD, Bootstrap, CSN, K-Means++)
├── index.html / style.css / observatory.css / sw.js # واجهة Obsidian Radar (5 ثيمات, RTL/LTR, PWA)
├── js/
│   ├── observatory.js      # لوحة المرصد التفاعلية (Canvas PCA, Physics Graph, SVG Charts)
│   ├── apk-inspector.js    # فاحص APK الجنائي المحلي + مقارن A vs B
│   └── boot.js / stack.js / search-engine.js / i18n.js ...
├── config/features.json    # Feature Flags للتحكم المرن بالمخرجات
├── schemas/apps.schema.json# JSON Schema الرسمي (v9)
├── scripts/                # apply_v14.py, apply_v14.ps1, cleanup_repo.sh, update_readme_stats.py
├── tests/                  # frontend.test.mjs, validate_artifacts.py, search_benchmark.py
└── .github/workflows/      # go.yml, ci.yml, submit-app.yml
```

### أبرز نقاط النهاية الثابتة (`JSON / SVG / XML`)
* **`/index.min.json`** — فهرس خفيف وسريع للتطبيقات والبحث الأولي.
* **`/apps.json`** و**`/data/shards/cat-<id>.json`** — البيانات الكاملة مقسمة حسب التصنيف.
* **`/api/v1/apps/<slug>.json`** و**`/api/v1/categories/<id>.json`** و**`/api/v1/search-index.json`** — واجهة API ثابتة للمطورين.
* **`/observatory/observatory.json`** و**`/observatory/history.json`** و**`/observatory/card.svg`** — لقطة المرصد الرياضي الحية والتطور اليومي وبطاقة README.
* **`/status.json`** — صحة المحرك ومعدل التغطية وزمن التشغيل.
* **`/obtainium/<category>.json`** — باقات جاهزة للاستيراد في **Obtainium**.

---

## 🛡️ الشفافية والأمان والترخيص

* **حدود الفحص الجنائي:** يقوم كل من المحرّك السحابي (`apk_inspector.go`) والفاحص المحلي (`/inspect/`) بتحليل **البيانات الوصفية وبنية ZIP و`AndroidManifest.xml` ورؤوس `DEX`/`ELF64` وشهادات التوقيع وإنتروبيا البايتات والبصمات فقط** — ولا يُعدّ ذلك فحصًا ضد البرمجيات الخبيثة (`Malware Scanning`).
* **الخصوصية:** لا يستخدم الموقع أي أدوات تتبّع أو إعلانات أو خطوط/مكتبات CDN خارجية، ويطبّق سياسة أمان محتوى صارمة (**Strict CSP**).
* **المساهمة والإبلاغ:** راجع [`CONTRIBUTING.md`](./CONTRIBUTING.md) و[`SECURITY.md`](./SECURITY.md)، والترخيص المفتوح هو **MIT** ([`LICENSE`](./LICENSE)).
