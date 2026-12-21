package main

import (
	"math"
	"strings"
	"time"
)

type ScoreExplanation struct {
	Profile        string   `json:"profile"`
	ProfileLabelAR string   `json:"profile_label_ar"`
	ProfileLabelEN string   `json:"profile_label_en"`
	Strengths      []string `json:"strengths,omitempty"`
	Weaknesses     []string `json:"weaknesses,omitempty"`
	MissingData    []string `json:"missing_data,omitempty"`
	Penalties      []string `json:"penalties,omitempty"`
	Improvements   []string `json:"improvements,omitempty"`
}

func healthScore(daysSinceCommit, closed90, opened90 int) int {
	if daysSinceCommit < 0 {
		daysSinceCommit = 9999
	}
	if closed90 < 0 {
		closed90 = 0
	}
	if opened90 < 0 {
		opened90 = 0
	}
	s := 0
	switch {
	case daysSinceCommit <= 30:
		s += 50
	case daysSinceCommit <= 90:
		s += 35
	case daysSinceCommit <= 365:
		s += 15
	}
	if opened90 == 0 {
		s += 20
	} else {
		ratio := (30 * closed90) / opened90
		if ratio > 30 {
			ratio = 30
		}
		s += ratio
	}
	return clamp0to100(s + 20)
}

func detectScoringProfile(it OutputItem) (profile, labelAR, labelEN string) {
	catSet := make(map[string]bool, len(it.Categories))
	for _, c := range it.Categories {
		catSet[c] = true
	}
	blob := strings.ToLower(it.Name + " " + it.Description + " " + strings.Join(it.Topics, " "))
	if catSet["quran-apps"] || catSet["islamic-apps"] || catSet["quran-tech-engines"] {
		return "quran_islamic", "تطبيقات ومحركات إسلامية", "Quranic & Islamic Software"
	}
	if catSet["local-ai"] || (it.Type == "engine" && (strings.Contains(blob, "llm") || strings.Contains(blob, "whisper") || strings.Contains(blob, "model") || strings.Contains(blob, "asr"))) {
		return "ai_engine", "محركات ذكاء اصطناعي", "AI Engines"
	}
	if catSet["dev-android-tools"] || catSet["re-tools"] || catSet["reverse-engineering"] {
		return "dev_tool", "أدوات مطورين وتحليل", "Developer Tools"
	}
	if it.Type == "engine" {
		if strings.Contains(blob, "library") || strings.Contains(blob, "sdk") || strings.Contains(blob, "framework") || strings.Contains(blob, "api") || strings.Contains(blob, "dataset") {
			return "library_framework", "مكتبات وأطر عمل", "Libraries & Frameworks"
		}
		return "other_tech", "مشاريع تقنية عامة", "Other Technical Projects"
	}
	return "android_app", "تطبيقات أندرويد", "Android Applications"
}

type profileWeights struct {
	maint, rel, inst, doc, comm, pop, priv float64
}

func getProfileWeights(profile string) profileWeights {
	switch profile {
	case "quran_islamic":
		return profileWeights{0.24, 0.20, 0.16, 0.12, 0.08, 0.08, 0.12}
	case "ai_engine":
		return profileWeights{0.28, 0.18, 0.06, 0.20, 0.14, 0.10, 0.04}
	case "dev_tool":
		return profileWeights{0.26, 0.20, 0.12, 0.16, 0.10, 0.08, 0.08}
	case "library_framework", "other_tech":
		return profileWeights{0.28, 0.18, 0.00, 0.24, 0.16, 0.14, 0.00}
	default:
		return profileWeights{0.22, 0.18, 0.18, 0.10, 0.08, 0.10, 0.14}
	}
}

func clamp0to100(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func safeDaysSince(iso string, now time.Time) (int, string) {
	if strings.TrimSpace(iso) == "" {
		return -1, "missing"
	}
	t, ok := parseISO(iso)
	if !ok {
		return -1, "missing"
	}
	if t.After(now.Add(24 * time.Hour)) {
		return -1, "future"
	}
	days := int(math.Floor(now.Sub(t).Hours() / 24.0))
	if days < 0 {
		days = 0
	}
	return days, "ok"
}

func computeRadarScoreV3(item OutputItem, closed90, opened90 int, hasIssueStats bool, now time.Time) (int, string, ScoreBreakdown, string, ScoreExplanation, int) {
	profile, pAR, pEN := detectScoringProfile(item)
	w := getProfileWeights(profile)
	var bd ScoreBreakdown
	expl := ScoreExplanation{Profile: profile, ProfileLabelAR: pAR, ProfileLabelEN: pEN}

	commitDays, commitStatus := safeDaysSince(item.PushedAt, now)
	relDays, relStatus := safeDaysSince(item.ReleaseDate, now)
	refDays, refStatus := commitDays, commitStatus
	if refStatus != "ok" && relStatus == "ok" {
		refDays, refStatus = relDays, "ok"
	}

	if refStatus == "future" || relStatus == "future" {
		bd.Maintenance = 15
		expl.Penalties = append(expl.Penalties, "تاريخ إصدار أو نشاط مستقبلي غير منطقي (تم استبعاده من نقاط الحداثة)")
	} else if refStatus == "missing" {
		bd.Maintenance = 30
		expl.MissingData = append(expl.MissingData, "تاريخ آخر نشاط أو commit غير متاح")
	} else if hasIssueStats {
		bd.Maintenance = healthScore(refDays, closed90, opened90)
	} else {
		bd.Maintenance = healthScore(refDays, 0, 0)
		expl.MissingData = append(expl.MissingData, "معدل إغلاق المشاكل خلال 90 يومًا غير مفحوص بعد")
	}
	if bd.Maintenance >= 80 {
		expl.Strengths = append(expl.Strengths, "صيانة ونشاط برمجي حديث ومستمر")
	} else if bd.Maintenance <= 35 {
		expl.Weaknesses = append(expl.Weaknesses, "بطء واضح في التحديثات أو توقف النشاط")
	}

	relScore := 35
	isAppProfile := profile == "android_app" || profile == "quran_islamic" || item.HasAPK
	switch {
	case item.HasRelease && !item.Prerelease && len(item.Assets) > 0:
		relScore = 88
	case item.HasRelease && !item.Prerelease:
		relScore = 74
	case item.HasRelease && item.Prerelease && len(item.Assets) > 0:
		relScore = 62
	case item.HasRelease:
		relScore = 50
	case !isAppProfile:
		relScore = 65
	}
	if item.ReleaseNotes != "" && relScore < 100 {
		relScore += 8
	}
	if item.IntegrityStatus == "verified" {
		relScore = clamp0to100(relScore + 6)
		expl.Strengths = append(expl.Strengths, "سلامة بصمة الشهادة متطابقة مع الإصدار السابق")
	} else if item.IntegrityStatus == "mismatch" {
		relScore = clamp0to100(relScore - 35)
		expl.Penalties = append(expl.Penalties, "عدم تطابق في بصمة الملف أو شهادة التوقيع")
	}
	if item.AssetRemovedAlert {
		relScore = clamp0to100(relScore - 25)
		expl.Penalties = append(expl.Penalties, "تمت إزالة ملف APK كان موجودًا في إصدار سابق")
	}
	if relStatus == "future" {
		relScore = clamp0to100(relScore - 25)
	}
	if item.SignatureChanged {
		relScore = clamp0to100(relScore - 20)
		expl.Penalties = append(expl.Penalties, "تغيّرت شهادة توقيع الـ APK عن الإصدار السابق")
	}
	bd.ReleaseReliability = clamp0to100(relScore)

	inst := 70
	if isAppProfile {
		inst = 15
		if item.HasAPK {
			inst += 48
			expl.Strengths = append(expl.Strengths, "ملف APK جاهز للتثبيت المباشر")
		} else {
			expl.Weaknesses = append(expl.Weaknesses, "لا يوجد ملف APK مباشر في الإصدار")
			expl.Improvements = append(expl.Improvements, "إضافة ملف APK مبني وموقّع داخل Releases")
		}
		if len(item.APKABIs) > 0 {
			inst += 12
		}
		if len(item.APKVariants) > 0 || item.StoreSource != "" {
			inst += 10
		}
		if item.PackageName != "" {
			inst += 7
		}
		if item.MinSDK > 0 {
			inst += 8
		}
	} else if item.HasRelease {
		inst = 82
	}
	bd.InstallReadiness = clamp0to100(inst)

	doc := 20
	descLen := len(strings.TrimSpace(item.Description))
	if descLen >= 25 {
		doc += 28
	} else if descLen >= 10 {
		doc += 15
	} else {
		expl.Weaknesses = append(expl.Weaknesses, "الوصف مختصر جدًا أو مفقود")
		expl.Improvements = append(expl.Improvements, "إضافة وصف واضح يحدد وظيفة المشروع")
	}
	if item.License != "" {
		doc += 24
		expl.Strengths = append(expl.Strengths, "رخصة مفتوحة المصدر واضحة ("+item.License+")")
	} else {
		expl.MissingData = append(expl.MissingData, "رخصة المصدر المفتوح غير محددة")
		expl.Improvements = append(expl.Improvements, "إضافة ملف LICENSE واضح للمستودع")
	}
	if len(item.Topics) >= 2 {
		doc += 12
	} else if len(item.Topics) == 1 {
		doc += 6
	}
	if item.ReleaseNotes != "" {
		doc += 8
	}
	if item.Homepage != "" {
		doc += 8
	}
	bd.Documentation = clamp0to100(doc)

	comm := 35
	if item.StoreSource != "" {
		comm += 22
		expl.Strengths = append(expl.Strengths, "مدرج في مصدر توزيع معروف ("+item.StoreSource+")")
	}
	if hasIssueStats {
		if opened90 == 0 {
			comm += 18
		} else {
			closeRate := float64(closed90) / float64(opened90)
			if closeRate >= 0.8 {
				comm += 28
				expl.Strengths = append(expl.Strengths, "استجابة ممتازة لإغلاق البلاغات والمشاكل")
			} else if closeRate >= 0.5 {
				comm += 18
			} else if closeRate >= 0.2 {
				comm += 8
			} else {
				expl.Weaknesses = append(expl.Weaknesses, "تراكم مشاكل مفتوحة بنسبة إغلاق منخفضة")
			}
		}
	} else {
		comm += 10
	}
	if item.License != "" {
		comm += 10
	}
	bd.Community = clamp0to100(comm)

	popStars := int(math.Round(math.Log10(float64(item.Stars+1)) * 18.0))
	if popStars > 72 {
		popStars = 72
	}
	popForks := int(math.Round(math.Log10(float64(item.Forks+1)) * 9.0))
	if popForks > 28 {
		popForks = 28
	}
	bd.Popularity = clamp0to100(popStars + popForks)

	priv := 50
	if item.ExodusStatus == "checked_clean" {
		priv += 30
		expl.Strengths = append(expl.Strengths, "تم فحصه عبر Exodus Privacy: 0 متتبّعات")
	} else if item.ExodusStatus == "checked_trackers" {
		if item.TrackersCount >= 5 {
			priv -= 30
			expl.Weaknesses = append(expl.Weaknesses, "يحتوي على متتبّعات مسجلة حسب Exodus Privacy")
		} else {
			priv -= 15
		}
	} else {
		expl.MissingData = append(expl.MissingData, "تقرير المتتبّعات (Exodus Privacy) غير متاح حاليًا")
	}
	if item.NoInternetVerified {
		priv += 15
		expl.Strengths = append(expl.Strengths, "مفحوص من الـ Manifest: لا يطلب صلاحية الإنترنت")
	}
	if len(item.AntiFeatures) > 0 {
		priv -= minInt(25, len(item.AntiFeatures)*10)
		expl.Penalties = append(expl.Penalties, "توجد تنبيهات خصوصية (Anti-Features) مسجلة")
	}
	if len(item.AddedPerms) > 0 {
		priv -= 10
		expl.Penalties = append(expl.Penalties, "أضاف الإصدار الجديد أذونات لم تكن موجودة سابقًا")
	}
	if item.APKInspected && len(item.SensitivePerms) <= 2 {
		priv += 5
	}
	bd.Privacy = clamp0to100(priv)

	conf := item.SourceConfidence.Score
	if conf <= 0 {
		conf = 40
	}

	totalW := w.maint + w.rel + w.inst + w.doc + w.comm + w.pop + w.priv
	weighted := (float64(bd.Maintenance)*w.maint + float64(bd.ReleaseReliability)*w.rel + float64(bd.InstallReadiness)*w.inst + float64(bd.Documentation)*w.doc + float64(bd.Community)*w.comm + float64(bd.Popularity)*w.pop + float64(bd.Privacy)*w.priv) / totalW
	composite := clamp0to100(int(math.Round(weighted)))

	scoreLabel := "ناشئ"
	switch {
	case composite >= 80:
		scoreLabel = "ممتاز"
	case composite >= 65:
		scoreLabel = "قوي"
	case composite >= 45:
		scoreLabel = "جيد"
	}
	healthLabel := "بطيء التحديث"
	switch {
	case refStatus == "future":
		healthLabel = "تاريخ غير منطقي"
	case bd.Maintenance >= 75:
		healthLabel = "صحي ونشط"
	case bd.Maintenance >= 50:
		healthLabel = "مستقر"
	case bd.Maintenance <= 25:
		healthLabel = "مهجور تقريبًا"
	}

	expl.Strengths = trimSlice(expl.Strengths, 4)
	expl.Weaknesses = trimSlice(expl.Weaknesses, 3)
	expl.MissingData = trimSlice(expl.MissingData, 3)
	expl.Penalties = trimSlice(expl.Penalties, 3)
	expl.Improvements = trimSlice(expl.Improvements, 3)
	return composite, scoreLabel, bd, healthLabel, expl, clamp0to100(conf)
}

func computeDiscoveryTags(it OutputItem, now time.Time) []string {
	var tags []string
	if days, st := safeDaysSince(it.CreatedAt, now); st == "ok" && days <= 180 {
		tags = append(tags, "new_project")
	}
	if days, st := safeDaysSince(it.PushedAt, now); st == "ok" && days <= 30 {
		tags = append(tags, "recently_updated")
	}
	if it.HasRelease {
		if days, st := safeDaysSince(it.ReleaseDate, now); st == "ok" && days <= 14 {
			tags = append(tags, "recently_released")
		}
	}
	if it.TrendLabel == "تريند ساخن" || it.TrendLabel == "صاعد بقوة" {
		tags = append(tags, "rising_stars")
	}
	if it.RadarScore >= 80 && it.DataConfidence >= 65 {
		tags = append(tags, "high_quality")
	}
	if it.RadarScore >= 68 && it.Stars >= 5 && it.Stars < 400 && it.ScoreBreakdown.Maintenance >= 65 {
		tags = append(tags, "underrated")
	}
	if it.HasRelease && !it.Prerelease && it.ScoreBreakdown.Maintenance >= 55 && len(it.IntegrityWarnings) == 0 {
		tags = append(tags, "stable")
	}
	if len(it.IntegrityWarnings) > 0 || it.SignatureChanged || it.AssetRemovedAlert || it.DataConfidence < 45 {
		tags = append(tags, "needs_review")
	}
	return uniqueSortedStrings(tags)
}

func trimSlice(s []string, max int) []string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
