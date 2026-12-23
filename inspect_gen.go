package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
)

const inspectDir = "inspect"

func renderInspectHTML(lang string) string {
	isEN := lang == "en"
	dir, rootRel := "rtl", "../"
	canon := siteURL + inspectDir + "/"
	arURL := canon
	enURL := siteURL + staticENDir + "/" + inspectDir + "/"
	altHref := "../en/inspect/"
	title := "فاحص APK الجنائي المحلي (صفر رفع) — 16KB ELF + إنتروبيا Shannon + AXML | رادار"
	desc := "افحص أي ملف APK محليًا في متصفحك بدون رفع بايت واحد: تحليل AndroidManifest.xml الثنائي، فحص 16 KB + NX-Stack + RELRO لملفات ELF64 .so، إنتروبيا Shannon للبايتات (كشف التشويش والتعبئة)، ومطابقة SHA-256 ضد الرادار."
	h1 := "فاحص APK الجنائي المحلي (Zero-Upload Lab)"
	sub := "يعمل 100% داخل متصفحك بـ DataView + DecompressionStream + WebCrypto — تحليل ELF64 (16KB/NX/RELRO) وإنتروبيا Shannon للبايتات ومطابقة سجل الرادار بدون رفع أي ملف."
	if isEN {
		dir, rootRel = "ltr", "../../"
		canon = enURL
		altHref = "../../inspect/"
		title = "Zero-Upload Local APK Forensic Lab — 16KB ELF + Shannon Entropy + AXML | Open Android Radar"
		desc = "Inspect any APK locally in your browser with zero uploads: binary AndroidManifest.xml decoder, ELF64 16KB/NX/RELRO hardening checks, Shannon byte-entropy strip scanner & WebCrypto SHA-256 cross-check."
		h1 = "Zero-Upload Local APK Forensic Lab"
		sub = "100% client-side binary forensics via DataView + DecompressionStream + WebCrypto — ELF64 (16KB/NX/RELRO), Shannon byte-entropy scanner & Radar API cross-verification."
	}

	ld := map[string]interface{}{
		"@context":            "https://schema.org",
		"@type":               "WebApplication",
		"name":                h1,
		"description":         desc,
		"url":                 canon,
		"applicationCategory": "DeveloperApplication",
		"operatingSystem":     "All",
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<!doctype html>
<html lang="%s" dir="%s" data-theme="obsidian">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>%s</title>
  <meta name="description" content="%s" />
  <meta name="theme-color" content="#070b14" id="meta-theme-color" />
  <meta http-equiv="Content-Security-Policy" content="default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' https: data:; connect-src 'self'; object-src 'none'; base-uri 'self';" />
  <link rel="canonical" href="%s" />
`, lang, dir, html.EscapeString(title), html.EscapeString(desc), html.EscapeString(canon))
	writeHreflangTags(&b, arURL, enURL)
	fmt.Fprintf(&b, `  <meta property="og:type" content="website" />
  <meta property="og:title" content="%s" />
  <meta property="og:description" content="%s" />
  <meta property="og:image" content="%sog/site.png" />
  <meta name="twitter:card" content="summary_large_image" />
  <link rel="icon" type="image/svg+xml" href="%sicon.svg" />
  <link rel="stylesheet" href="%sfonts/fonts.css" />
  <link rel="stylesheet" href="%sstyle.css?v=14.1" />
  <link rel="stylesheet" href="%sobservatory.css?v=14.1" />
  <script type="application/ld+json">%s</script>
  <script src="%sjs/boot.js?v=14.1"></script>
</head>
<body class="obs-body" data-insp-lang="%s" data-insp-root="%s">
  <div class="obs-ambient" aria-hidden="true"><div class="obs-aurora obs-aurora-1"></div><div class="obs-aurora obs-aurora-2"></div><div class="obs-aurora obs-aurora-3"></div></div>
  <div class="obs-scanline" aria-hidden="true"></div>
  <header class="site-header">
    <div class="wrap top-nav">
      <a class="brand-btn" href="%s">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" width="22" height="22" aria-hidden="true"><circle cx="12" cy="12" r="9" stroke-opacity=".35"/><circle cx="12" cy="12" r="5" stroke-opacity=".6"/><path d="M12 12L18 6"/></svg>
        <span class="brand-meta"><span>%s</span><span class="status-line"><span class="pulse-dot"></span><span>%s</span></span></span>
      </a>
      <nav class="obs-nav-pills">
        <a href="%s">%s</a>
        <a href="%s%s">%s</a>
      </nav>
      <div class="obs-actions">
        <button type="button" class="icon-btn" id="insp-theme-btn" title="Theme" aria-label="Switch Theme">◐</button>
        <a class="chip-action" href="%s">%s</a>
      </div>
    </div>
  </header>

  <main class="wrap obs-main">
    <section class="obs-hero" style="grid-template-columns:1fr">
      <div class="obs-hero-text">
        <span class="obs-kicker">%s</span>
        <h1>%s</h1>
        <p>%s</p>
      </div>
      <div class="obs-tabs" id="insp-mode-tabs" style="margin-block-end:12px">
        <button type="button" class="obs-tab active" data-imode="single">Single APK Forensics</button>
        <button type="button" class="obs-tab" data-imode="diff">Side-by-Side APK Diff (A vs B)</button>
      </div>
      <div id="insp-single-wrap">
        <label class="insp-dropzone insp-radar-zone" id="insp-dropzone" for="insp-file-input"><div class="insp-sonar" aria-hidden="true"><span></span><span></span><span></span></div>
          <input type="file" id="insp-file-input" accept=".apk,.apks,.zip,application/vnd.android.package-archive" hidden />
          <strong>%s</strong>
          <span>%s</span>
        </label>
      </div>
      <div id="insp-diff-wrap" hidden>
        <div class="obs-grid-2">
          <label class="insp-dropzone" id="insp-dz-a" for="insp-file-a">
            <input type="file" id="insp-file-a" accept=".apk,.apks,.zip,application/vnd.android.package-archive" hidden />
            <strong id="insp-lbl-a">APK A (Base / Old / GitHub)</strong>
            <span>Drop or select first .APK</span>
          </label>
          <label class="insp-dropzone" id="insp-dz-b" for="insp-file-b">
            <input type="file" id="insp-file-b" accept=".apk,.apks,.zip,application/vnd.android.package-archive" hidden />
            <strong id="insp-lbl-b">APK B (Target / New / F-Droid)</strong>
            <span>Drop or select second .APK</span>
          </label>
        </div>
      </div>
    </section>

    <div class="obs-callout">%s</div>
    <div id="insp-results"></div>
  </main>

  <footer class="site-footer wrap">
    %s • <a href="%s">%s</a> • <a href="%s%s">%s</a>
  </footer>
  <script src="%sjs/apk-inspector.js?v=14.1" defer></script>
</body>
</html>
`,
		html.EscapeString(title), html.EscapeString(desc), siteURL,
		rootRel, rootRel, rootRel, rootRel, staticJSONLD(ld), rootRel,
		lang, rootRel, rootRel,
		map[bool]string{true: "APK Forensic Lab", false: "فاحص APK الجنائي"}[isEN],
		map[bool]string{true: "100% Client-Side • Zero Upload", false: "محلي 100% • بدون رفع"}[isEN],
		rootRel, map[bool]string{true: "Catalog", false: "الفهرس"}[isEN],
		rootRel, map[bool]string{true: "en/observatory/", false: "observatory/"}[isEN],
		map[bool]string{true: "Observatory 2.0", false: "المرصد 2.0"}[isEN],
		html.EscapeString(altHref), map[bool]string{true: "العربية", false: "English"}[isEN],
		map[bool]string{true: "ZIP EOCD + AXML + ELF64 (16KB/NX/RELRO) + SHANNON ENTROPY + SIG v2/v3", false: "ZIP EOCD + AXML + ELF64 (16KB/NX/RELRO) + إنتروبيا SHANNON + SIG v2/v3"}[isEN],
		html.EscapeString(h1), html.EscapeString(sub),
		map[bool]string{true: "Drop any .APK file here or tap to select from your device", false: "اسحب أي ملف APK هنا أو اضغط لاختياره من جهازك"}[isEN],
		map[bool]string{true: "Parses ZIP Central Directory, binary AndroidManifest.xml, ELF64 16KB/NX/RELRO hardening, Shannon byte-entropy per .dex/.so & compares SHA-256 with Open Android Radar.", false: "يفك فهرس ZIP، يقرأ AndroidManifest.xml الثنائي، يفحص 16KB وNX وRELRO لمكتبات ELF64 .so، يحسب إنتروبيا Shannon لكل .dex/.so ويقارن SHA-256 بسجل الرادار."}[isEN],
		map[bool]string{true: "Transparency: This tool performs static binary metadata, manifest, ELF hardening, entropy, and hash verification — it does not scan APK binaries for malware.", false: "تنبيه الشفافية: الأداة تفحص البيانات الثنائية والـ Manifest وتقوية ELF والإنتروبيا والبصمات فقط، ولا تفحص ملفات APK ضد البرمجيات الخبيثة."}[isEN],
		html.EscapeString(engineVersion), rootRel, map[bool]string{true: "Home", false: "الرئيسية"}[isEN],
		rootRel, map[bool]string{true: "en/observatory/", false: "observatory/"}[isEN],
		map[bool]string{true: "Observatory 2.0", false: "المرصد 2.0"}[isEN],
		rootRel,
	)
	return b.String()
}

func generateInspectPages(enabled bool) string {
	if !enabled {
		return ""
	}
	_ = os.MkdirAll(inspectDir, 0755)
	_ = os.MkdirAll(filepath.Join(staticENDir, inspectDir), 0755)
	_ = writeFileAtomic(filepath.Join(inspectDir, "index.html"), []byte(renderInspectHTML("ar")))
	_ = writeFileAtomic(filepath.Join(staticENDir, inspectDir, "index.html"), []byte(renderInspectHTML("en")))
	return siteURL + inspectDir + "/"
}
