<div align="center">

<a href="https://ahmedx512.github.io/android-radar/">
  <img src="./icon.svg" width="96" height="96" alt="Open Android Radar Logo" />
</a>

# رادار — Open Android & Windows Radar

**منصة ذكية مفتوحة المصدر لاكتشاف وتحليل ومقارنة تطبيقات أندرويد (`APK`) ومحركات التقنية من GitHub وCodeberg وGitLab وF-Droid وIzzyOnDroid — بتحديث تلقائي كل 3 ساعات، وبدون سيرفر أو قواعد بيانات خارجية.**

`Engine: go-radar/12.0` • `Schema: v8` • `43 Categories (40+3) + Windows` • `Sharded Multi-Source Catalog` • `Arabic RTL + English LTR` • `Zero-Commit GitHub Pages` • `PWA Offline`

[افتح الرادار](https://ahmedx512.github.io/android-radar/) • [English](https://ahmedx512.github.io/android-radar/en/) • [دليل التطبيقات SEO](https://ahmedx512.github.io/android-radar/app/) • [دليل البدائل](https://ahmedx512.github.io/android-radar/alternatives/) • [apps.json](https://ahmedx512.github.io/android-radar/apps.json) • [JSON Schema](./schemas/apps.schema.json) • [RSS Feed](https://ahmedx512.github.io/android-radar/feed.xml)

</div>

---

## المعمارية والقدرات (`go-radar/12.0`)

- **محرك Go قياسي (`Go 1.23` بدون اعتماديات خارجية):** 8 عمال متوازيين، دعم `ETag / 304`، فهرسة متعددة المصادر (`GitHub`, `Codeberg`, `GitLab`, `F-Droid`, `IzzyOnDroid`)، كاش تراكمي (`radar-cache-v9`)، ونشر نظيف عبر GitHub Pages Artifact دون إضافة أي `commit` آلي على `main`.
- **فحص APK عن بُعد (`HTTP Range`):** قراءة `AndroidManifest.xml` الثنائي (`packageName`, `versionName`, `versionCode`, `minSdk`, `targetSdk`, والصلاحيات) وبصمة شهادة `X.509 SHA-256` من `META-INF` دون تنزيل الحزمة الكاملة.
- **Radar Score 3.0 (6 بروفايلات + تفسير شفاف):**
  - يفصل التقييم إلى 7 محاور: **صحة الصيانة** (`healthScore(daysSinceCommit, closed90, opened90)` مع استبعاد التواريخ المستقبلية)، **موثوقية الإصدارات**، **جاهزية التثبيت APK**، **جودة التوثيق**، **صحة المجتمع** (بدون ازدواجية احتساب الـ Forks)، **الشعبية** (بوزن محدود)، و**الخصوصية والمتتبّعات** (Exodus Privacy + فحص صلاحية `INTERNET`).
  - **`Data Confidence`** مؤشر مستقل تمامًا عن جودة المشروع وأمان التطبيق.
- **محرك البحث 3.0 (`js/search-engine.js`):** تطبيع عربي كامل + دعم **الأرابيزي** + مرادفات ثنائية اللغة (`data/synonyms.json`) + بحث «بديل لـ» (`data/alternatives.json`) + BM25 + تصحيح إملائي محدود.
- **توافق الجهاز المحلي (`Device Compatibility 2.0`):** محفوظ بالكامل في `localStorage` ويعطي 3 حالات صادقة (`Compatible` / `Incompatible` / `Insufficient Data`) دون تخمين.
- **صفحات SEO ثنائية اللغة (`AR + EN` مع `hreflang`) وباقات Obtainium:** توليد تلقائي لـ `/app/<slug>/` و`/en/app/<slug>/` و`/alternatives/<slug>/` و`sitemap.xml` و`robots.txt` و`/obtainium/<category>.json` (15 تطبيقًا افتراضيًا آمنًا بدون GitHub Token + نسخة كاملة اختيارية).
- **واجهة Obsidian Radar:** Vanilla HTML/CSS/JS بدون إطارات عمل أو CDN، 5 ثيمات (`obsidian`, `emerald`, `violet`, `amber`, `light`)، رادار Canvas 2D تفاعلي، Command Palette (`/` أو `Ctrl/Cmd+K`)، ومستوى خفيف تلقائي (`lite-mode`) للأجهزة المتوسطة.

---

## حدود التحقق الأمني (ما الذي لا يثبته النظام؟)

- **درجة Radar Score ليست شهادة أمان:** الدرجة تقيس الصيانة والموثوقية والتوثيق وجاهزية التثبيت، ولا تعني أن التطبيق خالٍ من الثغرات أو السلوك غير المرغوب.
- **فرق واضح بين 4 مفاهيم:**
  1. **Project Quality (`radar_score`):** جودة الصيانة والتوثيق والإصدارات.
  2. **Installation Readiness:** توفر APK ومعماريات وبيانات تثبيت.
  3. **Data Confidence (`data_confidence`):** مدى اكتمال وحداثة البيانات المرصودة.
  4. **Security & Integrity Signals (`integrity_status`):** حالة تطابق الشهادة/البصمة وتغيّرات الأذونات وتقارير Exodus.
- **حالة `verified` vs `published_hash`:** لا يُعرض `verified` لمجرد نسخ SHA-256 من وصف الإصدار؛ يُستخدم `verified` فقط عند مطابقة بصمة شهادة التوقيع المستخرجة مع الإصدار السابق، بينما غياب البيانات يُعرض كـ `unknown` أو `unchecked` ولا يُفسّر أبدًا كدليل براءة أو إدانة.
- **توقيع APK v2/v3:** الفحص الحالي يستخرج شهادات `META-INF/*.RSA/.DSA/.EC` (v1)؛ الحزم الموقّعة بـ v2/v3 فقط قد تظهر بدون شهادة حتى دعم `APK Signing Block`.

---

## التشغيل المحلي والاختبارات

```bash
# 1. اختبارات Go (بما فيها اختبارات httptest المعزولة عن الشبكة)
go vet ./...
go test -race -v ./...

# 2. اختبارات الواجهة (Node.js built-in runner)
for f in app.js sw.js js/*.js js/fx/*.js; do node --check "$f"; done
node --test tests/frontend.test.mjs

# 3. اختبارات محرك البحث والتحقق من المخرجات
python3 tests/search_benchmark.py --unit
GITHUB_TOKEN=your_token go run .
python3 tests/validate_artifacts.py
python3 tests/search_benchmark.py --unit --catalog apps.json

# 4. معاينة الموقع محليًا
python3 -m http.server 8080
```

### أسرار GitHub اختيارية (لا تُخزّن في الكود أبدًا)
- `EXODUS_API_KEY`: لرفع موثوقية استعلامات Exodus Privacy API إن تطلّبت مصادقة.
- `TELEGRAM_BOT_TOKEN` و`TELEGRAM_CHAT_ID`: لتفعيل النشر التلقائي لقسم «نزل النهاردة» على قناة تيليجرام من داخل `go.yml`.
