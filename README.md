<div align="center">

<img src="https://ahmedx512.github.io/android-radar/icon.svg" alt="شعار رادار المصادر المفتوحة" width="84" height="84" />

# رادار المصادر المفتوحة (Open Android Radar)

**دليل حي ومفتوح المصدر يرصد أحدث تطبيقات أندرويد APK ومحركات القرآن والتجويد والهندسة العكسية والذكاء الاصطناعي من GitHub — بتحديث تلقائي كل 3 ساعات وتقييم جودة `Radar Score`.**

<p>
  <a href="https://ahmedx512.github.io/android-radar/">
    <img src="https://img.shields.io/badge/Live_Site-GitHub_Pages-0284c7?style=for-the-badge&logo=githubpages&logoColor=white" alt="الموقع المباشر" />
  </a>
  <a href="https://github.com/Ahmedx512/android-radar/actions/workflows/go.yml">
    <img src="https://github.com/Ahmedx512/android-radar/actions/workflows/go.yml/badge.svg" alt="حالة محرك Go" />
  </a>
  <img src="https://img.shields.io/badge/Engine-Go_1.22%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="محرك Go" />
  <img src="https://img.shields.io/badge/License-MIT-22c55e?style=for-the-badge" alt="رخصة MIT" />
  <a href="https://github.com/Ahmedx512/android-radar/stargazers">
    <img src="https://img.shields.io/github/stars/Ahmedx512/android-radar?style=for-the-badge&color=f59e0b" alt="النجوم" />
  </a>
</p>

**[تصفّح الموقع المباشر](https://ahmedx512.github.io/android-radar/)** • **[ملف البيانات JSON](https://ahmedx512.github.io/android-radar/apps.json)** • **[اقترح إضافة مشروع](https://github.com/Ahmedx512/android-radar/issues/new)**

</div>

---

## الموقع المباشر

تصفّح الفهرس مباشرة من الموبايل أو الكمبيوتر بواجهة عربية سريعة (RTL) ومُهيّأة كـ PWA عبر `manifest.json`:

* **رابط الرادار:**

```text
[https://ahmedx512.github.io/android-radar/](https://ahmedx512.github.io/android-radar/)
```

* **ملف البيانات المباشر (`apps.json`):**

```text
[https://ahmedx512.github.io/android-radar/apps.json](https://ahmedx512.github.io/android-radar/apps.json)
```

* **التحديث التلقائي:** يعمل عبر **GitHub Actions** (`.github/workflows/go.yml`) كل **3 ساعات** باستخدام محرك **`go-radar/3.0`**.
* **آخر لقطة من الفهرس وقت التحديث:** **345** مشروع (**261** تطبيق APK جاهز + **84** محرك وتقنية) موزعة على **11** تصنيفًا متخصصًا — والأرقام بتتجدد تلقائيًا في الموقع مع كل تشغيل.

---

## فكرة المشروع

الوصول لتطبيقات أندرويد مفتوحة المصدر نشطة (بدون إعلانات أو مشاريع مهجورة) أو متابعة محركات القرآن والهندسة العكسية وسط آلاف مستودعات GitHub يحتاج بحث مستمر وتصفية يدوية.

**رادار المصادر المفتوحة** يحل ده تلقائيًا:
* يجلب المشاريع النشطة والموثوقة عبر GitHub API (`queries` + قائمة `pinned` منتقاة).
* يتحقق من وجود إصدار فعلي وملف `.apk` مباشر قبل تصنيف المشروع كتطبيق جاهز.
* يرتّب النتائج بـ **`Radar Score`** عشان التطبيقات النضيفة والمحدَّثة تطلع فوق دايمًا.
* يعرض كل ده في واجهة عربية سريعة مع دعم مباشر لـ **Obtainium** و**Atom Feeds**.

---

## محرك التجميع (`go-radar/3.0`)

تمت ترقية محرك الجمع إلى لغة **Go** باستخدام المكتبات القياسية فقط (صفر اعتماديات خارجية):

* **فحص متوازي (8 Workers):** فحص إصدارات المستودعات بالتوازي باستخدام Goroutines بدل الفحص التسلسلي.
* **كاش ذكي (`ETag / 304`):** يُحفظ تلقائيًا عبر `actions/cache` في `.radar-cache.json` (بصلاحية 30 يومًا) عشان المستودعات اللي مفيش فيها تحديث جديد ترجع `304 Not Modified` وتوفّر من رصيد الـ API.
* **فحص وبناء مؤتمت:** الـ Pipeline يشغّل `go vet ./...` ثم `go build -trimpath` قبل التنفيذ ونشر `apps.json`.
* **ملف مخرجات موحّد (`schema_version: 2`):** متوافق مع الواجهة ومع أي تطبيق خارجي أو بوت حابب يقرأ من `apps.json`.

### نظام التقييم (`Radar Score` — من 0 إلى 100)

| المعيار | الحد الأقصى | الوصف |
| :--- | :---: | :--- |
| حداثة آخر إصدار | **30** | كلما كان آخر إصدار أقرب زمنًا (من 7 أيام وحتى سنة) زادت النقاط |
| جاهزية APK / الإصدار | **25** | أولوية لإصدارات APK المستقرة، ثم التجريبية، ثم إصدارات المحركات |
| الانتشار والمجتمع | **25** | النجوم (`18`) والـ Forks (`7`) بمقياس لوغاريتمي متوازن |
| الجودة والتوثيق | **20** | وصف واضح، رخصة معروفة، وسوم (`topics`)، وتعدّد الملفات أو الـ Forks |

**التصنيفات:** `ممتاز` (80+) • `قوي` (65+) • `جيد` (45+) • `ناشئ` (أقل من 45).

---

## مميزات الواجهة

* **3 ثيمات ليلية:** أزرق أوبسيديان، زمردي فخم، وبنفسجي سيبراني — مع تحميل فوري للثيم بدون وميض.
* **شريط إحصائيات تفاعلي:** ضغطة واحدة على أي رقم تفلتر القائمة أو تفتح شبكة الأقسام.
* **لوحة تصنيفات شبكية (Category Hub):** تعرض الـ 11 قسمًا كاملين في شبكة واضحة مع تصفية سريعة (الكل / APK / محركات).
* **وضعان للعرض:** شبكة كروت كاملة أو قائمة مدمجة سريعة للموبايل.
* **بحث محلي + بحث حي في GitHub:** مع ترجمة تلقائية لعدة مصطلحات عربية شائعة.
* **فلاتر وترتيب متقدم:** حسب `Radar Score`، أحدث إصدار، النجوم، Forks، نشاط الكود، أصغر حجم APK، لغة البرمجة، الوسوم، تقييم `70+`، أو النشط خلال 30 يومًا.
* **مفضلة محلية (`localStorage`):** حفظ المشاريع بدون تسجيل دخول.
* **تفاصيل وفحص لحظي:** معاينة كل ملفات الإصدار، نسخ رابط **Obtainium** و**Atom Feed**، ومشاركة مباشرة أو فحص أحدث إصدار حي من GitHub API.
* **تصدير القائمة الحالية:** بصيغ `Markdown (Awesome List)`، و`JSON`، وملف روابط `.txt` لـ Obtainium، أو نسخ الكل.

---

## التصنيفات (11 قسمًا)

| المعرّف (`id`) | القسم | النوع | التركيز |
| :--- | :--- | :---: | :--- |
| `reverse-engineering` | هندسة عكسية APK | APK | فحص وتحليل وتعديل وتفكيك ملفات APK وSmali |
| `re-tools` | محركات وأدوات RE | محرك | محركات تفكيك وتحليل وأدوات CLI وملحقات |
| `manga-novels` | مانجا وروايات | APK | قارئات المانجا والمانهوا والروايات الخفيفة |
| `file-managers` | مديرو ملفات | APK | إدارة الملفات والأرشفة والشبكة وتخصيص الواجهة |
| `quran-apps` | تطبيقات القرآن | APK | مصاحف وقراءة وحفظ واستماع وتدبر |
| `islamic-apps` | برامج دينية شاملة | APK | الأذكار والحديث ومواقيت الصلاة والمكتبات |
| `quran-tech-engines` | محركات القرآن والذكاء الاصطناعي | محرك | التعرف على التلاوة ASR، التجويد، القراءات، والـ APIs |
| `productivity` | إنتاجية وملاحظات | APK | ملاحظات Markdown، مهام، مذاكرة، وPDF |
| `media-players` | ميديا وفيديو وصوت | APK | مشغلات فيديو وصوت وبودكاست بدون إعلانات |
| `privacy-security` | خصوصية وأمان | APK | مديرو كلمات مرور وجدران حماية وتشفير |
| `dev-android-tools` | أدوات نظام ومطورين | APK | متتبعات تحديثات GitHub وتطبيقات Terminal والنظام |

---

## هيكل المشروع

```text
android-radar/
├── .github/workflows/
│   └── go.yml              # بناء وتشغيل محرك Go وتحديث apps.json كل 3 ساعات
├── main.go                 # محرك الجمع (Workers + ETag Cache + Radar Score)
├── go.mod                  # تعريف موديول Go
├── categories.json         # تعريف الـ 11 تصنيفًا، كلمات البحث، وقوائم pinned
├── apps.json               # مخرجات الفهرس المباشرة (schema_version: 2)
├── index.html              # هيكل الواجهة + SEO و Open Graph
├── style.css               # التصميم، الثيمات، شريط الإحصائيات، وشبكة التصنيفات
├── app.js                  # منطق الواجهة، البحث الحي، الفلاتر، والتصدير
├── icon.svg                # أيقونة المشروع
├── manifest.json           # إعدادات تثبيت التطبيق (PWA)
├── update_radar.py         # السكريبت السابق بـ Python (نسخة احتياطية)
└── LICENSE                 # رخصة MIT
```

---

## استخدام البيانات كـ JSON API

تقدر تقرأ الفهرس مباشرة في أي تطبيق أو بوت أو أداة:

```bash
curl -s [https://ahmedx512.github.io/android-radar/apps.json](https://ahmedx512.github.io/android-radar/apps.json)
```

الرد بيحتوي على `schema_version` و`generated_at` و`engine` و`stats` (متوسط التقييم، زمن المسح، `etag_hits`، `api_calls`)، بالإضافة إلى مصفوفتي `categories` و`apps`.

---

## المساهمة واقترح مشروع

تعرف تطبيق APK مفتوح المصدر ونشط، أو محرك قرآن / ذكاء اصطناعي / هندسة عكسية يستحق الإضافة؟
* افتح **[Issue جديدة](https://github.com/Ahmedx512/android-radar/issues/new)** فيها رابط المستودع والتصنيف المقترح.
* أو اعمل **Pull Request** تضيف فيه المستودع بصيغة `owner/repo` جوه خانة `pinned` المناسبة في `categories.json`.

---

## خارطة الطريق

* [ ] إضافة **بحث عابر لكل الأقسام** عند ظهور `0` نتيجة داخل قسم واحد.
* [ ] تحويل الموقع إلى **Offline PWA كامل** بإضافة Service Worker (`sw.js`) وأيقونات PNG.
* [ ] إضافة مصادر إضافية بجانب GitHub (مثل Codeberg / IzzyOnDroid).
* [ ] حفظ تاريخ النجوم (SQLite / snapshots) لإضافة قسم **تريند الأسبوع**.
* [ ] إضافة لقطات شاشة حديثة للواجهة داخل `README.md`.

---

## الرخصة

المشروع مرخّص تحت **رخصة MIT** — تفاصيلها في ملف [LICENSE](LICENSE).
