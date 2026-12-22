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
	PrivacyDropped bool     `json:"privacy_axis_dropped,omitempty"`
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
	if catSet["local-ai"] || catSet["ai-engines-ml"] || (it.Type == "engine" && (strings.Contains(blob, "llm") || strings.Contains(blob, "whisper") || strings.Contains(blob, "model") || strings.Contains(blob, "asr"))) {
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

type profileWeights struct{ maint, rel, inst, doc, comm, pop, priv float64 }

func getProfileWeights(profile string) profileWeights {
	switch profile {
	case "quran_islamic":
		return profileWeights{0.25, 0.20, 0.16, 0.12, 0.08, 0.07, 0.12}
	case "ai_engine":
		return profileWeights{0.28, 0.18, 0.06, 0.20, 0.14, 0.10, 0.04}
	case "dev_tool":
		return profileWeights{0.26, 0.20, 0.12, 0.16, 0.10, 0.08, 0.08}
	case "library_framework", "other_tech":
		return profileWeights{0.28, 0.18, 0.00, 0.24, 0.16, 0.14, 0.00}
	default:
		return profileWeights{0.23, 0.18, 0.18, 0.10, 0.09, 0.09, 0.13}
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

func computeRadarScoreV4(item OutputItem, closed90, opened90 int, hasIssueStats bool, now time.Time) (int, string, ScoreBreakdown, string, ScoreExplanation, int) {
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
	if item.MaintenanceStatus == "archived" {
		bd.Maintenance = 15
		expl.Penalties = append(expl.Penalties, "المشروع مؤرشف أو متوقف التحديث")
	} else if refStatus == "future" || relStatus == "future" {
		bd.Maintenance = 10
		expl.Penalties = append(expl.Penalties, "تاريخ إصدار أو نشاط مستقبلي غير منطقي")
	} else if refStatus == "missing" {
		bd.Maintenance = 25
		expl.MissingData = append(expl.MissingData, "تاريخ آخر نشاط غير متاح")
	} else if hasIssueStats {
		bd.Maintenance = healthScore(refDays, closed90, opened90)
	} else {
		m := 16
		switch {
		case refDays <= 30:
			m = 82
		case refDays <= 90:
			m = 66
		case refDays <= 180:
			m = 48
		case refDays <= 365:
			m = 32
		}
		if len(item.ReleaseHistory) >= 3 {
			m += 8
		}
		bd.Maintenance = clamp0to100(m)
		expl.MissingData = append(expl.MissingData, "معدل إغلاق المشاكل خلال 90 يومًا غير متاح بعد")
	}
	if bd.Maintenance >= 80 {
		expl.Strengths = append(expl.Strengths, "صيانة ونشاط برمجي حديث ومستمر")
	} else if bd.Maintenance <= 35 {
		expl.Weaknesses = append(expl.Weaknesses, "بطء واضح في التحديثات أو توقف النشاط")
	}

	relScore := 25
	isAppProfile := profile == "android_app" || profile == "quran_islamic" || item.HasAPK
	switch {
	case item.HasRelease && !item.Prerelease && len(item.Assets) > 0:
		relScore = 76
	case item.HasRelease && !item.Prerelease:
		relScore = 62
	case item.HasRelease && item.Prerelease && len(item.Assets) > 0:
		relScore = 50
	case item.HasRelease:
		relScore = 40
	case !isAppProfile:
		relScore = 58
	}
	if item.ReleaseNotes != "" {
		relScore += 8
	}
	if len(item.ReleaseHistory) >= 3 {
		relScore += 6
	}
	if item.IntegrityStatus == "cert_matches_previous" || item.IntegrityStatus == "published_hash_matches" {
		relScore += 10
		expl.Strengths = append(expl.Strengths, "سلامة الشهادة أو ملف التحقق مطابقة")
	} else if item.IntegrityStatus == "hash_mismatch" || item.IntegrityStatus == "mismatch" {
		relScore -= 40
		expl.Penalties = append(expl.Penalties, "عدم تطابق في بصمة الملف أو شهادة التوقيع")
	}
	if item.AssetRemovedAlert {
		relScore -= 25
		expl.Penalties = append(expl.Penalties, "تمت إزالة ملف APK كان موجودًا في إصدار سابق")
	}
	if relStatus == "future" {
		relScore -= 25
	}
	if item.SignatureChanged {
		relScore -= 25
		expl.Penalties = append(expl.Penalties, "تغيّرت شهادة توقيع الـ APK عن الإصدار السابق")
	}
	bd.ReleaseReliability = clamp0to100(relScore)

	inst := 65
	if isAppProfile {
		inst = 10
		if item.HasAPK {
			inst += 44
			expl.Strengths = append(expl.Strengths, "ملف APK جاهز للتثبيت المباشر")
		} else {
			expl.Weaknesses = append(expl.Weaknesses, "لا يوجد ملف APK مباشر في الإصدار")
		}
		if len(item.APKABIs) > 0 {
			inst += 14
		}
		if len(item.APKVariants) > 0 || item.StoreSource != "" {
			inst += 12
		}
		if item.PackageName != "" {
			inst += 10
		}
		if item.MinSDK > 0 {
			inst += 10
		}
	} else if item.HasRelease {
		inst = 76
	}
	bd.InstallReadiness = clamp0to100(inst)

	doc := 12
	descLen := len(strings.TrimSpace(item.Description))
	if descLen >= 40 {
		doc += 26
	} else if descLen >= 15 {
		doc += 16
	} else {
		expl.Weaknesses = append(expl.Weaknesses, "الوصف مختصر جدًا أو مفقود")
	}
	if isOSILicense(item.License) {
		doc += 26
		expl.Strengths = append(expl.Strengths, "رخصة OSI معتمدة ("+normalizeSPDX(item.License)+")")
	} else if item.License != "" {
		doc += 16
	} else {
		expl.MissingData = append(expl.MissingData, "رخصة المصدر المفتوح غير محددة")
	}
	if len(item.Topics) >= 3 {
		doc += 12
	} else if len(item.Topics) >= 1 {
		doc += 6
	}
	if item.ReleaseNotes != "" {
		doc += 10
	}
	if item.Homepage != "" {
		doc += 8
	}
	if len(item.Screenshots) > 0 {
		doc += 6
	}
	bd.Documentation = clamp0to100(doc)

	comm := 22
	if item.StoreSource != "" && item.StoreSource != "F-Droid Archive" {
		comm += 22
		expl.Strengths = append(expl.Strengths, "مدرج في مصدر توزيع معروف ("+item.StoreSource+")")
	}
	if item.ContributorsCount >= 20 {
		comm += 24
	} else if item.ContributorsCount >= 5 {
		comm += 16
	} else if item.ContributorsCount >= 2 {
		comm += 8
	}
	if hasIssueStats {
		if opened90 == 0 {
			comm += 14
		} else {
			r := float64(closed90) / float64(opened90)
			if r >= 0.8 {
				comm += 24
			} else if r >= 0.5 {
				comm += 16
			} else if r >= 0.25 {
				comm += 8
			}
		}
	}
	if isOSILicense(item.License) {
		comm += 8
	}
	bd.Community = clamp0to100(comm)

	popStars := minInt(72, int(math.Round(math.Log10(float64(item.Stars+1))*18.0)))
	popForks := minInt(28, int(math.Round(math.Log10(float64(item.Forks+1))*9.0)))
	bd.Popularity = clamp0to100(popStars + popForks)

	hasExodus := item.ExodusStatus == "checked_clean" || item.ExodusStatus == "checked_trackers"
	hasStorePrivacy := item.StoreSource != "" && (strings.Contains(item.StoreSource, "F-Droid") || strings.Contains(item.StoreSource, "Izzy"))
	hasPrivacyEvidence := hasExodus || hasStorePrivacy || item.APKInspected || len(item.AntiFeatures) > 0
	if !hasPrivacyEvidence {
		w.priv = 0
		bd.Privacy = 0
		expl.PrivacyDropped = true
		expl.MissingData = append(expl.MissingData, "لا تتوفر بيانات خصوصية (تم إعادة توزيع الأوزان بدون افتراض 50)")
	} else {
		priv := 64
		if item.ExodusStatus == "checked_clean" {
			priv += 22
			expl.Strengths = append(expl.Strengths, "تم فحصه عبر Exodus Privacy: 0 متتبّعات")
		} else if item.ExodusStatus == "checked_trackers" {
			if item.TrackersCount >= 5 {
				priv -= 35
			} else {
				priv -= 18
			}
		}
		if item.NoInternetVerified {
			priv += 16
			expl.Strengths = append(expl.Strengths, "لا يطلب صلاحية الإنترنت (مفحوص من الـ Manifest)")
		}
		if hasStorePrivacy && len(item.AntiFeatures) == 0 {
			priv += 12
		}
		if len(item.AntiFeatures) > 0 {
			pen := 0
			for _, af := range item.AntiFeatures {
				if af == "Tracking" || af == "Ads" || af == "KnownVuln" {
					pen += 18
				} else {
					pen += 10
				}
			}
			priv -= minInt(45, pen)
			expl.Penalties = append(expl.Penalties, "تنبيهات خصوصية (Anti-Features): "+strings.Join(item.AntiFeatures, ", "))
		}
		if len(item.AddedPerms) > 0 {
			priv -= 12
		}
		bd.Privacy = clamp0to100(priv)
	}

	conf := item.SourceConfidence.Score
	if conf <= 0 {
		conf = 40
	}
	conf = clamp0to100(conf)

	totalW := w.maint + w.rel + w.inst + w.doc + w.comm + w.pop + w.priv
	if totalW <= 0 {
		totalW = 1
	}
	composite := clamp0to100(int(math.Round((float64(bd.Maintenance)*w.maint + float64(bd.ReleaseReliability)*w.rel + float64(bd.InstallReadiness)*w.inst + float64(bd.Documentation)*w.doc + float64(bd.Community)*w.comm + float64(bd.Popularity)*w.pop + float64(bd.Privacy)*w.priv) / totalW)))

	if item.Stars < 10 && conf < 80 && composite > 70 {
		composite = 70
		expl.Penalties = append(expl.Penalties, "تم تحديد سقف التقييم عند 70 لأن النجوم < 10 وثقة البيانات < 80")
	}

	scoreLabel := "ناشئ"
	switch {
	case composite >= 80:
		if bd.Maintenance >= 80 && conf >= 80 {
			scoreLabel = "ممتاز"
		} else {
			scoreLabel = "قوي"
			expl.Penalties = append(expl.Penalties, "تقييم «ممتاز» يتطلب صحة صيانة ≥ 80 وثقة بيانات ≥ 80")
		}
	case composite >= 65:
		scoreLabel = "قوي"
	case composite >= 45:
		scoreLabel = "جيد"
	}

	healthLabel := "بطيء التحديث"
	switch {
	case item.MaintenanceStatus == "archived":
		healthLabel = "مؤرشف"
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
	expl.Penalties = trimSlice(expl.Penalties, 4)
	expl.Improvements = trimSlice(expl.Improvements, 3)
	return composite, scoreLabel, bd, healthLabel, expl, conf
}

func computeRadarScoreV3(item OutputItem, closed90, opened90 int, hasIssueStats bool, now time.Time) (int, string, ScoreBreakdown, string, ScoreExplanation, int) {
	return computeRadarScoreV4(item, closed90, opened90, hasIssueStats, now)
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
	if it.TrendLabel != nil && (*it.TrendLabel == "تريند ساخن" || *it.TrendLabel == "صاعد بقوة") {
		tags = append(tags, "rising_stars")
	}
	if it.RadarScore >= 80 && it.DataConfidence >= 80 {
		tags = append(tags, "high_quality")
	}
	if it.RadarScore >= 65 && it.Stars >= 5 && it.Stars < 400 && it.ScoreBreakdown.Maintenance >= 65 {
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
