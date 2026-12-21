package main

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	engineVersion   = "go-radar/5.0"
	schemaVersion   = 3
	cacheVersion    = 5
	categoriesFile  = "categories.json"
	outputFile      = "apps.json"
	cacheFile       = ".radar-cache.json"
	historyFile     = "history.json"
	feedFile        = "feed.xml"
	siteURL         = "https://ahmedx512.github.io/android-radar/"
	fdroidIndexURL  = "https://f-droid.org/repo/index-v2.json"
	fdroidRepoBase  = "https://f-droid.org/repo"
	fdroidPageBase  = "https://f-droid.org/packages/"
	izzyIndexURL    = "https://apt.izzysoft.de/fdroid/repo/index-v2.json"
	izzyRepoBase    = "https://apt.izzysoft.de/fdroid/repo"
	izzyPageBase    = "https://apt.izzysoft.de/fdroid/index/apk/"
	workerCount     = 8
	maxCacheAgeDays = 30
	maxHistoryDays  = 35
	maxFeedItems    = 40
	maxScreenshots  = 6
	requestTimeout  = 18 * time.Second
	storeTimeout    = 50 * time.Second
	maxBodyBytes    = 6 << 20
	maxStoreBytes   = 128 << 20
)

var (
	reHTMLComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	reMDImage     = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	reMDLink      = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	reHTMLTag     = regexp.MustCompile(`<[^>]+>`)
	reInlineInURL = regexp.MustCompile(`(?i)\bin\s+https?://\S+`)
	reRawURL      = regexp.MustCompile(`https?://\S+`)
	reSpaces      = regexp.MustCompile(`\s+`)
	reRuleLine    = regexp.MustCompile(`^[=\-_*#]{3,}$`)
	reFullChange  = regexp.MustCompile(`(?i)\*\*?full changelog\*\*?`)
	reHashOnly    = regexp.MustCompile(`(?i)^[0-9a-f]{32,}$`)
	reX86         = regexp.MustCompile(`(^|[^a-z0-9])x86([^a-z0-9]|$)`)
	reGitHubURL   = regexp.MustCompile(`(?i)https?://(?:www\.)?github\.com/([a-z0-9_.-]+)/([a-z0-9_.-]+)`)
)

// Config & Output Structs

type CategoriesFile struct {
	Categories []CategoryConfig `json:"categories"`
}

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

type OutputCategory struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description"`
	Type        string `json:"type"`
}

type OutputAsset struct {
	Name    string  `json:"name"`
	URL     string  `json:"url"`
	SizeMB  float64 `json:"size_mb"`
	ABI     string  `json:"abi,omitempty"`
	Variant string  `json:"variant,omitempty"`
}

type OutputItem struct {
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	FullName       string        `json:"full_name"`
	Owner          string        `json:"owner"`
	Description    string        `json:"description"`
	HTMLURL        string        `json:"html_url"`
	PrimaryURL     string        `json:"primary_url"`
	Type           string        `json:"type"`
	HasRelease     bool          `json:"has_release"`
	HasAPK         bool          `json:"has_apk"`
	Pinned         bool          `json:"pinned"`
	Stars          int           `json:"stars"`
	Stars24h       int           `json:"stars_24h"`
	Stars7d        int           `json:"stars_7d"`
	StarsDeltaDays int           `json:"stars_delta_days"`
	TrendLabel     string        `json:"trend_label,omitempty"`
	IsNew24h       bool          `json:"is_new_24h"`
	Forks          int           `json:"forks"`
	OpenIssues     int           `json:"open_issues"`
	Language       string        `json:"language"`
	License        string        `json:"license"`
	Topics         []string      `json:"topics"`
	Categories     []string      `json:"categories"`
	Tag            string        `json:"tag"`
	ReleaseDate    string        `json:"release_date"`
	ReleaseNotes   string        `json:"release_notes,omitempty"`
	PushedAt       string        `json:"pushed_at"`
	ActivityStatus string        `json:"activity_status"`
	Prerelease     bool          `json:"prerelease"`
	APKSizeMB      float64       `json:"apk_size_mb"`
	APKABIs        []string      `json:"apk_abis,omitempty"`
	APKVariants    []string      `json:"apk_variants,omitempty"`
	Assets         []OutputAsset `json:"assets"`
	RadarScore     int           `json:"radar_score"`
	ScoreLabel     string        `json:"score_label"`
	PackageName    string        `json:"package_name,omitempty"`
	IconURL        string        `json:"icon_url,omitempty"`
	Screenshots    []string      `json:"screenshots,omitempty"`
	StoreSource    string        `json:"store_source,omitempty"`
	StoreURL       string        `json:"store_url,omitempty"`
	AntiFeatures   []string      `json:"anti_features,omitempty"`
}

type OutputStats struct {
	Total           int     `json:"total"`
	AppsCount       int     `json:"apps_count"`
	EnginesCount    int     `json:"engines_count"`
	WithAPKCount    int     `json:"with_apk_count"`
	PinnedCount     int     `json:"pinned_count"`
	Released24h     int     `json:"released_24h"`
	Released7d      int     `json:"released_7d"`
	RisingCount     int     `json:"rising_count"`
	HistoryDays     int     `json:"history_days"`
	CategoriesCount int     `json:"categories_count"`
	FeedItems       int     `json:"feed_items"`
	StoreEnriched   int     `json:"store_enriched"`
	WithScreenshots int     `json:"with_screenshots"`
	ETagHits        int64   `json:"etag_hits"`
	APICalls        int64   `json:"api_calls"`
	DurationMs      int64   `json:"duration_ms"`
	AvgScore        float64 `json:"avg_score"`
}

type RadarOutput struct {
	SchemaVersion int              `json:"schema_version"`
	GeneratedAt   string           `json:"generated_at"`
	Engine        string           `json:"engine"`
	FeedURL       string           `json:"feed_url"`
	Stats         OutputStats      `json:"stats"`
	Categories    []OutputCategory `json:"categories"`
	Apps          []OutputItem     `json:"apps"`
}

// GitHub API Structs

type ghLicense struct {
	SPDXID string `json:"spdx_id"`
}

type ghRepo struct {
	Name        string     `json:"name"`
	FullName    string     `json:"full_name"`
	Description string     `json:"description"`
	HTMLURL     string     `json:"html_url"`
	Archived    bool       `json:"archived"`
	Fork        bool       `json:"fork"`
	Stars       int        `json:"stargazers_count"`
	Forks       int        `json:"forks_count"`
	OpenIssues  int        `json:"open_issues_count"`
	Language    string     `json:"language"`
	License     *ghLicense `json:"license"`
	Topics      []string   `json:"topics"`
	PushedAt    string     `json:"pushed_at"`
}

type ghSearchResponse struct {
	Items []ghRepo `json:"items"`
}

type ghAsset struct {
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	DownloadURL string `json:"browser_download_url"`
}

type ghRelease struct {
	TagName     string    `json:"tag_name"`
	HTMLURL     string    `json:"html_url"`
	PublishedAt string    `json:"published_at"`
	CreatedAt   string    `json:"created_at"`
	Prerelease  bool      `json:"prerelease"`
	Draft       bool      `json:"draft"`
	Body        string    `json:"body"`
	Assets      []ghAsset `json:"assets"`
}

// F-Droid / IzzyOnDroid Index v2 Structs

type fdroidFile struct {
	Name string `json:"name"`
}

type fdroidScreenshots struct {
	Phone     map[string][]fdroidFile `json:"phone"`
	SevenInch map[string][]fdroidFile `json:"sevenInch"`
	TenInch   map[string][]fdroidFile `json:"tenInch"`
}

type fdroidMetadata struct {
	SourceCode   string                `json:"sourceCode"`
	IssueTracker string                `json:"issueTracker"`
	WebSite      string                `json:"webSite"`
	Icon         map[string]fdroidFile `json:"icon"`
	Screenshots  *fdroidScreenshots    `json:"screenshots"`
}

type fdroidManifest struct {
	VersionCode int64 `json:"versionCode"`
}

type fdroidVersion struct {
	Added        int64                      `json:"added"`
	AntiFeatures map[string]json.RawMessage `json:"antiFeatures"`
	Manifest     fdroidManifest             `json:"manifest"`
}

type fdroidPackage struct {
	Metadata fdroidMetadata           `json:"metadata"`
	Versions map[string]fdroidVersion `json:"versions"`
}

type fdroidIndexV2 struct {
	Packages map[string]fdroidPackage `json:"packages"`
}

type storeMeta struct {
	PackageName  string   `json:"package_name"`
	IconURL      string   `json:"icon_url,omitempty"`
	Screenshots  []string `json:"screenshots,omitempty"`
	StoreSource  string   `json:"store_source"`
	StoreURL     string   `json:"store_url"`
	AntiFeatures []string `json:"anti_features,omitempty"`
}

type storeRepoCache struct {
	ETag    string               `json:"etag,omitempty"`
	Updated string               `json:"updated,omitempty"`
	Items   map[string]storeMeta `json:"items,omitempty"`
}

// Cache & History Structs

type cachedRelease struct {
	TagName     string        `json:"tag_name"`
	HTMLURL     string        `json:"html_url"`
	PublishedAt string        `json:"published_at"`
	Prerelease  bool          `json:"prerelease"`
	Notes       string        `json:"notes"`
	Assets      []OutputAsset `json:"assets"`
}

type cacheEntry struct {
	UpdatedAt    string         `json:"updated_at"`
	RepoETag     string         `json:"repo_etag,omitempty"`
	Repo         *ghRepo        `json:"repo,omitempty"`
	ReleaseETag  string         `json:"release_etag,omitempty"`
	ReleasesETag string         `json:"releases_etag,omitempty"`
	ReleaseFound bool           `json:"release_found"`
	Release      *cachedRelease `json:"release,omitempty"`
}

type HistoryStore struct {
	UpdatedAt string                    `json:"updated_at"`
	Snapshots map[string]map[string]int `json:"snapshots"`
}

type CacheStore struct {
	Version int                   `json:"version"`
	Entries map[string]cacheEntry `json:"entries"`
	History HistoryStore          `json:"history"`
	FDroid  storeRepoCache        `json:"fdroid"`
	Izzy    storeRepoCache        `json:"izzy"`
}

// RSS 2.0 Structs

type rssFeed struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	AtomNS  string     `xml:"xmlns:atom,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string      `xml:"title"`
	Link        string      `xml:"link"`
	Description string      `xml:"description"`
	Language    string      `xml:"language"`
	LastBuild   string      `xml:"lastBuildDate"`
	AtomLink    rssAtomLink `xml:"atom:link"`
	Items       []rssItem   `xml:"item"`
}

type rssAtomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type rssItem struct {
	Title       string  `xml:"title"`
	Link        string  `xml:"link"`
	GUID        rssGUID `xml:"guid"`
	PubDate     string  `xml:"pubDate"`
	Description string  `xml:"description"`
	Category    string  `xml:"category,omitempty"`
}

type rssGUID struct {
	IsPermaLink bool   `xml:"isPermaLink,attr"`
	Value       string `xml:",chardata"`
}

// Search Rate Limiter

type searchLimiter struct {
	mu      sync.Mutex
	maxMin  int
	minGap  time.Duration
	history []time.Time
}

func newSearchLimiter(hasToken bool) *searchLimiter {
	maxMin := 8
	minGap := 900 * time.Millisecond
	if hasToken {
		maxMin = 24
		minGap = 400 * time.Millisecond
	}
	return &searchLimiter{maxMin: maxMin, minGap: minGap}
}

func (l *searchLimiter) wait() {
	for {
		l.mu.Lock()
		now := time.Now()
		cutoff := now.Add(-61 * time.Second)
		kept := l.history[:0]
		for _, t := range l.history {
			if t.After(cutoff) {
				kept = append(kept, t)
			}
		}
		l.history = kept

		var sleepFor time.Duration
		if len(l.history) > 0 {
			sinceLast := now.Sub(l.history[len(l.history)-1])
			if sinceLast < l.minGap {
				sleepFor = l.minGap - sinceLast
			}
		}
		if sleepFor == 0 && len(l.history) >= l.maxMin {
			sleepFor = l.history[0].Add(61 * time.Second).Sub(now)
			if sleepFor < 250*time.Millisecond {
				sleepFor = 250 * time.Millisecond
			}
		}
		if sleepFor == 0 {
			l.history = append(l.history, now)
			l.mu.Unlock()
			return
		}
		l.mu.Unlock()
		time.Sleep(sleepFor)
	}
}

// Radar Client

type radarClient struct {
	http      *http.Client
	storeHTTP *http.Client
	token     string
	limiter   *searchLimiter
	cacheMu   sync.Mutex
	cache     CacheStore
	apiCalls  atomic.Int64
	etagHits  atomic.Int64
}

func (c *radarClient) getCache(key string) (cacheEntry, bool) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	e, ok := c.cache.Entries[key]
	return e, ok
}

func (c *radarClient) setCache(key string, e cacheEntry) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()
	c.cache.Entries[key] = e
}

func (c *radarClient) doGET(endpoint, etag string) (int, []byte, string, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			cancel()
			return 0, nil, "", err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
		req.Header.Set("User-Agent", "open-android-radar/"+engineVersion)
		if c.token != "" {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}
		if etag != "" {
			req.Header.Set("If-None-Match", etag)
		}

		c.apiCalls.Add(1)
		resp, err := c.http.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			time.Sleep(time.Duration(attempt+1) * 700 * time.Millisecond)
			continue
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
		resp.Body.Close()
		cancel()

		newETag := strings.TrimSpace(resp.Header.Get("ETag"))
		if readErr != nil {
			lastErr = readErr
			time.Sleep(time.Duration(attempt+1) * 500 * time.Millisecond)
			continue
		}

		if resp.StatusCode == http.StatusNotModified {
			c.etagHits.Add(1)
			return resp.StatusCode, nil, etag, nil
		}

		if resp.StatusCode == http.StatusTooManyRequests || (resp.StatusCode == http.StatusForbidden && strings.Contains(strings.ToLower(string(body)), "rate limit")) {
			wait := time.Duration(attempt+1) * 4 * time.Second
			if ra := strings.TrimSpace(resp.Header.Get("Retry-After")); ra != "" {
				if secs, err := strconv.Atoi(ra); err == nil && secs > 0 && secs <= 25 {
					wait = time.Duration(secs) * time.Second
				}
			}
			lastErr = fmt.Errorf("rate limited (%d) on %s", resp.StatusCode, endpoint)
			if attempt < 2 {
				time.Sleep(wait)
				continue
			}
			return resp.StatusCode, body, newETag, lastErr
		}

		if resp.StatusCode >= 500 && attempt < 2 {
			lastErr = fmt.Errorf("server error %d", resp.StatusCode)
			time.Sleep(time.Duration(attempt+1) * 800 * time.Millisecond)
			continue
		}

		return resp.StatusCode, body, newETag, nil
	}
	return 0, nil, "", lastErr
}

// F-Droid & IzzyOnDroid Index Enrichment

func extractGitHubSlug(urls ...string) string {
	for _, raw := range urls {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		m := reGitHubURL.FindStringSubmatch(s)
		if len(m) < 3 {
			continue
		}
		owner := strings.ToLower(strings.TrimSpace(m[1]))
		repo := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(m[2]), ".git"))
		if owner == "" || repo == "" || owner == "sponsors" || owner == "topics" || owner == "search" {
			continue
		}
		return owner + "/" + repo
	}
	return ""
}

func isDebugPackage(pkg string) bool {
	low := strings.ToLower(pkg)
	for _, suf := range []string{".debug", ".nightly", ".beta", ".dev", ".canary", ".alpha", ".staging", ".test"} {
		if strings.HasSuffix(low, suf) {
			return true
		}
	}
	return false
}

func buildRepoAssetURL(repoBase, relPath string) string {
	p := strings.TrimSpace(relPath)
	if p == "" || strings.Contains(p, "..") {
		return ""
	}
	if strings.HasPrefix(p, "https://") {
		return p
	}
	return strings.TrimRight(repoBase, "/") + "/" + strings.TrimLeft(p, "/")
}

func pickLocalizedIcon(icons map[string]fdroidFile, repoBase string) string {
	if len(icons) == 0 {
		return ""
	}
	for _, loc := range []string{"en-US", "en", "ar", "en-GB"} {
		if f, ok := icons[loc]; ok && f.Name != "" {
			return buildRepoAssetURL(repoBase, f.Name)
		}
	}
	keys := make([]string, 0, len(icons))
	for k := range icons {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if icons[k].Name != "" {
			return buildRepoAssetURL(repoBase, icons[k].Name)
		}
	}
	return ""
}

func pickScreenshots(sc *fdroidScreenshots, repoBase string) []string {
	if sc == nil {
		return nil
	}
	buckets := []map[string][]fdroidFile{sc.Phone, sc.SevenInch, sc.TenInch}
	for _, bucket := range buckets {
		if len(bucket) == 0 {
			continue
		}
		var chosen []fdroidFile
		for _, loc := range []string{"en-US", "en", "ar", "en-GB"} {
			if list, ok := bucket[loc]; ok && len(list) > 0 {
				chosen = list
				break
			}
		}
		if len(chosen) == 0 {
			keys := make([]string, 0, len(bucket))
			for k := range bucket {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if len(bucket[k]) > 0 {
					chosen = bucket[k]
					break
				}
			}
		}
		if len(chosen) > 0 {
			seen := make(map[string]bool, len(chosen))
			out := make([]string, 0, maxScreenshots)
			for _, f := range chosen {
				u := buildRepoAssetURL(repoBase, f.Name)
				if u == "" || seen[u] {
					continue
				}
				seen[u] = true
				out = append(out, u)
				if len(out) >= maxScreenshots {
					break
				}
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	return nil
}

func extractLatestAntiFeatures(versions map[string]fdroidVersion) []string {
	if len(versions) == 0 {
		return nil
	}
	var best *fdroidVersion
	for _, v := range versions {
		vc := v
		if best == nil || vc.Added > best.Added || (vc.Added == best.Added && vc.Manifest.VersionCode > best.Manifest.VersionCode) {
			best = &vc
		}
	}
	if best == nil || len(best.AntiFeatures) == 0 {
		return nil
	}
	keys := make([]string, 0, len(best.AntiFeatures))
	for k := range best.AntiFeatures {
		if strings.TrimSpace(k) != "" {
			keys = append(keys, k)
		}
	}
	return uniqueSortedStrings(keys)
}

func shouldReplaceStoreMeta(cur, cand storeMeta) bool {
	curDebug := isDebugPackage(cur.PackageName)
	candDebug := isDebugPackage(cand.PackageName)
	if curDebug != candDebug {
		return curDebug && !candDebug
	}
	curScore := len(cur.Screenshots)
	if cur.IconURL != "" {
		curScore += 3
	}
	candScore := len(cand.Screenshots)
	if cand.IconURL != "" {
		candScore += 3
	}
	return candScore > curScore
}

func (c *radarClient) fetchStoreRepo(name, indexURL, repoBase, pageBase string, prev storeRepoCache, now time.Time) storeRepoCache {
	ctx, cancel := context.WithTimeout(context.Background(), storeTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, indexURL, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "store request warning [%s]: %v\n", name, err)
		return prev
	}
	req.Header.Set("User-Agent", "open-android-radar/"+engineVersion)
	req.Header.Set("Accept", "application/json")
	if prev.ETag != "" && len(prev.Items) > 0 {
		req.Header.Set("If-None-Match", prev.ETag)
	}

	resp, err := c.storeHTTP.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "store fetch warning [%s]: %v\n", name, err)
		return prev
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified && len(prev.Items) > 0 {
		c.etagHits.Add(1)
		fmt.Printf("Store index [%s]: 304 Not Modified (%d cached repos)\n", name, len(prev.Items))
		return prev
	}
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "store HTTP warning [%s]: status %d\n", name, resp.StatusCode)
		return prev
	}

	var idx fdroidIndexV2
	dec := json.NewDecoder(io.LimitReader(resp.Body, maxStoreBytes))
	if err := dec.Decode(&idx); err != nil {
		fmt.Fprintf(os.Stderr, "store decode warning [%s]: %v\n", name, err)
		return prev
	}

	items := make(map[string]storeMeta, len(idx.Packages)/2+16)
	for pkgName, pkg := range idx.Packages {
		slug := extractGitHubSlug(pkg.Metadata.SourceCode, pkg.Metadata.IssueTracker, pkg.Metadata.WebSite)
		if slug == "" {
			continue
		}
		meta := storeMeta{
			PackageName:  pkgName,
			IconURL:      pickLocalizedIcon(pkg.Metadata.Icon, repoBase),
			Screenshots:  pickScreenshots(pkg.Metadata.Screenshots, repoBase),
			StoreSource:  name,
			StoreURL:     pageBase + url.PathEscape(pkgName),
			AntiFeatures: extractLatestAntiFeatures(pkg.Versions),
		}
		if cur, exists := items[slug]; !exists || shouldReplaceStoreMeta(cur, meta) {
			items[slug] = meta
		}
	}

	fmt.Printf("Store index [%s]: parsed %d GitHub-linked apps from %d packages\n", name, len(items), len(idx.Packages))
	return storeRepoCache{
		ETag:    strings.TrimSpace(resp.Header.Get("ETag")),
		Updated: now.Format(time.RFC3339),
		Items:   items,
	}
}

func mergeStoreIndexes(fdroid, izzy map[string]storeMeta) map[string]storeMeta {
	merged := make(map[string]storeMeta, len(fdroid)+len(izzy))
	for slug, m := range izzy {
		merged[slug] = m
	}
	for slug, fm := range fdroid {
		if im, exists := merged[slug]; exists {
			combined := fm
			combined.StoreSource = "F-Droid + Izzy"
			if combined.IconURL == "" {
				combined.IconURL = im.IconURL
			}
			if len(combined.Screenshots) == 0 && len(im.Screenshots) > 0 {
				combined.Screenshots = im.Screenshots
			}
			if len(combined.AntiFeatures) == 0 && len(im.AntiFeatures) > 0 {
				combined.AntiFeatures = im.AntiFeatures
			}
			merged[slug] = combined
		} else {
			merged[slug] = fm
		}
	}
	return merged
}

// Job Processing

type repoJob struct {
	key        string
	fullName   string
	pinned     bool
	pinnedCats map[string]bool
	cats       map[string]CategoryConfig
	searchMeta *ghRepo
}

type jobResult struct {
	job  *repoJob
	repo *ghRepo
	rel  *cachedRelease
	err  error
}

func normalizeRepoSlug(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "https://github.com/")
	s = strings.TrimPrefix(s, "http://github.com/")
	s = strings.Trim(s, "/")
	s = strings.TrimSuffix(s, ".git")
	parts := strings.Split(s, "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return ""
	}
	return parts[0] + "/" + parts[1]
}

func buildSearchQuery(raw string, cat CategoryConfig, now time.Time) string {
	q := strings.TrimSpace(raw)
	low := strings.ToLower(q)
	if !strings.Contains(low, "archived:") {
		q += " archived:false"
	}
	if !strings.Contains(low, "fork:") {
		q += " fork:false"
	}
	if cat.MinStars > 0 && !strings.Contains(low, "stars:") {
		q += fmt.Sprintf(" stars:>=%d", cat.MinStars)
	}
	if cat.DaysActive > 0 && !strings.Contains(low, "pushed:") {
		since := now.AddDate(0, 0, -cat.DaysActive).Format("2006-01-02")
		q += " pushed:>=" + since
	}
	return q
}

func detectAPKMeta(filename string) (string, string) {
	low := strings.ToLower(filename)
	abi := ""
	switch {
	case strings.Contains(low, "arm64-v8a"), strings.Contains(low, "arm64_v8a"),
		strings.Contains(low, "arm64"), strings.Contains(low, "aarch64"), strings.Contains(low, "armv8"):
		abi = "arm64-v8a"
	case strings.Contains(low, "armeabi-v7a"), strings.Contains(low, "armeabi_v7a"),
		strings.Contains(low, "armeabi"), strings.Contains(low, "armv7"), strings.Contains(low, "arm-v7a"):
		abi = "armeabi-v7a"
	case strings.Contains(low, "x86_64"), strings.Contains(low, "x86-64"),
		strings.Contains(low, "amd64"), strings.Contains(low, "x64"):
		abi = "x86_64"
	case reX86.MatchString(low):
		abi = "x86"
	case strings.Contains(low, "universal"), strings.Contains(low, "all-abi"),
		strings.Contains(low, "allarch"), strings.Contains(low, "fat-release"):
		abi = "universal"
	}

	variant := ""
	switch {
	case strings.Contains(low, "fdroid"), strings.Contains(low, "f-droid"):
		variant = "F-Droid"
	case strings.Contains(low, "izzy"):
		variant = "Izzy"
	case strings.Contains(low, "foss"):
		variant = "FOSS"
	case strings.Contains(low, "nogms"), strings.Contains(low, "no-gms"),
		strings.Contains(low, "vanilla"), strings.Contains(low, "degoogled"):
		variant = "NoGMS"
	case strings.Contains(low, "nightly"), strings.Contains(low, "canary"),
		strings.Contains(low, "alpha"), strings.Contains(low, "beta"),
		strings.Contains(low, "debug"):
		variant = "Beta"
	case strings.Contains(low, "lite"), strings.Contains(low, "mini"):
		variant = "Lite"
	case strings.Contains(low, "full"):
		variant = "Full"
	}
	return abi, variant
}

func scoreAPKAsset(a OutputAsset) int {
	low := strings.ToLower(a.Name)
	s := 0
	switch a.ABI {
	case "universal":
		s += 30
	case "arm64-v8a":
		s += 28
	case "armeabi-v7a":
		s += 12
	case "x86_64":
		s += 5
	case "x86":
		s += 2
	}
	switch a.Variant {
	case "FOSS", "F-Droid", "NoGMS":
		s += 12
	case "Izzy", "Full":
		s += 6
	case "Beta":
		s -= 18
	}
	if strings.Contains(low, "release") {
		s += 8
	}
	if strings.Contains(low, "debug") || strings.Contains(low, "unsigned") || strings.Contains(low, "unaligned") {
		s -= 40
	}
	if strings.Contains(low, "wear") || strings.Contains(low, "androidtv") || strings.Contains(low, "-tv-") {
		s -= 15
	}
	return s
}

func cleanReleaseNotes(raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	s := strings.ReplaceAll(raw, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = reHTMLComment.ReplaceAllString(s, "")
	s = reMDImage.ReplaceAllString(s, "")
	s = reMDLink.ReplaceAllString(s, "$1")
	s = reHTMLTag.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)

	var lines []string
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || reRuleLine.MatchString(t) || reFullChange.MatchString(t) || reHashOnly.MatchString(t) {
			continue
		}
		if strings.HasPrefix(t, "http://") || strings.HasPrefix(t, "https://") {
			continue
		}
		isBullet := false
		if strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") || strings.HasPrefix(t, "• ") {
			isBullet = true
			t = strings.TrimSpace(t[2:])
		}
		t = strings.TrimLeft(t, "#> ")
		t = strings.NewReplacer("**", "", "__", "", "`", "").Replace(t)
		t = reInlineInURL.ReplaceAllString(t, "")
		t = reRawURL.ReplaceAllString(t, "")
		t = strings.TrimSpace(reSpaces.ReplaceAllString(t, " "))
		t = strings.TrimRight(t, ":-,;")
		if len([]rune(t)) < 4 {
			continue
		}
		if isBullet {
			t = "• " + t
		}
		lines = append(lines, t)
		if len(lines) >= 5 {
			break
		}
	}
	out := strings.Join(lines, "\n")
	runes := []rune(out)
	if len(runes) > 360 {
		out = strings.TrimSpace(string(runes[:357])) + "..."
	}
	return out
}

func convertRelease(rel ghRelease) *cachedRelease {
	pub := strings.TrimSpace(rel.PublishedAt)
	if pub == "" {
		pub = strings.TrimSpace(rel.CreatedAt)
	}
	var apks []OutputAsset
	var others []OutputAsset
	for _, a := range rel.Assets {
		if !strings.HasPrefix(a.DownloadURL, "https://") {
			continue
		}
		sizeMB := math.Round((float64(a.Size)/1048576.0)*10) / 10
		if strings.HasSuffix(strings.ToLower(a.Name), ".apk") {
			abi, variant := detectAPKMeta(a.Name)
			apks = append(apks, OutputAsset{
				Name:    a.Name,
				URL:     a.DownloadURL,
				SizeMB:  sizeMB,
				ABI:     abi,
				Variant: variant,
			})
		} else if len(others) < 6 {
			others = append(others, OutputAsset{
				Name:   a.Name,
				URL:    a.DownloadURL,
				SizeMB: sizeMB,
			})
		}
	}
	sort.Slice(apks, func(i, j int) bool {
		si, sj := scoreAPKAsset(apks[i]), scoreAPKAsset(apks[j])
		if si != sj {
			return si > sj
		}
		return apks[i].Name < apks[j].Name
	})
	chosen := apks
	if len(chosen) == 0 {
		chosen = others
	}
	if len(chosen) > 10 {
		chosen = chosen[:10]
	}
	return &cachedRelease{
		TagName:     rel.TagName,
		HTMLURL:     rel.HTMLURL,
		PublishedAt: pub,
		Prerelease:  rel.Prerelease,
		Notes:       cleanReleaseNotes(rel.Body),
		Assets:      chosen,
	}
}

func pickBestRelease(list []ghRelease) *ghRelease {
	var stableAPK, preAPK, stableAny, preAny *ghRelease
	for i := range list {
		r := &list[i]
		if r.Draft {
			continue
		}
		hasAPK := false
		for _, a := range r.Assets {
			if strings.HasSuffix(strings.ToLower(a.Name), ".apk") && strings.HasPrefix(a.DownloadURL, "https://") {
				hasAPK = true
				break
			}
		}
		if hasAPK && !r.Prerelease && stableAPK == nil {
			stableAPK = r
		} else if hasAPK && r.Prerelease && preAPK == nil {
			preAPK = r
		} else if !r.Prerelease && stableAny == nil {
			stableAny = r
		} else if preAny == nil {
			preAny = r
		}
	}
	switch {
	case stableAPK != nil:
		return stableAPK
	case preAPK != nil:
		return preAPK
	case stableAny != nil:
		return stableAny
	default:
		return preAny
	}
}

func (c *radarClient) processJob(job *repoJob, now time.Time) jobResult {
	res := jobResult{job: job}
	entry, hasCache := c.getCache(job.key)
	parts := strings.Split(job.fullName, "/")
	if len(parts) != 2 {
		res.err = errors.New("invalid repo slug")
		return res
	}
	ownerEsc := url.PathEscape(parts[0])
	repoEsc := url.PathEscape(parts[1])

	// 1. Repo metadata (use searchMeta when already available to save API calls)
	if job.searchMeta != nil {
		res.repo = job.searchMeta
		entry.Repo = job.searchMeta
	} else {
		repoURL := fmt.Sprintf("https://api.github.com/repos/%s/%s", ownerEsc, repoEsc)
		repoETag := ""
		if hasCache && entry.Repo != nil {
			repoETag = entry.RepoETag
		}
		code, body, newETag, err := c.doGET(repoURL, repoETag)
		switch {
		case code == http.StatusNotModified && entry.Repo != nil:
			res.repo = entry.Repo
		case code == http.StatusOK:
			var r ghRepo
			if jsonErr := json.Unmarshal(body, &r); jsonErr != nil {
				res.err = jsonErr
				return res
			}
			res.repo = &r
			entry.Repo = &r
			entry.RepoETag = newETag
		case code == http.StatusNotFound:
			res.err = errors.New("repo not found")
			return res
		case entry.Repo != nil:
			res.repo = entry.Repo
		default:
			if err != nil {
				res.err = err
			} else {
				res.err = fmt.Errorf("repo fetch HTTP %d", code)
			}
			return res
		}
	}

	if res.repo == nil || res.repo.Archived || (res.repo.Fork && !job.pinned) {
		return res
	}

	// 2. Latest release (with ETag cache)
	latestURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/latest", ownerEsc, repoEsc)
	relETag := ""
	if hasCache && entry.ReleaseFound && entry.Release != nil {
		relETag = entry.ReleaseETag
	}
	code, body, newETag, _ := c.doGET(latestURL, relETag)

	var picked *cachedRelease
	needListFallback := false

	switch {
	case code == http.StatusNotModified && entry.Release != nil:
		picked = entry.Release
		if !releaseHasAPK(picked) {
			needListFallback = true
		}
	case code == http.StatusOK:
		var rel ghRelease
		if json.Unmarshal(body, &rel) == nil && !rel.Draft {
			picked = convertRelease(rel)
			entry.ReleaseETag = newETag
			if !releaseHasAPK(picked) {
				needListFallback = true
			}
		} else {
			needListFallback = true
		}
	case code == http.StatusNotFound:
		needListFallback = true
	default:
		if entry.Release != nil {
			picked = entry.Release
		}
	}

	// 3. Fallback to /releases?per_page=6 if no latest release or latest lacks APK
	if needListFallback {
		listURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases?per_page=6", ownerEsc, repoEsc)
		listETag := ""
		if hasCache && entry.ReleasesETag != "" && entry.Release != nil {
			listETag = entry.ReleasesETag
		}
		lCode, lBody, lNewETag, _ := c.doGET(listURL, listETag)
		switch {
		case lCode == http.StatusNotModified && entry.Release != nil:
			if releaseHasAPK(entry.Release) || picked == nil {
				picked = entry.Release
			}
		case lCode == http.StatusOK:
			var list []ghRelease
			if json.Unmarshal(lBody, &list) == nil {
				entry.ReleasesETag = lNewETag
				if best := pickBestRelease(list); best != nil {
					cand := convertRelease(*best)
					if picked == nil || (releaseHasAPK(cand) && !releaseHasAPK(picked)) {
						picked = cand
					}
				}
			}
		}
	}

	if picked != nil {
		entry.ReleaseFound = true
		entry.Release = picked
		res.rel = picked
	} else {
		entry.ReleaseFound = false
		entry.Release = nil
	}
	entry.UpdatedAt = now.Format(time.RFC3339)
	c.setCache(job.key, entry)
	return res
}

func releaseHasAPK(r *cachedRelease) bool {
	if r == nil {
		return false
	}
	for _, a := range r.Assets {
		if strings.HasSuffix(strings.ToLower(a.Name), ".apk") {
			return true
		}
	}
	return false
}

// Scoring & Trend Helpers

func parseISO(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	return time.Time{}, false
}

func computeRadarScore(item OutputItem, now time.Time) (int, string) {
	score := 0

	// 1. Freshness (30)
	refTime, ok := parseISO(item.ReleaseDate)
	if !ok {
		refTime, ok = parseISO(item.PushedAt)
	}
	if ok {
		days := now.Sub(refTime).Hours() / 24.0
		switch {
		case days <= 7:
			score += 30
		case days <= 30:
			score += 26
		case days <= 60:
			score += 22
		case days <= 120:
			score += 17
		case days <= 210:
			score += 12
		case days <= 365:
			score += 7
		default:
			score += 2
		}
	}

	// 2. Readiness (25)
	switch {
	case item.HasAPK && !item.Prerelease:
		score += 25
	case item.HasAPK && item.Prerelease:
		score += 20
	case item.HasRelease && !item.Prerelease:
		score += 18
	case item.HasRelease:
		score += 14
	default:
		score += 6
	}

	// 3. Popularity (25)
	starPts := int(math.Round(math.Log10(float64(item.Stars+1)) * 4.5))
	if starPts > 18 {
		starPts = 18
	}
	forkPts := int(math.Round(math.Log10(float64(item.Forks+1)) * 2.3))
	if forkPts > 7 {
		forkPts = 7
	}
	score += starPts + forkPts

	// 4. Docs & quality (20)
	if len(strings.TrimSpace(item.Description)) >= 15 {
		score += 6
	}
	if item.License != "" {
		score += 6
	}
	if len(item.Topics) >= 2 {
		score += 4
	} else if len(item.Topics) == 1 {
		score += 2
	}
	if len(item.Assets) >= 2 || item.Forks >= 20 {
		score += 4
	} else if len(item.Assets) == 1 || item.Forks >= 5 {
		score += 2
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

func computeTrend(id string, currentStars int, today string, h HistoryStore) (int, int, int, string) {
	if len(h.Snapshots) <= 1 {
		return 0, 0, 0, ""
	}
	todayTime, _ := time.Parse("2006-01-02", today)
	var dates []string
	for d := range h.Snapshots {
		if d < today {
			dates = append(dates, d)
		}
	}
	if len(dates) == 0 {
		return 0, 0, 0, ""
	}
	sort.Strings(dates)

	// 24h delta: newest past snapshot within 1..3 days ago
	d24h := 0
	for i := len(dates) - 1; i >= 0; i-- {
		dt, err := time.Parse("2006-01-02", dates[i])
		if err != nil {
			continue
		}
		diffDays := int(math.Round(todayTime.Sub(dt).Hours() / 24.0))
		if diffDays >= 1 && diffDays <= 3 {
			if prev, ok := h.Snapshots[dates[i]][id]; ok && currentStars > prev {
				d24h = currentStars - prev
			}
			break
		}
	}

	// 7d delta: pick snapshot closest to 7 days ago (prefer 5..10 days), else oldest snapshot
	bestDate := ""
	bestDiff := 9999
	for _, ds := range dates {
		dt, err := time.Parse("2006-01-02", ds)
		if err != nil {
			continue
		}
		diffDays := int(math.Round(todayTime.Sub(dt).Hours() / 24.0))
		if diffDays >= 5 && diffDays <= 10 {
			dist := diffDays - 7
			if dist < 0 {
				dist = -dist
			}
			if dist < bestDiff {
				bestDiff = dist
				bestDate = ds
			}
		}
	}
	if bestDate == "" {
		bestDate = dates[0]
	}

	dt, err := time.Parse("2006-01-02", bestDate)
	deltaDays := 0
	if err == nil {
		deltaDays = int(math.Round(todayTime.Sub(dt).Hours() / 24.0))
	}
	d7d := 0
	if prev, ok := h.Snapshots[bestDate][id]; ok && currentStars > prev {
		d7d = currentStars - prev
	}

	trendLabel := ""
	switch {
	case d7d >= 100 || (d7d >= 40 && currentStars > 0 && float64(d7d)/float64(currentStars) >= 0.08):
		trendLabel = "تريند ساخن"
	case d7d >= 20:
		trendLabel = "صاعد بقوة"
	case d7d >= 5:
		trendLabel = "متصاعد"
	}
	return d24h, d7d, deltaDays, trendLabel
}

func uniqueSortedStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	var out []string
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// File I/O Helpers

func mergeHistory(a, b HistoryStore) HistoryStore {
	out := HistoryStore{Snapshots: make(map[string]map[string]int)}
	for _, src := range []HistoryStore{a, b} {
		for date, repos := range src.Snapshots {
			if out.Snapshots[date] == nil {
				out.Snapshots[date] = make(map[string]int)
			}
			for id, st := range repos {
				if cur, ok := out.Snapshots[date][id]; !ok || st > cur {
					out.Snapshots[date][id] = st
				}
			}
		}
	}
	return out
}

func pruneHistory(h *HistoryStore, now time.Time) {
	cutoff := now.AddDate(0, 0, -maxHistoryDays).Format("2006-01-02")
	for d := range h.Snapshots {
		if d < cutoff {
			delete(h.Snapshots, d)
		}
	}
}

func loadCacheAndHistory(now time.Time) CacheStore {
	cs := CacheStore{
		Version: cacheVersion,
		Entries: make(map[string]cacheEntry),
		History: HistoryStore{Snapshots: make(map[string]map[string]int)},
	}
	if b, err := os.ReadFile(cacheFile); err == nil {
		var loaded CacheStore
		if json.Unmarshal(b, &loaded) == nil {
			cs.History = mergeHistory(cs.History, loaded.History)
			if loaded.FDroid.Items != nil {
				cs.FDroid = loaded.FDroid
			}
			if loaded.Izzy.Items != nil {
				cs.Izzy = loaded.Izzy
			}
			if loaded.Version == cacheVersion && loaded.Entries != nil {
				cutoff := now.AddDate(0, 0, -maxCacheAgeDays)
				for k, v := range loaded.Entries {
					if t, ok := parseISO(v.UpdatedAt); ok && t.After(cutoff) {
						cs.Entries[k] = v
					}
				}
			}
		}
	}
	if b, err := os.ReadFile(historyFile); err == nil {
		var h HistoryStore
		if json.Unmarshal(b, &h) == nil {
			cs.History = mergeHistory(cs.History, h)
		}
	}
	pruneHistory(&cs.History, now)
	return cs
}

func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func buildRSSFeed(items []OutputItem, catLabels map[string]string, now time.Time) ([]byte, int, error) {
	var withDates []OutputItem
	for _, it := range items {
		if it.HasRelease && it.ReleaseDate != "" {
			if _, ok := parseISO(it.ReleaseDate); ok {
				withDates = append(withDates, it)
			}
		}
	}
	sort.Slice(withDates, func(i, j int) bool {
		return withDates[i].ReleaseDate > withDates[j].ReleaseDate
	})
	if len(withDates) > maxFeedItems {
		withDates = withDates[:maxFeedItems]
	}

	rssItems := make([]rssItem, 0, len(withDates))
	for _, it := range withDates {
		t, _ := parseISO(it.ReleaseDate)
		catName := ""
		if len(it.Categories) > 0 {
			catName = catLabels[it.Categories[0]]
		}
		var descParts []string
		if it.Type == "app" && it.HasAPK {
			apkLine := fmt.Sprintf("APK جاهز • %.1f MB", it.APKSizeMB)
			if len(it.APKABIs) > 0 {
				apkLine += " • " + strings.Join(it.APKABIs, ", ")
			}
			descParts = append(descParts, apkLine)
		}
		if it.StoreSource != "" {
			descParts = append(descParts, "موثّق في: "+it.StoreSource)
		}
		descParts = append(descParts, fmt.Sprintf("★ %d • Radar Score: %d/100 (%s)", it.Stars, it.RadarScore, it.ScoreLabel))
		if it.Description != "" {
			descParts = append(descParts, it.Description)
		}
		if it.ReleaseNotes != "" {
			descParts = append(descParts, "الجديد:\n"+it.ReleaseNotes)
		}
		link := it.PrimaryURL
		if !strings.HasPrefix(link, "https://") {
			link = it.HTMLURL
		}
		title := fmt.Sprintf("%s %s", it.Name, it.Tag)
		if it.HasAPK {
			title += " [APK]"
		}
		rssItems = append(rssItems, rssItem{
			Title:       title,
			Link:        link,
			GUID:        rssGUID{IsPermaLink: false, Value: it.ID + "@" + it.Tag},
			PubDate:     t.UTC().Format(time.RFC1123Z),
			Description: strings.Join(descParts, "\n\n"),
			Category:    catName,
		})
	}

	feed := rssFeed{
		Version: "2.0",
		AtomNS:  "http://www.w3.org/2005/Atom",
		Channel: rssChannel{
			Title:       "رادار المصادر المفتوحة — أحدث الإصدارات",
			Link:        siteURL,
			Description: "أحدث إصدارات تطبيقات أندرويد APK ومحركات القرآن والهندسة العكسية مفتوحة المصدر من GitHub وF-Droid وIzzyOnDroid.",
			Language:    "ar",
			LastBuild:   now.UTC().Format(time.RFC1123Z),
			AtomLink: rssAtomLink{
				Href: siteURL + feedFile,
				Rel:  "self",
				Type: "application/rss+xml",
			},
			Items: rssItems,
		},
	}

	body, err := xml.MarshalIndent(feed, "", "  ")
	if err != nil {
		return nil, 0, err
	}
	return append([]byte(xml.Header), body...), len(rssItems), nil
}

// Main

func main() {
	start := time.Now()
	now := start.UTC()
	today := now.Format("2006-01-02")

	cfgBytes, err := os.ReadFile(categoriesFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read %s: %v\n", categoriesFile, err)
		os.Exit(1)
	}
	var cfg CategoriesFile
	if err := json.Unmarshal(cfgBytes, &cfg); err != nil {
		fmt.Fprintf(os.Stderr, "invalid %s: %v\n", categoriesFile, err)
		os.Exit(1)
	}

	token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	client := &radarClient{
		http:      &http.Client{Timeout: requestTimeout + 4*time.Second},
		storeHTTP: &http.Client{Timeout: storeTimeout + 5*time.Second},
		token:     token,
		limiter:   newSearchLimiter(token != ""),
		cache:     loadCacheAndHistory(now),
	}

	// Fetch F-Droid & IzzyOnDroid indexes concurrently in background while GitHub search runs
	var storeWG sync.WaitGroup
	var fdroidCache, izzyCache storeRepoCache
	prevFDroid := client.cache.FDroid
	prevIzzy := client.cache.Izzy
	storeWG.Add(2)
	go func() {
		defer storeWG.Done()
		fdroidCache = client.fetchStoreRepo("F-Droid", fdroidIndexURL, fdroidRepoBase, fdroidPageBase, prevFDroid, now)
	}()
	go func() {
		defer storeWG.Done()
		izzyCache = client.fetchStoreRepo("IzzyOnDroid", izzyIndexURL, izzyRepoBase, izzyPageBase, prevIzzy, now)
	}()

	jobs := make(map[string]*repoJob)
	ensureJob := func(fullName string, cat CategoryConfig, isPinned bool, meta *ghRepo) {
		norm := normalizeRepoSlug(fullName)
		if norm == "" {
			return
		}
		key := strings.ToLower(norm)
		j, ok := jobs[key]
		if !ok {
			j = &repoJob{
				key:        key,
				fullName:   norm,
				pinnedCats: make(map[string]bool),
				cats:       make(map[string]CategoryConfig),
			}
			jobs[key] = j
		}
		j.cats[cat.ID] = cat
		if isPinned {
			j.pinned = true
			j.pinnedCats[cat.ID] = true
		}
		if meta != nil && j.searchMeta == nil {
			j.searchMeta = meta
		}
	}

	catLabels := make(map[string]string, len(cfg.Categories))
	outCats := make([]OutputCategory, 0, len(cfg.Categories))
	for _, cat := range cfg.Categories {
		catLabels[cat.ID] = cat.Label
		outCats = append(outCats, OutputCategory{
			ID:          cat.ID,
			Label:       cat.Label,
			Description: cat.Description,
			Type:        cat.Type,
		})
		for _, p := range cat.Pinned {
			ensureJob(p, cat, true, nil)
		}
	}

	// Search queries (deduplicated across categories)
	seenQuery := make(map[string]bool)
	for _, cat := range cfg.Categories {
		perPage := cat.MaxCheck + 8
		if perPage < 15 {
			perPage = 15
		}
		if perPage > 40 {
			perPage = 40
		}
		for _, rawQ := range cat.Queries {
			q := buildSearchQuery(rawQ, cat, now)
			qKey := strings.ToLower(q) + "|" + strconv.Itoa(perPage)
			if seenQuery[qKey] {
				continue
			}
			seenQuery[qKey] = true

			client.limiter.wait()
			searchURL := fmt.Sprintf(
				"https://api.github.com/search/repositories?q=%s&sort=updated&order=desc&per_page=%d",
				url.QueryEscape(q), perPage,
			)
			code, body, _, err := client.doGET(searchURL, "")
			if err != nil || code != http.StatusOK {
				fmt.Fprintf(os.Stderr, "search warning [%s] (%d): %v\n", rawQ, code, err)
				continue
			}
			var sr ghSearchResponse
			if json.Unmarshal(body, &sr) != nil {
				continue
			}
			added := 0
			for i := range sr.Items {
				r := sr.Items[i]
				if r.Archived || r.Fork {
					continue
				}
				rc := r
				ensureJob(r.FullName, cat, false, &rc)
				added++
				if cat.MaxCheck > 0 && added >= cat.MaxCheck {
					break
				}
			}
		}
	}

	// Parallel worker pool for ALL jobs (pinned + search results together)
	jobList := make([]*repoJob, 0, len(jobs))
	for _, j := range jobs {
		jobList = append(jobList, j)
	}

	jobsCh := make(chan *repoJob, len(jobList))
	resultsCh := make(chan jobResult, len(jobList))
	var wg sync.WaitGroup
	workers := workerCount
	if len(jobList) > 0 && len(jobList) < workers {
		workers = len(jobList)
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobsCh {
				resultsCh <- client.processJob(j, now)
			}
		}()
	}
	for _, j := range jobList {
		jobsCh <- j
	}
	close(jobsCh)
	wg.Wait()
	close(resultsCh)

	// Wait for F-Droid & IzzyOnDroid indexes and merge
	storeWG.Wait()
	client.cache.FDroid = fdroidCache
	client.cache.Izzy = izzyCache
	storeMap := mergeStoreIndexes(fdroidCache.Items, izzyCache.Items)

	// Record today's star snapshot
	if client.cache.History.Snapshots == nil {
		client.cache.History.Snapshots = make(map[string]map[string]int)
	}
	if client.cache.History.Snapshots[today] == nil {
		client.cache.History.Snapshots[today] = make(map[string]int)
	}

	var items []OutputItem
	appsCount, enginesCount, withAPKCount, pinnedCount := 0, 0, 0, 0
	released24h, released7d, risingCount, scoreSum := 0, 0, 0, 0
	storeEnriched, withScreenshots := 0, 0

	for r := range resultsCh {
		if r.err != nil || r.repo == nil {
			continue
		}
		repo := r.repo
		rel := r.rel
		id := strings.ToLower(repo.FullName)
		client.cache.History.Snapshots[today][id] = repo.Stars

		hasRelease := rel != nil
		hasAPK := releaseHasAPK(rel)
		relDate := ""
		tag := ""
		prerelease := false
		notes := ""
		primaryURL := repo.HTMLURL
		var apkSize float64
		var assets []OutputAsset
		var abis []string
		var variants []string

		if rel != nil {
			relDate = rel.PublishedAt
			tag = rel.TagName
			prerelease = rel.Prerelease
			notes = rel.Notes
			assets = rel.Assets
			if rel.HTMLURL != "" && strings.HasPrefix(rel.HTMLURL, "https://") {
				primaryURL = rel.HTMLURL
			} else {
				primaryURL = repo.HTMLURL + "/releases"
			}
			for _, a := range assets {
				if strings.HasSuffix(strings.ToLower(a.Name), ".apk") {
					if apkSize == 0 {
						primaryURL = a.URL
						apkSize = a.SizeMB
					}
					if a.ABI != "" {
						abis = append(abis, a.ABI)
					}
					if a.Variant != "" {
						variants = append(variants, a.Variant)
					}
				}
			}
		} else {
			primaryURL = repo.HTMLURL + "/releases"
		}

		// Filter matching categories
		var matchedCats []string
		itemType := "engine"
		for cid, cat := range r.job.cats {
			isPinnedHere := r.job.pinnedCats[cid]
			if !isPinnedHere {
				if repo.Stars < cat.MinStars {
					continue
				}
				ref, ok := parseISO(relDate)
				if !ok {
					ref, ok = parseISO(repo.PushedAt)
				}
				if cat.DaysActive > 0 && ok && now.Sub(ref).Hours()/24.0 > float64(cat.DaysActive) {
					continue
				}
			}
			if cat.RequireAPK && !hasAPK {
				continue
			}
			matchedCats = append(matchedCats, cid)
			if cat.Type == "app" && hasAPK {
				itemType = "app"
			}
		}
		if len(matchedCats) == 0 {
			continue
		}
		sort.Strings(matchedCats)

		actRef, ok := parseISO(relDate)
		if !ok {
			actRef, ok = parseISO(repo.PushedAt)
		}
		actStatus := "steady"
		if ok {
			days := now.Sub(actRef).Hours() / 24.0
			if days <= 30 {
				actStatus = "hot"
			} else if days <= 120 {
				actStatus = "active"
			}
		}

		isNew24h := false
		if hasRelease {
			if rt, ok := parseISO(relDate); ok {
				age := now.Sub(rt)
				if age >= 0 && age <= 24*time.Hour {
					isNew24h = true
					released24h++
				}
				if age >= 0 && age <= 7*24*time.Hour {
					released7d++
				}
			}
		}

		owner := strings.Split(repo.FullName, "/")[0]
		license := ""
		if repo.License != nil && repo.License.SPDXID != "" && repo.License.SPDXID != "NOASSERTION" {
			license = repo.License.SPDXID
		}
		topics := repo.Topics
		if len(topics) > 8 {
			topics = topics[:8]
		}
		if assets == nil {
			assets = []OutputAsset{}
		}
		if topics == nil {
			topics = []string{}
		}

		s24, s7, dDays, tLabel := computeTrend(id, repo.Stars, today, client.cache.History)
		if tLabel != "" {
			risingCount++
		}

		it := OutputItem{
			ID:             id,
			Name:           repo.Name,
			FullName:       repo.FullName,
			Owner:          owner,
			Description:    strings.TrimSpace(repo.Description),
			HTMLURL:        repo.HTMLURL,
			PrimaryURL:     primaryURL,
			Type:           itemType,
			HasRelease:     hasRelease,
			HasAPK:         hasAPK,
			Pinned:         r.job.pinned,
			Stars:          repo.Stars,
			Stars24h:       s24,
			Stars7d:        s7,
			StarsDeltaDays: dDays,
			TrendLabel:     tLabel,
			IsNew24h:       isNew24h,
			Forks:          repo.Forks,
			OpenIssues:     repo.OpenIssues,
			Language:       repo.Language,
			License:        license,
			Topics:         topics,
			Categories:     matchedCats,
			Tag:            tag,
			ReleaseDate:    relDate,
			ReleaseNotes:   notes,
			PushedAt:       repo.PushedAt,
			ActivityStatus: actStatus,
			Prerelease:     prerelease,
			APKSizeMB:      apkSize,
			APKABIs:        uniqueSortedStrings(abis),
			APKVariants:    uniqueSortedStrings(variants),
			Assets:         assets,
		}

		if sm, ok := storeMap[id]; ok {
			it.PackageName = sm.PackageName
			it.IconURL = sm.IconURL
			it.Screenshots = sm.Screenshots
			it.StoreSource = sm.StoreSource
			it.StoreURL = sm.StoreURL
			it.AntiFeatures = sm.AntiFeatures
			storeEnriched++
			if len(sm.Screenshots) > 0 {
				withScreenshots++
			}
		}

		it.RadarScore, it.ScoreLabel = computeRadarScore(it, now)
		items = append(items, it)

		scoreSum += it.RadarScore
		if it.Type == "app" {
			appsCount++
		} else {
			enginesCount++
		}
		if it.HasAPK {
			withAPKCount++
		}
		if it.Pinned {
			pinnedCount++
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Pinned != items[j].Pinned {
			return items[i].Pinned
		}
		if items[i].RadarScore != items[j].RadarScore {
			return items[i].RadarScore > items[j].RadarScore
		}
		if items[i].Stars != items[j].Stars {
			return items[i].Stars > items[j].Stars
		}
		return items[i].ReleaseDate > items[j].ReleaseDate
	})

	// Safety guard: never wipe existing apps.json with near-empty transient failure
	if len(items) < 10 {
		if _, statErr := os.Stat(outputFile); statErr == nil {
			fmt.Fprintf(os.Stderr, "aborting overwrite: only %d items fetched\n", len(items))
			os.Exit(1)
		}
	}

	avgScore := 0.0
	if len(items) > 0 {
		avgScore = math.Round((float64(scoreSum)/float64(len(items)))*10) / 10
	}

	// Build RSS 2.0 feed.xml
	feedBytes, feedCount, err := buildRSSFeed(items, catLabels, now)
	if err != nil {
		fmt.Fprintf(os.Stderr, "feed warning: %v\n", err)
	} else if err := writeFileAtomic(feedFile, feedBytes); err != nil {
		fmt.Fprintf(os.Stderr, "failed writing %s: %v\n", feedFile, err)
	}

	// Persist history.json and .radar-cache.json
	client.cache.History.UpdatedAt = now.Format(time.RFC3339)
	pruneHistory(&client.cache.History, now)
	if hb, err := json.Marshal(client.cache.History); err == nil {
		_ = writeFileAtomic(historyFile, hb)
	}
	client.cache.Version = cacheVersion
	if cb, err := json.Marshal(client.cache); err == nil {
		_ = writeFileAtomic(cacheFile, cb)
	}

	stats := OutputStats{
		Total:           len(items),
		AppsCount:       appsCount,
		EnginesCount:    enginesCount,
		WithAPKCount:    withAPKCount,
		PinnedCount:     pinnedCount,
		Released24h:     released24h,
		Released7d:      released7d,
		RisingCount:     risingCount,
		HistoryDays:     len(client.cache.History.Snapshots),
		CategoriesCount: len(outCats),
		FeedItems:       feedCount,
		StoreEnriched:   storeEnriched,
		WithScreenshots: withScreenshots,
		ETagHits:        client.etagHits.Load(),
		APICalls:        client.apiCalls.Load(),
		DurationMs:      time.Since(start).Milliseconds(),
		AvgScore:        avgScore,
	}

	out := RadarOutput{
		SchemaVersion: schemaVersion,
		GeneratedAt:   now.Format(time.RFC3339),
		Engine:        engineVersion,
		FeedURL:       siteURL + feedFile,
		Stats:         stats,
		Categories:    outCats,
		Apps:          items,
	}

	outBytes, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal failed: %v\n", err)
		os.Exit(1)
	}
	if err := writeFileAtomic(outputFile, outBytes); err != nil {
		fmt.Fprintf(os.Stderr, "failed writing %s: %v\n", outputFile, err)
		os.Exit(1)
	}

	fmt.Printf(
		"Saved %d items (%d apps, %d engines, %d store-enriched, %d with screenshots, %d 24h, %d rising, avg %.1f) in %dms | API: %d | 304: %d | Feed: %d\n",
		stats.Total, stats.AppsCount, stats.EnginesCount, stats.StoreEnriched, stats.WithScreenshots,
		stats.Released24h, stats.RisingCount, stats.AvgScore, stats.DurationMs, stats.APICalls, stats.ETagHits, stats.FeedItems,
	)
}
