go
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
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	configFile      = "categories.json"
	outputFile      = "apps.json"
	cacheFile       = ".radar-cache.json"
	userAgent       = "open-android-radar-go/3.0"
	releaseWorkers  = 8
	searchInterval  = 900 * time.Millisecond
	maxSearchPerMin = 25
	cacheTTLDays    = 30
)

var ignoredExts = []string{".sha256", ".sha512", ".sig", ".asc", ".md5", ".txt"}

type CategoryConfig struct {
	ID          string   `json:"id"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Type        string   `json:"type"`
	RequireAPK  bool     `json:"require_apk"`
	DaysActive  int      `json:"days_active"`
	MinStars    int      `json:"min_stars"`
	MaxCheck    int      `json:"max_check"`
	Queries     []string `json:"queries"`
	Pinned      []string `json:"pinned"`
}

type CategoriesFile struct {
	Categories []CategoryConfig `json:"categories"`
}

type Asset struct {
	Name   string  `json:"name"`
	URL    string  `json:"url"`
	SizeMB float64 `json:"size_mb"`
}

type ReleaseInfo struct {
	HasRelease  bool    `json:"has_release"`
	HasAPK      bool    `json:"has_apk"`
	Tag         string  `json:"tag"`
	ReleaseDate string  `json:"release_date"`
	Prerelease  bool    `json:"prerelease"`
	PrimaryURL  string  `json:"primary_url"`
	APKName     string  `json:"apk_name"`
	APKSizeMB   float64 `json:"apk_size_mb"`
	Assets      []Asset `json:"assets"`
}

type AppEntry struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	FullName       string   `json:"full_name"`
	Owner          string   `json:"owner"`
	Description    string   `json:"description"`
	HTMLURL        string   `json:"html_url"`
	PrimaryURL     string   `json:"primary_url"`
	Type           string   `json:"type"`
	HasRelease     bool     `json:"has_release"`
	HasAPK         bool     `json:"has_apk"`
	Pinned         bool     `json:"pinned"`
	Stars          int      `json:"stars"`
	Forks          int      `json:"forks"`
	OpenIssues     int      `json:"open_issues"`
	Language       string   `json:"language"`
	License        string   `json:"license"`
	Topics         []string `json:"topics"`
	Categories     []string `json:"categories"`
	Tag            string   `json:"tag"`
	ReleaseDate    string   `json:"release_date"`
	PushedAt       string   `json:"pushed_at"`
	ActivityStatus string   `json:"activity_status"`
	Prerelease     bool     `json:"prerelease"`
	APKName        string   `json:"apk_name"`
	APKSizeMB      float64  `json:"apk_size_mb"`
	Assets         []Asset  `json:"assets"`
	RadarScore     int      `json:"radar_score"`
	ScoreLabel     string   `json:"score_label"`
}

type CategoryMeta struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Type        string `json:"type"`
}

type Stats struct {
	Total           int     `json:"total"`
	AppsCount       int     `json:"apps_count"`
	EnginesCount    int     `json:"engines_count"`
	WithAPKCount    int     `json:"with_apk_count"`
	CategoriesCount int     `json:"categories_count"`
	ETagHits        int64   `json:"etag_hits"`
	APICalls        int64   `json:"api_calls"`
	DurationMS      int64   `json:"duration_ms"`
	AvgScore        float64 `json:"avg_score"`
}

type RadarPayload struct {
	SchemaVersion int            `json:"schema_version"`
	GeneratedAt   string         `json:"generated_at"`
	Engine        string         `json:"engine"`
	Stats         Stats          `json:"stats"`
	Categories    []CategoryMeta `json:"categories"`
	Apps          []AppEntry     `json:"apps"`
}

type GHLicense struct {
	SPDXID string `json:"spdx_id"`
}

type GHRepo struct {
	Name            string     `json:"name"`
	FullName        string     `json:"full_name"`
	Description     string     `json:"description"`
	HTMLURL         string     `json:"html_url"`
	StargazersCount int        `json:"stargazers_count"`
	ForksCount      int        `json:"forks_count"`
	OpenIssuesCount int        `json:"open_issues_count"`
	Language        string     `json:"language"`
	License         *GHLicense `json:"license"`
	Topics          []string   `json:"topics"`
	PushedAt        string     `json:"pushed_at"`
	Archived        bool       `json:"archived"`
	Disabled        bool       `json:"disabled"`
}

type GHAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type GHRelease struct {
	TagName     string    `json:"tag_name"`
	PublishedAt string    `json:"published_at"`
	CreatedAt   string    `json:"created_at"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	Assets      []GHAsset `json:"assets"`
}

type GHSearchResp struct {
	Items []GHRepo `json:"items"`
}

type RelCacheItem struct {
	ETag      string       `json:"etag"`
	Status    string       `json:"status"`
	Rel       *ReleaseInfo `json:"rel"`
	UpdatedAt string       `json:"updated_at"`
}

type SearchCacheItem struct {
	ETag      string   `json:"etag"`
	Items     []GHRepo `json:"items"`
	UpdatedAt string   `json:"updated_at"`
}

type RepoCacheItem struct {
	ETag      string  `json:"etag"`
	Repo      *GHRepo `json:"repo"`
	UpdatedAt string  `json:"updated_at"`
}

type RadarCache struct {
	Releases map[string]RelCacheItem    `json:"releases"`
	Searches map[string]SearchCacheItem `json:"searches"`
	Repos    map[string]RepoCacheItem   `json:"repos"`
}

type candidate struct {
	repo   GHRepo
	catIDs []string
	catMap map[string]CategoryConfig
	pinned bool
}

type relJobResult struct {
	cand   *candidate
	status string
	rel    *ReleaseInfo
}

func nowRFC() string { return time.Now().UTC().Format(time.RFC3339) }

func ensureCacheMaps(c *RadarCache) {
	if c.Releases == nil {
		c.Releases = make(map[string]RelCacheItem)
	}
	if c.Searches == nil {
		c.Searches = make(map[string]SearchCacheItem)
	}
	if c.Repos == nil {
		c.Repos = make(map[string]RepoCacheItem)
	}
}

func loadCache() *RadarCache {
	c := &RadarCache{}
	data, err := os.ReadFile(cacheFile)
	if err == nil {
		_ = json.Unmarshal(data, c)
	}
	ensureCacheMaps(c)
	return c
}

func saveCache(c *RadarCache) {
	cutoff := time.Now().UTC().AddDate(0, 0, -cacheTTLDays)
	stale := func(ts string) bool {
		t, err := time.Parse(time.RFC3339, ts)
		return err == nil && t.Before(cutoff)
	}
	for k, v := range c.Releases {
		if stale(v.UpdatedAt) {
			delete(c.Releases, k)
		}
	}
	for k, v := range c.Searches {
		if stale(v.UpdatedAt) {
			delete(c.Searches, k)
		}
	}
	for k, v := range c.Repos {
		if stale(v.UpdatedAt) {
			delete(c.Repos, k)
		}
	}
	data, err := json.Marshal(c)
	if err != nil {
		fmt.Printf("Cache marshal warn: %v\n", err)
		return
	}
	if err := os.WriteFile(cacheFile, data, 0644); err != nil {
		fmt.Printf("Cache write warn: %v\n", err)
	}
}

func repoAPIPath(fullName string) string {
	parts := strings.SplitN(fullName, "/", 2)
	if len(parts) != 2 {
		return url.PathEscape(fullName)
	}
	return url.PathEscape(parts[0]) + "/" + url.PathEscape(parts[1])
}

func isIgnoredAsset(name string) bool {
	low := strings.ToLower(name)
	for _, ext := range ignoredExts {
		if strings.HasSuffix(low, ext) {
			return true
		}
	}
	return false
}

func pickBestAPK(apks []Asset) Asset {
	for _, kw := range []string{"universal", "arm64-v8a", "arm64", "foss", "release"} {
		for _, a := range apks {
			if strings.Contains(strings.ToLower(a.Name), kw) {
				return a
			}
		}
	}
	return apks[0]
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func calcActivity(iso string) string {
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return "steady"
	}
	days := int(time.Since(t).Hours() / 24)
	if days <= 30 {
		return "hot"
	}
	if days <= 120 {
		return "active"
	}
	return "steady"
}

func calcScore(repo GHRepo, rel *ReleaseInfo, entryType, relDate string) (int, string) {
	score := 0
	if t, err := time.Parse(time.RFC3339, relDate); err == nil {
		days := int(time.Since(t).Hours() / 24)
		switch {
		case days <= 7:
			score += 30
		case days <= 30:
			score += 25
		case days <= 90:
			score += 19
		case days <= 180:
			score += 12
		case days <= 365:
			score += 6
		default:
			score += 2
		}
	} else {
		score += 4
	}

	hasAPK := rel != nil && rel.HasAPK
	hasRel := rel != nil && rel.HasRelease
	hasAssets := rel != nil && len(rel.Assets) > 0
	switch {
	case hasAPK && !rel.Prerelease:
		score += 25
	case hasAPK:
		score += 20
	case entryType == "engine" && hasRel && hasAssets:
		score += 20
	case entryType == "engine" && hasRel:
		score += 15
	case entryType == "engine":
		score += 10
	default:
		score += 5
	}

	starsPts := int(math.Round(math.Log10(float64(repo.StargazersCount+1)) * 4.5))
	if starsPts > 18 {
		starsPts = 18
	}
	forksPts := int(math.Round(math.Log10(float64(repo.ForksCount+1)) * 2.3))
	if forksPts > 7 {
		forksPts = 7
	}
	score += starsPts + forksPts

	if len(strings.TrimSpace(repo.Description)) >= 20 {
		score += 6
	}
	if repo.License != nil && repo.License.SPDXID != "" && repo.License.SPDXID != "NOASSERTION" {
		score += 6
	}
	if len(repo.Topics) >= 2 {
		score += 4
	}
	if (rel != nil && len(rel.Assets) >= 2) || repo.ForksCount >= 5 {
		score += 4
	}

	if score > 100 {
		score = 100
	}
	if score < 0 {
		score = 0
	}
	label := "ناشئ"
	switch {
	case score >= 80:
		label = "ممتاز"
	case score >= 65:
		label = "قوي"
	case score >= 45:
		label = "جيد"
	}
	return score, label
}

func doGET(client *http.Client, token, rawURL, etag string) (int, []byte, string, http.Header, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, nil, "", nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, "", nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return resp.StatusCode, nil, resp.Header.Get("ETag"), resp.Header, err
	}
	return resp.StatusCode, body, resp.Header.Get("ETag"), resp.Header, nil
}

func parseReleases(data []byte) (string, *ReleaseInfo) {
	var rels []GHRelease
	if err := json.Unmarshal(data, &rels); err != nil {
		return "NONE", nil
	}
	valid := make([]GHRelease, 0, len(rels))
	for _, r := range rels {
		if !r.Draft {
			valid = append(valid, r)
		}
	}
	for _, r := range valid {
		var apks []Asset
		for _, a := range r.Assets {
			if strings.HasSuffix(strings.ToLower(a.Name), ".apk") && strings.HasPrefix(a.BrowserDownloadURL, "https://") {
				apks = append(apks, Asset{
					Name:   a.Name,
					URL:    a.BrowserDownloadURL,
					SizeMB: round1(float64(a.Size) / (1024 * 1024)),
				})
			}
		}
		if len(apks) > 0 {
			best := pickBestAPK(apks)
			if len(apks) > 6 {
				apks = apks[:6]
			}
			tag := r.TagName
			if tag == "" {
				tag = "latest"
			}
			relDate := r.PublishedAt
			if relDate == "" {
				relDate = r.CreatedAt
			}
			return "OK", &ReleaseInfo{
				HasRelease:  true,
				HasAPK:      true,
				Tag:         tag,
				ReleaseDate: relDate,
				Prerelease:  r.Prerelease,
				PrimaryURL:  best.URL,
				APKName:     best.Name,
				APKSizeMB:   best.SizeMB,
				Assets:      apks,
			}
		}
	}
	if len(valid) > 0 {
		r := valid[0]
		others := []Asset{}
		for _, a := range r.Assets {
			if strings.HasPrefix(a.BrowserDownloadURL, "https://") && !isIgnoredAsset(a.Name) {
				others = append(others, Asset{
					Name:   a.Name,
					URL:    a.BrowserDownloadURL,
					SizeMB: round1(float64(a.Size) / (1024 * 1024)),
				})
			}
		}
		if len(others) > 6 {
			others = others[:6]
		}
		primary := ""
		if len(others) > 0 {
			primary = others[0].URL
		}
		tag := r.TagName
		if tag == "" {
			tag = "latest"
		}
		relDate := r.PublishedAt
		if relDate == "" {
			relDate = r.CreatedAt
		}
		return "OK", &ReleaseInfo{
			HasRelease:  true,
			HasAPK:      false,
			Tag:         tag,
			ReleaseDate: relDate,
			Prerelease:  r.Prerelease,
			PrimaryURL:  primary,
			Assets:      others,
		}
	}
	return "NONE", nil
}

func retryDelay(hdr http.Header) (time.Duration, bool) {
	if hdr == nil {
		return 0, false
	}
	if s, err := strconv.Atoi(strings.TrimSpace(hdr.Get("Retry-After"))); err == nil && s > 0 && s <= 15 {
		return time.Duration(s) * time.Second, true
	}
	return 0, false
}

func fetchRelease(client *http.Client, token string, cache *RadarCache, mu *sync.Mutex, etagHits, apiCalls *atomic.Int64, fullName string) (string, *ReleaseInfo, bool) {
	key := strings.ToLower(fullName)
	mu.Lock()
	cached, hasCached := cache.Releases[key]
	mu.Unlock()

	rawURL := "https://api.github.com/repos/" + repoAPIPath(fullName) + "/releases?per_page=3"
	for attempt := 0; attempt < 2; attempt++ {
		apiCalls.Add(1)
		status, body, newETag, hdr, err := doGET(client, token, rawURL, cached.ETag)
		if err != nil {
			if hasCached {
				return cached.Status, cached.Rel, false
			}
			return "NONE", nil, false
		}
		if status == http.StatusNotModified && hasCached {
			etagHits.Add(1)
			cached.UpdatedAt = nowRFC()
			mu.Lock()
			cache.Releases[key] = cached
			mu.Unlock()
			return cached.Status, cached.Rel, false
		}
		if status == http.StatusForbidden || status == http.StatusTooManyRequests {
			if attempt == 0 {
				if d, ok := retryDelay(hdr); ok {
					time.Sleep(d)
					continue
				}
			}
			if hasCached {
				return cached.Status, cached.Rel, true
			}
			return "NONE", nil, true
		}
		if status == http.StatusOK {
			st, rel := parseReleases(body)
			mu.Lock()
			cache.Releases[key] = RelCacheItem{ETag: newETag, Status: st, Rel: rel, UpdatedAt: nowRFC()}
			mu.Unlock()
			return st, rel, false
		}
		mu.Lock()
		cache.Releases[key] = RelCacheItem{ETag: "", Status: "NONE", Rel: nil, UpdatedAt: nowRFC()}
		mu.Unlock()
		return "NONE", nil, false
	}
	return "NONE", nil, true
}

func fetchPinnedRepo(client *http.Client, token string, cache *RadarCache, etagHits, apiCalls *atomic.Int64, fullName string) (*GHRepo, bool) {
	key := strings.ToLower(fullName)
	cached, hasCached := cache.Repos[key]
	rawURL := "https://api.github.com/repos/" + repoAPIPath(fullName)
	apiCalls.Add(1)
	status, body, newETag, _, err := doGET(client, token, rawURL, cached.ETag)
	if err != nil {
		return cached.Repo, false
	}
	if status == http.StatusNotModified && hasCached && cached.Repo != nil {
		etagHits.Add(1)
		cached.UpdatedAt = nowRFC()
		cache.Repos[key] = cached
		return cached.Repo, false
	}
	if status == http.StatusForbidden || status == http.StatusTooManyRequests {
		return cached.Repo, true
	}
	if status == http.StatusOK {
		var r GHRepo
		if json.Unmarshal(body, &r) == nil && r.FullName != "" {
			cache.Repos[key] = RepoCacheItem{ETag: newETag, Repo: &r, UpdatedAt: nowRFC()}
			return &r, false
		}
	}
	return nil, false
}

func buildEntry(c *candidate, rel *ReleaseInfo) (AppEntry, bool) {
	hasAPK := rel != nil && rel.HasAPK
	hasRel := rel != nil && rel.HasRelease
	cats := make([]string, 0, len(c.catIDs))
	hasAppCat := false
	for _, cid := range c.catIDs {
		cfg := c.catMap[cid]
		if !cfg.RequireAPK || hasAPK {
			cats = append(cats, cid)
			if cfg.Type == "app" {
				hasAppCat = true
			}
		}
	}
	if len(cats) == 0 {
		return AppEntry{}, false
	}
	entryType := "engine"
	if hasAppCat && hasAPK {
		entryType = "app"
	}
	repo := c.repo
	parts := strings.SplitN(repo.FullName, "/", 2)
	owner := parts[0]
	name := repo.Name
	if name == "" {
		if len(parts) == 2 {
			name = parts[1]
		} else {
			name = repo.FullName
		}
	}
	htmlURL := repo.HTMLURL
	if htmlURL == "" {
		htmlURL = "https://github.com/" + repo.FullName
	}
	lic := ""
	if repo.License != nil && repo.License.SPDXID != "NOASSERTION" {
		lic = repo.License.SPDXID
	}
	topics := repo.Topics
	if topics == nil {
		topics = []string{}
	} else if len(topics) > 8 {
		topics = topics[:8]
	}
	primaryURL, tag, relDate, pre := htmlURL, "source", repo.PushedAt, false
	apkName, apkSize := "", 0.0
	assets := []Asset{}
	if rel != nil {
		tag = rel.Tag
		pre = rel.Prerelease
		if rel.ReleaseDate != "" {
			relDate = rel.ReleaseDate
		}
		if rel.Assets != nil {
			assets = rel.Assets
		}
		apkName = rel.APKName
		apkSize = rel.APKSizeMB
		if rel.PrimaryURL != "" {
			primaryURL = rel.PrimaryURL
		} else if hasRel {
			primaryURL = htmlURL + "/releases"
		}
	}
	score, scoreLabel := calcScore(repo, rel, entryType, relDate)
	return AppEntry{
		ID:             strings.ToLower(repo.FullName),
		Name:           name,
		FullName:       repo.FullName,
		Owner:          owner,
		Description:    strings.TrimSpace(repo.Description),
		HTMLURL:        htmlURL,
		PrimaryURL:     primaryURL,
		Type:           entryType,
		HasRelease:     hasRel,
		HasAPK:         hasAPK,
		Pinned:         c.pinned,
		Stars:          repo.StargazersCount,
		Forks:          repo.ForksCount,
		OpenIssues:     repo.OpenIssuesCount,
		Language:       repo.Language,
		License:        lic,
		Topics:         topics,
		Categories:     cats,
		Tag:            tag,
		ReleaseDate:    relDate,
		PushedAt:       repo.PushedAt,
		ActivityStatus: calcActivity(relDate),
		Prerelease:     pre,
		APKName:        apkName,
		APKSizeMB:      apkSize,
		Assets:         assets,
		RadarScore:     score,
		ScoreLabel:     scoreLabel,
	}, true
}

func main() {
	start := time.Now()
	token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	cfgBytes, err := os.ReadFile(configFile)
	if err != nil {
		fmt.Printf("Failed to read %s: %v\n", configFile, err)
		os.Exit(1)
	}
	var cfgFile CategoriesFile
	if err := json.Unmarshal(cfgBytes, &cfgFile); err != nil {
		fmt.Printf("Failed to parse %s: %v\n", configFile, err)
		os.Exit(1)
	}

	client := &http.Client{
		Transport: &http.Transport{
			MaxIdleConns:        32,
			MaxIdleConnsPerHost: 16,
			IdleConnTimeout:     60 * time.Second,
		},
	}
	cache := loadCache()
	var cacheMu sync.Mutex
	var etagHits, apiCalls atomic.Int64
	var searchRateLimited atomic.Bool
	var searchTimes []time.Time

	cands := make(map[string]*candidate)
	addCandidate := func(r GHRepo, cfg CategoryConfig, pinned bool) {
		if r.FullName == "" || r.Archived || r.Disabled {
			return
		}
		key := strings.ToLower(r.FullName)
		c, ok := cands[key]
		if !ok {
			c = &candidate{repo: r, catMap: make(map[string]CategoryConfig)}
			cands[key] = c
		} else if pinned || r.StargazersCount > c.repo.StargazersCount {
			c.repo = r
		}
		if pinned {
			c.pinned = true
		}
		if _, exists := c.catMap[cfg.ID]; !exists {
			c.catMap[cfg.ID] = cfg
			c.catIDs = append(c.catIDs, cfg.ID)
		}
	}

	for _, cfg := range cfgFile.Categories {
		if cfg.DaysActive <= 0 {
			cfg.DaysActive = 240
		}
		if cfg.MinStars <= 0 {
			cfg.MinStars = 3
		}
		if cfg.MaxCheck <= 0 {
			cfg.MaxCheck = 15
		}
		if cfg.Type == "" {
			cfg.Type = "app"
		}
		fmt.Printf("=== Category: %s ===\n", cfg.ID)

		for _, p := range cfg.Pinned {
			p = strings.TrimSpace(p)
			if !strings.Contains(p, "/") {
				continue
			}
			repo, rl := fetchPinnedRepo(client, token, cache, &etagHits, &apiCalls, p)
			if repo != nil {
				addCandidate(*repo, cfg, true)
			}
			if rl {
				fmt.Println("Rate limit hit while fetching pinned repos.")
				break
			}
		}

		cutoff := time.Now().UTC().AddDate(0, 0, -cfg.DaysActive).Format("2006-01-02")
		catPool := make(map[string]GHRepo)
		for _, q := range cfg.Queries {
			if searchRateLimited.Load() {
				break
			}
			fullQ := fmt.Sprintf("%s archived:false fork:false stars:>=%d pushed:>%s", q, cfg.MinStars, cutoff)
			params := url.Values{}
			params.Set("q", fullQ)
			params.Set("sort", "stars")
			params.Set("order", "desc")
			params.Set("per_page", "30")
			rawURL := "https://api.github.com/search/repositories?" + params.Encode()

			cacheKey := strings.ToLower(q + "|" + strconv.Itoa(cfg.MinStars) + "|" + strconv.Itoa(cfg.DaysActive))
			cached, hasCached := cache.Searches[cacheKey]

			now := time.Now()
			pruned := searchTimes[:0]
			for _, ts := range searchTimes {
				if now.Sub(ts) < time.Minute {
					pruned = append(pruned, ts)
				}
			}
			searchTimes = pruned
			if len(searchTimes) >= maxSearchPerMin {
				wait := time.Minute - now.Sub(searchTimes[0]) + 500*time.Millisecond
				if wait > 0 {
					time.Sleep(wait)
				}
			} else if len(searchTimes) > 0 {
				elapsed := now.Sub(searchTimes[len(searchTimes)-1])
				if elapsed < searchInterval {
					time.Sleep(searchInterval - elapsed)
				}
			}

			for attempt := 0; attempt < 2; attempt++ {
				searchTimes = append(searchTimes, time.Now())
				apiCalls.Add(1)
				status, body, newETag, hdr, err := doGET(client, token, rawURL, cached.ETag)
				if err != nil {
					if hasCached {
						for _, r := range cached.Items {
							catPool[strings.ToLower(r.FullName)] = r
						}
					}
					break
				}
				if status == http.StatusNotModified && hasCached {
					etagHits.Add(1)
					cached.UpdatedAt = nowRFC()
					cache.Searches[cacheKey] = cached
					for _, r := range cached.Items {
						catPool[strings.ToLower(r.FullName)] = r
					}
					break
				}
				if status == http.StatusForbidden || status == http.StatusTooManyRequests {
					if attempt == 0 {
						if d, ok := retryDelay(hdr); ok {
							time.Sleep(d)
							continue
						}
					}
					fmt.Printf("Search rate limit hit on %s.\n", cfg.ID)
					if hasCached {
						for _, r := range cached.Items {
							catPool[strings.ToLower(r.FullName)] = r
						}
					}
					searchRateLimited.Store(true)
					break
				}
				if status == http.StatusOK {
					var sr GHSearchResp
					if json.Unmarshal(body, &sr) == nil {
						cache.Searches[cacheKey] = SearchCacheItem{ETag: newETag, Items: sr.Items, UpdatedAt: nowRFC()}
						for _, r := range sr.Items {
							if r.StargazersCount >= cfg.MinStars {
								catPool[strings.ToLower(r.FullName)] = r
							}
						}
					}
				}
				break
			}
		}

		sortedCat := make([]GHRepo, 0, len(catPool))
		for _, r := range catPool {
			sortedCat = append(sortedCat, r)
		}
		sort.Slice(sortedCat, func(i, j int) bool {
			return sortedCat[i].StargazersCount > sortedCat[j].StargazersCount
		})
		limit := cfg.MaxCheck * 2
		if limit < 25 {
			limit = 25
		}
		if limit > 45 {
			limit = 45
		}
		if len(sortedCat) > limit {
			sortedCat = sortedCat[:limit]
		}
		for _, r := range sortedCat {
			addCandidate(r, cfg, false)
		}
	}

	jobList := make([]*candidate, 0, len(cands))
	for _, c := range cands {
		jobList = append(jobList, c)
	}
	fmt.Printf("Checking %d unique repositories across %d parallel workers...\n", len(jobList), releaseWorkers)

	jobs := make(chan *candidate, len(jobList))
	results := make(chan relJobResult, len(jobList))
	var rateLimited atomic.Bool
	var wg sync.WaitGroup
	for i := 0; i < releaseWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for c := range jobs {
				if rateLimited.Load() {
					results <- relJobResult{cand: c, status: "SKIP"}
					continue
				}
				st, rel, rl := fetchRelease(client, token, cache, &cacheMu, &etagHits, &apiCalls, c.repo.FullName)
				if rl {
					rateLimited.Store(true)
				}
				results <- relJobResult{cand: c, status: st, rel: rel}
			}
		}()
	}
	for _, c := range jobList {
		jobs <- c
	}
	close(jobs)
	wg.Wait()
	close(results)

	items := make([]AppEntry, 0, len(jobList))
	appsCount, enginesCount, apkCount, totalScore := 0, 0, 0, 0
	for res := range results {
		if res.status == "SKIP" {
			continue
		}
		entry, ok := buildEntry(res.cand, res.rel)
		if !ok {
			continue
		}
		items = append(items, entry)
		if entry.Type == "app" {
			appsCount++
		} else {
			enginesCount++
		}
		if entry.HasAPK {
			apkCount++
		}
		totalScore += entry.RadarScore
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Pinned != items[j].Pinned {
			return items[i].Pinned
		}
		if items[i].RadarScore != items[j].RadarScore {
			return items[i].RadarScore > items[j].RadarScore
		}
		return items[i].ReleaseDate > items[j].ReleaseDate
	})

	saveCache(cache)

	if len(items) == 0 {
		if _, err := os.Stat(outputFile); err == nil {
			fmt.Println("No items fetched; keeping existing apps.json.")
			return
		}
	}

	avgScore := 0.0
	if len(items) > 0 {
		avgScore = round1(float64(totalScore) / float64(len(items)))
	}
	catMetas := make([]CategoryMeta, 0, len(cfgFile.Categories))
	for _, c := range cfgFile.Categories {
		t := c.Type
		if t == "" {
			t = "app"
		}
		catMetas = append(catMetas, CategoryMeta{
			ID:          c.ID,
			Label:       c.Label,
			Description: c.Description,
			Type:        t,
		})
	}
	payload := RadarPayload{
		SchemaVersion: 2,
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
		Engine:        "go-radar/3.0",
		Stats: Stats{
			Total:           len(items),
			AppsCount:       appsCount,
			EnginesCount:    enginesCount,
			WithAPKCount:    apkCount,
			CategoriesCount: len(cfgFile.Categories),
			ETagHits:        etagHits.Load(),
			APICalls:        apiCalls.Load(),
			DurationMS:      time.Since(start).Milliseconds(),
			AvgScore:        avgScore,
		},
		Categories: catMetas,
		Apps:       items,
	}

	out, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		fmt.Printf("Failed to marshal %s: %v\n", outputFile, err)
		os.Exit(1)
	}
	if err := os.WriteFile(outputFile, out, 0644); err != nil {
		fmt.Printf("Failed to write %s: %v\n", outputFile, err)
		os.Exit(1)
	}
	fmt.Printf("Saved %d items (%d apps, %d engines, avg score %.1f) in %dms | API calls: %d | ETag 304 hits: %d\n",
		len(items), appsCount, enginesCount, avgScore, payload.Stats.DurationMS, payload.Stats.APICalls, payload.Stats.ETagHits)
}

