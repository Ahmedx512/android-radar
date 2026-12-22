<div align="center">

<a href="https://ahmedx512.github.io/android-radar/">
  <img src="./icon.svg" width="104" height="104" alt="Open Android Radar Logo" />
</a>

# رادار المصادر المفتوحة — Open Android Radar

**منصة ذكية مفتوحة المصدر لاكتشاف وتحليل ومقارنة تطبيقات أندرويد (`APK`) وبرامج ويندوز ومحركات التقنية — تعمل تلقائيًا كل 3 ساعات بمحرك Go قياسي (`go-radar/13.0`, `schema_version: 9`) بدون سيرفر أو قواعد بيانات خارجية.**

<p>
  <a href="https://github.com/Ahmedx512/android-radar/actions/workflows/go.yml">
    <img src="https://github.com/Ahmedx512/android-radar/actions/workflows/go.yml/badge.svg" alt="Go Radar Engine" />
  </a>
  <img src="https://img.shields.io/badge/Engine-go--radar%2F13.0-6366f1?style=flat-square" alt="go-radar/13.0" />
  <img src="https://img.shields.io/badge/Schema-v9-38bdf8?style=flat-square" alt="Schema v9" />
  <img src="https://img.shields.io/badge/Go-1.23%20Stdlib-00ADD8?style=flat-square" alt="Go Stdlib Only" />
  <img src="https://img.shields.io/badge/Frontend-Vanilla%20PWA-f59e0b?style=flat-square" alt="Vanilla PWA" />
</p>

<p>
  <a href="https://ahmedx512.github.io/android-radar/"><strong>افتح الرادار (عربي)</strong></a> •
  <a href="https://ahmedx512.github.io/android-radar/en/"><strong>English Index</strong></a> •
  <a href="https://ahmedx512.github.io/android-radar/app/">الدليل المقسّم</a> •
  <a href="https://ahmedx512.github.io/android-radar/digest/">النشرة الأسبوعية</a> •
  <a href="https://ahmedx512.github.io/android-radar/status.json">Status</a> •
  <a href="./docs/API_V1.md">API v1 Docs</a> •
  <a href="./docs/BADGES.md">Badges</a>
</p>

</div>

---

## إحصائيات آخر تشغيل (تُحدّث تلقائيًا من `apps.json`)

<!-- RADAR:STATS:START -->
- **Engine:** `go-radar/13.0` | **Schema:** `v9`
- **Catalog:** يتم تحديث الأرقام تلقائيًا عبر `scripts/update_readme_stats.py` من `apps.json`.
<!-- RADAR:STATS:END -->

---

## أبرز قدرات `go-radar/13.0`

* **محوّلات مصادر موحدة مع Circuit Breaker وتحديث طبقي (`engine_v13.go` & `adapters.go`):** واجهة `SourceAdapter` واحدة لـ `F-Droid` و`F-Droid Archive` و`IzzyOnDroid` و`GitHub` و`GitLab` و`Codeberg` وكتالوج المجتمع، مع `CircuitBreaker` وتأخير عشوائي `jitteredBackoff` واحترام `Retry-After`/`X-RateLimit-*` وتحديث طبقي (`3h` للمثبّت والنشط / `24h` دوّار للباقي).
* **تقييم Radar Score 4.0 المعاير (`scoring.go`):** 6 بروفايلات تقييم، معايرة بثقة البيانات (`< 10` نجوم وثقة `< 80` يُسقّف عند `70`، ووسم `ممتاز` يشترط صيانة `>= 80` وثقة `>= 80`)، إسقاط محور الخصوصية وإعادة توزيع الأوزان تلقائيًا عند غياب بيانات خصوصية (بدون افتراض 50)، وإشارة **`anti_features[]`** من F-Droid وIzzyOnDroid أوفلاين.
* **دقة الأصول والهوية (`engine_v13.go` & `dedup_merge.go`):** اختيار ذكي للـ APK (`ConnectBot` يختار `-oss`، و`Godot` يستبعد `perfetto`/`debug`)، تطبيع أسماء المستودعات العامة (`android`/`client`), فحص `version_reliable`, تطبيع `SPDX` ولاحقات الحزم (`.fdroid`/`.beta`) لتقليص تعارضات المصادر، تتبع المنشأ `provenance`, التحقق من ملفات `.sha256`/`.sha256sum`, ودعم توقيعات `v1/v2/v3/v4` مع `cert_history[]`.
* **ميزات ثابتة بدون سيرفر (`media_api_gen.go`):** صور معاينة **PNG `1200×630`** (`og/*.png`), شارات **`/badge/<slug>.svg`**, خلاصات Atom لكل تطبيق وقسم, **النشرة الأسبوعية** (`/digest/<YYYY-Www>/` عربي + إنجليزي), **API ثابت `/api/v1/`**, **`index.min.json`** للتحميل السريع (`< 600 KB` gzipped), **حزمتي (`My Stack`)** محليًا, **تطبيق الأسبوع**, وصفحة **`/en/`** إنجليزية حقيقية ودليل **`/app/`** مقسّم و**Sitemap Index**.
* **أمان وحدود شفافة (`SECURITY.md`):** سياسة **CSP** صارمة بدون Inline Scripts (`js/boot.js`), روابط `https://` فقط مع `rel="noopener noreferrer"`, وصياغة دقيقة للسلامة (`cert_matches_previous` / `published_hash_matches` / `published_hash` / `hash_mismatch` / `unknown`). **الرادار لا يفحص ملفات APK ضد البرمجيات الخبيثة.**

---

## التشغيل والاختبارات المحلية

```bash
gofmt -l .
go vet ./...
go test -race ./...
go test -run=Fuzz ./...
node --test tests/
python3 tests/search_benchmark.py --unit
```

راجع [`CONTRIBUTING.md`](./CONTRIBUTING.md)، [`SECURITY.md`](./SECURITY.md)، [`docs/API_V1.md`](./docs/API_V1.md)، و[`docs/BADGES.md`](./docs/BADGES.md).
