package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	shardsDir         = "data/shards"
	shardsManifestRel = "data/shards/manifest.json"
	coverageRel       = "data/shards/coverage.json"
	conflictsRel      = "data/shards/conflicts.json"
	evolutionRel      = "data/shards/evolution.json"
)

type SourceConflict struct {
	Field     string `json:"field"`
	SourceA   string `json:"source_a"`
	ValueA    string `json:"value_a"`
	SourceB   string `json:"source_b"`
	ValueB    string `json:"value_b"`
	Detected  string `json:"detected_at"`
}

type ConflictReportEntry struct {
	AppID     string           `json:"app_id"`
	Name      string           `json:"name"`
	Conflicts []SourceConflict `json:"conflicts"`
}

type ShardManifestEntry struct {
	CategoryID string `json:"category_id"`
	Label      string `json:"label"`
	LabelEN    string `json:"label_en,omitempty"`
	File       string `json:"file"`
	Count      int    `json:"count"`
	SHA256     string `json:"sha256"`
}

type ShardsManifest struct {
	SchemaVersion int                  `json:"schema_version"`
	GeneratedAt   string               `json:"generated_at"`
	Engine        string               `json:"engine"`
	TotalApps     int                  `json:"total_apps"`
	Shards        []ShardManifestEntry `json:"shards"`
}

type CategoryShardPayload struct {
	SchemaVersion int          `json:"schema_version"`
	GeneratedAt   string       `json:"generated_at"`
	CategoryID    string       `json:"category_id"`
	Count         int          `json:"count"`
	Apps          []OutputItem `json:"apps"`
}

type EvolutionSnapshot struct {
	Date         string  `json:"date"`
	Stars        int     `json:"stars,omitempty"`
	Tag          string  `json:"tag,omitempty"`
	APKSizeMB    float64 `json:"apk_size_mb,omitempty"`
	PermCount    int     `json:"perm_count,omitempty"`
	RadarScore   int     `json:"radar_score,omitempty"`
	MaintStatus  string  `json:"maintenance_status,omitempty"`
}

// genericWebsiteHosts must never be used as a deduplication signal!
var genericWebsiteHosts = map[string]bool{
	"github.com": true, "gitlab.com": true, "codeberg.org": true,
	"f-droid.org": true, "apt.izzysoft.de": true, "play.google.com": true,
	"t.me": true, "discord.gg": true, "twitter.com": true, "x.com": true,
}

func normalizeWebsiteSignal(raw string) string {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(s, "https://") {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return ""
	}
	host := strings.ToLower(strings.TrimPrefix(u.Hostname(), "www."))
	if host == "" || genericWebsiteHosts[host] || strings.HasSuffix(host, ".github.io") || strings.HasSuffix(host, ".gitlab.io") {
		return ""
	}
	path := strings.TrimRight(strings.ToLower(u.Path), "/")
	return host + path
}

func classifyMaintenanceStatus(it OutputItem, archived bool, now time.Time) string {
	if archived {
		return "archived"
	}
	dRel, stRel := safeDaysSince(it.ReleaseDate, now)
	dPush, stPush := safeDaysSince(it.PushedAt, now)
	bestDays := -1
	if stRel == "ok" {
		bestDays = dRel
	}
	if stPush == "ok" && (bestDays < 0 || dPush < bestDays) {
		bestDays = dPush
	}
	if bestDays < 0 {
		return "unknown"
	}
	if bestDays <= 180 {
		return "active"
	}
	return "low_activity"
}

func recordConflictIfDiff(conflicts *[]SourceConflict, field, srcA, valA, srcB, valB, nowISO string) {
	a := strings.TrimSpace(valA)
	b := strings.TrimSpace(valB)
	if a == "" || b == "" || strings.EqualFold(a, b) {
		return
	}
	for _, c := range *conflicts {
		if c.Field == field && c.SourceA == srcA && c.SourceB == srcB {
			return
		}
	}
	*conflicts = append(*conflicts, SourceConflict{
		Field: field, SourceA: srcA, ValueA: a, SourceB: srcB, ValueB: b, Detected: nowISO,
	})
}

// Multi-signal Deduplication & Merge Engine (NEVER merges by application name alone!)
type DedupCatalog struct {
	Items     []OutputItem
	byPkg     map[string]int
	byRepo    map[string]int
	byGHID    map[int64]int
	byWeb     map[string]int
	byCert    map[string]int
	DupCounts map[string]int
}

func newDedupCatalog() *DedupCatalog {
	return &DedupCatalog{
		byPkg:     make(map[string]int, 4096),
		byRepo:    make(map[string]int, 4096),
		byGHID:    make(map[int64]int, 2048),
		byWeb:     make(map[string]int, 2048),
		byCert:    make(map[string]int, 2048),
		DupCounts: make(map[string]int),
	}
}

func (d *DedupCatalog) findMatch(cand OutputItem) (int, bool) {
	if pkg := normalizePackageKey(cand.PackageName); pkg != "" {
		if idx, ok := d.byPkg[pkg]; ok {
			return idx, true
		}
	}
	if cand.CertSHA256 != "" && cand.PackageName != "" {
		if idx, ok := d.byCert[cand.CertSHA256+"|"+normalizePackageKey(cand.PackageName)]; ok {
			return idx, true
		}
	}
	if cand.GitHubID > 0 {
		if idx, ok := d.byGHID[cand.GitHubID]; ok {
			return idx, true
		}
	}
	for _, repoURL := range cand.SourceRepositories {
		if rk := extractStoreRepoKey(repoURL); rk != "" {
			if idx, ok := d.byRepo[rk]; ok {
				return idx, true
			}
		}
	}
	if rk := extractStoreRepoKey(cand.HTMLURL); rk != "" {
		if idx, ok := d.byRepo[rk]; ok {
			return idx, true
		}
	}
	if web := normalizeWebsiteSignal(cand.Homepage); web != "" {
		if idx, ok := d.byWeb[web]; ok {
			// Guard: only merge via website if package names do not conflict!
			exPkg := strings.ToLower(strings.TrimSpace(d.Items[idx].PackageName))
			cPkg := strings.ToLower(strings.TrimSpace(cand.PackageName))
			if exPkg == "" || cPkg == "" || exPkg == cPkg {
				return idx, true
			}
		}
	}
	return -1, false
}

func (d *DedupCatalog) indexItem(idx int) {
	it := d.Items[idx]
	if pkg := normalizePackageKey(it.PackageName); pkg != "" {
		d.byPkg[pkg] = idx
	}
	if it.CertSHA256 != "" && it.PackageName != "" {
		d.byCert[it.CertSHA256+"|"+normalizePackageKey(it.PackageName)] = idx
	}
	if it.GitHubID > 0 {
		d.byGHID[it.GitHubID] = idx
	}
	if rk := extractStoreRepoKey(it.HTMLURL); rk != "" {
		d.byRepo[rk] = idx
	}
	for _, r := range it.SourceRepositories {
		if rk := extractStoreRepoKey(r); rk != "" {
			d.byRepo[rk] = idx
		}
	}
	if web := normalizeWebsiteSignal(it.Homepage); web != "" {
		d.byWeb[web] = idx
	}
}

func (d *DedupCatalog) AddOrMerge(cand OutputItem, candSource string, nowISO string) bool {
	if idx, found := d.findMatch(cand); found {
		cur := &d.Items[idx]
		for _, cid := range cand.Categories {
			d.DupCounts[cid]++
		}
		curSource := cur.StoreSource
		if curSource == "" {
			curSource = staticForgeLabel(cur.SourceForge)
		}

		sameStore := strings.EqualFold(curSource, candSource) || (strings.Contains(curSource, candSource) && candSource != "")
		isArchiveCand := strings.EqualFold(candSource, "F-Droid Archive")
		if !sameStore && !isArchiveCand {
			licA, licB := normalizeSPDX(cur.License), normalizeSPDX(cand.License)
			if licA != "" && licB != "" && !strings.EqualFold(licA, licB) {
				recordConflictIfDiff(&cur.SourceConflicts, "license", curSource, licA, candSource, licB, nowISO)
			}
			if cur.MinSDK > 0 && cand.MinSDK > 0 && (cur.MinSDK-cand.MinSDK >= 2 || cand.MinSDK-cur.MinSDK >= 2) {
				recordConflictIfDiff(&cur.SourceConflicts, "min_sdk", curSource, fmt.Sprintf("API %d", cur.MinSDK), candSource, fmt.Sprintf("API %d", cand.MinSDK), nowISO)
			}
			pA, pB := normalizePackageKey(cur.PackageName), normalizePackageKey(cand.PackageName)
			if pA != "" && pB != "" && pA != pB {
				recordConflictIfDiff(&cur.SourceConflicts, "package_name", curSource, cur.PackageName, candSource, cand.PackageName, nowISO)
			}
		}
		if sourcePriority(candSource) > sourcePriority(curSource) {
			if cand.License != "" {
				cur.License = normalizeSPDX(cand.License)
				setProvenance(cur, "license", candSource, nowISO)
			}
			if cand.MinSDK > 0 {
				cur.MinSDK = cand.MinSDK
				setProvenance(cur, "min_sdk", candSource, nowISO)
			}
		}
		if cur.StoreTitle == "" && cand.StoreTitle != "" {
			cur.StoreTitle = cand.StoreTitle
		}

		// Merge complementary fields without losing source attribution
		cur.DistributionSources = uniqueSortedStrings(append(cur.DistributionSources, cand.DistributionSources...))
		cur.SourceRepositories = uniqueSortedStrings(append(cur.SourceRepositories, cand.SourceRepositories...))
		cur.Categories = uniqueSortedStrings(append(cur.Categories, cand.Categories...))
		cur.Subcategories = uniqueSortedStrings(append(cur.Subcategories, cand.Subcategories...))
		cur.AntiFeatures = uniqueSortedStrings(append(cur.AntiFeatures, cand.AntiFeatures...))
		cur.APKABIs = uniqueSortedStrings(append(cur.APKABIs, cand.APKABIs...))
		cur.APKVariants = uniqueSortedStrings(append(cur.APKVariants, cand.APKVariants...))

		if cur.PackageName == "" && cand.PackageName != "" {
			cur.PackageName = cand.PackageName
		}
		if cur.IconURL == "" && cand.IconURL != "" {
			cur.IconURL = cand.IconURL
		}
		if len(cur.Screenshots) == 0 && len(cand.Screenshots) > 0 {
			cur.Screenshots = cand.Screenshots
		}
		if cur.Homepage == "" && cand.Homepage != "" {
			cur.Homepage = cand.Homepage
		}
		if cur.License == "" && cand.License != "" {
			cur.License = cand.License
		}
		if cur.MinSDK == 0 && cand.MinSDK > 0 {
			cur.MinSDK = cand.MinSDK
		}
		if cur.TargetSDK == 0 && cand.TargetSDK > 0 {
			cur.TargetSDK = cand.TargetSDK
		}
		if !cur.HasAPK && cand.HasAPK {
			cur.HasAPK = true
			cur.PrimaryURL = cand.PrimaryURL
			cur.APKSizeMB = cand.APKSizeMB
			cur.Assets = cand.Assets
			if cur.Tag == "" {
				cur.Tag = cand.Tag
			}
			if cur.ReleaseDate == "" {
				cur.ReleaseDate = cand.ReleaseDate
			}
		}
		if cur.StoreSource == "" && cand.StoreSource != "" {
			cur.StoreSource = cand.StoreSource
			cur.StoreURL = cand.StoreURL
		} else if cur.StoreSource != "" && cand.StoreSource != "" && !strings.Contains(cur.StoreSource, cand.StoreSource) {
			if cand.StoreSource != "F-Droid Archive" {
				cur.StoreSource = cur.StoreSource + " + " + cand.StoreSource
			}
		}
		if len(cur.Permissions) == 0 && len(cand.Permissions) > 0 {
			cur.Permissions = cand.Permissions
			cur.PermissionDetails = buildPermissionDetails(cand.Permissions)
			shortAll, sens, hasNet := classifyPermissions(cand.Permissions)
			cur.Permissions = shortAll
			cur.SensitivePerms = sens
			cur.NoInternetVerified = !hasNet
		}
		// Never downgrade an active app to archived just because an older version lives in F-Droid Archive!
		if cur.MaintenanceStatus == "unknown" && cand.MaintenanceStatus != "unknown" {
			cur.MaintenanceStatus = cand.MaintenanceStatus
		}
		d.indexItem(idx)
		return false
	}

	idx := len(d.Items)
	d.Items = append(d.Items, cand)
	d.indexItem(idx)
	return true
}

func storeRecordToOutputItem(rec StoreCatalogRecord, cats []CategoryConfig, catByID map[string]CategoryConfig, now time.Time) (OutputItem, bool, string) {
	nowISO := now.UTC().Format(time.RFC3339)
	htmlURL := rec.SourceCodeURL
	if htmlURL == "" {
		htmlURL = rec.StoreURL
	}
	if !strings.HasPrefix(htmlURL, "https://") {
		return OutputItem{}, false, "invalid_url"
	}

	primaryURL := rec.APKURL
	hasAPK := strings.HasPrefix(primaryURL, "https://")
	if !hasAPK {
		primaryURL = rec.StoreURL
	}

	id := strings.ToLower(rec.PackageName)
	if rec.RepoKey != "" {
		id = rec.RepoKey
	}
	fullName := rec.RepoFullName
	if fullName == "" {
		fullName = rec.PackageName
	}
	owner := rec.Author
	if owner == "" && strings.Contains(fullName, "/") {
		owner = strings.Split(fullName, "/")[0]
	}
	if owner == "" {
		owner = rec.StoreSource
	}

	var assets []OutputAsset
	if hasAPK {
		abi, variant := detectAPKMeta(rec.APKName)
		if abi == "" && len(rec.ABIs) == 1 {
			abi = rec.ABIs[0]
		}
		if variant == "" {
			if strings.Contains(rec.StoreSource, "F-Droid") {
				variant = "F-Droid"
			} else if strings.Contains(rec.StoreSource, "Izzy") {
				variant = "Izzy"
			}
		}
		assets = []OutputAsset{{
			Name:    rec.APKName,
			URL:     rec.APKURL,
			SizeMB:  rec.APKSizeMB,
			ABI:     abi,
			Variant: variant,
			SHA256:  rec.APKSHA256,
		}}
	} else {
		assets = []OutputAsset{}
	}

	var shortPerms, sensPerms []string
	noNet := false
	if len(rec.Permissions) > 0 {
		var hasNet bool
		shortPerms, sensPerms, hasNet = classifyPermissions(rec.Permissions)
		noNet = !hasNet
	}

	distSrc := []string{rec.StoreSource}
	var srcRepos []string
	if rec.SourceCodeURL != "" {
		srcRepos = []string{rec.SourceCodeURL}
	}

	it := OutputItem{
		ID:                  id,
		Name:                rec.Name,
		FullName:            fullName,
		Owner:               owner,
		Description:         rec.Summary,
		HTMLURL:             htmlURL,
		Homepage:            rec.Website,
		PrimaryURL:          primaryURL,
		Type:                "app",
		HasRelease:          rec.VersionName != "" || hasAPK,
		HasAPK:              hasAPK,
		License:             normalizeSPDX(rec.License),
		StoreTitle:          rec.Name,
		VersionReliable:     true,
		Topics:              rec.StoreCategories,
		Tag:                 rec.VersionName,
		VersionName:         rec.VersionName,
		VersionCode:         rec.VersionCode,
		ReleaseChannel:      "stable",
		ReleaseDate:         rec.LastUpdatedAt,
		PushedAt:            rec.LastUpdatedAt,
		CreatedAt:           rec.AddedAt,
		LastCheckedAt:       nowISO,
		LastSuccessfulCheck: nowISO,
		CheckStatus:         "ok",
		DataFreshness:       "fresh",
		APKSizeMB:           rec.APKSizeMB,
		APKSource:           strings.ToLower(strings.ReplaceAll(rec.StoreSource, " ", "_")),
		APKABIs:             rec.ABIs,
		PrimarySHA256:       rec.APKSHA256,
		SignatureStatus:     "store_indexed",
		IntegrityStatus:     "published_hash",
		SourceForge:         rec.Forge,
		PackageName:         rec.PackageName,
		IconURL:             rec.IconURL,
		Screenshots:         rec.Screenshots,
		VisualSource:        strings.ToLower(rec.StoreSource),
		StoreSource:         rec.StoreSource,
		StoreURL:            rec.StoreURL,
		AntiFeatures:        rec.AntiFeatures,
		MinSDK:              rec.MinSDK,
		TargetSDK:           rec.TargetSDK,
		Permissions:         shortPerms,
		SensitivePerms:      sensPerms,
		PermissionDetails:   buildPermissionDetails(shortPerms),
		NoInternetVerified:  noNet && len(shortPerms) > 0,
		APKInspected:        len(shortPerms) > 0,
		TrackersCount:       -1,
		ExodusStatus:        "unchecked",
		DistributionSources: distSrc,
		SourceRepositories:  srcRepos,
		Assets:              assets,
	}
	if it.PrimarySHA256 == "" {
		it.IntegrityStatus = "unknown"
	}

	it.MaintenanceStatus = classifyMaintenanceStatus(it, rec.Archived, now)
	switch it.MaintenanceStatus {
	case "active":
		it.ActivityStatus = "active"
		if d, st := safeDaysSince(it.ReleaseDate, now); st == "ok" && d <= 30 {
			it.ActivityStatus = "hot"
		}
	case "archived":
		it.ActivityStatus = "archived"
	default:
		it.ActivityStatus = "steady"
	}

	// Automatic multi-signal category classification
	cl := classifyItemCategories(it, rec.StoreCategories, cats, nil)
	if cl.LowConfidence || len(cl.AllCategories) == 0 {
		return it, false, "low_confidence_classification"
	}
	it.PrimaryCategory = cl.PrimaryCategory
	it.SecondaryCategories = cl.SecondaryCategories
	it.Categories = cl.AllCategories
	it.ClassificationConfidence = cl.Confidence
	it.Subcategories = assignSubcategories(&ghRepo{Name: it.Name, Description: it.Description, Topics: it.Topics}, it.Categories, catByID)
	setProvenance(&it, "version", rec.StoreSource, nowISO)
	if it.License != "" {
		setProvenance(&it, "license", rec.StoreSource, nowISO)
	}
	if it.MinSDK > 0 {
		setProvenance(&it, "min_sdk", rec.StoreSource, nowISO)
	}
	if len(it.APKABIs) > 0 {
		setProvenance(&it, "abis", rec.StoreSource, nowISO)
	}
	if it.PrimarySHA256 != "" {
		it.HashSource = "store_index"
		setProvenance(&it, "hash", rec.StoreSource, nowISO)
	}
	return it, true, ""
}

// Quality Control Gate: rejects/quarantines malformed or invalid records
func validateQualityGate(it OutputItem, validCats map[string]bool) (bool, string) {
	if strings.TrimSpace(it.ID) == "" || strings.TrimSpace(it.Name) == "" {
		return false, "missing_identity"
	}
	if !strings.HasPrefix(it.HTMLURL, "https://") {
		return false, "invalid_html_url"
	}
	if it.PrimaryURL != "" && !strings.HasPrefix(it.PrimaryURL, "https://") {
		return false, "invalid_primary_url"
	}
	if len(it.Categories) == 0 {
		return false, "missing_category"
	}
	for _, c := range it.Categories {
		if !validCats[c] {
			return false, "unsupported_category:" + c
		}
	}
	if it.PackageName != "" && (strings.ContainsAny(it.PackageName, " /\\") || !strings.Contains(it.PackageName, ".")) {
		return false, "malformed_package_name"
	}
	if it.ReleaseDate != "" {
		if _, ok := parseISO(it.ReleaseDate); !ok {
			return false, "invalid_release_timestamp"
		}
	}
	return true, ""
}

// Write Static Category Shards + Coverage + Conflicts + Evolution Reports
func writeShardsAndAnalytics(items []OutputItem, cats []CategoryConfig, coverage []CategoryCoverage, now time.Time) (ShardsManifest, error) {
	nowISO := now.UTC().Format(time.RFC3339)
	_ = os.RemoveAll(shardsDir)
	if err := os.MkdirAll(shardsDir, 0755); err != nil {
		return ShardsManifest{}, err
	}

	manifest := ShardsManifest{
		SchemaVersion: schemaVersion,
		GeneratedAt:   nowISO,
		Engine:        engineVersion,
		TotalApps:     len(items),
		Shards:        make([]ShardManifestEntry, 0, len(cats)),
	}

	for _, c := range cats {
		var bucket []OutputItem
		for _, it := range items {
			for _, cid := range it.Categories {
				if cid == c.ID {
					bucket = append(bucket, it)
					break
				}
			}
		}
		if len(bucket) == 0 {
			continue
		}
		payload := CategoryShardPayload{
			SchemaVersion: schemaVersion,
			GeneratedAt:   nowISO,
			CategoryID:    c.ID,
			Count:         len(bucket),
			Apps:          bucket,
		}
		b, err := json.Marshal(payload)
		if err != nil {
			continue
		}
		relFile := filepath.Join(shardsDir, "cat-"+c.ID+".json")
		if err := writeFileAtomic(relFile, b); err != nil {
			continue
		}
		sum := sha256.Sum256(b)
		manifest.Shards = append(manifest.Shards, ShardManifestEntry{
			CategoryID: c.ID,
			Label:      c.Label,
			LabelEN:    c.LabelEN,
			File:       "data/shards/cat-" + c.ID + ".json",
			Count:      len(bucket),
			SHA256:     hex.EncodeToString(sum[:8]),
		})
	}

	if mb, err := json.MarshalIndent(manifest, "", "  "); err == nil {
		_ = writeFileAtomic(shardsManifestRel, mb)
	}
	if cb, err := json.MarshalIndent(map[string]interface{}{
		"generated_at": nowISO,
		"engine":       engineVersion,
		"total_apps":   len(items),
		"categories":   coverage,
	}, "", "  "); err == nil {
		_ = writeFileAtomic(coverageRel, cb)
	}

	var conflicts []ConflictReportEntry
	for _, it := range items {
		if len(it.SourceConflicts) > 0 {
			conflicts = append(conflicts, ConflictReportEntry{AppID: it.ID, Name: it.Name, Conflicts: it.SourceConflicts})
		}
	}
	if confB, err := json.MarshalIndent(map[string]interface{}{
		"generated_at": nowISO,
		"count":        len(conflicts),
		"items":        conflicts,
	}, "", "  "); err == nil {
		_ = writeFileAtomic(conflictsRel, confB)
	}

	return manifest, nil
}
