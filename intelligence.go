package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

const (
	alternativesFile     = "data/alternatives.json"
	diffReportFile       = "diff_report.md"
	exodusTimeout        = 6 * time.Second
	exodusCacheTTL       = 14 * 24 * time.Hour
	exodusErrCacheTTL    = 12 * time.Hour
	maxExodusPerRun      = 100
	issueStatsCacheTTL   = 7 * 24 * time.Hour
	maxIssueStatsPerRun  = 120
	exodusSearchEndpoint = "https://reports.exodus-privacy.eu.org/api/search/"
)

type exodusAppResp struct {
	Reports []struct {
		Handle        string `json:"handle"`
		VersionName   string `json:"version_name"`
		VersionCode   string `json:"version_code"`
		CreationDate  string `json:"creation_date"`
		Trackers      []int  `json:"trackers"`
		TrackersFound []struct {
			Name string `json:"name"`
		} `json:"trackers_found"`
	} `json:"reports"`
}

type ExodusCache struct {
	PackageName string   `json:"package_name"`
	Status      string   `json:"status"`
	Count       int      `json:"count"`
	ReportDate  string   `json:"report_date,omitempty"`
	ReportURL   string   `json:"report_url,omitempty"`
	Trackers    []string `json:"trackers,omitempty"`
	CheckedAt   string   `json:"checked_at"`
}

type IssueStatsCache struct {
	Closed90  int    `json:"closed_90"`
	Opened90  int    `json:"opened_90"`
	CheckedAt string `json:"checked_at"`
}

type ReleaseHistoryItem struct {
	Tag        string  `json:"tag"`
	Date       string  `json:"date"`
	Prerelease bool    `json:"prerelease"`
	HasAPK     bool    `json:"has_apk"`
	APKSizeMB  float64 `json:"apk_size_mb,omitempty"`
	URL        string  `json:"url,omitempty"`
}

type SourceConfidence struct {
	Level   string   `json:"level"`
	LabelAR string   `json:"label_ar"`
	LabelEN string   `json:"label_en"`
	Score   int      `json:"score"`
	Reasons []string `json:"reasons"`
}

type IntegrityWarning struct {
	Code      string `json:"code"`
	Severity  string `json:"severity"`
	MessageAR string `json:"message_ar"`
	MessageEN string `json:"message_en"`
	Source    string `json:"source"`
	CheckedAt string `json:"checked_at"`
}

type PermissionDetail struct {
	Name      string `json:"name"`
	LabelAR   string `json:"label_ar"`
	Category  string `json:"category"`
	Sensitive bool   `json:"sensitive"`
	ReasonAR  string `json:"reason_ar,omitempty"`
	ReasonEN  string `json:"reason_en,omitempty"`
}

type AlternativeTarget struct {
	Slug       string   `json:"slug"`
	Name       string   `json:"name"`
	NameAR     string   `json:"name_ar"`
	DescAR     string   `json:"desc_ar"`
	DescEN     string   `json:"desc_en"`
	Repos      []string `json:"repos"`
	Keywords   []string `json:"keywords"`
	Categories []string `json:"categories"`
}

type AlternativesFile struct {
	Version string              `json:"version"`
	Targets []AlternativeTarget `json:"targets"`
}

type ghIssueSearchResp struct {
	TotalCount int `json:"total_count"`
}

var permIntelligenceDict = map[string]struct {
	labelAR, category string
	sens              bool
	reasonAR, reasonEN string
}{
	"INTERNET":                   {"الاتصال بالإنترنت", "network", false, "", ""},
	"ACCESS_NETWORK_STATE":       {"معرفة حالة الشبكة", "network", false, "", ""},
	"ACCESS_WIFI_STATE":          {"معرفة حالة الواي فاي", "network", false, "", ""},
	"CAMERA":                     {"الكاميرا", "hardware", true, "يتيح التقاط الصور والفيديو", "Allows capturing photos and video"},
	"RECORD_AUDIO":               {"الميكروفون وتسجيل الصوت", "hardware", true, "يتيح تسجيل الصوت من الميكروفون", "Allows recording audio"},
	"ACCESS_FINE_LOCATION":       {"الموقع الجغرافي الدقيق", "location", true, "يتيح قراءة موقع GPS الدقيق", "Reads precise GPS location"},
	"ACCESS_COARSE_LOCATION":     {"الموقع الجغرافي التقريبي", "location", true, "يتيح قراءة الموقع التقريبي", "Reads approximate location"},
	"ACCESS_BACKGROUND_LOCATION": {"الموقع في الخلفية", "location", true, "يتيح الوصول للموقع أثناء عدم فتح التطبيق", "Background location access"},
	"READ_CONTACTS":              {"قراءة جهات الاتصال", "personal", true, "يصل إلى دفتر عناوين المستخدم", "Reads contacts directory"},
	"WRITE_CONTACTS":             {"تعديل جهات الاتصال", "personal", true, "يتيح تعديل أو إضافة جهات اتصال", "Modifies contacts"},
	"READ_SMS":                   {"قراءة الرسائل SMS", "personal", true, "يقرأ الرسائل النصية بما فيها رموز التحقق", "Reads SMS including OTP codes"},
	"SEND_SMS":                   {"إرسال رسائل SMS", "personal", true, "يتيح إرسال رسائل نصية", "Can send SMS messages"},
	"READ_CALL_LOG":              {"سجل المكالمات", "personal", true, "يصل إلى سجل المكالمات", "Reads call log"},
	"READ_PHONE_STATE":           {"قراءة حالة الهاتف", "identity", true, "يقرأ حالة الشبكة ومعرفات محددة", "Reads phone state"},
	"MANAGE_EXTERNAL_STORAGE":    {"الوصول الكامل لجميع الملفات", "storage", true, "يصل إلى معظم ملفات التخزين المشترك", "Broad access across shared storage"},
	"READ_EXTERNAL_STORAGE":      {"قراءة التخزين", "storage", true, "يقرأ ملفات التخزين المشترك", "Reads shared storage"},
	"WRITE_EXTERNAL_STORAGE":     {"الكتابة على التخزين", "storage", true, "يكتب ملفات على التخزين المشترك", "Writes shared storage"},
	"REQUEST_INSTALL_PACKAGES":   {"تثبيت تطبيقات APK", "system", true, "يسمح بطلب تثبيت حزم APK أخرى", "Allows installing other APKs"},
	"QUERY_ALL_PACKAGES":         {"معرفة جميع التطبيقات المثبتة", "identity", true, "يقرأ قائمة كل التطبيقات المثبتة", "Lists all installed apps"},
	"SYSTEM_ALERT_WINDOW":        {"الظهور فوق التطبيقات", "system", true, "يرسم واجهة فوق تطبيقات أخرى", "Draws overlays over apps"},
	"BIND_ACCESSIBILITY_SERVICE": {"خدمات إمكانية الوصول", "system", true, "صلاحية متقدمة لقراءة الشاشة والتفاعل معها", "Elevated accessibility UI access"},
	"POST_NOTIFICATIONS":         {"إرسال إشعارات", "ui", false, "", ""},
	"WAKE_LOCK":                  {"منع سكون الشاشة", "power", false, "", ""},
	"FOREGROUND_SERVICE":         {"العمل في الخلفية", "power", false, "", ""},
	"RECEIVE_BOOT_COMPLETED":     {"التشغيل التلقائي مع الجهاز", "power", false, "", ""},
	"VIBRATE":                    {"الاهتزاز", "ui", false, "", ""},
	"USE_BIOMETRIC":              {"البصمة والقياسات الحيوية", "security", false, "", ""},
	"NFC":                        {"تقنية NFC", "hardware", false, "", ""},
	"BLUETOOTH_CONNECT":          {"الاتصال بالبلوتوث", "hardware", false, "", ""},
}

func buildPermissionDetails(perms []string) []PermissionDetail {
	if len(perms) == 0 {
		return nil
	}
	out := make([]PermissionDetail, 0, len(perms))
	for _, p := range perms {
		if info, ok := permIntelligenceDict[p]; ok {
			out = append(out, PermissionDetail{
				Name: p, LabelAR: info.labelAR, Category: info.category,
				Sensitive: info.sens, ReasonAR: info.reasonAR, ReasonEN: info.reasonEN,
			})
		} else {
			out = append(out, PermissionDetail{Name: p, LabelAR: p, Category: "other", Sensitive: sensitivePermSet[p]})
		}
	}
	return out
}

func loadAlternatives() AlternativesFile {
	var af AlternativesFile
	if b, err := os.ReadFile(alternativesFile); err == nil {
		_ = json.Unmarshal(b, &af)
	}
	return af
}

func matchAlternativeTargets(it OutputItem, af AlternativesFile) []string {
	if len(af.Targets) == 0 {
		return nil
	}
	lowID, lowFull := strings.ToLower(it.ID), strings.ToLower(it.FullName)
	blob := strings.ToLower(it.Name + " " + it.Description + " " + strings.Join(it.Topics, " "))
	catSet := make(map[string]bool, len(it.Categories))
	for _, c := range it.Categories {
		catSet[c] = true
	}
	var matched []string
	for _, tgt := range af.Targets {
		hit := false
		for _, r := range tgt.Repos {
			lr := strings.ToLower(r)
			if lr == lowID || lr == lowFull {
				hit = true
				break
			}
		}
		if !hit && it.HasAPK {
			catMatch := len(tgt.Categories) == 0
			for _, tc := range tgt.Categories {
				if catSet[tc] {
					catMatch = true
					break
				}
			}
			if catMatch {
				for _, kw := range tgt.Keywords {
					if kw != "" && strings.Contains(blob, strings.ToLower(kw)) {
						hit = true
						break
					}
				}
			}
		}
		if hit {
			matched = append(matched, tgt.Slug)
		}
	}
	return uniqueSortedStrings(matched)
}

func (c *radarClient) fetchExodusPrivacy(pkg string, now time.Time) ExodusCache {
	ec := ExodusCache{
		PackageName: pkg, Status: "unchecked", Count: -1,
		ReportURL: "https://reports.exodus-privacy.eu.org/en/reports/search/" + url.PathEscape(pkg) + "/",
		CheckedAt: now.UTC().Format(time.RFC3339),
	}
	if pkg == "" || !strings.Contains(pkg, ".") {
		return ec
	}
	if c.exodusBreaker != nil && !c.exodusBreaker.Allow() {
		ec.Status = "api_error"
		return ec
	}
	tok := strings.TrimSpace(os.Getenv("EXODUS_API_KEY"))
	for attempt := 0; attempt < 2; attempt++ {
		t0 := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), exodusTimeout)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, exodusSearchEndpoint+url.PathEscape(pkg)+"/", nil)
		if err != nil {
			cancel()
			ec.Status = "api_error"
			return ec
		}
		req.Header.Set("User-Agent", "open-android-radar/"+engineVersion)
		req.Header.Set("Accept", "application/json")
		if tok != "" {
			req.Header.Set("Authorization", "Token "+tok)
		}
		resp, err := c.http.Do(req)
		dur := time.Since(t0).Milliseconds()
		if err != nil {
			cancel()
			slog.Warn("exodus request error", "pkg", pkg, "attempt", attempt+1, "err", err.Error())
			if c.exodusBreaker != nil {
				c.exodusBreaker.RecordFailure(dur, err.Error())
			}
			if attempt == 0 {
				time.Sleep(jitteredBackoff(400*time.Millisecond, attempt))
				continue
			}
			ec.Status = "api_error"
			return ec
		}
		body, rErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		resp.Body.Close()
		cancel()
		if resp.StatusCode == http.StatusNotFound {
			if c.exodusBreaker != nil {
				c.exodusBreaker.RecordSuccess(dur, false)
			}
			ec.Status = "not_found"
			return ec
		}
		if resp.StatusCode != http.StatusOK || rErr != nil {
			trunc := strings.TrimSpace(string(body))
			if len(trunc) > 200 {
				trunc = trunc[:200]
			}
			slog.Warn("exodus http failure", "pkg", pkg, "status", resp.StatusCode, "body", trunc)
			if c.exodusBreaker != nil {
				c.exodusBreaker.RecordFailure(dur, fmt.Sprintf("HTTP %d", resp.StatusCode))
			}
			if (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500) && attempt == 0 {
				time.Sleep(parseRetryDelay(resp.Header, jitteredBackoff(600*time.Millisecond, attempt)))
				continue
			}
			ec.Status = "api_error"
			return ec
		}
		if c.exodusBreaker != nil {
			c.exodusBreaker.RecordSuccess(dur, false)
		}
		var wrapped map[string]exodusAppResp
		if json.Unmarshal(body, &wrapped) == nil {
			if appData, ok := wrapped[pkg]; ok && len(appData.Reports) > 0 {
				return parseExodusReports(ec, appData)
			}
			for _, v := range wrapped {
				if len(v.Reports) > 0 {
					return parseExodusReports(ec, v)
				}
			}
			ec.Status = "not_found"
			return ec
		}
		var direct exodusAppResp
		if json.Unmarshal(body, &direct) == nil && len(direct.Reports) > 0 {
			return parseExodusReports(ec, direct)
		}
		ec.Status = "not_found"
		return ec
	}
	ec.Status = "api_error"
	return ec
}

func parseExodusReports(ec ExodusCache, appData exodusAppResp) ExodusCache {
	best := appData.Reports[0]
	for _, r := range appData.Reports[1:] {
		if r.CreationDate > best.CreationDate {
			best = r
		}
	}
	count := len(best.Trackers)
	var names []string
	for _, tf := range best.TrackersFound {
		if strings.TrimSpace(tf.Name) != "" {
			names = append(names, tf.Name)
		}
	}
	if len(names) > count {
		count = len(names)
	}
	ec.Count = count
	ec.ReportDate = best.CreationDate
	ec.Trackers = trimSlice(uniqueSortedStrings(names), 12)
	if count == 0 {
		ec.Status = "checked_clean"
	} else {
		ec.Status = "checked_trackers"
	}
	return ec
}

func (c *radarClient) fetchIssueHealth90d(fullName string, now time.Time) (IssueStatsCache, bool) {
	out := IssueStatsCache{CheckedAt: now.UTC().Format(time.RFC3339)}
	since := now.AddDate(0, 0, -90).UTC().Format("2006-01-02")
	qOpen := fmt.Sprintf("repo:%s is:issue created:>=%s", fullName, since)
	c.limiter.wait()
	c1, b1, _, e1 := c.doGET("https://api.github.com/search/issues?per_page=1&q="+url.QueryEscape(qOpen), "")
	if e1 != nil || c1 != http.StatusOK {
		return out, false
	}
	var sr1 ghIssueSearchResp
	if json.Unmarshal(b1, &sr1) != nil {
		return out, false
	}
	qClosed := fmt.Sprintf("repo:%s is:issue is:closed closed:>=%s", fullName, since)
	c.limiter.wait()
	c2, b2, _, e2 := c.doGET("https://api.github.com/search/issues?per_page=1&q="+url.QueryEscape(qClosed), "")
	if e2 != nil || c2 != http.StatusOK {
		return out, false
	}
	var sr2 ghIssueSearchResp
	if json.Unmarshal(b2, &sr2) != nil {
		return out, false
	}
	out.Opened90 = sr1.TotalCount
	out.Closed90 = sr2.TotalCount
	return out, true
}

func computeSourceConfidence(it OutputItem) SourceConfidence {
	sc := 25
	var reasons []string
	if it.SourceForge == "github" || it.SourceForge == "codeberg" || it.SourceForge == "gitlab" {
		sc += 25
		reasons = append(reasons, "مستودع مصدر مفتوح موثّق على "+staticForgeLabel(it.SourceForge))
	}
	if it.StoreSource != "" {
		sc += 25
		reasons = append(reasons, "مدرج في فهرس توزيع معروف ("+it.StoreSource+")")
	}
	if it.APKInspected {
		sc += 15
		reasons = append(reasons, "تم فحص ملف AndroidManifest.xml عن بُعد")
	}
	if it.DataFreshness == "fresh" {
		sc += 10
		reasons = append(reasons, "بيانات محدثة خلال آخر 24 ساعة")
	} else if it.DataFreshness == "stale" || it.DataFreshness == "error" {
		sc -= 15
		reasons = append(reasons, "البيانات مأخوذة من كاش قديم أو تعذّر الفحص الأخير")
	}
	if it.PrimarySHA256 != "" || it.CertSHA256 != "" {
		sc += 8
		reasons = append(reasons, "تتوفر بصمة ملف أو شهادة توقيع")
	}
	sc = clamp0to100(sc)
	level, lAR, lEN := "unverified", "مصدر غير مؤكد", "Unverified Source"
	switch {
	case it.StoreSource != "" && it.APKInspected && it.DataFreshness == "fresh":
		level, lAR, lEN = "official_known", "مصدر رسمي معروف ومفحوص", "Official & Inspected"
	case it.StoreSource != "":
		level, lAR, lEN = "store_distributed", "مصدر توزيع معروف", "Known Store Distribution"
	case it.DataFreshness == "stale" || it.DataFreshness == "error":
		level, lAR, lEN = "stale_info", "معلومات قديمة (كاش)", "Stale / Cached Data"
	case it.APKInspected && it.HasRelease:
		level, lAR, lEN = "github_verified", "مستودع مطابق ومفحوص", "Verified Repository"
	case it.HasRelease || it.Description != "":
		level, lAR, lEN = "partial_info", "معلومات جزئية", "Partial Metadata"
	}
	return SourceConfidence{Level: level, LabelAR: lAR, LabelEN: lEN, Score: sc, Reasons: trimSlice(reasons, 4)}
}

func computeIntegrityAndWarnings(it *OutputItem, prevEntry cacheEntry, now time.Time) {
	nowISO := now.UTC().Format(time.RFC3339)
	var warnings []IntegrityWarning
	addWarn := func(code, sev, msgAR, msgEN, src string) {
		warnings = append(warnings, IntegrityWarning{Code: code, Severity: sev, MessageAR: msgAR, MessageEN: msgEN, Source: src, CheckedAt: nowISO})
	}
	it.IntegrityStatus = "unknown"
	if it.SignatureChanged {
		it.IntegrityStatus = "hash_mismatch"
		addWarn("cert_changed", "critical", "بصمة شهادة توقيع الـ APK تغيّرت مقارنة بالإصدار السابق", "APK signing certificate changed from previous release", "apk_inspector")
	} else if it.CertSHA256 != "" && prevEntry.PrevCertSHA256 != "" && prevEntry.PrevCertSHA256 == it.CertSHA256 {
		it.IntegrityStatus = "cert_matches_previous"
	} else if it.ChecksumMatched {
		it.IntegrityStatus = "published_hash_matches"
	} else if it.PrimarySHA256 != "" || it.CertSHA256 != "" {
		it.IntegrityStatus = "published_hash"
	}
	it.IntegrityLabelAR, it.IntegrityLabelEN = integrityLabels(it.IntegrityStatus)
	if _, st := safeDaysSince(it.ReleaseDate, now); st == "future" {
		addWarn("future_release_date", "warning", "تاريخ الإصدار يظهر في المستقبل بشكل غير منطقي", "Release timestamp is in the future", "forge_api")
	}
	if _, st := safeDaysSince(it.PushedAt, now); st == "future" {
		addWarn("future_push_date", "warning", "تاريخ آخر نشاط كود يظهر في المستقبل بشكل غير منطقي", "Repository push timestamp is in the future", "forge_api")
	}
	if it.PackageChanged {
		addWarn("package_changed", "warning", "تغيّر اسم الحزمة مقارنة بالإصدار السابق", "Package name changed from previous release", "apk_inspector")
	}
	if it.AssetRemovedAlert {
		addWarn("apk_removed", "warning", "الإصدار الحالي لا يحتوي على APK رغم وجوده سابقًا", "APK asset removed compared to previous release", "forge_api")
	}
	if it.ChannelRegression {
		addWarn("channel_regression", "info", "تحوّل أحدث إصدار متاح من مستقر إلى تجريبي", "Latest release switched from stable to prerelease", "forge_api")
	}
	if it.PrevAPKSizeMB > 0 && it.APKSizeMB > 0 {
		diff := it.APKSizeMB - it.PrevAPKSizeMB
		pct := (diff / it.PrevAPKSizeMB) * 100.0
		if pct >= 80 && diff >= 8 {
			it.SizeJumpPct = int(math.Round(pct))
			addWarn("apk_size_spike", "info",
				fmt.Sprintf("قفز حجم الـ APK بنسبة +%d%% (من %.1f إلى %.1f MB)", it.SizeJumpPct, it.PrevAPKSizeMB, it.APKSizeMB),
				fmt.Sprintf("APK size jumped +%d%% (%.1f -> %.1f MB)", it.SizeJumpPct, it.PrevAPKSizeMB, it.APKSizeMB),
				"forge_api")
		}
	}
	if len(it.AddedPerms) > 0 {
		addWarn("permissions_added", "warning",
			fmt.Sprintf("أضاف الإصدار الجديد %d إذنًا: %s", len(it.AddedPerms), strings.Join(it.AddedPerms, ", ")),
			fmt.Sprintf("Added %d new permission(s): %s", len(it.AddedPerms), strings.Join(it.AddedPerms, ", ")),
			"apk_inspector")
	}
	if it.PrimaryURL != "" && !strings.HasPrefix(it.PrimaryURL, "https://") {
		addWarn("invalid_url", "warning", "رابط التحميل الأساسي لا يستخدم HTTPS", "Primary URL does not use HTTPS", "validator")
	}
	if it.StoreSource != "" && it.MinSDK > 0 && prevEntry.APKInspect != nil && prevEntry.APKInspect.MinSDK > 0 && it.MinSDK != prevEntry.APKInspect.MinSDK {
		addWarn("sdk_conflict", "info",
			fmt.Sprintf("اختلاف بسيط في Min SDK بين المتجر (%d) والـ APK (%d)", it.MinSDK, prevEntry.APKInspect.MinSDK),
			fmt.Sprintf("Min SDK differs between store (%d) and inspected APK (%d)", it.MinSDK, prevEntry.APKInspect.MinSDK),
			"apk_inspector")
	}
	it.IntegrityWarnings = warnings
}

func computeStringSliceDiff(prev, curr []string) (added, removed []string) {
	pSet, cSet := make(map[string]bool, len(prev)), make(map[string]bool, len(curr))
	for _, x := range prev {
		pSet[x] = true
	}
	for _, x := range curr {
		cSet[x] = true
	}
	for _, x := range curr {
		if !pSet[x] {
			added = append(added, x)
		}
	}
	for _, x := range prev {
		if !cSet[x] {
			removed = append(removed, x)
		}
	}
	sort.Strings(added)
	sort.Strings(removed)
	return added, removed
}

func appendReleaseHistory(hist []ReleaseHistoryItem, it OutputItem) []ReleaseHistoryItem {
	if !it.HasRelease || it.Tag == "" {
		return hist
	}
	for _, ex := range hist {
		if ex.Tag == it.Tag {
			return hist
		}
	}
	next := append([]ReleaseHistoryItem{{Tag: it.Tag, Date: it.ReleaseDate, Prerelease: it.Prerelease, HasAPK: it.HasAPK, APKSizeMB: it.APKSizeMB, URL: it.PrimaryURL}}, hist...)
	if len(next) > 6 {
		next = next[:6]
	}
	return next
}

func buildDiffReportMarkdown(prevIDs map[string]bool, items []OutputItem, stats OutputStats, now time.Time) string {
	var b strings.Builder
	currIDs := make(map[string]bool, len(items))
	var added, risers, certAlerts, permAlerts, apkRemoved []OutputItem
	for _, it := range items {
		currIDs[it.ID] = true
		if len(prevIDs) > 0 && !prevIDs[it.ID] {
			added = append(added, it)
		}
		if (it.Stars7d != nil && *it.Stars7d >= 20) || (it.Stars24h != nil && *it.Stars24h >= 15) {
			risers = append(risers, it)
		}
		if it.SignatureChanged {
			certAlerts = append(certAlerts, it)
		}
		if len(it.AddedPerms) > 0 {
			permAlerts = append(permAlerts, it)
		}
		if it.AssetRemovedAlert {
			apkRemoved = append(apkRemoved, it)
		}
	}
	var removed []string
	for id := range prevIDs {
		if !currIDs[id] {
			removed = append(removed, id)
		}
	}
	sort.Strings(removed)
	sort.Slice(risers, func(i, j int) bool {
		ai, aj := 0, 0
		if risers[i].Stars7d != nil { ai = *risers[i].Stars7d }
		if risers[j].Stars7d != nil { aj = *risers[j].Stars7d }
		return ai > aj
	})

	fmt.Fprintf(&b, "## Open Android Radar — Run Diff Report (%s)\n\n", now.UTC().Format("2006-01-02 15:04 UTC"))
	fmt.Fprintf(&b, "- **Engine:** `%s` | **Schema:** `v%d` | **Duration:** `%.1fs`\n", engineVersion, schemaVersion, float64(stats.DurationMs)/1000.0)
	fmt.Fprintf(&b, "- **Catalog:** `%d` total (`%d` APK apps, `%d` engines, `%d` new 24h, avg `%.1f/100`)\n", stats.Total, stats.AppsCount, stats.EnginesCount, stats.Released24h, stats.AvgScore)
	fmt.Fprintf(&b, "- **Intelligence:** Store `%d` | Visual `%d` | APK Inspected `%d` | Offline-Perm `%d` | Exodus `%d` (`%d` clean) | Codeberg/GitLab `%d`\n",
		stats.StoreEnriched, stats.VisualEnriched, stats.APKInspectedCount, stats.NoInternetCount, stats.ExodusCheckedCount, stats.TrackerFreeCount, stats.ExternalForgeCount)
	fmt.Fprintf(&b, "- **Maintenance:** Active `%d` | Low Activity `%d` | Archived `%d` | Unknown `%d`\n", stats.ActiveCount, stats.LowActivityCount, stats.ArchivedCount, stats.UnknownMaintCount)
	fmt.Fprintf(&b, "- **Shards & Integrity:** `%d` category shards | `%d` source conflicts | `%d` quarantined | `%d` SEO pages | `%d` Obtainium packs\n\n", stats.ShardsCount, stats.ConflictsCount, stats.QuarantinedCount, stats.StaticPages, stats.ObtainiumPacks)
	if len(stats.Adapters) > 0 {
		b.WriteString("### Source Adapters Report\n")
		for _, ad := range stats.Adapters {
			fmt.Fprintf(&b, "- **%s** (`%s`): `%s` — `%d` records (%dms)\n", ad.Name, ad.SourceType, ad.Status, ad.Discovered, ad.DurationMs)
		}
		b.WriteString("\n")
	}

	if len(added) > 0 {
		fmt.Fprintf(&b, "### New Projects Added (%d)\n", len(added))
		for i, a := range added {
			if i >= 15 {
				fmt.Fprintf(&b, "- ... and %d more\n", len(added)-i)
				break
			}
			fmt.Fprintf(&b, "- **%s** (`%s`) — ★ %d | Score %d\n", a.Name, a.FullName, a.Stars, a.RadarScore)
		}
		b.WriteString("\n")
	}
	if len(removed) > 0 {
		fmt.Fprintf(&b, "### Removed / Filtered Out (%d)\n", len(removed))
		for i, id := range removed {
			if i >= 15 {
				fmt.Fprintf(&b, "- ... and %d more\n", len(removed)-i)
				break
			}
			fmt.Fprintf(&b, "- `%s`\n", id)
		}
		b.WriteString("\n")
	}
	if len(risers) > 0 {
		b.WriteString("### Top Rising Stars\n")
		for i, r := range risers {
			if i >= 10 {
				break
			}
			s7 := 0
			if r.Stars7d != nil { s7 = *r.Stars7d }
			fmt.Fprintf(&b, "- **%s** (`%s`) — +%d ★ (%dd)\n", r.DisplayName, r.FullName, s7, r.StarsDeltaDays)
		}
		b.WriteString("\n")
	}
	if len(certAlerts) > 0 || len(permAlerts) > 0 || len(apkRemoved) > 0 {
		b.WriteString("### Integrity & Security Alerts\n")
		for _, it := range certAlerts {
			fmt.Fprintf(&b, "- **Cert Changed:** `%s` (%s)\n", it.FullName, it.Tag)
		}
		for _, it := range permAlerts {
			fmt.Fprintf(&b, "- **Permissions Added:** `%s` (+%s)\n", it.FullName, strings.Join(it.AddedPerms, ", "))
		}
		for _, it := range apkRemoved {
			fmt.Fprintf(&b, "- **APK Removed:** `%s` (%s)\n", it.FullName, it.Tag)
		}
	}
	var lowConf []OutputItem
	for _, it := range items {
		if it.ClassificationConfidence > 0 && it.ClassificationConfidence < 0.9 {
			lowConf = append(lowConf, it)
		}
	}
	if len(lowConf) > 0 {
		fmt.Fprintf(&b, "\n### Low-Confidence Classifications (< 0.90): %d items (top 20)\n", len(lowConf))
		for i, lc := range lowConf {
			if i >= 20 {
				break
			}
			fmt.Fprintf(&b, "- `%s` -> `%s` (conf `%.2f`)\n", lc.FullName, lc.PrimaryCategory, lc.ClassificationConfidence)
		}
	}
	if len(stats.QuarantineReasons) > 0 {
		b.WriteString("\n### Quarantine Breakdown\n")
		var qKeys []string
		for k := range stats.QuarantineReasons {
			qKeys = append(qKeys, k)
		}
		sort.Strings(qKeys)
		for _, k := range qKeys {
			fmt.Fprintf(&b, "- `%s`: `%d`\n", k, stats.QuarantineReasons[k])
		}
	}
	return b.String()
}

// fetchIssueHealthBatchGraphQL fetches closed90 and opened90 issue counts for up to 20 GitHub repos
// in ONE GraphQL HTTP call (~1.5s vs ~200s with REST search limiter!).
func (c *radarClient) fetchIssueHealthBatchGraphQL(slugs []string, now time.Time) map[string]IssueStatsCache {
	res := make(map[string]IssueStatsCache)
	if c.token == "" || len(slugs) == 0 {
		return res
	}
	nowISO := now.UTC().Format(time.RFC3339)
	since := now.AddDate(0, 0, -90).UTC().Format("2006-01-02")

	for start := 0; start < len(slugs); start += 20 {
		end := start + 20
		if end > len(slugs) {
			end = len(slugs)
		}
		chunk := slugs[start:end]
		var qb strings.Builder
		qb.WriteString("query {")
		aliasMap := make(map[string]string, len(chunk))
		for i, full := range chunk {
			alias := fmt.Sprintf("r%d", i)
			aliasMap[alias] = strings.ToLower(full)
			safeFull := strings.ReplaceAll(full, `"`, "")
			fmt.Fprintf(&qb, ` o%d: search(query: "repo:%s is:issue created:>=%s", type: ISSUE, first: 1) { issueCount }`, i, safeFull, since)
			fmt.Fprintf(&qb, ` c%d: search(query: "repo:%s is:issue is:closed closed:>=%s", type: ISSUE, first: 1) { issueCount }`, i, safeFull, since)
		}
		qb.WriteString(" }")

		payload, _ := json.Marshal(map[string]string{"query": qb.String()})
		ctx, cancel := context.WithTimeout(context.Background(), 14*time.Second)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.github.com/graphql", strings.NewReader(string(payload)))
		if err != nil {
			cancel()
			continue
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "open-android-radar/"+engineVersion)

		resp, err := c.http.Do(req)
		if err != nil {
			cancel()
			continue
		}
		body, rErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		resp.Body.Close()
		cancel()
		if rErr != nil || resp.StatusCode != http.StatusOK {
			continue
		}
		c.apiCalls.Add(1)

		var parsed struct {
			Data map[string]struct {
				IssueCount int `json:"issueCount"`
			} `json:"data"`
		}
		if json.Unmarshal(body, &parsed) != nil || parsed.Data == nil {
			continue
		}
		for i := range chunk {
			alias := fmt.Sprintf("r%d", i)
			key := aliasMap[alias]
			oData, okO := parsed.Data[fmt.Sprintf("o%d", i)]
			cData, okC := parsed.Data[fmt.Sprintf("c%d", i)]
			if okO && okC {
				res[key] = IssueStatsCache{Opened90: oData.IssueCount, Closed90: cData.IssueCount, CheckedAt: nowISO}
			}
		}
	}
	return res
}
