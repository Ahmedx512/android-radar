package main

import (
	"math"
	"sort"
	"strings"
)

const classificationMinConfidence = 0.45

type ClassificationResult struct {
	PrimaryCategory     string
	SecondaryCategories []string
	AllCategories       []string
	Confidence          float64
	LowConfidence       bool
}

type CategoryCoverage struct {
	ID                     string  `json:"id"`
	Label                  string  `json:"label"`
	LabelEN                string  `json:"label_en,omitempty"`
	GroupID                string  `json:"group_id,omitempty"`
	TotalDiscovered        int     `json:"total_discovered"`
	VerifiedApps           int     `json:"verified_apps"`
	WithAPK                int     `json:"with_apk"`
	WithoutAPK             int     `json:"without_apk"`
	ActiveProjects         int     `json:"active_projects"`
	LowActivityProjects    int     `json:"low_activity_projects"`
	ArchivedProjects       int     `json:"archived_projects"`
	UnknownStatusProjects  int     `json:"unknown_status_projects"`
	NewDiscoveries         int     `json:"new_discoveries"`
	DuplicateCandidates    int     `json:"duplicate_candidates"`
	PendingReview          int     `json:"pending_review"`
	DataCompleteness       float64 `json:"data_completeness"`
	UnderrepresentedScore  int     `json:"underrepresented_priority"`
}

// Mapping from F-Droid native categories to candidate Radar category IDs (baseline hint only; keywords refine!)
var fdroidCategoryHints = map[string][]string{
	"Connectivity":        {"networking-tools", "selfhosted-clients", "storage-backup"},
	"Development":         {"dev-android-tools", "re-tools", "reverse-engineering"},
	"Games":               {"emulation-gaming", "puzzles-board"},
	"Graphics":            {"graphics-design", "photography-camera"},
	"Internet":            {"browsers-networking", "social-networking", "news-rss", "communication-messaging"},
	"Money":               {"finance-money", "shopping-utilities", "business-work"},
	"Multimedia":          {"media-players", "audio-music", "video-streaming", "photography-camera"},
	"Navigation":          {"maps-navigation", "travel-transit", "weather-climate"},
	"Phone & SMS":         {"communication-messaging"},
	"Reading":             {"ebooks-rss-podcasts", "news-rss", "manga-novels", "quran-apps"},
	"Science & Education": {"education", "science", "mathematics", "medical-healthcare", "local-ai"},
	"Security":            {"security-tools", "privacy-security"},
	"Sports & Health":     {"health-fitness", "medical-healthcare", "lifestyle-daily"},
	"System":              {"system-utilities", "file-managers", "launchers-customization", "storage-backup"},
	"Theming":             {"launchers-customization"},
	"Time":                {"productivity", "islamic-apps", "lifestyle-daily"},
	"Writing":             {"productivity", "lifestyle-daily"},
	"Office":              {"business-work", "productivity"},
}

func classifyItemCategories(it OutputItem, storeCats []string, cats []CategoryConfig, existingMatched []string) ClassificationResult {
	blob := strings.ToLower(strings.Join([]string{
		it.Name,
		it.PackageName,
		it.Description,
		strings.Join(it.Topics, " "),
		strings.Join(it.RuntimeBadges, " "),
	}, " "))
	pkgLow := strings.ToLower(it.PackageName)

	scores := make(map[string]float64, len(cats))

	// 1. Existing explicit category matches (e.g., pinned or targeted query match) carry strong weight
	for _, cid := range existingMatched {
		scores[cid] += 0.65
	}

	// 2. Keyword & subcategory signals across the full 43-category taxonomy
	for _, cat := range cats {
		kwHits := 0.0
		for _, kw := range cat.Keywords {
			kl := strings.ToLower(strings.TrimSpace(kw))
			if len(kl) < 3 {
				continue
			}
			if strings.Contains(blob, kl) {
				// Longer specific keywords carry higher precision
				if len(kl) >= 6 {
					kwHits += 0.34
				} else {
					kwHits += 0.22
				}
				if pkgLow != "" && strings.Contains(pkgLow, kl) {
					kwHits += 0.18
				}
			}
		}
		for _, sub := range cat.Subcategories {
			for _, kw := range sub.Keywords {
				kl := strings.ToLower(strings.TrimSpace(kw))
				if len(kl) >= 4 && strings.Contains(blob, kl) {
					kwHits += 0.18
					break
				}
			}
		}
		if kwHits > 0.95 {
			kwHits = 0.95
		}
		if kwHits > 0 {
			scores[cat.ID] += kwHits
		}
	}

	// 3. F-Droid native category hints (soft prior so we never blindly misclassify, but breaks ties cleanly!)
	for _, fc := range storeCats {
		if hints, ok := fdroidCategoryHints[fc]; ok {
			for idx, cid := range hints {
				// Primary hint gets 0.46, secondary hints get 0.24
				w := 0.24
				if idx == 0 {
					w = 0.46
				}
				scores[cid] += w
			}
		}
	}

	// Filter to valid categories from cfg
	validIDs := make(map[string]bool, len(cats))
	for _, c := range cats {
		validIDs[c.ID] = true
	}

	type pair struct {
		id    string
		score float64
	}
	var ranked []pair
	for cid, sc := range scores {
		if !validIDs[cid] || sc <= 0 {
			continue
		}
		if sc > 1.0 {
			sc = 1.0
		}
		ranked = append(ranked, pair{id: cid, score: sc})
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].score != ranked[j].score {
			return ranked[i].score > ranked[j].score
		}
		return ranked[i].id < ranked[j].id
	})

	if len(ranked) == 0 {
		return ClassificationResult{LowConfidence: true, Confidence: 0}
	}

	top := ranked[0]
	res := ClassificationResult{
		PrimaryCategory: top.id,
		Confidence:      math.Round(top.score*100) / 100,
		LowConfidence:   top.score < classificationMinConfidence,
	}
	if res.LowConfidence {
		// Do not silently force unrelated category when confidence is too low
		return res
	}

	all := []string{top.id}
	var secondary []string
	for _, p := range ranked[1:] {
		if len(all) >= 3 {
			break
		}
		if p.score >= 0.55 && p.score >= top.score*0.62 {
			all = append(all, p.id)
			secondary = append(secondary, p.id)
		}
	}
	res.SecondaryCategories = secondary
	res.AllCategories = all
	return res
}

func computeItemCompleteness(it OutputItem) float64 {
	pts := 0.0
	const total = 10.0
	if it.Name != "" {
		pts++
	}
	if it.PackageName != "" {
		pts++
	}
	if strings.HasPrefix(it.HTMLURL, "https://") {
		pts++
	}
	if it.License != "" {
		pts++
	}
	if len(strings.TrimSpace(it.Description)) >= 15 {
		pts++
	}
	if it.IconURL != "" {
		pts++
	}
	if it.Tag != "" || it.VersionName != "" {
		pts++
	}
	if it.MinSDK > 0 {
		pts++
	}
	if len(it.APKABIs) > 0 || !it.HasAPK {
		pts++
	}
	if len(it.DistributionSources) > 0 {
		pts++
	}
	return pts / total
}

func computeCategoryCoverage(cats []CategoryConfig, items []OutputItem, pending []DiscoveryCandidate, prevIDs map[string]bool, dupCounts map[string]int) []CategoryCoverage {
	byID := make(map[string]*CategoryCoverage, len(cats))
	compSum := make(map[string]float64, len(cats))
	order := make([]string, 0, len(cats))

	for _, c := range cats {
		byID[c.ID] = &CategoryCoverage{
			ID:                  c.ID,
			Label:               c.Label,
			LabelEN:             c.LabelEN,
			GroupID:             c.GroupID,
			DuplicateCandidates: dupCounts[c.ID],
		}
		order = append(order, c.ID)
	}

	for _, it := range items {
		comp := computeItemCompleteness(it)
		isNew := len(prevIDs) > 0 && !prevIDs[it.ID]
		for _, cid := range it.Categories {
			cc, ok := byID[cid]
			if !ok {
				continue
			}
			cc.TotalDiscovered++
			compSum[cid] += comp
			if it.DataConfidence >= 60 {
				cc.VerifiedApps++
			}
			if it.HasAPK {
				cc.WithAPK++
			} else {
				cc.WithoutAPK++
			}
			switch it.MaintenanceStatus {
			case "active":
				cc.ActiveProjects++
			case "low_activity":
				cc.LowActivityProjects++
			case "archived":
				cc.ArchivedProjects++
			default:
				cc.UnknownStatusProjects++
			}
			if isNew {
				cc.NewDiscoveries++
			}
		}
	}

	for _, pc := range pending {
		for _, cid := range pc.Categories {
			if cc, ok := byID[cid]; ok {
				cc.PendingReview++
			}
		}
	}

	out := make([]CategoryCoverage, 0, len(order))
	for _, cid := range order {
		cc := byID[cid]
		if cc.TotalDiscovered > 0 {
			cc.DataCompleteness = math.Round((compSum[cid]/float64(cc.TotalDiscovered))*1000) / 10
		}
		// Compute Underrepresented Priority (0-100): higher score = needs more discovery attention!
		prio := 0
		switch {
		case cc.TotalDiscovered < 10:
			prio += 60
		case cc.TotalDiscovered < 25:
			prio += 40
		case cc.TotalDiscovered < 50:
			prio += 20
		}
		if cc.ActiveProjects < 10 {
			prio += 20
		}
		if cc.DataCompleteness < 70 {
			prio += 15
		}
		if prio > 100 {
			prio = 100
		}
		cc.UnderrepresentedScore = prio
		out = append(out, *cc)
	}
	return out
}

func prioritizeUnderrepresentedCategories(cats []CategoryConfig, prevCounts map[string]int) []CategoryConfig {
	ordered := append([]CategoryConfig(nil), cats...)
	if len(prevCounts) == 0 {
		return ordered
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		ci, cj := prevCounts[ordered[i].ID], prevCounts[ordered[j].ID]
		if ci != cj {
			return ci < cj // fewest items first!
		}
		return ordered[i].ID < ordered[j].ID
	})
	return ordered
}
