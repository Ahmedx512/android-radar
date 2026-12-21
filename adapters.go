package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

const (
	fdroidArchiveIndexURL = "https://f-droid.org/archive/index-v2.json"
	fdroidArchiveRepoBase = "https://f-droid.org/archive"
	fdroidArchivePageBase = "https://f-droid.org/packages/"
	communityCatalogFile  = "data/community_catalog.json"
	maxArchiveBytes       = 192 << 20
	maxArchiveRecords     = 1200
)

type AdapterRunReport struct {
	Name       string `json:"name"`
	SourceType string `json:"source_type"`
	Status     string `json:"status"` // ok | cached_304 | partial | error
	Discovered int    `json:"discovered"`
	DurationMs int64  `json:"duration_ms"`
	Error      string `json:"error,omitempty"`
}

// Rich F-Droid Index v2 structs (extends basic metadata to full catalog ingestion)
type fdroidLocalizedText map[string]string

type fdroidFullMetadata struct {
	Name         fdroidLocalizedText   `json:"name"`
	Summary      fdroidLocalizedText   `json:"summary"`
	Description  fdroidLocalizedText   `json:"description"`
	Categories   []string              `json:"categories"`
	License      string                `json:"license"`
	AuthorName   string                `json:"authorName"`
	SourceCode   string                `json:"sourceCode"`
	IssueTracker string                `json:"issueTracker"`
	WebSite      string                `json:"webSite"`
	Added        int64                 `json:"added"`
	LastUpdated  int64                 `json:"lastUpdated"`
	Icon         map[string]fdroidFile `json:"icon"`
	Screenshots  *fdroidScreenshots    `json:"screenshots"`
}

type fdroidVersionFile struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type fdroidPermEntry struct {
	Name string `json:"name"`
}

type fdroidFullManifest struct {
	VersionName    string            `json:"versionName"`
	VersionCode    int64             `json:"versionCode"`
	UsesSDK        *fdroidUsesSDK    `json:"usesSdk"`
	NativeCode     []string          `json:"nativecode"`
	UsesPermission []fdroidPermEntry `json:"usesPermission"`
}

type fdroidFullVersion struct {
	Added        int64                      `json:"added"`
	File         fdroidVersionFile          `json:"file"`
	AntiFeatures map[string]json.RawMessage `json:"antiFeatures"`
	Manifest     fdroidFullManifest         `json:"manifest"`
}

type fdroidFullPackage struct {
	Metadata fdroidFullMetadata           `json:"metadata"`
	Versions map[string]fdroidFullVersion `json:"versions"`
}

type fdroidFullIndexV2 struct {
	Packages map[string]fdroidFullPackage `json:"packages"`
}

// Unified Store Discovery Record (produced by F-Droid, F-Droid Archive, IzzyOnDroid)
type StoreCatalogRecord struct {
	PackageName      string   `json:"package_name"`
	Name             string   `json:"name"`
	Author           string   `json:"author,omitempty"`
	Summary          string   `json:"summary,omitempty"`
	License          string   `json:"license,omitempty"`
	SourceCodeURL    string   `json:"source_code_url,omitempty"`
	RepoKey          string   `json:"repo_key,omitempty"`
	Forge            string   `json:"forge,omitempty"`
	RepoFullName     string   `json:"repo_full_name,omitempty"`
	Website          string   `json:"website,omitempty"`
	StoreSource      string   `json:"store_source"`
	StoreURL         string   `json:"store_url"`
	Archived         bool     `json:"archived,omitempty"`
	IconURL          string   `json:"icon_url,omitempty"`
	Screenshots      []string `json:"screenshots,omitempty"`
	StoreCategories  []string `json:"store_categories,omitempty"`
	AntiFeatures     []string `json:"anti_features,omitempty"`
	VersionName      string   `json:"version_name,omitempty"`
	VersionCode      int64    `json:"version_code,omitempty"`
	APKURL           string   `json:"apk_url,omitempty"`
	APKName          string   `json:"apk_name,omitempty"`
	APKSizeMB        float64  `json:"apk_size_mb,omitempty"`
	APKSHA256        string   `json:"apk_sha256,omitempty"`
	ABIs             []string `json:"abis,omitempty"`
	MinSDK           int      `json:"min_sdk,omitempty"`
	TargetSDK        int      `json:"target_sdk,omitempty"`
	Permissions      []string `json:"permissions,omitempty"`
	AddedAt          string   `json:"added_at,omitempty"`
	LastUpdatedAt    string   `json:"last_updated_at,omitempty"`
}

type FullStoreCache struct {
	ETag    string               `json:"etag,omitempty"`
	Updated string               `json:"updated,omitempty"`
	Records []StoreCatalogRecord `json:"records,omitempty"`
}

type CommunityEntry struct {
	Repo        string `json:"repo"`
	Category    string `json:"category"`
	PackageName string `json:"package_name,omitempty"`
}

type CommunityCatalogFile struct {
	Version string           `json:"version"`
	Source  string           `json:"source"`
	Entries []CommunityEntry `json:"entries"`
}

func pickLocalizedStr(m fdroidLocalizedText) string {
	if len(m) == 0 {
		return ""
	}
	for _, loc := range []string{"en-US", "en", "en-GB", "ar"} {
		if v := strings.TrimSpace(m[loc]); v != "" {
			return v
		}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if v := strings.TrimSpace(m[k]); v != "" {
			return v
		}
	}
	return ""
}

func pickLocalizedArabic(m fdroidLocalizedText) string {
	if len(m) == 0 {
		return ""
	}
	for _, loc := range []string{"ar", "ar-EG", "ar-SA"} {
		if v := strings.TrimSpace(m[loc]); v != "" {
			return v
		}
	}
	return ""
}

func msToRFC3339(ms int64) string {
	if ms <= 0 {
		return ""
	}
	// Guard against seconds vs milliseconds
	if ms < 1_000_000_000_000 {
		return time.Unix(ms, 0).UTC().Format(time.RFC3339)
	}
	return time.UnixMilli(ms).UTC().Format(time.RFC3339)
}

func parseFDroidIndexV2Full(body io.Reader, storeName, repoBase, pageBase string, isArchive bool, maxLimit int) ([]StoreCatalogRecord, error) {
	var idx fdroidFullIndexV2
	dec := json.NewDecoder(body)
	if err := dec.Decode(&idx); err != nil {
		return nil, err
	}
	records := make([]StoreCatalogRecord, 0, len(idx.Packages))
	for pkgName, pkg := range idx.Packages {
		if strings.TrimSpace(pkgName) == "" || isDebugPackage(pkgName) {
			continue
		}
		meta := pkg.Metadata
		appName := pickLocalizedStr(meta.Name)
		if appName == "" {
			parts := strings.Split(pkgName, ".")
			appName = parts[len(parts)-1]
		}
		summary := pickLocalizedStr(meta.Summary)
		if summary == "" {
			rawDesc := pickLocalizedStr(meta.Description)
			summary = staticTruncateRunes(cleanReleaseNotes(rawDesc), 220)
		}

		// Pick best latest version
		var best *fdroidFullVersion
		for _, v := range pkg.Versions {
			vc := v
			if best == nil || vc.Added > best.Added || (vc.Added == best.Added && vc.Manifest.VersionCode > best.Manifest.VersionCode) {
				best = &vc
			}
		}

		rec := StoreCatalogRecord{
			PackageName:     pkgName,
			Name:            appName,
			Author:          strings.TrimSpace(meta.AuthorName),
			Summary:         summary,
			License:         strings.TrimSpace(meta.License),
			SourceCodeURL:   sanitizeHTTPS(meta.SourceCode),
			Website:         sanitizeHTTPS(meta.WebSite),
			StoreSource:     storeName,
			StoreURL:        pageBase + url.PathEscape(pkgName),
			Archived:        isArchive,
			IconURL:         pickLocalizedIcon(meta.Icon, repoBase),
			Screenshots:     pickScreenshots(meta.Screenshots, repoBase),
			StoreCategories: uniqueSortedStrings(meta.Categories),
			AddedAt:         msToRFC3339(meta.Added),
			LastUpdatedAt:   msToRFC3339(meta.LastUpdated),
		}

		// Extract canonical forge key when linked to GitHub / GitLab / Codeberg
		if rk := extractStoreRepoKey(meta.SourceCode, meta.IssueTracker, meta.WebSite); rk != "" {
			rec.RepoKey = rk
			if strings.HasPrefix(rk, "codeberg:") {
				rec.Forge = "codeberg"
				rec.RepoFullName = strings.TrimPrefix(rk, "codeberg:")
			} else if strings.HasPrefix(rk, "gitlab:") {
				rec.Forge = "gitlab"
				rec.RepoFullName = strings.TrimPrefix(rk, "gitlab:")
			} else {
				rec.Forge = "github"
				rec.RepoFullName = rk
			}
		}

		if best != nil {
			rec.VersionName = strings.TrimSpace(best.Manifest.VersionName)
			rec.VersionCode = best.Manifest.VersionCode
			if best.Added > 0 {
				rec.LastUpdatedAt = msToRFC3339(best.Added)
			}
			if best.File.Name != "" {
				apkURL := buildRepoAssetURL(repoBase, best.File.Name)
				if strings.HasPrefix(apkURL, "https://") {
					rec.APKURL = apkURL
					parts := strings.Split(best.File.Name, "/")
					rec.APKName = parts[len(parts)-1]
				}
			}
			if best.File.Size > 0 {
				rec.APKSizeMB = math.Round((float64(best.File.Size)/1048576.0)*10) / 10
			}
			if len(best.File.SHA256) == 64 {
				rec.APKSHA256 = strings.ToLower(best.File.SHA256)
			}
			if best.Manifest.UsesSDK != nil {
				rec.MinSDK = best.Manifest.UsesSDK.MinSDKVersion
				rec.TargetSDK = best.Manifest.UsesSDK.TargetSDKVersion
			}
			if len(best.Manifest.NativeCode) > 0 {
				var abis []string
				for _, ab := range best.Manifest.NativeCode {
					low := strings.ToLower(strings.TrimSpace(ab))
					if low == "arm64-v8a" || low == "armeabi-v7a" || low == "x86_64" || low == "x86" {
						abis = append(abis, low)
					}
				}
				rec.ABIs = uniqueSortedStrings(abis)
			}
			if len(best.AntiFeatures) > 0 {
				var af []string
				for k := range best.AntiFeatures {
					if strings.TrimSpace(k) != "" {
						af = append(af, k)
					}
				}
				rec.AntiFeatures = uniqueSortedStrings(af)
			}
			if len(best.Manifest.UsesPermission) > 0 {
				var rawP []string
				for _, pe := range best.Manifest.UsesPermission {
					if pe.Name != "" {
						rawP = append(rawP, pe.Name)
					}
				}
				shortP, _, _ := classifyPermissions(rawP)
				rec.Permissions = shortP
			}
		}

		records = append(records, rec)
	}

	// Deterministic sort by LastUpdatedAt desc so Archive cap keeps most relevant archived apps
	sort.Slice(records, func(i, j int) bool {
		if records[i].LastUpdatedAt != records[j].LastUpdatedAt {
			return records[i].LastUpdatedAt > records[j].LastUpdatedAt
		}
		return records[i].PackageName < records[j].PackageName
	})
	if maxLimit > 0 && len(records) > maxLimit {
		records = records[:maxLimit]
	}
	return records, nil
}

func (c *radarClient) fetchFullStoreAdapter(name, indexURL, repoBase, pageBase string, isArchive bool, maxLimit int, maxBytes int64, prev FullStoreCache, now time.Time) (FullStoreCache, AdapterRunReport) {
	t0 := time.Now()
	rep := AdapterRunReport{Name: name, SourceType: "fdroid_index_v2", Status: "ok"}

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), storeTimeout+25*time.Second)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, indexURL, nil)
		if err != nil {
			cancel()
			rep.Status = "error"
			rep.Error = err.Error()
			rep.DurationMs = time.Since(t0).Milliseconds()
			return prev, rep
		}
		req.Header.Set("User-Agent", "open-android-radar/"+engineVersion)
		req.Header.Set("Accept", "application/json")
		if prev.ETag != "" && len(prev.Records) > 0 {
			req.Header.Set("If-None-Match", prev.ETag)
		}

		resp, err := c.storeHTTP.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			if attempt == 0 {
				time.Sleep(1500 * time.Millisecond)
				continue
			}
			rep.Status = "error"
			rep.Error = err.Error()
			rep.Discovered = len(prev.Records)
			rep.DurationMs = time.Since(t0).Milliseconds()
			return prev, rep
		}

		if resp.StatusCode == http.StatusNotModified && len(prev.Records) > 0 {
			resp.Body.Close()
			cancel()
			c.etagHits.Add(1)
			rep.Status = "cached_304"
			rep.Discovered = len(prev.Records)
			rep.DurationMs = time.Since(t0).Milliseconds()
			fmt.Printf("Adapter [%s]: 304 Not Modified (%d cached records)\n", name, len(prev.Records))
			return prev, rep
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			cancel()
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			if resp.StatusCode >= 500 && attempt == 0 {
				time.Sleep(1500 * time.Millisecond)
				continue
			}
			rep.Status = "error"
			rep.Error = lastErr.Error()
			rep.Discovered = len(prev.Records)
			rep.DurationMs = time.Since(t0).Milliseconds()
			return prev, rep
		}

		recs, decErr := parseFDroidIndexV2Full(io.LimitReader(resp.Body, maxBytes), name, repoBase, pageBase, isArchive, maxLimit)
		etag := strings.TrimSpace(resp.Header.Get("ETag"))
		resp.Body.Close()
		cancel()
		if decErr != nil {
			rep.Status = "error"
			rep.Error = decErr.Error()
			rep.Discovered = len(prev.Records)
			rep.DurationMs = time.Since(t0).Milliseconds()
			return prev, rep
		}

		out := FullStoreCache{
			ETag:    etag,
			Updated: now.UTC().Format(time.RFC3339),
			Records: recs,
		}
		rep.Discovered = len(recs)
		rep.DurationMs = time.Since(t0).Milliseconds()
		fmt.Printf("Adapter [%s]: ingested %d Android records in %dms\n", name, len(recs), rep.DurationMs)
		return out, rep
	}
	rep.Status = "error"
	if lastErr != nil {
		rep.Error = lastErr.Error()
	}
	rep.DurationMs = time.Since(t0).Milliseconds()
	return prev, rep
}

func loadCommunityCatalog() (CommunityCatalogFile, AdapterRunReport) {
	t0 := time.Now()
	rep := AdapterRunReport{Name: "Community FOSS Catalog", SourceType: "curated_json", Status: "ok"}
	var cc CommunityCatalogFile
	b, err := os.ReadFile(communityCatalogFile)
	if err != nil {
		rep.Status = "error"
		rep.Error = err.Error()
		rep.DurationMs = time.Since(t0).Milliseconds()
		return cc, rep
	}
	if err := json.Unmarshal(b, &cc); err != nil {
		rep.Status = "error"
		rep.Error = err.Error()
		rep.DurationMs = time.Since(t0).Milliseconds()
		return cc, rep
	}
	rep.Discovered = len(cc.Entries)
	rep.DurationMs = time.Since(t0).Milliseconds()
	return cc, rep
}
