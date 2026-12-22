package main

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	staticAppDir           = "app"
	staticAltDir           = "alternatives"
	staticENDir            = "en"
	obtainiumDir           = "obtainium"
	sitemapFile            = "sitemap.xml"
	robotsFile             = "robots.txt"
	obtainiumSafeLimit     = 15
	maxStaticAppPages      = 600
	appDirPageSize         = 48
	sitemapsSubDir         = "sitemaps"
	obtainiumCategoryColor = int64(4279994329)
)

var reSlugUnsafe = regexp.MustCompile(`[^a-z0-9]+`)

var staticSDKToAndroid = map[int]string{
	21: "Android 5.0", 22: "Android 5.1", 23: "Android 6.0", 24: "Android 7.0",
	25: "Android 7.1", 26: "Android 8.0", 27: "Android 8.1", 28: "Android 9",
	29: "Android 10", 30: "Android 11", 31: "Android 12", 32: "Android 12L",
	33: "Android 13", 34: "Android 14", 35: "Android 15", 36: "Android 16",
}

type obtainiumCategoryObj struct {
	Name  string `json:"name"`
	Color int64  `json:"color"`
}

type obtainiumAppEntry struct {
	ID                 string   `json:"id"`
	URL                string   `json:"url"`
	Author             string   `json:"author"`
	Name               string   `json:"name"`
	PreferredAPKIndex  int      `json:"preferredApkIndex"`
	AdditionalSettings string   `json:"additionalSettings"`
	OverrideSource     *string  `json:"overrideSource"`
	Categories         []string `json:"categories"`
}

type obtainiumExportPayload struct {
	Apps       []obtainiumAppEntry    `json:"apps"`
	Categories []obtainiumCategoryObj `json:"categories"`
}

type obtainiumPackManifestItem struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	SafeCount  int    `json:"safe_count"`
	TotalCount int    `json:"total_count"`
	SafeURL    string `json:"safe_url"`
	FullURL    string `json:"full_url,omitempty"`
	UpdatedAt  string `json:"updated_at"`
}

type obtainiumPackManifest struct {
	GeneratedAt string                      `json:"generated_at"`
	Engine      string                      `json:"engine"`
	SafeLimit   int                         `json:"safe_limit"`
	Packs       []obtainiumPackManifestItem `json:"packs"`
}

type sitemapXHTML struct {
	Rel      string `xml:"rel,attr"`
	Hreflang string `xml:"hreflang,attr"`
	Href     string `xml:"href,attr"`
}

type sitemapURLEntry struct {
	Loc        string         `xml:"loc"`
	LastMod    string         `xml:"lastmod,omitempty"`
	ChangeFreq string         `xml:"changefreq,omitempty"`
	Priority   string         `xml:"priority,omitempty"`
	Links      []sitemapXHTML `xml:"xhtml:link,omitempty"`
}

type sitemapIndexEntry struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod,omitempty"`
}

type sitemapIndexXML struct {
	XMLName  xml.Name            `xml:"sitemapindex"`
	Xmlns    string              `xml:"xmlns,attr"`
	Sitemaps []sitemapIndexEntry `xml:"sitemap"`
}

type sitemapURLSet struct {
	XMLName xml.Name          `xml:"urlset"`
	Xmlns   string            `xml:"xmlns,attr"`
	XHTML   string            `xml:"xmlns:xhtml,attr"`
	URLs    []sitemapURLEntry `xml:"url"`
}

func makeAppSlugBase(it OutputItem) string {
	raw := strings.ToLower(strings.TrimSpace(it.ID))
	if raw == "" {
		raw = strings.ToLower(strings.TrimSpace(it.FullName))
	}
	if raw == "" {
		raw = strings.ToLower(strings.TrimSpace(it.Name))
	}
	slug := strings.Trim(reSlugUnsafe.ReplaceAllString(raw, "-"), "-")
	if len(slug) > 80 {
		slug = strings.Trim(slug[:80], "-")
	}
	if slug == "" {
		return "app"
	}
	return slug
}

func assignStaticSlugs(items []OutputItem) {
	used := make(map[string]int, len(items))
	for i := range items {
		base := makeAppSlugBase(items[i])
		slug := base
		if cnt, exists := used[base]; exists {
			cnt++
			used[base] = cnt
			slug = fmt.Sprintf("%s-%d", base, cnt)
			for used[slug] > 0 {
				cnt++
				used[base] = cnt
				slug = fmt.Sprintf("%s-%d", base, cnt)
			}
		} else {
			used[base] = 1
		}
		used[slug] = 1
		items[i].Slug = slug
		if i < maxStaticAppPages {
			items[i].StaticURL = siteURL + staticAppDir + "/" + slug + "/"
			items[i].StaticURLEN = siteURL + staticENDir + "/" + staticAppDir + "/" + slug + "/"
		}
	}
}

func staticSDKLabel(sdk int, lang string) string {
	if sdk <= 0 {
		if lang == "en" {
			return "Unavailable"
		}
		return "غير متاح"
	}
	if ver, ok := staticSDKToAndroid[sdk]; ok {
		return fmt.Sprintf("%s (API %d)", ver, sdk)
	}
	return fmt.Sprintf("API %d", sdk)
}

func staticTruncateRunes(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	if max <= 3 {
		return string(r[:max])
	}
	return strings.TrimSpace(string(r[:max-3])) + "..."
}


func findLocalIconRel(it OutputItem, rootRel string) string {
	candidates := []string{it.Name, it.ID}
	if it.ID == "bitwarden/android" {
		candidates = append([]string{"bitwarden"}, candidates...)
	}
	for _, c := range candidates {
		clean := strings.TrimSpace(c)
		if clean == "" || strings.ContainsAny(clean, `/\`) {
			continue
		}
		if _, err := os.Stat(filepath.Join("icons", clean+".png")); err == nil {
			return rootRel + "icons/" + clean + ".png"
		}
	}
	return ""
}

func staticSafeHTTPS(raw, fallback string) string {
	if strings.HasPrefix(raw, "https://") {
		return raw
	}
	return fallback
}

func staticShortDate(iso string, fallback time.Time) string {
	if t, ok := parseISO(iso); ok {
		return t.UTC().Format("2006-01-02")
	}
	return fallback.UTC().Format("2006-01-02")
}

func staticForgeLabel(forge string) string {
	switch forge {
	case "codeberg":
		return "Codeberg"
	case "gitlab":
		return "GitLab"
	default:
		return "GitHub"
	}
}

func staticScoreTierClass(s int) string {
	switch {
	case s >= 80:
		return "s-top"
	case s >= 65:
		return "s-good"
	case s >= 45:
		return "s-mid"
	default:
		return "s-low"
	}
}

func staticJSONLD(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func buildObtainiumPayload(apps []OutputItem, catLabel string) obtainiumExportPayload {
	entries := make([]obtainiumAppEntry, 0, len(apps))
	for _, it := range apps {
		if !strings.HasPrefix(it.HTMLURL, "https://") {
			continue
		}
		appID := strings.TrimSpace(it.PackageName)
		if appID == "" {
			slug := it.Slug
			if slug == "" {
				slug = makeAppSlugBase(it)
			}
			appID = "radar." + slug
		}
		extraMap := map[string]interface{}{
			"includePrereleases": it.Prerelease, "fallbackToOlderReleases": true,
			"filterReleaseTitlesByRegEx": "", "filterReleaseNotesByRegEx": "",
			"verifyLatestTag": false, "dontSortReleasesList": false,
			"useLatestAssetDateAsReleaseDate": false, "releaseTitleAsVersion": false,
			"trackOnly": false, "versionExtractionRegEx": "", "matchGroupToUse": "",
			"versionDetection": true, "releaseDateAsVersion": false,
			"useVersionCodeAsOSVersion": false, "apkFilterRegEx": "",
			"invertAPKFilter": false, "autoApkFilterByArch": true,
			"appName": it.Name, "shizukuPretendToBeGooglePlay": false,
			"allowInsecure": false, "exemptFromBackgroundUpdates": false,
			"skipUpdateNotifications": false, "about": staticTruncateRunes(it.Description, 180),
		}
		extraBytes, _ := json.Marshal(extraMap)
		author := it.Owner
		if author == "" {
			author = "developer"
		}
		cats := []string{}
		if catLabel != "" {
			cats = []string{catLabel}
		} else if len(it.Categories) > 0 {
			cats = append(cats, it.Categories[0])
		}
		entries = append(entries, obtainiumAppEntry{
			ID: appID, URL: it.HTMLURL, Author: author, Name: it.Name,
			PreferredAPKIndex: 0, AdditionalSettings: string(extraBytes), OverrideSource: nil, Categories: cats,
		})
	}
	cats := []obtainiumCategoryObj{}
	if catLabel != "" {
		cats = []obtainiumCategoryObj{{Name: catLabel, Color: obtainiumCategoryColor}}
	}
	return obtainiumExportPayload{Apps: entries, Categories: cats}
}

func findSimilarStatic(target OutputItem, all []OutputItem, limit int) []OutputItem {
	type scoredSim struct {
		item  OutputItem
		score int
	}
	tCats, tSubs, tTopics := map[string]bool{}, map[string]bool{}, map[string]bool{}
	skip := map[string]bool{"android": true, "android-app": true, "kotlin": true, "java": true, "open-source": true, "foss": true}
	for _, c := range target.Categories {
		tCats[c] = true
	}
	for _, s := range target.Subcategories {
		tSubs[s] = true
	}
	for _, tp := range target.Topics {
		low := strings.ToLower(tp)
		if !skip[low] {
			tTopics[low] = true
		}
	}
	var cands []scoredSim
	for _, cand := range all {
		if cand.ID == target.ID || cand.Slug == "" {
			continue
		}
		sc := 0
		for _, s := range cand.Subcategories {
			if tSubs[s] {
				sc += 35
			}
		}
		for _, c := range cand.Categories {
			if tCats[c] {
				sc += 18
			}
		}
		for _, tp := range cand.Topics {
			if tTopics[strings.ToLower(tp)] {
				sc += 12
			}
		}
		if sc == 0 {
			continue
		}
		if cand.Type == target.Type {
			sc += 8
		}
		if cand.Language != "" && cand.Language == target.Language {
			sc += 3
		}
		sc += minInt(8, cand.RadarScore/15)
		cands = append(cands, scoredSim{item: cand, score: sc})
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].item.Stars > cands[j].item.Stars
	})
	if len(cands) > limit {
		cands = cands[:limit]
	}
	out := make([]OutputItem, 0, len(cands))
	for _, c := range cands {
		out = append(out, c.item)
	}
	return out
}

const staticPageCSS = `:root{--bg:#040710;--s1:#0a1120;--s2:#101a30;--line:rgba(148,163,184,0.16);--accent:#38bdf8;--text:#f1f5f9;--soft:#cbd5e1;--muted:#94a3b8;--ok:#34d399;--warn:#fbbf24;--bad:#f87171}
*{box-sizing:border-box}
body{margin:0;background:radial-gradient(circle at top,#0c1e38 0%,var(--bg) 52%);color:var(--text);font-family:"IBM Plex Sans Arabic","Segoe UI",Tahoma,system-ui,sans-serif;line-height:1.65;min-block-size:100vh}
a{color:var(--accent);text-decoration:none}a:hover{text-decoration:underline}
.wrap{max-inline-size:900px;margin-inline:auto;padding:20px 16px 48px}
.ltr{direction:ltr;unicode-bidi:isolate}
.topbar{display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:10px;margin-block-end:16px}
.crumb{display:flex;flex-wrap:wrap;gap:6px;align-items:center;font-size:.82rem;color:var(--muted)}.crumb a{color:var(--soft)}
.lang-sw{display:inline-flex;align-items:center;padding:6px 12px;border-radius:999px;border:1px solid var(--line);background:var(--s1);color:var(--text);font-size:.8rem;font-weight:600}
.card{background:var(--s1);border:1px solid var(--line);border-radius:16px;padding:20px;margin-block-end:14px}
.hero{display:flex;gap:14px;align-items:center;flex-wrap:wrap}
.ico{inline-size:68px;block-size:68px;border-radius:16px;background:rgba(255,255,255,.05);border:1px solid var(--line);padding:5px;object-fit:contain;flex-shrink:0}
.hero-meta{min-inline-size:0;flex:1}
h1{margin:0;font-size:clamp(1.35rem,3vw,1.85rem);line-height:1.2;word-break:break-word}
.repo{color:var(--muted);font-family:ui-monospace,monospace;font-size:.82rem;margin-block-start:2px;word-break:break-all}
.pkg{display:inline-block;margin-block-start:6px;padding:2px 8px;border-radius:8px;background:rgba(56,189,248,.1);border:1px solid rgba(56,189,248,.28);color:var(--accent);font-family:ui-monospace,monospace;font-size:.73rem}
.badges{display:flex;flex-wrap:wrap;gap:6px;margin-block-start:12px}
.badge{font-size:.73rem;font-weight:600;padding:3px 10px;border-radius:999px;border:1px solid var(--line);background:var(--s2);color:var(--soft)}
.badge.ok,.badge.s-top{color:#6ee7b7;border-color:rgba(52,211,153,.4);background:rgba(16,185,129,.12)}
.badge.s-good{color:#bae6fd;border-color:rgba(56,189,248,.38);background:rgba(14,165,233,.12)}
.badge.s-mid,.badge.warn{color:#fde68a;border-color:rgba(245,158,11,.42);background:rgba(245,158,11,.12)}
.badge.bad{color:#fca5a5;border-color:rgba(248,113,113,.45);background:rgba(239,68,68,.14)}
.desc{margin:12px 0 0;color:var(--soft);font-size:.96rem}
.btns{display:flex;flex-wrap:wrap;gap:8px;margin-block-start:16px}
.btn{display:inline-flex;align-items:center;justify-content:center;min-block-size:42px;padding:8px 16px;border-radius:12px;border:1px solid var(--line);background:var(--s2);color:var(--text);font-weight:600;font-size:.86rem}
.btn:hover{text-decoration:none;border-color:var(--accent)}
.btn.primary{background:linear-gradient(135deg,#0284c7,#0ea5e9);border-color:transparent;color:#fff}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(120px,1fr));gap:8px;margin-block-start:16px}
.stat{background:var(--s2);border:1px solid var(--line);border-radius:12px;padding:12px;text-align:center}
.stat strong{display:block;font-size:1.05rem;font-variant-numeric:tabular-nums}.stat span{font-size:.74rem;color:var(--muted)}
h2{margin:0 0 12px;font-size:1.05rem;color:var(--accent)}
.shots{display:flex;gap:10px;overflow-x:auto;padding-block-end:6px}.shots img{block-size:230px;inline-size:auto;max-inline-size:290px;object-fit:cover;border-radius:12px;border:1px solid var(--line)}
.bd-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:8px}
.bd{background:var(--s2);border:1px solid var(--line);border-radius:10px;padding:9px 11px}
.bd-h{display:flex;justify-content:space-between;font-size:.78rem;margin-block-end:6px;color:var(--soft)}
.bar{block-size:6px;border-radius:999px;background:rgba(255,255,255,.08);overflow:hidden}.fill{block-size:100%;background:var(--accent);border-radius:999px}
.kv{inline-size:100%;border-collapse:collapse;font-size:.86rem}.kv th,.kv td{padding:9px 10px;border-block-end:1px solid rgba(148,163,184,.12);text-align:start;vertical-align:top}.kv th{color:var(--muted);inline-size:36%;font-weight:600}.kv td{color:var(--text);word-break:break-word}
.mono{font-family:ui-monospace,monospace;font-size:.76rem}
.pills{display:flex;flex-wrap:wrap;gap:6px}.pill{font-size:.76rem;padding:4px 10px;border-radius:8px;background:var(--s2);border:1px solid var(--line);color:var(--soft)}.pill.sens{border-color:rgba(245,158,11,.45);background:rgba(245,158,11,.12);color:#fde68a}
.callout{padding:11px 13px;border-radius:12px;font-size:.85rem;margin-block-end:10px}.callout.ok{background:rgba(16,185,129,.12);border:1px solid rgba(52,211,153,.38);color:#6ee7b7}.callout.warn{background:rgba(245,158,11,.12);border:1px solid rgba(245,158,11,.4);color:#fde68a}.callout.bad{background:rgba(239,68,68,.14);border:1px solid rgba(248,113,113,.48);color:#fca5a5}
.notes{white-space:pre-line;font-size:.88rem;color:var(--soft);background:var(--s2);border:1px solid var(--line);border-radius:12px;padding:12px 14px}
.sim-grid,.dir-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(220px,1fr));gap:9px}
.sim-card{display:block;padding:11px 13px;border-radius:12px;border:1px solid var(--line);background:var(--s2);color:var(--text)}.sim-card:hover{text-decoration:none;border-color:var(--accent)}.sim-card strong{display:block;font-size:.9rem}.sim-card span{font-size:.76rem;color:var(--muted)}
.foot{text-align:center;color:var(--muted);font-size:.78rem;margin-block-start:26px}`

func writeHreflangTags(b *strings.Builder, arURL, enURL string) {
	fmt.Fprintf(b, "<link rel=\"alternate\" hreflang=\"ar\" href=\"%s\" />\n", html.EscapeString(arURL))
	fmt.Fprintf(b, "<link rel=\"alternate\" hreflang=\"en\" href=\"%s\" />\n", html.EscapeString(enURL))
	fmt.Fprintf(b, "<link rel=\"alternate\" hreflang=\"x-default\" href=\"%s\" />\n", html.EscapeString(arURL))
}

func renderStaticAppHTMLLang(it OutputItem, catByID map[string]OutputCategory, similar []OutputItem, altBySlug map[string]AlternativeTarget, lang string, showExodus bool, now time.Time) string {
	dispName := it.DisplayName
	if dispName == "" {
		dispName = it.Name
	}
	isEN := lang == "en"
	dir, locale, rootRel := "rtl", "ar_EG", "../../"
	arURL := it.StaticURL
	if arURL == "" {
		arURL = siteURL + staticAppDir + "/" + it.Slug + "/"
	}
	enURL := it.StaticURLEN
	if enURL == "" {
		enURL = siteURL + staticENDir + "/" + staticAppDir + "/" + it.Slug + "/"
	}
	canonical, altLangRel := arURL, "../../en/app/"+it.Slug+"/"
	if isEN {
		dir, locale, rootRel = "ltr", "en_US", "../../../"
		canonical, altLangRel = enURL, "../../../app/"+it.Slug+"/"
	}
	radarLink := rootRel + "?repo=" + html.EscapeString(it.FullName)
	if isEN {
		radarLink = rootRel + "?lang=en&repo=" + html.EscapeString(it.FullName)
	}
	obtainiumURI := "#"
	if strings.HasPrefix(it.HTMLURL, "https://") {
		obtainiumURI = "obtainium://add/" + it.HTMLURL
	}
	forgeName := staticForgeLabel(it.SourceForge)
	primaryCatID, primaryCatLabel := "", "تطبيقات أندرويد"
	if isEN {
		primaryCatLabel = "Android Apps"
	}
	if len(it.Categories) > 0 {
		primaryCatID = it.Categories[0]
		if c, ok := catByID[primaryCatID]; ok {
			primaryCatLabel = c.Label
		}
	}

	pageTitle := fmt.Sprintf("تحميل %s APK مفتوح المصدر — الصلاحيات والتقييم | رادار المصادر المفتوحة", dispName)
	metaDesc := staticTruncateRunes(fmt.Sprintf("%s (%s) • %d/100 • %s", it.Name, it.Tag, it.RadarScore, it.Description), 160)
	if isEN {
		pageTitle = fmt.Sprintf("Download %s APK (Open Source) — Permissions & Score | Open Android Radar", dispName)
	}

	localIco := findLocalIconRel(it, rootRel)
	iconSrc := localIco
	if iconSrc == "" {
		iconSrc = staticSafeHTTPS(it.IconURL, rootRel+"icon.svg")
	}
	ogImage := siteURL + ogDir + "/site.png"
	if strings.HasPrefix(it.OGImageURL, "https://") {
		ogImage = it.OGImageURL
	}
	twitterCard := "summary_large_image"

	swLD := map[string]interface{}{
		"@context": "https://schema.org", "@type": "SoftwareApplication", "name": dispName,
		"url": canonical, "sameAs": it.HTMLURL, "operatingSystem": "Android",
		"applicationCategory": primaryCatLabel, "isAccessibleForFree": true, "inLanguage": lang,
		"description": staticTruncateRunes(strings.TrimSpace(it.Description), 300),
		"offers":      map[string]interface{}{"@type": "Offer", "price": "0", "priceCurrency": "USD"},
	}
	if it.Tag != "" {
		swLD["softwareVersion"] = it.Tag
	}
	if it.HasAPK && strings.HasPrefix(it.PrimaryURL, "https://") {
		swLD["downloadUrl"] = it.PrimaryURL
	}

	var b strings.Builder
	fmt.Fprintf(&b, "<!doctype html>\n<html lang=\"%s\" dir=\"%s\">\n<head>\n<meta charset=\"utf-8\" />\n<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" />\n", lang, dir)
	fmt.Fprintf(&b, "<title>%s</title>\n<meta name=\"description\" content=\"%s\" />\n<link rel=\"canonical\" href=\"%s\" />\n", html.EscapeString(pageTitle), html.EscapeString(metaDesc), html.EscapeString(canonical))
	writeHreflangTags(&b, arURL, enURL)
	fmt.Fprintf(&b, "<link rel=\"icon\" href=\"%sicon.svg\" type=\"image/svg+xml\" />\n", rootRel)
	fmt.Fprintf(&b, "<meta property=\"og:type\" content=\"website\" /><meta property=\"og:locale\" content=\"%s\" /><meta property=\"og:title\" content=\"%s\" /><meta property=\"og:description\" content=\"%s\" /><meta property=\"og:url\" content=\"%s\" /><meta property=\"og:image\" content=\"%s\" />\n", locale, html.EscapeString(pageTitle), html.EscapeString(metaDesc), html.EscapeString(canonical), html.EscapeString(ogImage))
	fmt.Fprintf(&b, "<meta name=\"twitter:card\" content=\"%s\" /><meta name=\"twitter:title\" content=\"%s\" /><meta name=\"twitter:image\" content=\"%s\" />\n", twitterCard, html.EscapeString(pageTitle), html.EscapeString(ogImage))
	fmt.Fprintf(&b, "<script type=\"application/ld+json\">%s</script>\n<style>%s</style>\n</head>\n<body>\n<div class=\"wrap\">\n", staticJSONLD(swLD), staticPageCSS)

	homeLabel, dirLabel, dirHref := "رادار المصادر المفتوحة", "دليل التطبيقات", rootRel+staticAppDir+"/"
	if isEN {
		homeLabel, dirLabel, dirHref = "Open Android Radar", "App Directory", rootRel+staticENDir+"/"+staticAppDir+"/"
	}
	fmt.Fprintf(&b, "<div class=\"topbar\"><nav class=\"crumb\"><a href=\"%s\">%s</a> › <a href=\"%s\">%s</a> › <span>%s</span></nav>", rootRel, homeLabel, dirHref, dirLabel, html.EscapeString(dispName))
	if isEN {
		fmt.Fprintf(&b, "<a class=\"lang-sw\" href=\"%s\" hreflang=\"ar\">العربية</a></div>\n", html.EscapeString(altLangRel))
	} else {
		fmt.Fprintf(&b, "<a class=\"lang-sw ltr\" href=\"%s\" hreflang=\"en\">English</a></div>\n", html.EscapeString(altLangRel))
	}

	b.WriteString("<main><section class=\"card\"><div class=\"hero\">")
	fmt.Fprintf(&b, "<img class=\"ico\" src=\"%s\" alt=\"%s\" referrerpolicy=\"no-referrer\" onerror=\"this.onerror=null;this.src='%sicon.svg'\" />", html.EscapeString(iconSrc), html.EscapeString(dispName), rootRel)
	fmt.Fprintf(&b, "<div class=\"hero-meta\"><h1 class=\"ltr\">%s</h1><div class=\"repo ltr\">%s</div>", html.EscapeString(dispName), html.EscapeString(it.FullName))
	if it.PackageName != "" {
		fmt.Fprintf(&b, "<span class=\"pkg ltr\">%s</span>", html.EscapeString(it.PackageName))
	}
	b.WriteString("</div></div><div class=\"badges\">")
	if it.RadarScore > 0 {
		fmt.Fprintf(&b, "<span class=\"badge %s\">Score %d/100</span>", staticScoreTierClass(it.RadarScore), it.RadarScore)
	}
	if it.DataConfidence > 0 {
		fmt.Fprintf(&b, "<span class=\"badge\">Confidence %d/100</span>", it.DataConfidence)
	}
	fmt.Fprintf(&b, "<span class=\"badge ltr\">%s</span>", html.EscapeString(forgeName))
	if it.StoreSource != "" {
		fmt.Fprintf(&b, "<span class=\"badge ok ltr\">%s</span>", html.EscapeString(it.StoreSource))
	}
	if it.NoInternetVerified {
		lbl := "بلا إنترنت"
		if isEN {
			lbl = "No INTERNET"
		}
		fmt.Fprintf(&b, "<span class=\"badge ok\">%s</span>", lbl)
	}
	if showExodus && it.ExodusStatus == "checked_clean" {
		lbl := "بدون متتبّعات"
		if isEN {
			lbl = "0 Trackers"
		}
		fmt.Fprintf(&b, "<span class=\"badge ok\">%s</span>", lbl)
	}
	if it.License != "" {
		fmt.Fprintf(&b, "<span class=\"badge ltr\">%s</span>", html.EscapeString(it.License))
	}
	b.WriteString("</div>")
	if it.Description != "" {
		fmt.Fprintf(&b, "<p class=\"desc\" dir=\"auto\">%s</p>", html.EscapeString(it.Description))
	}
	b.WriteString("<div class=\"btns\">")
	if strings.HasPrefix(it.PrimaryURL, "https://") {
		txt := "تحميل أفضل APK"
		if isEN {
			txt = "Download Best APK"
		} else if !it.HasAPK {
			txt = "فتح أحدث إصدار"
		}
		fmt.Fprintf(&b, "<a class=\"btn primary\" href=\"%s\" target=\"_blank\" rel=\"noopener\">%s</a>", html.EscapeString(it.PrimaryURL), txt)
	}
	if obtainiumURI != "#" {
		fmt.Fprintf(&b, "<a class=\"btn\" href=\"%s\" rel=\"noopener\">Obtainium</a>", html.EscapeString(obtainiumURI))
	}
	radarTxt := "فتح في الرادار"
	if isEN {
		radarTxt = "Open in Live Radar"
	}
	fmt.Fprintf(&b, "<a class=\"btn\" href=\"%s\">%s</a>", radarLink, radarTxt)
	if strings.HasPrefix(it.HTMLURL, "https://") {
		fmt.Fprintf(&b, "<a class=\"btn\" href=\"%s\" target=\"_blank\" rel=\"noopener\">%s</a>", html.EscapeString(it.HTMLURL), html.EscapeString(forgeName))
	}
	b.WriteString("</div></section>")

	if len(it.AlternativeTo) > 0 && len(altBySlug) > 0 {
		altBase := rootRel + staticAltDir + "/"
		h := "بديل مفتوح المصدر لـ"
		if isEN {
			altBase = rootRel + staticENDir + "/" + staticAltDir + "/"
			h = "Open-Source Alternative To"
		}
		fmt.Fprintf(&b, "<section class=\"card\"><h2>%s</h2><div class=\"pills\">", h)
		for _, slug := range it.AlternativeTo {
			if tgt, ok := altBySlug[slug]; ok {
				nm := tgt.NameAR
				if isEN {
					nm = tgt.Name
				}
				fmt.Fprintf(&b, "<a class=\"btn\" href=\"%s%s/\">%s</a>", altBase, html.EscapeString(tgt.Slug), html.EscapeString(nm))
			}
		}
		b.WriteString("</div></section>")
	}

	for _, w := range it.IntegrityWarnings {
		cls, msg := "warn", w.MessageAR
		if w.Severity == "critical" {
			cls = "bad"
		}
		if isEN {
			msg = w.MessageEN
		}
		fmt.Fprintf(&b, "<div class=\"callout %s\">%s</div>", cls, html.EscapeString(msg))
	}

	if it.RadarScore > 0 {
		bd := it.ScoreBreakdown
		h := fmt.Sprintf("Radar Score 3.0 (%d/100)", it.RadarScore)
		fmt.Fprintf(&b, "<section class=\"card\"><h2>%s</h2><div class=\"bd-grid\">", h)
		for _, p := range []struct {
			AR, EN string
			V      int
		}{
			{"صحة الصيانة", "Maintenance", bd.Maintenance},
			{"موثوقية الإصدار", "Reliability", bd.ReleaseReliability},
			{"جاهزية APK", "Readiness", bd.InstallReadiness},
			{"التوثيق", "Docs", bd.Documentation},
			{"المجتمع", "Community", bd.Community},
			{"الخصوصية", "Privacy", bd.Privacy},
			{"الشعبية", "Popularity", bd.Popularity},
		} {
			lbl := p.AR
			if isEN {
				lbl = p.EN
			}
			v := clamp0to100(p.V)
			fmt.Fprintf(&b, "<div class=\"bd\"><div class=\"bd-h\"><span>%s</span><strong class=\"ltr\">%d/100</strong></div><div class=\"bar\"><div class=\"fill\" style=\"width:%d%%\"></div></div></div>", lbl, v, v)
		}
		b.WriteString("</div></section>")
	}

	if it.APKInspected && len(it.PermissionDetails) > 0 {
		h := "صلاحيات التطبيق الحقيقية"
		if isEN {
			h = "Inspected APK Permissions"
		}
		fmt.Fprintf(&b, "<section class=\"card\"><h2>%s</h2><div class=\"pills\">", h)
		for _, pd := range it.PermissionDetails {
			lbl, cls := pd.Name, "pill"
			if !isEN && pd.LabelAR != "" && pd.LabelAR != pd.Name {
				lbl = fmt.Sprintf("%s (%s)", pd.LabelAR, pd.Name)
			}
			if pd.Sensitive {
				cls = "pill sens"
			}
			fmt.Fprintf(&b, "<span class=\"%s\">%s</span>", cls, html.EscapeString(lbl))
		}
		b.WriteString("</div></section>")
	}

	if primaryCatID != "" {
		fmt.Fprintf(&b, "<section class=\"card\"><h2>Obtainium Pack</h2><div class=\"btns\"><a class=\"btn primary\" href=\"%sobtainium/%s.json\" download=\"obtainium-%s.json\">Obtainium (%d)</a></div></section>", rootRel, html.EscapeString(primaryCatID), html.EscapeString(primaryCatID), obtainiumSafeLimit)
	}

	if len(similar) > 0 {
		h, simBase := "بدائل مشابهة", rootRel+staticAppDir+"/"
		if isEN {
			h, simBase = "Similar Alternatives", rootRel+staticENDir+"/"+staticAppDir+"/"
		}
		fmt.Fprintf(&b, "<section class=\"card\"><h2>%s</h2><div class=\"sim-grid\">", h)
		for _, s := range similar {
			fmt.Fprintf(&b, "<a class=\"sim-card\" href=\"%s%s/\"><strong class=\"ltr\">%s</strong><span>★ %d • %d/100</span></a>", simBase, html.EscapeString(s.Slug), html.EscapeString(s.Name), s.Stars, s.RadarScore)
		}
		b.WriteString("</div></section>")
	}

	if !it.HasAPK {
		engNote := "ملاحظة: هذا المشروع محرك برمجي أو مكتبة للمطورين بدون ملف APK جاهز — راجع المستودع لتعليمات البناء والاستخدام."
		if isEN {
			engNote = "Note: This project is a developer engine/library without a standalone APK. Refer to the upstream repository for build and usage instructions."
		}
		fmt.Fprintf(&b, "<div class=\"callout warn\">%s</div>", engNote)
	}
	for _, cid := range it.Categories {
		if cid == "quran-apps" || cid == "quran-tech-engines" {
			mushafNote := "تنبيه علمي: يُنصح دائمًا بالاعتماد على نصوص المصاحف الموثّقة والمعتمدة رسميًا (مثل مجمع الملك فهد) ومراجعة التشكيل."
			if isEN {
				mushafNote = "Note: Always verify Quranic text against authorized Mushaf editions (such as King Fahd Complex)."
			}
			fmt.Fprintf(&b, "<div class=\"callout ok\">%s</div>", mushafNote)
			break
		}
	}
	malNote := "تنبيه الشفافية: رادار المصادر المفتوحة يحلّل بيانات الإصدارات والـ Manifest والشهادات فقط، ولا يفحص ملفات APK ضد البرمجيات الخبيثة."
	if isEN {
		malNote = "Transparency note: Open Android Radar inspects release metadata, manifests, and signing certificates only; it does not scan APK binaries for malware."
	}
	fmt.Fprintf(&b, "<div class=\"callout\">%s</div>", malNote)
	if it.BadgeURL != "" {
		fmt.Fprintf(&b, "<section class=\"card\"><h2>Radar Score Badge</h2><p><img src=\"%s\" alt=\"Radar Score\" /></p><p class=\"mono ltr\">[![Radar Score](%s)](%s)</p></section>", html.EscapeString(it.BadgeURL), html.EscapeString(it.BadgeURL), html.EscapeString(arURL))
	}
	fmt.Fprintf(&b, "</main><footer class=\"foot\">%s • %s • <a href=\"%s\">Home</a> • <a href=\"%ssitemap.xml\">Sitemap</a></footer></div></body></html>\n", html.EscapeString(engineVersion), now.UTC().Format("2006-01-02"), rootRel, rootRel)
	return b.String()
}

func renderAlternativePageHTML(tgt AlternativeTarget, matched []OutputItem, lang string, now time.Time) string {
	isEN := lang == "en"
	dir, rootRel := "rtl", "../../"
	arURL := siteURL + staticAltDir + "/" + tgt.Slug + "/"
	enURL := siteURL + staticENDir + "/" + staticAltDir + "/" + tgt.Slug + "/"
	canonical, altLangHref := arURL, "../../en/alternatives/"+tgt.Slug+"/"
	title := fmt.Sprintf("أفضل بدائل %s مفتوحة المصدر للأندرويد | رادار المصادر المفتوحة", tgt.NameAR)
	heading := fmt.Sprintf("أفضل بدائل %s مفتوحة المصدر للأندرويد", tgt.NameAR)
	desc := tgt.DescAR
	if isEN {
		dir, rootRel = "ltr", "../../../"
		canonical, altLangHref = enURL, "../../../alternatives/"+tgt.Slug+"/"
		title = fmt.Sprintf("Best Open-Source %s Alternatives for Android | Open Android Radar", tgt.Name)
		heading = fmt.Sprintf("Best Open-Source %s Alternatives for Android", tgt.Name)
		desc = tgt.DescEN
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<!doctype html>\n<html lang=\"%s\" dir=\"%s\">\n<head><meta charset=\"utf-8\" /><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /><title>%s</title><meta name=\"description\" content=\"%s\" /><link rel=\"canonical\" href=\"%s\" />\n", lang, dir, html.EscapeString(title), html.EscapeString(staticTruncateRunes(desc, 160)), html.EscapeString(canonical))
	writeHreflangTags(&b, arURL, enURL)
	fmt.Fprintf(&b, "<style>%s</style></head><body><div class=\"wrap\">", staticPageCSS)
	if isEN {
		fmt.Fprintf(&b, "<div class=\"topbar\"><nav class=\"crumb\"><a href=\"%s?lang=en\">Radar</a> › <a href=\"%sen/alternatives/\">Alternatives</a> › <span>%s</span></nav><a class=\"lang-sw\" href=\"%s\">العربية</a></div>", rootRel, rootRel, html.EscapeString(tgt.Name), html.EscapeString(altLangHref))
	} else {
		fmt.Fprintf(&b, "<div class=\"topbar\"><nav class=\"crumb\"><a href=\"%s\">الرادار</a> › <a href=\"%salternatives/\">البدائل</a> › <span>%s</span></nav><a class=\"lang-sw ltr\" href=\"%s\">English</a></div>", rootRel, rootRel, html.EscapeString(tgt.NameAR), html.EscapeString(altLangHref))
	}
	fmt.Fprintf(&b, "<section class=\"card\"><h1>%s</h1><p class=\"desc\">%s</p></section>", html.EscapeString(heading), html.EscapeString(desc))
	appBase := rootRel + staticAppDir + "/"
	if isEN {
		appBase = rootRel + staticENDir + "/" + staticAppDir + "/"
	}
	for i, it := range matched {
		fmt.Fprintf(&b, "<section class=\"card\"><h2 style=\"margin:0;color:var(--text)\">%d. <a class=\"ltr\" href=\"%s%s/\">%s</a></h2><div class=\"repo ltr\">%s</div><div class=\"badges\"><span class=\"badge %s\">%d/100</span><span class=\"badge ltr\">★ %d</span></div><p class=\"desc\" dir=\"auto\">%s</p></section>",
			i+1, appBase, html.EscapeString(it.Slug), html.EscapeString(dispName), html.EscapeString(it.FullName), staticScoreTierClass(it.RadarScore), it.RadarScore, it.Stars, html.EscapeString(it.Description))
	}
	fmt.Fprintf(&b, "<footer class=\"foot\">%s • %s</footer></div></body></html>\n", html.EscapeString(engineVersion), now.UTC().Format("2006-01-02"))
	return b.String()
}

func renderAlternativesIndexHTML(targets []AlternativeTarget, matchCounts map[string]int, lang string, now time.Time) string {
	isEN := lang == "en"
	dir, rootRel := "rtl", "../"
	arURL, enURL := siteURL+staticAltDir+"/", siteURL+staticENDir+"/"+staticAltDir+"/"
	canonical, altHref := arURL, "../en/alternatives/"
	heading := "دليل بدائل التطبيقات مفتوحة المصدر"
	if isEN {
		dir, rootRel = "ltr", "../../"
		canonical, altHref = enURL, "../../alternatives/"
		heading = "Open-Source Android Alternatives"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "<!doctype html>\n<html lang=\"%s\" dir=\"%s\"><head><meta charset=\"utf-8\" /><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /><title>%s</title><link rel=\"canonical\" href=\"%s\" />\n", lang, dir, html.EscapeString(heading), html.EscapeString(canonical))
	writeHreflangTags(&b, arURL, enURL)
	fmt.Fprintf(&b, "<style>%s</style></head><body><div class=\"wrap\"><div class=\"topbar\"><nav class=\"crumb\"><a href=\"%s\">Radar</a> › <span>%s</span></nav><a class=\"lang-sw\" href=\"%s\">%s</a></div><section class=\"card\"><h1>%s</h1><div class=\"dir-grid\" style=\"margin-block-start:14px\">", staticPageCSS, rootRel, html.EscapeString(heading), altHref, map[bool]string{true: "العربية", false: "English"}[isEN], html.EscapeString(heading))
	for _, t := range targets {
		nm, sub := t.NameAR, fmt.Sprintf("%d بديل", matchCounts[t.Slug])
		if isEN {
			nm, sub = t.Name, fmt.Sprintf("%d alternatives", matchCounts[t.Slug])
		}
		fmt.Fprintf(&b, "<a class=\"sim-card\" href=\"./%s/\"><strong>%s</strong><span>%s</span></a>", html.EscapeString(t.Slug), html.EscapeString(nm), sub)
	}
	fmt.Fprintf(&b, "</div></section><footer class=\"foot\">%s • %s</footer></div></body></html>\n", html.EscapeString(engineVersion), now.UTC().Format("2006-01-02"))
	return b.String()
}

func generatePaginatedDirectories(items []OutputItem, cats []OutputCategory, catApkCounts map[string]int, now time.Time) (int, []string) {
	pagesWritten := 0
	var catPageURLs []string
	for _, lang := range []string{"ar", "en"} {
		isEN := lang == "en"
		dirAttr, rootRel, baseDir, baseURL, altHref := "rtl", "../", staticAppDir, siteURL+staticAppDir+"/", "../en/app/"
		if isEN {
			dirAttr, rootRel, baseDir, baseURL, altHref = "ltr", "../../", filepath.Join(staticENDir, staticAppDir), siteURL+staticENDir+"/"+staticAppDir+"/", "../../app/"
		}
		_ = os.MkdirAll(filepath.Join(baseDir, "category"), 0755)
		var hub strings.Builder
		heading := fmt.Sprintf("دليل التصنيفات والمشاريع (%d مشروع)", len(items))
		if isEN {
			heading = fmt.Sprintf("Open-Source Android Directory Hub (%d Projects)", len(items))
		}
		fmt.Fprintf(&hub, "<!doctype html>\n<html lang=\"%s\" dir=\"%s\"><head><meta charset=\"utf-8\" /><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /><title>%s</title><link rel=\"canonical\" href=\"%s\" />\n", lang, dirAttr, html.EscapeString(heading), html.EscapeString(baseURL))
		writeHreflangTags(&hub, siteURL+staticAppDir+"/", siteURL+staticENDir+"/"+staticAppDir+"/")
		fmt.Fprintf(&hub, "<style>%s</style></head><body><div class=\"wrap\"><div class=\"topbar\"><nav class=\"crumb\"><a href=\"%s\">Radar</a> › <span>%s</span></nav><a class=\"lang-sw\" href=\"%s\">%s</a></div><section class=\"card\"><h1>%s</h1><div class=\"dir-grid\" style=\"margin-block-start:14px\">", staticPageCSS, rootRel, html.EscapeString(heading), altHref, map[bool]string{true: "العربية", false: "English"}[isEN], html.EscapeString(heading))
		for _, c := range cats {
			var group []OutputItem
			for _, it := range items {
				for _, cid := range it.Categories {
					if cid == c.ID {
						group = append(group, it)
						break
					}
				}
			}
			if len(group) == 0 {
				continue
			}
			cLabel := c.Label
			if isEN && c.LabelEN != "" {
				cLabel = c.LabelEN
			}
			totalPages := (len(group) + appDirPageSize - 1) / appDirPageSize
			fmt.Fprintf(&hub, "<a class=\"sim-card\" href=\"./category/%s/page-1.html\"><strong>%s</strong><span>%d • %d %s</span></a>", html.EscapeString(c.ID), html.EscapeString(cLabel), len(group), totalPages, map[bool]string{true: "pages", false: "صفحة"}[isEN])
			cDir := filepath.Join(baseDir, "category", c.ID)
			_ = os.MkdirAll(cDir, 0755)
			for p := 1; p <= totalPages; p++ {
				start, end := (p-1)*appDirPageSize, minInt(p*appDirPageSize, len(group))
				pageRel := fmt.Sprintf("category/%s/page-%d.html", c.ID, p)
				pCanon, pRootRel := baseURL+pageRel, rootRel+"../../"
				if !isEN {
					catPageURLs = append(catPageURLs, pCanon)
				}
				var pb strings.Builder
				pTitle := fmt.Sprintf("%s — %s %d/%d | Open Android Radar", cLabel, map[bool]string{true: "Page", false: "صفحة"}[isEN], p, totalPages)
				fmt.Fprintf(&pb, "<!doctype html>\n<html lang=\"%s\" dir=\"%s\"><head><meta charset=\"utf-8\" /><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /><title>%s</title><link rel=\"canonical\" href=\"%s\" />\n", lang, dirAttr, html.EscapeString(pTitle), html.EscapeString(pCanon))
				writeHreflangTags(&pb, siteURL+staticAppDir+"/"+pageRel, siteURL+staticENDir+"/"+staticAppDir+"/"+pageRel)
				fmt.Fprintf(&pb, "<style>%s</style></head><body><div class=\"wrap\"><div class=\"topbar\"><nav class=\"crumb\"><a href=\"%s\">Radar</a> › <a href=\"../../\">%s</a> › <span>%s (%d/%d)</span></nav></div><section class=\"card\"><h1>%s (%d)</h1><div class=\"btns\"><a class=\"btn\" href=\"%sobtainium/%s.json\" download=\"obtainium-%s.json\">Obtainium Pack</a><a class=\"btn\" href=\"%sfeed/%s.xml\">Category Atom Feed</a></div></section><section class=\"card\"><div class=\"dir-grid\">", staticPageCSS, pRootRel, map[bool]string{true: "Directory", false: "الدليل"}[isEN], html.EscapeString(cLabel), p, totalPages, html.EscapeString(cLabel), len(group), pRootRel, html.EscapeString(c.ID), html.EscapeString(c.ID), pRootRel, html.EscapeString(c.ID))
				for _, it := range group[start:end] {
					nm := it.DisplayName
					if nm == "" {
						nm = it.Name
					}
					href := it.HTMLURL
					if it.StaticURL != "" {
						href = "../../" + it.Slug + "/"
					}
					fmt.Fprintf(&pb, "<a class=\"sim-card\" href=\"%s\"><strong class=\"ltr\">%s</strong><span>%d/100 • ★ %d</span></a>", html.EscapeString(href), html.EscapeString(nm), it.RadarScore, it.Stars)
				}
				pb.WriteString("</div>")
				if totalPages > 1 {
					pb.WriteString("<div class=\"btns\">")
					if p > 1 {
						fmt.Fprintf(&pb, "<a class=\"btn\" href=\"./page-%d.html\">← %s</a>", p-1, map[bool]string{true: "Prev", false: "السابق"}[isEN])
					}
					if p < totalPages {
						fmt.Fprintf(&pb, "<a class=\"btn primary\" href=\"./page-%d.html\">%s →</a>", p+1, map[bool]string{true: "Next", false: "التالي"}[isEN])
					}
					pb.WriteString("</div>")
				}
				fmt.Fprintf(&pb, "</section><footer class=\"foot\">%s • %s</footer></div></body></html>\n", html.EscapeString(engineVersion), now.UTC().Format("2006-01-02"))
				if writeFileAtomic(filepath.Join(cDir, fmt.Sprintf("page-%d.html", p)), []byte(pb.String())) == nil {
					pagesWritten++
				}
			}
		}
		fmt.Fprintf(&hub, "</div></section><footer class=\"foot\">%s • %s • <a href=\"%ssitemap.xml\">Sitemap</a></footer></div></body></html>\n", html.EscapeString(engineVersion), now.UTC().Format("2006-01-02"), rootRel)
		if writeFileAtomic(filepath.Join(baseDir, "index.html"), []byte(hub.String())) == nil {
			pagesWritten++
		}
	}
	_ = catApkCounts
	return pagesWritten, catPageURLs
}

func renderRealENIndexHTML(items []OutputItem, cats []OutputCategory, stats OutputStats, aotw *AppOfTheWeek, now time.Time) string {
	var b strings.Builder
	enCanon := siteURL + staticENDir + "/"
	ld := map[string]interface{}{"@context": "https://schema.org", "@type": "WebSite", "name": "Open Android Radar", "url": enCanon, "inLanguage": "en"}
	b.WriteString("<!doctype html>\n<html lang=\"en\" dir=\"ltr\">\n<head><meta charset=\"utf-8\" /><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /><title>Open Android Radar — Open-Source Android APK & Software Intelligence</title>")
	fmt.Fprintf(&b, "<meta name=\"description\" content=\"Explore %d verified open-source Android APK apps across %d categories with remote manifest inspection and Radar Score 4.0.\" /><link rel=\"canonical\" href=\"%s\" />\n", stats.Total, stats.CategoriesCount, html.EscapeString(enCanon))
	writeHreflangTags(&b, siteURL, enCanon)
	fmt.Fprintf(&b, "<meta property=\"og:type\" content=\"website\" /><meta property=\"og:locale\" content=\"en_US\" /><meta property=\"og:image\" content=\"%sog/site.png\" /><meta name=\"twitter:card\" content=\"summary_large_image\" /><script type=\"application/ld+json\">%s</script><style>%s</style></head><body><div class=\"wrap\">", siteURL, staticJSONLD(ld), staticPageCSS)
	b.WriteString("<div class=\"topbar\"><nav class=\"crumb\"><strong>Open Android Radar</strong> • <a href=\"./app/\">Directory</a> • <a href=\"./alternatives/\">Alternatives</a> • <a href=\"../digest/\">Digest</a> • <a href=\"../status.json\">Status</a></nav><a class=\"lang-sw\" href=\"../\" hreflang=\"ar\">العربية</a></div>")
	fmt.Fprintf(&b, "<section class=\"card\"><h1>Open Android Radar</h1><p class=\"desc\">Automated open-source Android discovery and intelligence platform (%d projects across %d categories, refreshed every 3 hours).</p><div class=\"btns\"><a class=\"btn primary\" href=\"../?lang=en\">Launch Interactive Radar (EN)</a><a class=\"btn\" href=\"./app/\">Browse Directory</a><a class=\"btn\" href=\"./alternatives/\">Alternatives</a><a class=\"btn\" href=\"../api/v1/search-index.json\">API v1</a></div></section>", stats.Total, stats.CategoriesCount)
	if aotw != nil {
		fmt.Fprintf(&b, "<section class=\"card\"><h2>App of the Week (%s)</h2><p class=\"desc\"><strong><a href=\"./app/%s/\">%s</a></strong> — Radar Score %d/100 • Confidence %d%% • %s</p></section>", html.EscapeString(aotw.Week), html.EscapeString(aotw.Slug), html.EscapeString(aotw.DisplayName), aotw.RadarScore, aotw.Confidence, html.EscapeString(aotw.Description))
	}
	b.WriteString("<section class=\"card\"><h2>Categories</h2><div class=\"pills\">")
	for _, c := range cats {
		lbl := c.LabelEN
		if lbl == "" {
			lbl = c.Label
		}
		fmt.Fprintf(&b, "<a class=\"btn\" href=\"./app/category/%s/page-1.html\">%s</a>", html.EscapeString(c.ID), html.EscapeString(lbl))
	}
	b.WriteString("</div></section><section class=\"card\"><h2>Top 50 Open-Source Projects</h2><div class=\"dir-grid\">")
	for i := 0; i < minInt(50, len(items)); i++ {
		it := items[i]
		nm := it.DisplayName
		if nm == "" {
			nm = it.Name
		}
		href := it.HTMLURL
		if it.StaticURLEN != "" {
			href = "./app/" + it.Slug + "/"
		}
		fmt.Fprintf(&b, "<a class=\"sim-card\" href=\"%s\"><strong>%s</strong><span>%d/100 • ★ %d • %s</span></a>", html.EscapeString(href), html.EscapeString(nm), it.RadarScore, it.Stars, html.EscapeString(it.Tag))
	}
	fmt.Fprintf(&b, "</div></section><footer class=\"foot\">%s • %s • <a href=\"../\">Arabic Home</a> • <a href=\"../sitemap.xml\">Sitemap</a></footer></div></body></html>\n", html.EscapeString(engineVersion), now.UTC().Format("2006-01-02"))
	return b.String()
}

func buildSitemapXML(items []OutputItem, alts []AlternativeTarget, now time.Time) ([]byte, error) {
	todayStr := now.UTC().Format("2006-01-02")
	pair := func(ar, en string) []sitemapXHTML {
		return []sitemapXHTML{{Rel: "alternate", Hreflang: "ar", Href: ar}, {Rel: "alternate", Hreflang: "en", Href: en}, {Rel: "alternate", Hreflang: "x-default", Href: ar}}
	}
	urls := []sitemapURLEntry{
		{Loc: siteURL, LastMod: todayStr, ChangeFreq: "hourly", Priority: "1.0", Links: pair(siteURL, siteURL+"en/")},
		{Loc: siteURL + "en/", LastMod: todayStr, ChangeFreq: "hourly", Priority: "0.9", Links: pair(siteURL, siteURL+"en/")},
	}
	for _, it := range items {
		if it.StaticURL == "" {
			continue
		}
		en := it.StaticURLEN
		if en == "" {
			en = siteURL + staticENDir + "/" + staticAppDir + "/" + it.Slug + "/"
		}
		urls = append(urls, sitemapURLEntry{Loc: it.StaticURL, LastMod: staticShortDate(it.ReleaseDate, now), ChangeFreq: "weekly", Priority: "0.7", Links: pair(it.StaticURL, en)})
	}
	body, err := xml.MarshalIndent(sitemapURLSet{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9", XHTML: "http://www.w3.org/1999/xhtml", URLs: urls}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), body...), nil
}

func writeSitemapIndex(items []OutputItem, alts []AlternativeTarget, catPageURLs []string, digestURL string, now time.Time) error {
	todayStr := now.UTC().Format("2006-01-02")
	_ = os.RemoveAll(sitemapsSubDir)
	if err := os.MkdirAll(sitemapsSubDir, 0755); err != nil {
		return err
	}
	pair := func(ar, en string) []sitemapXHTML {
		return []sitemapXHTML{{Rel: "alternate", Hreflang: "ar", Href: ar}, {Rel: "alternate", Hreflang: "en", Href: en}, {Rel: "alternate", Hreflang: "x-default", Href: ar}}
	}
	var indexEntries []sitemapIndexEntry
	writeChild := func(filename string, entries []sitemapURLEntry) {
		if len(entries) == 0 {
			return
		}
		body, err := xml.MarshalIndent(sitemapURLSet{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9", XHTML: "http://www.w3.org/1999/xhtml", URLs: entries}, "", "  ")
		if err == nil && writeFileAtomic(filepath.Join(sitemapsSubDir, filename), append([]byte(xml.Header), body...)) == nil {
			indexEntries = append(indexEntries, sitemapIndexEntry{Loc: siteURL + sitemapsSubDir + "/" + filename, LastMod: todayStr})
		}
	}
	core := []sitemapURLEntry{
		{Loc: siteURL, LastMod: todayStr, ChangeFreq: "hourly", Priority: "1.0", Links: pair(siteURL, siteURL+"en/")},
		{Loc: siteURL + "en/", LastMod: todayStr, ChangeFreq: "hourly", Priority: "0.9", Links: pair(siteURL, siteURL+"en/")},
		{Loc: siteURL + staticAppDir + "/", LastMod: todayStr, ChangeFreq: "daily", Priority: "0.9", Links: pair(siteURL+staticAppDir+"/", siteURL+staticENDir+"/"+staticAppDir+"/")},
		{Loc: siteURL + staticAltDir + "/", LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.85", Links: pair(siteURL+staticAltDir+"/", siteURL+staticENDir+"/"+staticAltDir+"/")},
	}
	if digestURL != "" {
		core = append(core, sitemapURLEntry{Loc: digestURL, LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.8"})
	}
	writeChild("sitemap-core.xml", core)
	var altURLs []sitemapURLEntry
	for _, t := range alts {
		ar, en := siteURL+staticAltDir+"/"+t.Slug+"/", siteURL+staticENDir+"/"+staticAltDir+"/"+t.Slug+"/"
		altURLs = append(altURLs, sitemapURLEntry{Loc: ar, LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.8", Links: pair(ar, en)}, sitemapURLEntry{Loc: en, LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.8", Links: pair(ar, en)})
	}
	writeChild("sitemap-alts.xml", altURLs)
	var catURLs []sitemapURLEntry
	for _, u := range catPageURLs {
		enU := strings.Replace(u, siteURL+staticAppDir+"/", siteURL+staticENDir+"/"+staticAppDir+"/", 1)
		catURLs = append(catURLs, sitemapURLEntry{Loc: u, LastMod: todayStr, ChangeFreq: "daily", Priority: "0.75", Links: pair(u, enU)})
	}
	writeChild("sitemap-cats.xml", catURLs)
	var appURLs []sitemapURLEntry
	for _, it := range items {
		if it.StaticURL == "" {
			continue
		}
		ar, en := it.StaticURL, it.StaticURLEN
		if en == "" {
			en = siteURL + staticENDir + "/" + staticAppDir + "/" + it.Slug + "/"
		}
		lm := staticShortDate(it.ReleaseDate, now)
		appURLs = append(appURLs, sitemapURLEntry{Loc: ar, LastMod: lm, ChangeFreq: "weekly", Priority: "0.7", Links: pair(ar, en)}, sitemapURLEntry{Loc: en, LastMod: lm, ChangeFreq: "weekly", Priority: "0.7", Links: pair(ar, en)})
	}
	for start, chunkIdx := 0, 1; start < len(appURLs); start, chunkIdx = start+500, chunkIdx+1 {
		writeChild(fmt.Sprintf("sitemap-apps-%d.xml", chunkIdx), appURLs[start:minInt(start+500, len(appURLs))])
	}
	idxBody, err := xml.MarshalIndent(sitemapIndexXML{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9", Sitemaps: indexEntries}, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(sitemapFile, append([]byte(xml.Header), idxBody...))
}

func buildRobotsTxt() []byte {
	return []byte("User-agent: *\nAllow: /\n\nSitemap: " + siteURL + sitemapFile + "\n")
}

func generateStaticSiteAndPacks(items []OutputItem, cats []OutputCategory, altsCfg AlternativesFile, stats OutputStats, aotw *AppOfTheWeek, digestURL string, now time.Time) (int, int, int, error) {
	if len(items) == 0 {
		return 0, 0, 0, nil
	}
	if items[0].Slug == "" {
		assignStaticSlugs(items)
	}
	for _, d := range []string{staticAppDir, staticAltDir, staticENDir, obtainiumDir} {
		_ = os.RemoveAll(d)
		if err := os.MkdirAll(d, 0755); err != nil {
			return 0, 0, 0, err
		}
	}
	_ = os.MkdirAll(filepath.Join(staticENDir, staticAppDir), 0755)
	_ = os.MkdirAll(filepath.Join(staticENDir, staticAltDir), 0755)
	_ = writeFileAtomic(filepath.Join(staticENDir, "index.html"), []byte(renderRealENIndexHTML(items, cats, stats, aotw, now)))

	catByID := make(map[string]OutputCategory, len(cats))
	for _, c := range cats {
		catByID[c.ID] = c
	}
	altBySlug := make(map[string]AlternativeTarget, len(altsCfg.Targets))
	for _, t := range altsCfg.Targets {
		altBySlug[t.Slug] = t
	}

	nowISO := now.UTC().Format(time.RFC3339)
	catApkCounts := make(map[string]int, len(cats))
	manifest := obtainiumPackManifest{GeneratedAt: nowISO, Engine: engineVersion, SafeLimit: obtainiumSafeLimit}
	packCount := 0
	for _, c := range cats {
		var apkList []OutputItem
		for _, it := range items {
			if !it.HasAPK || !strings.HasPrefix(it.HTMLURL, "https://") {
				continue
			}
			for _, cid := range it.Categories {
				if cid == c.ID {
					apkList = append(apkList, it)
					break
				}
			}
		}
		if len(apkList) == 0 {
			continue
		}
		sort.Slice(apkList, func(i, j int) bool {
			if apkList[i].Pinned != apkList[j].Pinned {
				return apkList[i].Pinned
			}
			if apkList[i].RadarScore != apkList[j].RadarScore {
				return apkList[i].RadarScore > apkList[j].RadarScore
			}
			return apkList[i].Stars > apkList[j].Stars
		})
		catApkCounts[c.ID] = len(apkList)
		safeList := apkList
		if len(safeList) > obtainiumSafeLimit {
			safeList = apkList[:obtainiumSafeLimit]
		}
		safePayload := buildObtainiumPayload(safeList, c.Label)
		if b, err := json.MarshalIndent(safePayload, "", "  "); err == nil && writeFileAtomic(filepath.Join(obtainiumDir, c.ID+".json"), b) == nil {
			packCount++
		}
		pItem := obtainiumPackManifestItem{ID: c.ID, Label: c.Label, SafeCount: len(safePayload.Apps), TotalCount: len(apkList), SafeURL: siteURL + obtainiumDir + "/" + c.ID + ".json", UpdatedAt: nowISO}
		if len(apkList) > obtainiumSafeLimit {
			fullPayload := buildObtainiumPayload(apkList, c.Label+" (All)")
			if b, err := json.MarshalIndent(fullPayload, "", "  "); err == nil && writeFileAtomic(filepath.Join(obtainiumDir, c.ID+"-full.json"), b) == nil {
				packCount++
				pItem.FullURL = siteURL + obtainiumDir + "/" + c.ID + "-full.json"
			}
		}
		manifest.Packs = append(manifest.Packs, pItem)
	}
	if mb, err := json.MarshalIndent(manifest, "", "  "); err == nil {
		_ = writeFileAtomic(filepath.Join(obtainiumDir, "index.json"), mb)
	}

	staticPages := 0
	for idx, it := range items {
		if idx >= maxStaticAppPages {
			break
		}
		if it.Slug == "" {
			continue
		}
		sim := findSimilarStatic(it, items, 4)
		arDir, enDir := filepath.Join(staticAppDir, it.Slug), filepath.Join(staticENDir, staticAppDir, it.Slug)
		if os.MkdirAll(arDir, 0755) == nil && writeFileAtomic(filepath.Join(arDir, "index.html"), []byte(renderStaticAppHTMLLang(it, catByID, sim, altBySlug, "ar", stats.ExodusCheckedCount > 0, now))) == nil {
			staticPages++
		}
		if os.MkdirAll(enDir, 0755) == nil && writeFileAtomic(filepath.Join(enDir, "index.html"), []byte(renderStaticAppHTMLLang(it, catByID, sim, altBySlug, "en", stats.ExodusCheckedCount > 0, now))) == nil {
			staticPages++
		}
	}
	dirPages, catPageURLs := generatePaginatedDirectories(items, cats, catApkCounts, now)
	staticPages += dirPages

	altPages := 0
	matchCounts := make(map[string]int, len(altsCfg.Targets))
	for _, tgt := range altsCfg.Targets {
		var matched []OutputItem
		for _, it := range items {
			for _, slug := range it.AlternativeTo {
				if slug == tgt.Slug {
					matched = append(matched, it)
					break
				}
			}
		}
		sort.Slice(matched, func(i, j int) bool {
			if matched[i].RadarScore != matched[j].RadarScore {
				return matched[i].RadarScore > matched[j].RadarScore
			}
			return matched[i].Stars > matched[j].Stars
		})
		matchCounts[tgt.Slug] = len(matched)
		arDir, enDir := filepath.Join(staticAltDir, tgt.Slug), filepath.Join(staticENDir, staticAltDir, tgt.Slug)
		if os.MkdirAll(arDir, 0755) == nil && writeFileAtomic(filepath.Join(arDir, "index.html"), []byte(renderAlternativePageHTML(tgt, matched, "ar", now))) == nil {
			altPages++
		}
		if os.MkdirAll(enDir, 0755) == nil && writeFileAtomic(filepath.Join(enDir, "index.html"), []byte(renderAlternativePageHTML(tgt, matched, "en", now))) == nil {
			altPages++
		}
	}
	_ = writeFileAtomic(filepath.Join(staticAltDir, "index.html"), []byte(renderAlternativesIndexHTML(altsCfg.Targets, matchCounts, "ar", now)))
	_ = writeFileAtomic(filepath.Join(staticENDir, staticAltDir, "index.html"), []byte(renderAlternativesIndexHTML(altsCfg.Targets, matchCounts, "en", now)))
	altPages += 2

	_ = writeSitemapIndex(items, altsCfg.Targets, catPageURLs, digestURL, now)
	_ = writeFileAtomic(robotsFile, buildRobotsTxt())
	return staticPages, altPages, packCount, nil
}
