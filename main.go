package main

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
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
	engineVersion      = "go-radar/13.0"
	schemaVersion      = 9
	cacheVersion       = 13
	searchIndexVersion = "2.0.0-hybrid-bm25"
	categoriesFile     = "categories.json"
	outputFile         = "apps.json"
	cacheFile          = ".radar-cache.json"
	historyFile        = "history.json"
	pendingReviewFile  = "pending_review.json"
	feedFile           = "feed.xml"
	siteURL            = "https://ahmedx512.github.io/android-radar/"
	fdroidIndexURL     = "https://f-droid.org/repo/index-v2.json"
	fdroidRepoBase     = "https://f-droid.org/repo"
	fdroidPageBase     = "https://f-droid.org/packages/"
	izzyIndexURL       = "https://apt.izzysoft.de/fdroid/repo/index-v2.json"
	izzyRepoBase       = "https://apt.izzysoft.de/fdroid/repo"
	izzyPageBase       = "https://apt.izzysoft.de/fdroid/index/apk/"
	workerCount        = 16
	maxCacheAgeDays    = 30
	maxHistoryDays     = 95
	maxFeedItems       = 40
	maxScreenshots     = 6
	maxPendingItems    = 120
	requestTimeout     = 18 * time.Second
	storeTimeout       = 50 * time.Second
	maxBodyBytes       = 6 << 20
	maxStoreBytes      = 128 << 20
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
	reSHA256Line  = regexp.MustCompile(`(?i)\b([0-9a-f]{64})\b`)
)

// Config & Taxonomy Structs

type GroupConfig struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	LabelEN string `json:"label_en,omitempty"`
}

type SubcategoryConfig struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Keywords []string `json:"keywords"`
}

type CategoriesFile struct {
	SchemaVersion int              `json:"schema_version,omitempty"`
	Groups        []GroupConfig    `json:"groups,omitempty"`
	Categories    []CategoryConfig `json:"categories"`
}

type CategoryConfig struct {
	ID            string              `json:"id"`
	GroupID       string              `json:"group_id,omitempty"`
	GroupLabel    string              `json:"group_label,omitempty"`
	Label            string              `json:"label"`
	LabelEN          string              `json:"label_en,omitempty"`
	Description      string              `json:"description"`
	FDroidCategories []string            `json:"fdroid_categories,omitempty"`
	Keywords         []string            `json:"keywords,omitempty"`
	Type          string              `json:"type"`
	RequireAPK    bool                `json:"require_apk"`
	DaysActive    int                 `json:"days_active"`
	MinStars      int                 `json:"min_stars"`
	MaxCheck      int                 `json:"max_check"`
	Subcategories []SubcategoryConfig `json:"subcategories,omitempty"`
	Queries       []string            `json:"queries"`
	Pinned        []string            `json:"pinned"`
}

type OutputSubcategory struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type OutputCategory struct {
	ID            string              `json:"id"`
	GroupID       string              `json:"group_id,omitempty"`
	GroupLabel    string              `json:"group_label,omitempty"`
	Label         string              `json:"label"`
	LabelEN       string              `json:"label_en,omitempty"`
	Description   string              `json:"description"`
	Type          string              `json:"type"`
	Subcategories []OutputSubcategory `json:"subcategories,omitempty"`
}

// Output Data Structs

type OutputAsset struct {
	Name    string  `json:"name"`
	URL     string  `json:"url"`
	SizeMB  float64 `json:"size_mb"`
	ABI     string  `json:"abi,omitempty"`
	Variant string  `json:"variant,omitempty"`
	SHA256  string  `json:"sha256,omitempty"`
}

type ScoreBreakdown struct {
	Maintenance        int `json:"maintenance"`
	ReleaseReliability int `json:"release_reliability"`
	InstallReadiness   int `json:"install_readiness"`
	Documentation      int `json:"documentation"`
	Community          int `json:"community"`
	Popularity         int `json:"popularity"`
	Privacy            int `json:"privacy"`
}

type OutputItem struct {
	ID                  string         `json:"id"`
	GitHubID            int64          `json:"github_id,omitempty"`
	Name                string         `json:"name"`
	FullName            string         `json:"full_name"`
	Owner               string         `json:"owner"`
	Description         string         `json:"description"`
	HTMLURL             string         `json:"html_url"`
	Homepage            string         `json:"homepage,omitempty"`
	PrimaryURL          string         `json:"primary_url"`
	Type                string         `json:"type"`
	HasRelease          bool           `json:"has_release"`
	HasAPK              bool           `json:"has_apk"`
	Pinned              bool           `json:"pinned"`
	Stars               int            `json:"stars"`
	Stars24h            *int           `json:"stars_24h"`
	Stars24hDays        int            `json:"stars_24h_days,omitempty"`
	Stars7d             *int           `json:"stars_7d"`
	Stars30d            int            `json:"stars_30d,omitempty"`
	Stars90d            int            `json:"stars_90d,omitempty"`
	StarsDeltaDays      int            `json:"stars_delta_days"`
	TrendStatus         string         `json:"trend_status,omitempty"`
	TrendLabel          *string        `json:"trend_label"`
	IsNew24h            bool           `json:"is_new_24h"`
	Forks               int            `json:"forks"`
	OpenIssues          int            `json:"open_issues"`
	Language            string         `json:"language"`
	License             string         `json:"license"`
	Topics              []string       `json:"topics"`
	Categories          []string       `json:"categories"`
	Subcategories       []string       `json:"subcategories,omitempty"`
	Tag                 string         `json:"tag"`
	ReleaseChannel      string         `json:"release_channel,omitempty"`
	ReleaseDate         string         `json:"release_date"`
	ReleaseNotes        string         `json:"release_notes,omitempty"`
	PushedAt            string         `json:"pushed_at"`
	CreatedAt           string         `json:"created_at,omitempty"`
	LastCheckedAt       string         `json:"last_checked_at,omitempty"`
	LastSuccessfulCheck string         `json:"last_successful_check,omitempty"`
	CheckStatus         string         `json:"check_status,omitempty"`
	DataFreshness       string         `json:"data_freshness,omitempty"`
	AssetRemovedAlert   bool           `json:"asset_removed_alert,omitempty"`
	ActivityStatus      string         `json:"activity_status"`
	HealthLabel         string         `json:"health_label,omitempty"`
	Prerelease          bool           `json:"prerelease"`
	APKSizeMB           float64        `json:"apk_size_mb"`
	APKSource           string         `json:"apk_source,omitempty"`
	APKABIs             []string       `json:"apk_abis,omitempty"`
	APKVariants         []string       `json:"apk_variants,omitempty"`
	PrimarySHA256       string         `json:"primary_sha256,omitempty"`
	SignatureStatus     string         `json:"signature_status,omitempty"`
	MinSDK              int            `json:"min_sdk,omitempty"`
	TargetSDK           int            `json:"target_sdk,omitempty"`
	Assets              []OutputAsset  `json:"assets"`
	RadarScore          int            `json:"radar_score"`
	ScoreLabel          string         `json:"score_label"`
	ScoreBreakdown      ScoreBreakdown `json:"score_breakdown"`
	SourceForge         string         `json:"source_forge,omitempty"`
	PackageName         string         `json:"package_name,omitempty"`
	IconURL             string         `json:"icon_url,omitempty"`
	Screenshots         []string       `json:"screenshots,omitempty"`
	VisualSource        string         `json:"visual_source,omitempty"`
	StoreSource         string         `json:"store_source,omitempty"`
	StoreURL            string         `json:"store_url,omitempty"`
	AntiFeatures        []string       `json:"anti_features,omitempty"`
	Permissions         []string       `json:"permissions,omitempty"`
	SensitivePerms      []string       `json:"sensitive_perms,omitempty"`
	NoInternetVerified  bool           `json:"no_internet_verified,omitempty"`
	APKInspected        bool           `json:"apk_inspected,omitempty"`
	CertSHA256          string         `json:"cert_sha256,omitempty"`
	CertSubject         string         `json:"cert_subject,omitempty"`
	SignatureChanged    bool           `json:"signature_changed_alert,omitempty"`
	Slug                string               `json:"slug,omitempty"`
	StaticURL           string               `json:"static_url,omitempty"`
	StaticURLEN         string               `json:"static_url_en,omitempty"`
	VersionName         string               `json:"version_name,omitempty"`
	VersionCode         int64                `json:"version_code,omitempty"`
	ScoringProfile      string               `json:"scoring_profile,omitempty"`
	ScoreExplanation    *ScoreExplanation    `json:"score_explanation,omitempty"`
	DataConfidence      int                  `json:"data_confidence"`
	SourceConfidence    SourceConfidence     `json:"source_confidence"`
	IntegrityStatus     string               `json:"integrity_status,omitempty"`
	IntegrityWarnings   []IntegrityWarning   `json:"integrity_warnings,omitempty"`
	PermissionDetails   []PermissionDetail   `json:"permission_details,omitempty"`
	AddedPerms          []string             `json:"added_perms,omitempty"`
	RemovedPerms        []string             `json:"removed_perms,omitempty"`
	PackageChanged      bool                 `json:"package_changed_alert,omitempty"`
	ChannelRegression   bool                 `json:"channel_regression_alert,omitempty"`
	PrevTag             string               `json:"prev_tag,omitempty"`
	PrevAPKSizeMB       float64              `json:"prev_apk_size_mb,omitempty"`
	SizeJumpPct         int                  `json:"size_jump_pct,omitempty"`
	ReleaseHistory      []ReleaseHistoryItem `json:"release_history,omitempty"`
	ExodusStatus        string               `json:"exodus_status,omitempty"`
	TrackersCount       int                  `json:"trackers_count"`
	Trackers            []string             `json:"trackers,omitempty"`
	ExodusURL           string               `json:"exodus_url,omitempty"`
	AlternativeTo       []string             `json:"alternative_to,omitempty"`
	DiscoveryTags       []string             `json:"discovery_tags,omitempty"`
	Closed90            int                  `json:"closed_90,omitempty"`
	Opened90            int                  `json:"opened_90,omitempty"`
	TechStack                string               `json:"tech_stack,omitempty"`
	RuntimeBadges            []string             `json:"runtime_badges,omitempty"`
	SigScheme                string               `json:"sig_scheme,omitempty"`
	PrimaryCategory          string               `json:"primary_category,omitempty"`
	SecondaryCategories      []string             `json:"secondary_categories,omitempty"`
	ClassificationConfidence float64              `json:"classification_confidence,omitempty"`
	MaintenanceStatus        string               `json:"maintenance_status,omitempty"`
	DistributionSources      []string             `json:"distribution_sources,omitempty"`
	SourceRepositories       []string             `json:"source_repositories,omitempty"`
	SourceConflicts          []SourceConflict           `json:"source_conflicts,omitempty"`
	DisplayName              string                     `json:"display_name,omitempty"`
	StoreTitle               string                     `json:"store_title,omitempty"`
	VersionReliable          bool                       `json:"version_reliable"`
	HashSource               string                     `json:"hash_source,omitempty"`
	ChecksumMatched          bool                       `json:"checksum_matched,omitempty"`
	IntegrityLabelAR         string                     `json:"integrity_label_ar,omitempty"`
	IntegrityLabelEN         string                     `json:"integrity_label_en,omitempty"`
	CertHistory              []CertHistoryEntry         `json:"cert_history,omitempty"`
	Provenance               map[string]FieldProvenance `json:"provenance,omitempty"`
	ContributorsCount        int                        `json:"contributors_count,omitempty"`
	BadgeURL                 string                     `json:"badge_url,omitempty"`
	FeedURL                  string                     `json:"feed_url,omitempty"`
	APIURL                   string                     `json:"api_url,omitempty"`
	OGImageURL               string                     `json:"og_image_url,omitempty"`
}

type FreshnessDist struct {
	Fresh      int `json:"fresh"`
	NeedsCheck int `json:"needs_check"`
	Stale      int `json:"stale"`
	Error      int `json:"error"`
}

type OutputStats struct {
	Total              int           `json:"total"`
	AppsCount          int           `json:"apps_count"`
	EnginesCount       int           `json:"engines_count"`
	WithAPKCount       int           `json:"with_apk_count"`
	PinnedCount        int           `json:"pinned_count"`
	Released24h        int           `json:"released_24h"`
	Released7d         int           `json:"released_7d"`
	RisingCount        int           `json:"rising_count"`
	HistoryDays        int           `json:"history_days"`
	CategoriesCount    int           `json:"categories_count"`
	FeedItems          int           `json:"feed_items"`
	StoreEnriched      int           `json:"store_enriched"`
	VisualEnriched     int           `json:"visual_enriched"`
	WithScreenshots    int           `json:"with_screenshots"`
	APKInspectedCount  int           `json:"apk_inspected_count"`
	NoInternetCount    int           `json:"no_internet_count"`
	ExternalForgeCount int           `json:"external_forge_count"`
	CertAlertCount     int           `json:"cert_alert_count"`
	StaticPages            int           `json:"static_pages"`
	AlternativePages       int           `json:"alternative_pages"`
	ObtainiumPacks         int           `json:"obtainium_packs"`
	ExodusCheckedCount     int           `json:"exodus_checked_count"`
	TrackerFreeCount       int           `json:"tracker_free_count"`
	IntegrityWarningsCount int                `json:"integrity_warnings_count"`
	ActiveCount            int                `json:"active_count"`
	LowActivityCount       int                `json:"low_activity_count"`
	ArchivedCount          int                `json:"archived_count"`
	UnknownMaintCount      int                `json:"unknown_maint_count"`
	ShardsCount            int                `json:"shards_count"`
	ConflictsCount         int                `json:"conflicts_count"`
	QuarantinedCount       int                `json:"quarantined_count"`
	QuarantineReasons      map[string]int     `json:"quarantine_reasons,omitempty"`
	Metrics                RunMetrics         `json:"metrics"`
	Adapters               []AdapterRunReport `json:"adapters,omitempty"`
	FailedChecks       int           `json:"failed_checks"`
	PendingDiscoveries int           `json:"pending_discoveries"`
	Freshness          FreshnessDist `json:"freshness_dist"`
	RateLimitRemaining int           `json:"rate_limit_remaining"`
	SearchIndexVersion string        `json:"search_index_version"`
	ETagHits           int64         `json:"etag_hits"`
	APICalls           int64         `json:"api_calls"`
	DurationMs         int64         `json:"duration_ms"`
	AvgScore           float64       `json:"avg_score"`
}

type RadarOutput struct {
	SchemaVersion int              `json:"schema_version"`
	GeneratedAt   string           `json:"generated_at"`
	Engine        string           `json:"engine"`
	FeedURL          string             `json:"feed_url"`
	ShardsManifest   string             `json:"shards_manifest,omitempty"`
	IndexMinURL      string             `json:"index_min_url,omitempty"`
	StatusURL        string             `json:"status_url,omitempty"`
	DigestURL        string             `json:"digest_url,omitempty"`
	AppOfTheWeek     *AppOfTheWeek      `json:"app_of_the_week,omitempty"`
	Stats            OutputStats        `json:"stats"`
	CategoryCoverage []CategoryCoverage `json:"category_coverage,omitempty"`
	Groups        []GroupConfig    `json:"groups,omitempty"`
	Categories    []OutputCategory `json:"categories"`
	Apps          []OutputItem     `json:"apps"`
}

type DiscoveryCandidate struct {
	FullName    string   `json:"full_name"`
	GitHubID    int64    `json:"github_id,omitempty"`
	HTMLURL     string   `json:"html_url"`
	Description string   `json:"description,omitempty"`
	Stars       int      `json:"stars"`
	License     string   `json:"license,omitempty"`
	HasAPK      bool     `json:"has_apk"`
	Categories  []string `json:"categories"`
	Reason      string   `json:"reason"`
	Status      string   `json:"status"`
	CheckedAt   string   `json:"checked_at"`
}

type PendingReviewOutput struct {
	GeneratedAt string               `json:"generated_at"`
	Engine      string               `json:"engine"`
	Count       int                  `json:"count"`
	Candidates  []DiscoveryCandidate `json:"candidates"`
}

// GitHub API Structs

type ghLicense struct {
	SPDXID string `json:"spdx_id"`
}

type ghRepo struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	FullName    string     `json:"full_name"`
	Description string     `json:"description"`
	HTMLURL     string     `json:"html_url"`
	Homepage    string     `json:"homepage"`
	Archived    bool       `json:"archived"`
	Fork        bool       `json:"fork"`
	Stars       int        `json:"stargazers_count"`
	Forks       int        `json:"forks_count"`
	OpenIssues  int        `json:"open_issues_count"`
	Language    string     `json:"language"`
	License     *ghLicense `json:"license"`
	Topics      []string   `json:"topics"`
	PushedAt    string     `json:"pushed_at"`
	CreatedAt   string     `json:"created_at"`
}

type ghSearchResponse struct {
	Items []ghRepo `json:"items"`
}

type ghAsset struct {
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	DownloadURL string `json:"browser_download_url"`
	Digest      string `json:"digest"`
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

type fdroidUsesSDK struct {
	MinSDKVersion    int `json:"minSdkVersion"`
	TargetSDKVersion int `json:"targetSdkVersion"`
}

type fdroidManifest struct {
	VersionCode int64          `json:"versionCode"`
	UsesSDK     *fdroidUsesSDK `json:"usesSdk"`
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
	MinSDK       int      `json:"min_sdk,omitempty"`
	TargetSDK    int      `json:"target_sdk,omitempty"`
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
	BodySHA256  string        `json:"body_sha256,omitempty"`
	Assets      []OutputAsset `json:"assets"`
}

type cacheEntry struct {
	UpdatedAt           string         `json:"updated_at"`
	LastSuccessfulCheck string         `json:"last_successful_check,omitempty"`
	RepoETag            string         `json:"repo_etag,omitempty"`
	Repo                *ghRepo        `json:"repo,omitempty"`
	ReleaseETag         string         `json:"release_etag,omitempty"`
	ReleasesETag        string         `json:"releases_etag,omitempty"`
	ReleaseFound        bool           `json:"release_found"`
	HadAPKPrev          bool              `json:"had_apk_prev,omitempty"`
	Release             *cachedRelease    `json:"release,omitempty"`
	APKInspect          *APKInspectResult `json:"apk_inspect,omitempty"`
	PrevCertSHA256      string               `json:"prev_cert_sha256,omitempty"`
	CertHistory         []CertHistoryEntry   `json:"cert_history,omitempty"`
	NextCheckAt         string               `json:"next_check_at,omitempty"`
	PrevPackageName     string               `json:"prev_package_name,omitempty"`
	PrevPerms           []string             `json:"prev_perms,omitempty"`
	PrevTag             string               `json:"prev_tag,omitempty"`
	PrevAPKSizeMB       float64              `json:"prev_apk_size_mb,omitempty"`
	PrevPrerelease      bool                 `json:"prev_prerelease,omitempty"`
	HasPrevReleaseMeta  bool                 `json:"has_prev_release_meta,omitempty"`
	ReleaseHistory      []ReleaseHistoryItem `json:"release_history,omitempty"`
	Exodus              *ExodusCache         `json:"exodus,omitempty"`
	IssueStats          *IssueStatsCache     `json:"issue_stats,omitempty"`
	Visual              *VisualCache         `json:"visual,omitempty"`
}

type HistoryStore struct {
	UpdatedAt string                    `json:"updated_at"`
	Snapshots map[string]map[string]int `json:"snapshots"`
}

type CacheStore struct {
	Version int                   `json:"version"`
	Entries map[string]cacheEntry `json:"entries"`
	History HistoryStore          `json:"history"`
	FDroid            storeRepoCache        `json:"fdroid"`
	Izzy              storeRepoCache        `json:"izzy"`
	FDroidFull        FullStoreCache        `json:"fdroid_full"`
	FDroidArchiveFull FullStoreCache        `json:"fdroid_archive_full"`
	IzzyFull          FullStoreCache        `json:"izzy_full"`
	PrevCatCounts     map[string]int        `json:"prev_cat_counts,omitempty"`
	QuarantineSeen    map[string]string     `json:"quarantine_first_seen,omitempty"`
	LastRunIDs        []string              `json:"last_run_ids,omitempty"`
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
		maxMin = 28
		minGap = 220 * time.Millisecond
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
	http          *http.Client
	storeHTTP     *http.Client
	token         string
	limiter       *searchLimiter
	cacheMu       sync.Mutex
	cache         CacheStore
	apiCalls      atomic.Int64
	etagHits      atomic.Int64
	rateRemaining atomic.Int64
	apkBudget     atomic.Int64
	visualBudget  atomic.Int64
	exodusBudget  atomic.Int64
	issueBudget   atomic.Int64
	ghBreaker     *CircuitBreaker
	exodusBreaker *CircuitBreaker
	flags         FeatureFlags
	overrides     OverridesFile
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
	if c.ghBreaker != nil && !c.ghBreaker.Allow() {
		return 0, nil, "", errors.New("github circuit breaker open")
	}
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

		if remStr := strings.TrimSpace(resp.Header.Get("X-RateLimit-Remaining")); remStr != "" {
			if rem, convErr := strconv.ParseInt(remStr, 10, 64); convErr == nil {
				c.rateRemaining.Store(rem)
			}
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
			if c.ghBreaker != nil {
				c.ghBreaker.RecordSuccess(0, true)
			}
			return resp.StatusCode, nil, etag, nil
		}

		if resp.StatusCode == http.StatusTooManyRequests || (resp.StatusCode == http.StatusForbidden && strings.Contains(strings.ToLower(string(body)), "rate limit")) {
			wait := parseRetryDelay(resp.Header, jitteredBackoff(2*time.Second, attempt))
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

		if c.ghBreaker != nil {
			if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
				c.ghBreaker.RecordFailure(0, fmt.Sprintf("HTTP %d", resp.StatusCode))
			} else {
				c.ghBreaker.RecordSuccess(0, false)
			}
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

func extractLatestVersionMeta(versions map[string]fdroidVersion) ([]string, int, int) {
	if len(versions) == 0 {
		return nil, 0, 0
	}
	var best *fdroidVersion
	for _, v := range versions {
		vc := v
		if best == nil || vc.Added > best.Added || (vc.Added == best.Added && vc.Manifest.VersionCode > best.Manifest.VersionCode) {
			best = &vc
		}
	}
	if best == nil {
		return nil, 0, 0
	}
	var af []string
	if len(best.AntiFeatures) > 0 {
		keys := make([]string, 0, len(best.AntiFeatures))
		for k := range best.AntiFeatures {
			if strings.TrimSpace(k) != "" {
				keys = append(keys, k)
			}
		}
		af = uniqueSortedStrings(keys)
	}
	minSDK, targetSDK := 0, 0
	if best.Manifest.UsesSDK != nil {
		minSDK = best.Manifest.UsesSDK.MinSDKVersion
		targetSDK = best.Manifest.UsesSDK.TargetSDKVersion
	}
	return af, minSDK, targetSDK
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
	if cur.MinSDK > 0 {
		curScore++
	}
	candScore := len(cand.Screenshots)
	if cand.IconURL != "" {
		candScore += 3
	}
	if cand.MinSDK > 0 {
		candScore++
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
		slug := extractStoreRepoKey(pkg.Metadata.SourceCode, pkg.Metadata.IssueTracker, pkg.Metadata.WebSite)
		if slug == "" {
			continue
		}
		af, minSDK, targetSDK := extractLatestVersionMeta(pkg.Versions)
		meta := storeMeta{
			PackageName:  pkgName,
			IconURL:      pickLocalizedIcon(pkg.Metadata.Icon, repoBase),
			Screenshots:  pickScreenshots(pkg.Metadata.Screenshots, repoBase),
			StoreSource:  name,
			StoreURL:     pageBase + url.PathEscape(pkgName),
			AntiFeatures: af,
			MinSDK:       minSDK,
			TargetSDK:    targetSDK,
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
			if combined.MinSDK == 0 {
				combined.MinSDK = im.MinSDK
			}
			if combined.TargetSDK == 0 {
				combined.TargetSDK = im.TargetSDK
			}
			merged[slug] = combined
		} else {
			merged[slug] = fm
		}
	}
	return merged
}

// Job Processing & Update Intelligence

type repoJob struct {
	key        string
	forge      string
	fullName   string
	pinned     bool
	pinnedCats map[string]bool
	cats       map[string]CategoryConfig
	searchMeta *ghRepo
}

type jobResult struct {
	job                 *repoJob
	repo                *ghRepo
	rel                 *cachedRelease
	checkStatus         string
	lastSuccessfulCheck string
	assetRemovedAlert   bool
	err                 error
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

func sanitizeHTTPS(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "https://") {
		return s
	}
	return ""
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
		strings.Contains(low, "no-google"), strings.Contains(low, "nogoogle"),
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

func parseAssetDigest(digest string) string {
	d := strings.TrimSpace(strings.ToLower(digest))
	if strings.HasPrefix(d, "sha256:") {
		h := strings.TrimPrefix(d, "sha256:")
		if len(h) == 64 {
			return h
		}
	}
	return ""
}

func extractBodySHA256(body string) string {
	for _, line := range strings.Split(body, "\n") {
		low := strings.ToLower(line)
		if strings.Contains(low, "sha256") || strings.Contains(low, "sha-256") {
			if m := reSHA256Line.FindStringSubmatch(line); len(m) >= 2 {
				return strings.ToLower(m[1])
			}
		}
	}
	return ""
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
		sha := parseAssetDigest(a.Digest)
		if strings.HasSuffix(strings.ToLower(a.Name), ".apk") {
			abi, variant := detectAPKMeta(a.Name)
			apks = append(apks, OutputAsset{
				Name:    a.Name,
				URL:     a.DownloadURL,
				SizeMB:  sizeMB,
				ABI:     abi,
				Variant: variant,
				SHA256:  sha,
			})
		} else if len(others) < 6 {
			others = append(others, OutputAsset{
				Name:   a.Name,
				URL:    a.DownloadURL,
				SizeMB: sizeMB,
				SHA256: sha,
			})
		}
	}
	apks = selectBestAPKAssets(apks, nil)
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
		BodySHA256:  extractBodySHA256(rel.Body),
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

func classifyDataFreshness(checkStatus, lastSuccessISO string, now time.Time) string {
	if checkStatus == "error" || checkStatus == "rate_limited" {
		if t, ok := parseISO(lastSuccessISO); ok && now.Sub(t).Hours() <= 72 {
			return "needs_check"
		}
		return "error"
	}
	if checkStatus == "cached_fallback" {
		if t, ok := parseISO(lastSuccessISO); ok {
			hrs := now.Sub(t).Hours()
			if hrs <= 24 {
				return "needs_check"
			}
			return "stale"
		}
		return "stale"
	}
	t, ok := parseISO(lastSuccessISO)
	if !ok {
		return "stale"
	}
	hrs := now.Sub(t).Hours()
	switch {
	case hrs <= 24:
		return "fresh"
	case hrs <= 72:
		return "needs_check"
	default:
		return "stale"
	}
}

func (c *radarClient) processJob(job *repoJob, now time.Time) jobResult {
	nowISO := now.Format(time.RFC3339)
	res := jobResult{job: job, checkStatus: "ok"}
	entry, hasCache := c.getCache(job.key)
	if !shouldRefreshJob(job, entry, hasCache, now, c.flags.Enabled("tiered_refresh")) {
		res.repo = entry.Repo
		res.rel = entry.Release
		res.lastSuccessfulCheck = entry.LastSuccessfulCheck
		res.checkStatus = "ok"
		return res
	}
	parts := strings.Split(job.fullName, "/")
	if len(parts) != 2 {
		res.checkStatus = "error"
		res.err = errors.New("invalid repo slug")
		return res
	}
	ownerEsc := url.PathEscape(parts[0])
	repoEsc := url.PathEscape(parts[1])

	repoCheckedOK := false
	// 1. Repo metadata
	if job.searchMeta != nil {
		res.repo = job.searchMeta
		entry.Repo = job.searchMeta
		repoCheckedOK = true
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
			repoCheckedOK = true
		case code == http.StatusOK:
			var r ghRepo
			if jsonErr := json.Unmarshal(body, &r); jsonErr != nil {
				res.checkStatus = "error"
				res.err = jsonErr
				return res
			}
			res.repo = &r
			entry.Repo = &r
			entry.RepoETag = newETag
			repoCheckedOK = true
		case code == http.StatusNotFound:
			res.checkStatus = "error"
			res.err = errors.New("repo not found")
			return res
		case entry.Repo != nil:
			res.repo = entry.Repo
			res.checkStatus = "cached_fallback"
		default:
			res.checkStatus = "error"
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
	relCheckedOK := false

	switch {
	case code == http.StatusNotModified && entry.Release != nil:
		picked = entry.Release
		relCheckedOK = true
		if !releaseHasAPK(picked) {
			needListFallback = true
		}
	case code == http.StatusOK:
		var rel ghRelease
		if json.Unmarshal(body, &rel) == nil && !rel.Draft {
			picked = convertRelease(rel)
			entry.ReleaseETag = newETag
			relCheckedOK = true
			if !releaseHasAPK(picked) {
				needListFallback = true
			}
		} else {
			needListFallback = true
		}
	case code == http.StatusNotFound:
		relCheckedOK = true
		needListFallback = true
	default:
		if entry.Release != nil {
			picked = entry.Release
			res.checkStatus = "cached_fallback"
		} else {
			res.checkStatus = "rate_limited"
		}
	}

	// 3. Fallback to /releases?per_page=6 (never replace stable APK with prerelease!)
	if needListFallback {
		listURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases?per_page=6", ownerEsc, repoEsc)
		listETag := ""
		if hasCache && entry.ReleasesETag != "" && entry.Release != nil {
			listETag = entry.ReleasesETag
		}
		lCode, lBody, lNewETag, _ := c.doGET(listURL, listETag)
		switch {
		case lCode == http.StatusNotModified && entry.Release != nil:
			relCheckedOK = true
			if releaseHasAPK(entry.Release) || picked == nil {
				picked = entry.Release
			}
		case lCode == http.StatusOK:
			relCheckedOK = true
			var list []ghRelease
			if json.Unmarshal(lBody, &list) == nil {
				entry.ReleasesETag = lNewETag
				if best := pickBestRelease(list); best != nil {
					cand := convertRelease(*best)
					// Never silently replace a stable APK release with a prerelease
					if picked == nil {
						picked = cand
					} else if releaseHasAPK(cand) && !releaseHasAPK(picked) && (!cand.Prerelease || picked.Prerelease) {
						picked = cand
					}
				}
			}
		}
	}

	// Detect APK removal regression
	nowHasAPK := releaseHasAPK(picked)
	if relCheckedOK && entry.HadAPKPrev && !nowHasAPK {
		res.assetRemovedAlert = true
	}

	if picked != nil {
		entry.ReleaseFound = true
		entry.Release = picked
		entry.HadAPKPrev = nowHasAPK
		res.rel = picked
	} else {
		entry.ReleaseFound = false
		entry.Release = nil
		if res.checkStatus == "ok" {
			res.checkStatus = "no_release"
		}
	}

	if repoCheckedOK && relCheckedOK {
		entry.LastSuccessfulCheck = nowISO
		res.lastSuccessfulCheck = nowISO
	} else {
		res.lastSuccessfulCheck = entry.LastSuccessfulCheck
		if res.lastSuccessfulCheck == "" {
			res.lastSuccessfulCheck = entry.UpdatedAt
		}
	}

	entry.NextCheckAt = computeNextCheckAt(job, res.repo, res.rel, now)
	entry.UpdatedAt = nowISO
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

// Subcategory Auto-Classification (High Confidence)

func assignSubcategories(repo *ghRepo, matchedCats []string, catByID map[string]CategoryConfig) []string {
	blob := strings.ToLower(repo.Name + " " + repo.Description + " " + strings.Join(repo.Topics, " "))
	var subs []string
	for _, cid := range matchedCats {
		cfg, ok := catByID[cid]
		if !ok || len(cfg.Subcategories) == 0 {
			continue
		}
		for _, sub := range cfg.Subcategories {
			for _, kw := range sub.Keywords {
				if kw != "" && strings.Contains(blob, strings.ToLower(kw)) {
					subs = append(subs, sub.ID)
					break
				}
			}
		}
	}
	return uniqueSortedStrings(subs)
}

// Radar Score 2.0 (6 Independent Pillars + Transparent Health Label)

func parseISO(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	return time.Time{}, false
}

func computeRadarScoreV2(item OutputItem, now time.Time) (int, string, ScoreBreakdown, string) {
	var bd ScoreBreakdown

	// A. Maintenance Score (0-100)
	refTime, ok := parseISO(item.ReleaseDate)
	if !ok {
		refTime, ok = parseISO(item.PushedAt)
	}
	maint := 40
	if ok {
		days := now.Sub(refTime).Hours() / 24.0
		switch {
		case days <= 14:
			maint = 100
		case days <= 45:
			maint = 88
		case days <= 90:
			maint = 74
		case days <= 180:
			maint = 56
		case days <= 365:
			maint = 36
		default:
			maint = 15
		}
	}
	if pt, pOk := parseISO(item.PushedAt); pOk {
		pDays := now.Sub(pt).Hours() / 24.0
		if pDays <= 30 && maint < 85 {
			maint += 10
		}
	}
	if maint > 100 {
		maint = 100
	}
	bd.Maintenance = maint

	// B. Release Reliability (0-100)
	relScore := 35 // Neutral baseline when project is source/engine without releases
	switch {
	case item.HasRelease && !item.Prerelease && len(item.Assets) > 0:
		relScore = 92
	case item.HasRelease && !item.Prerelease:
		relScore = 76
	case item.HasRelease && item.Prerelease && len(item.Assets) > 0:
		relScore = 68
	case item.HasRelease:
		relScore = 55
	}
	if item.ReleaseNotes != "" && relScore < 100 {
		relScore += 8
	}
	if item.AssetRemovedAlert && relScore > 25 {
		relScore -= 25
	}
	if relScore > 100 {
		relScore = 100
	}
	bd.ReleaseReliability = relScore

	// C. Installation Readiness (0-100)
	inst := 40
	if item.Type == "app" || item.HasAPK {
		inst = 20
		if item.HasAPK {
			inst += 50
		}
		if len(item.APKABIs) > 0 {
			inst += 12
		}
		if len(item.APKVariants) > 0 || item.StoreSource != "" {
			inst += 10
		}
		if item.PackageName != "" || item.MinSDK > 0 {
			inst += 8
		}
	} else if item.HasRelease {
		inst = 75
	}
	if inst > 100 {
		inst = 100
	}
	bd.InstallReadiness = inst

	// D. Documentation Quality (0-100)
	doc := 20
	if len(strings.TrimSpace(item.Description)) >= 15 {
		doc += 30
	}
	if item.License != "" {
		doc += 22
	}
	if len(item.Topics) >= 2 {
		doc += 14
	} else if len(item.Topics) == 1 {
		doc += 8
	}
	if item.ReleaseNotes != "" {
		doc += 8
	}
	if item.Homepage != "" {
		doc += 6
	}
	if doc > 100 {
		doc = 100
	}
	bd.Documentation = doc

	// E. Community Activity (0-100)
	comm := 30
	forkLog := int(math.Round(math.Log10(float64(item.Forks+1)) * 18.0))
	if forkLog > 48 {
		forkLog = 48
	}
	comm += forkLog
	if item.StoreSource != "" {
		comm += 14
	}
	if item.OpenIssues > 0 {
		comm += 8
	}
	if comm > 100 {
		comm = 100
	}
	bd.Community = comm

	// F. Popularity (0-100 — completely separated from maintenance & docs)
	popStars := int(math.Round(math.Log10(float64(item.Stars+1)) * 19.0))
	if popStars > 76 {
		popStars = 76
	}
	popForks := int(math.Round(math.Log10(float64(item.Forks+1)) * 8.0))
	if popForks > 24 {
		popForks = 24
	}
	bd.Popularity = popStars + popForks
	if bd.Popularity > 100 {
		bd.Popularity = 100
	}

	// Weighted composite Radar Score (Popularity intentionally capped to 18% weight so health & readiness lead)
	composite := int(math.Round(
		float64(bd.Maintenance)*0.24 +
			float64(bd.ReleaseReliability)*0.20 +
			float64(bd.InstallReadiness)*0.18 +
			float64(bd.Documentation)*0.12 +
			float64(bd.Community)*0.08 +
			float64(bd.Popularity)*0.18,
	))
	if composite > 100 {
		composite = 100
	}
	if composite < 0 {
		composite = 0
	}

	scoreLabel := "ناشئ"
	switch {
	case composite >= 80:
		scoreLabel = "ممتاز"
	case composite >= 65:
		scoreLabel = "قوي"
	case composite >= 45:
		scoreLabel = "جيد"
	}

	healthAvg := (bd.Maintenance + bd.ReleaseReliability + bd.Documentation) / 3
	healthLabel := "بطيء التحديث"
	switch {
	case healthAvg >= 80 && bd.Maintenance >= 74:
		healthLabel = "صحي ونشط"
	case healthAvg >= 60:
		healthLabel = "مستقر"
	case bd.Maintenance <= 20:
		healthLabel = "مهجور تقريبًا"
	}

	return composite, scoreLabel, bd, healthLabel
}

// Trend Intelligence V2 (Strict Window Accuracy — Never Lie About 24h!)

type trendMetrics struct {
	Stars24h       *int
	Stars24hDays   int
	Stars7d        *int
	Stars30d       int
	Stars90d       int
	StarsDeltaDays int
	TrendStatus    string
	TrendLabel     *string
}

func lookupHistoryStars(snap map[string]int, id string, ghID int64) (int, bool) {
	if ghID > 0 {
		if v, ok := snap["gh:"+strconv.FormatInt(ghID, 10)]; ok {
			return v, true
		}
	}
	v, ok := snap[id]
	return v, ok
}

func computeTrendV2(id string, ghID int64, currentStars int, today string, h HistoryStore) trendMetrics {
	tm := trendMetrics{TrendStatus: "insufficient_history"}
	if len(h.Snapshots) <= 1 {
		return tm
	}
	todayTime, err := time.Parse("2006-01-02", today)
	if err != nil {
		return tm
	}
	var dates []string
	for d := range h.Snapshots {
		if d < today {
			dates = append(dates, d)
		}
	}
	if len(dates) == 0 {
		return tm
	}
	sort.Strings(dates)
	findClosest := func(target, minD, maxD int) (string, int) {
		bestD, bestDist, bestActual := "", 9999, 0
		for _, ds := range dates {
			dt, e := time.Parse("2006-01-02", ds)
			if e != nil {
				continue
			}
			diff := int(math.Round(todayTime.Sub(dt).Hours() / 24.0))
			if diff >= minD && diff <= maxD {
				dist := diff - target
				if dist < 0 {
					dist = -dist
				}
				if dist < bestDist {
					bestDist, bestD, bestActual = dist, ds, diff
				}
			}
		}
		return bestD, bestActual
	}
	if d1, actual1 := findClosest(1, 1, 1); d1 != "" {
		if prev, ok := lookupHistoryStars(h.Snapshots[d1], id, ghID); ok {
			tm.Stars24hDays = actual1
			diff := 0
			if currentStars > prev {
				diff = currentStars - prev
			}
			tm.Stars24h = &diff
		}
	}
	if len(h.Snapshots) >= 7 {
		if d7, actual7 := findClosest(7, 6, 10); d7 != "" {
			if prev, ok := lookupHistoryStars(h.Snapshots[d7], id, ghID); ok {
				tm.StarsDeltaDays = actual7
				tm.TrendStatus = "sufficient"
				diff := 0
				if currentStars > prev {
					diff = currentStars - prev
				}
				tm.Stars7d = &diff
				var lbl string
				switch {
				case diff >= 100 || (diff >= 40 && currentStars >= 100 && float64(diff)/float64(currentStars) >= 0.08):
					lbl = "تريند ساخن"
				case diff >= 20:
					lbl = "صاعد بقوة"
				case diff >= 5:
					lbl = "متصاعد"
				}
				if lbl != "" {
					tm.TrendLabel = &lbl
				}
			}
		}
	}
	if d30, _ := findClosest(30, 22, 40); d30 != "" {
		if prev, ok := lookupHistoryStars(h.Snapshots[d30], id, ghID); ok && currentStars > prev {
			tm.Stars30d = currentStars - prev
		}
	}
	if d90, _ := findClosest(90, 70, 110); d90 != "" {
		if prev, ok := lookupHistoryStars(h.Snapshots[d90], id, ghID); ok && currentStars > prev {
			tm.Stars90d = currentStars - prev
		}
	}
	return tm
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
			if len(loaded.LastRunIDs) > 0 {
				cs.LastRunIDs = loaded.LastRunIDs
			}
			if len(loaded.FDroidFull.Records) > 0 {
				cs.FDroidFull = loaded.FDroidFull
			}
			if len(loaded.FDroidArchiveFull.Records) > 0 {
				cs.FDroidArchiveFull = loaded.FDroidArchiveFull
			}
			if len(loaded.IzzyFull.Records) > 0 {
				cs.IzzyFull = loaded.IzzyFull
			}
			if len(loaded.PrevCatCounts) > 0 {
				cs.PrevCatCounts = loaded.PrevCatCounts
			}
			if len(loaded.QuarantineSeen) > 0 {
				cs.QuarantineSeen = loaded.QuarantineSeen
			}
			// Safe migration: accept cacheVersion >= 5 entries cleanly
			if loaded.Version >= 5 && loaded.Entries != nil {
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
		descParts = append(descParts, fmt.Sprintf("★ %d • Radar Score: %d/100 (%s) • الحالة: %s", it.Stars, it.RadarScore, it.ScoreLabel, it.HealthLabel))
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
		rName := it.DisplayName
		if rName == "" {
			rName = it.Name
		}
		title := fmt.Sprintf("%s %s", rName, it.Tag)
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
			Description: "أحدث إصدارات تطبيقات أندرويد APK ومحركات القرآن والهندسة العكسية والذكاء الاصطناعي مفتوحة المصدر.",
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
	nowISO := now.Format(time.RFC3339)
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
	fastTransport := &http.Transport{
		MaxIdleConns:        128,
		MaxIdleConnsPerHost: 32,
		IdleConnTimeout:     60 * time.Second,
		ForceAttemptHTTP2:   true,
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	flags := loadFeatureFlags()
	overrides := loadManualOverrides()
	client := &radarClient{
		http:          &http.Client{Timeout: requestTimeout + 3*time.Second, Transport: fastTransport},
		storeHTTP:     &http.Client{Timeout: storeTimeout + 5*time.Second, Transport: fastTransport},
		token:         token,
		limiter:       newSearchLimiter(token != ""),
		cache:         loadCacheAndHistory(now),
		ghBreaker:     newCircuitBreaker("GitHub", 8, 25*time.Second),
		exodusBreaker: newCircuitBreaker("Exodus Privacy", 5, 30*time.Second),
		flags:         flags,
		overrides:     overrides,
	}
	client.rateRemaining.Store(-1)
	altsCfg := loadAlternatives()
	prevIDs := make(map[string]bool, len(client.cache.LastRunIDs))
	for _, id := range client.cache.LastRunIDs {
		prevIDs[id] = true
	}
	if len(prevIDs) == 0 {
		if prevBytes, pErr := os.ReadFile(outputFile); pErr == nil {
			var prevOut RadarOutput
			if json.Unmarshal(prevBytes, &prevOut) == nil {
				for _, app := range prevOut.Apps {
					prevIDs[app.ID] = true
				}
			}
		}
	}

	// Fetch Official F-Droid, F-Droid Archive, and IzzyOnDroid full catalog adapters concurrently!
	var storeWG sync.WaitGroup
	fdAdapter := newStoreIndexAdapter("F-Droid", fdroidIndexURL, fdroidRepoBase, fdroidPageBase, false, 0, maxStoreBytes, client, client.cache.FDroidFull)
	archAdapter := newStoreIndexAdapter("F-Droid Archive", fdroidArchiveIndexURL, fdroidArchiveRepoBase, fdroidArchivePageBase, true, maxArchiveRecords, maxArchiveBytes, client, client.cache.FDroidArchiveFull)
	izzyAdapter := newStoreIndexAdapter("IzzyOnDroid", izzyIndexURL, izzyRepoBase, izzyPageBase, false, 0, maxStoreBytes, client, client.cache.IzzyFull)
	var fdroidFullCache, fdroidArchCache, izzyFullCache FullStoreCache
	var repFDroid, repArch, repIzzy AdapterRunReport
	storeCtx := context.Background()
	storeWG.Add(3)
	go func() {
		defer storeWG.Done()
		t0 := time.Now()
		recs, err := fdAdapter.Discover(storeCtx)
		fdroidFullCache = fdAdapter.cache
		repFDroid = AdapterRunReport{Name: fdAdapter.Name(), SourceType: "fdroid_index_v2", Status: "ok", Discovered: len(recs), DurationMs: time.Since(t0).Milliseconds()}
		if err != nil {
			repFDroid.Status = "error"
			repFDroid.Error = err.Error()
		}
	}()
	go func() {
		defer storeWG.Done()
		t0 := time.Now()
		recs, err := archAdapter.Discover(storeCtx)
		fdroidArchCache = archAdapter.cache
		repArch = AdapterRunReport{Name: archAdapter.Name(), SourceType: "fdroid_index_v2", Status: "ok", Discovered: len(recs), DurationMs: time.Since(t0).Milliseconds()}
		if err != nil {
			repArch.Status = "error"
			repArch.Error = err.Error()
		}
	}()
	go func() {
		defer storeWG.Done()
		t0 := time.Now()
		recs, err := izzyAdapter.Discover(storeCtx)
		izzyFullCache = izzyAdapter.cache
		repIzzy = AdapterRunReport{Name: izzyAdapter.Name(), SourceType: "fdroid_index_v2", Status: "ok", Discovered: len(recs), DurationMs: time.Since(t0).Milliseconds()}
		if err != nil {
			repIzzy.Status = "error"
			repIzzy.Error = err.Error()
		}
	}()
	commCat, repComm := loadCommunityCatalog()

	jobs := make(map[string]*repoJob)
	ensureJob := func(fullName string, cat CategoryConfig, isPinned bool, meta *ghRepo) {
		forge, norm := parseForgeRef(fullName)
		if norm == "" {
			return
		}
		key := makeJobKey(forge, norm)
		j, ok := jobs[key]
		if !ok {
			j = &repoJob{
				key:        key,
				forge:      forge,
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
	catByID := make(map[string]CategoryConfig, len(cfg.Categories))
	outCats := make([]OutputCategory, 0, len(cfg.Categories))
	for _, cat := range cfg.Categories {
		catLabels[cat.ID] = cat.Label
		catByID[cat.ID] = cat
		var outSubs []OutputSubcategory
		for _, s := range cat.Subcategories {
			outSubs = append(outSubs, OutputSubcategory{ID: s.ID, Label: s.Label})
		}
		outCats = append(outCats, OutputCategory{
			ID:            cat.ID,
			GroupID:       cat.GroupID,
			GroupLabel:    cat.GroupLabel,
			Label:         cat.Label,
			LabelEN:       cat.LabelEN,
			Description:   cat.Description,
			Type:          cat.Type,
			Subcategories: outSubs,
		})
		for _, p := range cat.Pinned {
			ensureJob(p, cat, true, nil)
		}
	}

	// Inject Community FOSS Catalog adapter entries
	for _, ce := range commCat.Entries {
		if cat, ok := catByID[ce.Category]; ok {
			ensureJob(ce.Repo, cat, true, nil)
		}
	}

	// Prioritize underrepresented categories first in rotating search scheduler!
	prioritizedCats := prioritizeUnderrepresentedCategories(cfg.Categories, client.cache.PrevCatCounts)
	// Rotating Search Query Scheduler (26 high-signal queries per run, per_page=100 -> ~50s max!)
	type scheduledQuery struct {
		cat     CategoryConfig
		rawQ    string
		query   string
		perPage int
	}
	seenQuery := make(map[string]bool)
	var allQueries []scheduledQuery
	// Interleave round-robin across categories so every category gets searched every run!
	maxQLen := 0
	for _, cat := range cfg.Categories {
		if len(cat.Queries) > maxQLen {
			maxQLen = len(cat.Queries)
		}
	}
	for qIdx := 0; qIdx < maxQLen; qIdx++ {
		for _, cat := range prioritizedCats {
			if qIdx >= len(cat.Queries) {
				continue
			}
			rawQ := cat.Queries[qIdx]
			perPage := cat.MaxCheck * 2
			if perPage < 40 {
				perPage = 40
			}
			if perPage > 100 {
				perPage = 100
			}
			q := buildSearchQuery(rawQ, cat, now)
			qKey := strings.ToLower(q) + "|" + strconv.Itoa(perPage)
			if seenQuery[qKey] {
				continue
			}
			seenQuery[qKey] = true
			allQueries = append(allQueries, scheduledQuery{cat: cat, rawQ: rawQ, query: q, perPage: perPage})
		}
	}
	const maxQueriesPerRun = 26
	activeQueries := allQueries
	if len(allQueries) > maxQueriesPerRun {
		// Always include the first query of each category (round-robin slot 0), rotate the rest!
		baseCount := len(cfg.Categories)
		if baseCount > maxQueriesPerRun {
			baseCount = maxQueriesPerRun
		}
		activeQueries = append([]scheduledQuery{}, allQueries[:baseCount]...)
		remPool := allQueries[baseCount:]
		slotNeed := maxQueriesPerRun - baseCount
		if slotNeed > 0 && len(remPool) > 0 {
			rotStart := ((now.YearDay()*8 + now.Hour()/3) * slotNeed) % len(remPool)
			for k := 0; k < slotNeed && k < len(remPool); k++ {
				activeQueries = append(activeQueries, remPool[(rotStart+k)%len(remPool)])
			}
		}
	}
	fmt.Printf("Search scheduler: running %d/%d round-robin queries (per_page up to 100)\n", len(activeQueries), len(allQueries))
	for _, sq := range activeQueries {
		client.limiter.wait()
		searchURL := fmt.Sprintf(
			"https://api.github.com/search/repositories?q=%s&sort=updated&order=desc&per_page=%d",
			url.QueryEscape(sq.query), sq.perPage,
		)
		code, body, _, err := client.doGET(searchURL, "")
		if err != nil || code != http.StatusOK {
			fmt.Fprintf(os.Stderr, "search warning [%s] (%d): %v\n", sq.rawQ, code, err)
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
			ensureJob(r.FullName, sq.cat, false, &rc)
			added++
			if sq.cat.MaxCheck > 0 && added >= sq.cat.MaxCheck {
				break
			}
		}
	}

	// Parallel worker pool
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
				if j.forge != "" && j.forge != "github" {
					resultsCh <- client.processExternalJob(j, now)
				} else {
					resultsCh <- client.processJob(j, now)
				}
			}
		}()
	}
	for _, j := range jobList {
		jobsCh <- j
	}
	close(jobsCh)
	wg.Wait()
	close(resultsCh)

	storeWG.Wait()
	client.cache.FDroidFull = fdroidFullCache
	client.cache.FDroidArchiveFull = fdroidArchCache
	client.cache.IzzyFull = izzyFullCache

	// Build repo-keyed enrichment map from full F-Droid + IzzyOnDroid adapters (zero extra downloads!)
	fdMetaMap := make(map[string]storeMeta, len(fdroidFullCache.Records))
	for _, rec := range fdroidFullCache.Records {
		if rec.RepoKey == "" {
			continue
		}
		sm := storeMeta{
			PackageName: rec.PackageName, IconURL: rec.IconURL, Screenshots: rec.Screenshots,
			StoreSource: "F-Droid", StoreURL: rec.StoreURL, AntiFeatures: rec.AntiFeatures,
			MinSDK: rec.MinSDK, TargetSDK: rec.TargetSDK,
		}
		if cur, ex := fdMetaMap[rec.RepoKey]; !ex || shouldReplaceStoreMeta(cur, sm) {
			fdMetaMap[rec.RepoKey] = sm
		}
	}
	izzyMetaMap := make(map[string]storeMeta, len(izzyFullCache.Records))
	for _, rec := range izzyFullCache.Records {
		if rec.RepoKey == "" {
			continue
		}
		sm := storeMeta{
			PackageName: rec.PackageName, IconURL: rec.IconURL, Screenshots: rec.Screenshots,
			StoreSource: "IzzyOnDroid", StoreURL: rec.StoreURL, AntiFeatures: rec.AntiFeatures,
			MinSDK: rec.MinSDK, TargetSDK: rec.TargetSDK,
		}
		if cur, ex := izzyMetaMap[rec.RepoKey]; !ex || shouldReplaceStoreMeta(cur, sm) {
			izzyMetaMap[rec.RepoKey] = sm
		}
	}
	storeMap := mergeStoreIndexes(fdMetaMap, izzyMetaMap)

	if client.cache.History.Snapshots == nil {
		client.cache.History.Snapshots = make(map[string]map[string]int)
	}
	if client.cache.History.Snapshots[today] == nil {
		client.cache.History.Snapshots[today] = make(map[string]int)
	}

	var items []OutputItem
	var pending []DiscoveryCandidate
	seenForgeID := make(map[string]bool)
	appsCount, enginesCount, withAPKCount, pinnedCount := 0, 0, 0, 0
	released24h, released7d, risingCount, scoreSum := 0, 0, 0, 0
	storeEnriched, visualEnriched, withScreenshots, failedChecks := 0, 0, 0, 0
	apkInspectedCount, noInternetCount, externalForgeCount, certAlertCount := 0, 0, 0, 0
	exodusCheckedCount, trackerFreeCount, integrityWarningsCount := 0, 0, 0
	var freshDist FreshnessDist

	for r := range resultsCh {
		if r.err != nil || r.repo == nil {
			failedChecks++
			continue
		}
		repo := r.repo
		forge := r.job.forge
		if forge == "" {
			forge = "github"
		}
		if repo.ID > 0 {
			fk := forge + ":" + strconv.FormatInt(repo.ID, 10)
			if seenForgeID[fk] {
				continue
			}
			seenForgeID[fk] = true
		}

		rel := r.rel
		id := makeJobKey(forge, repo.FullName)
		client.cache.History.Snapshots[today][id] = repo.Stars
		if repo.ID > 0 {
			client.cache.History.Snapshots[today]["gh:"+strconv.FormatInt(repo.ID, 10)] = repo.Stars
		}

		hasRelease := rel != nil
		hasAPK := releaseHasAPK(rel)
		relDate := ""
		tag := ""
		prerelease := false
		notes := ""
		primaryURL := repo.HTMLURL
		primarySHA := ""
		apkSource := "none"
		releaseChannel := "source_only"
		var apkSize float64
		var assets []OutputAsset
		var abis []string
		var variants []string

		if rel != nil {
			relDate = rel.PublishedAt
			tag = rel.TagName
			prerelease = rel.Prerelease
			notes = rel.Notes
			var ovPtr *OverrideEntry
			if ov, ok := overrides.Entries[strings.ToLower(repo.FullName)]; ok {
				ovCopy := ov
				ovPtr = &ovCopy
			}
			assets = selectBestAPKAssets(rel.Assets, ovPtr)
			if prerelease {
				releaseChannel = "prerelease"
			} else {
				releaseChannel = "stable"
			}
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
						primarySHA = a.SHA256
					}
					if a.ABI != "" {
						abis = append(abis, a.ABI)
					}
					if a.Variant != "" {
						variants = append(variants, a.Variant)
					}
				}
			}
			if hasAPK {
				if prerelease {
					apkSource = "github_prerelease"
				} else {
					apkSource = "github_release"
				}
			}
			if primarySHA == "" && rel.BodySHA256 != "" {
				primarySHA = rel.BodySHA256
			}
		} else {
			primaryURL = repo.HTMLURL + "/releases"
		}

		license := ""
		if repo.License != nil {
			license = normalizeSPDX(repo.License.SPDXID)
		}

		// Filter matching categories & capture Discovery Review candidates
		var matchedCats []string
		var candidateCats []string
		itemType := "engine"
		rejectReason := ""
		for cid, cat := range r.job.cats {
			isPinnedHere := r.job.pinnedCats[cid]
			candidateCats = append(candidateCats, cid)
			if !isPinnedHere {
				if repo.Stars < cat.MinStars {
					rejectReason = "below_min_stars"
					continue
				}
				ref, ok := parseISO(relDate)
				if !ok {
					ref, ok = parseISO(repo.PushedAt)
				}
				if cat.DaysActive > 0 && ok && now.Sub(ref).Hours()/24.0 > float64(cat.DaysActive) {
					rejectReason = "inactive_window"
					continue
				}
			}
			if cat.RequireAPK && !hasAPK {
				rejectReason = "missing_apk_release"
				continue
			}
			matchedCats = append(matchedCats, cid)
			if cat.Type == "app" && hasAPK {
				itemType = "app"
			}
		}

		if len(matchedCats) == 0 {
			// Record worthy discovery candidates for Pending Discovery Review
			if !r.job.pinned && repo.Stars >= 15 && len(pending) < maxPendingItems && rejectReason == "missing_apk_release" {
				pending = append(pending, DiscoveryCandidate{
					FullName:    repo.FullName,
					GitHubID:    repo.ID,
					HTMLURL:     repo.HTMLURL,
					Description: strings.TrimSpace(repo.Description),
					Stars:       repo.Stars,
					License:     license,
					HasAPK:      hasAPK,
					Categories:  uniqueSortedStrings(candidateCats),
					Reason:      rejectReason,
					Status:      "Pending Discovery Review",
					CheckedAt:   nowISO,
				})
			}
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

		tm := computeTrendV2(id, repo.ID, repo.Stars, today, client.cache.History)
		if tm.TrendLabel != nil && *tm.TrendLabel != "" {
			risingCount++
		}

		freshness := classifyDataFreshness(r.checkStatus, r.lastSuccessfulCheck, now)
		switch freshness {
		case "fresh":
			freshDist.Fresh++
		case "needs_check":
			freshDist.NeedsCheck++
		case "stale":
			freshDist.Stale++
		default:
			freshDist.Error++
		}

		it := OutputItem{
			ID:                  id,
			GitHubID:            repo.ID,
			Name:                repo.Name,
			FullName:            repo.FullName,
			Owner:               owner,
			Description:         strings.TrimSpace(repo.Description),
			HTMLURL:             repo.HTMLURL,
			Homepage:            sanitizeHTTPS(repo.Homepage),
			PrimaryURL:          primaryURL,
			Type:                itemType,
			HasRelease:          hasRelease,
			HasAPK:              hasAPK,
			Pinned:              r.job.pinned,
			Stars:               repo.Stars,
			Stars24h:            tm.Stars24h,
			Stars24hDays:        tm.Stars24hDays,
			Stars7d:             tm.Stars7d,
			Stars30d:            tm.Stars30d,
			Stars90d:            tm.Stars90d,
			StarsDeltaDays:      tm.StarsDeltaDays,
			TrendStatus:         tm.TrendStatus,
			TrendLabel:          tm.TrendLabel,
			IsNew24h:            isNew24h,
			Forks:               repo.Forks,
			OpenIssues:          repo.OpenIssues,
			Language:            repo.Language,
			License:             license,
			Topics:              topics,
			Categories:          matchedCats,
			Subcategories:       assignSubcategories(repo, matchedCats, catByID),
			Tag:                 tag,
			ReleaseChannel:      releaseChannel,
			ReleaseDate:         relDate,
			ReleaseNotes:        notes,
			PushedAt:            repo.PushedAt,
			CreatedAt:           repo.CreatedAt,
			LastCheckedAt:       nowISO,
			LastSuccessfulCheck: r.lastSuccessfulCheck,
			CheckStatus:         r.checkStatus,
			DataFreshness:       freshness,
			AssetRemovedAlert:   r.assetRemovedAlert,
			ActivityStatus:      actStatus,
			Prerelease:          prerelease,
			APKSizeMB:           apkSize,
			APKSource:           apkSource,
			APKABIs:             uniqueSortedStrings(abis),
			APKVariants:         uniqueSortedStrings(variants),
			PrimarySHA256:       primarySHA,
			SignatureStatus:     "unknown",
			SourceForge:         forge,
			TrackersCount:       -1,
			ExodusStatus:        "unchecked",
			IntegrityStatus:     "unknown",
			Assets:              assets,
		}

		if sm, ok := storeMap[id]; ok {
			it.PackageName = sm.PackageName
			it.IconURL = sm.IconURL
			it.Screenshots = sm.Screenshots
			it.StoreSource = sm.StoreSource
			it.StoreURL = sm.StoreURL
			it.AntiFeatures = sm.AntiFeatures
			it.MinSDK = sm.MinSDK
			it.TargetSDK = sm.TargetSDK
			it.SignatureStatus = "store_indexed"
			if sm.IconURL != "" || len(sm.Screenshots) > 0 {
				it.VisualSource = strings.ToLower(sm.StoreSource)
			}
			storeEnriched++
		}

		if forge != "github" {
			externalForgeCount++
		}

		it.DistributionSources = []string{staticForgeLabel(forge)}
		if it.StoreSource != "" {
			it.DistributionSources = uniqueSortedStrings(append(it.DistributionSources, it.StoreSource))
		}
		if strings.HasPrefix(it.HTMLURL, "https://") {
			it.SourceRepositories = []string{it.HTMLURL}
		}
		it.MaintenanceStatus = classifyMaintenanceStatus(it, repo.Archived, now)
		cl := classifyItemCategories(it, nil, cfg.Categories, matchedCats)
		if !cl.LowConfidence && len(cl.AllCategories) > 0 {
			it.PrimaryCategory = cl.PrimaryCategory
			it.SecondaryCategories = cl.SecondaryCategories
			it.Categories = cl.AllCategories
			it.ClassificationConfidence = cl.Confidence
		} else if len(matchedCats) > 0 {
			it.PrimaryCategory = matchedCats[0]
			if len(matchedCats) > 1 {
				it.SecondaryCategories = matchedCats[1:]
			}
			it.ClassificationConfidence = 0.75
		}
		items = append(items, it)

	}

	// Parallel Post-Enrichment Pool: Remote APK Inspection (HTTP Range) + Fastlane/README Visuals
	// Sort briefly by Pinned/Stars so highest-value apps get inspected first within cold-run budgets
	sort.Slice(items, func(i, j int) bool {
		if items[i].Pinned != items[j].Pinned {
			return items[i].Pinned
		}
		return items[i].Stars > items[j].Stars
	})

	// Batch GitHub GraphQL issue health (up to 120 repos in ~6 fast POST calls, ~2s vs ~200s!)
	if client.token != "" {
		var needIssues []string
		for i := range items {
			if items[i].SourceForge != "github" {
				continue
			}
			e, _ := client.getCache(items[i].ID)
			if e.IssueStats != nil {
				if t, ok := parseISO(e.IssueStats.CheckedAt); ok && now.Sub(t) < issueStatsCacheTTL {
					continue
				}
			}
			needIssues = append(needIssues, items[i].FullName)
			if len(needIssues) >= maxIssueStatsPerRun {
				break
			}
		}
		if len(needIssues) > 0 {
			batchStats := client.fetchIssueHealthBatchGraphQL(needIssues, now)
			for k, st := range batchStats {
				e, _ := client.getCache(k)
				stCopy := st
				e.IssueStats = &stCopy
				e.UpdatedAt = nowISO
				client.setCache(k, e)
			}
			fmt.Printf("GraphQL issue health batch: updated %d/%d repos\n", len(batchStats), len(needIssues))
		}
	}

	enrichIdxCh := make(chan int, len(items))
	var enrichWG sync.WaitGroup
	enrichWorkers := workerCount
	if len(items) < enrichWorkers {
		enrichWorkers = len(items)
	}
	for w := 0; w < enrichWorkers; w++ {
		enrichWG.Add(1)
		go func() {
			defer enrichWG.Done()
			for idx := range enrichIdxCh {
				it := &items[idx]
				entry, _ := client.getCache(it.ID)
				dirty := false

				// 1. Remote APK Inspection (HTTP Range — cached by PrimaryURL)
				if it.HasAPK && strings.HasPrefix(it.PrimaryURL, "https://") {
					var insp *APKInspectResult
					if entry.APKInspect != nil && entry.APKInspect.AssetURL == it.PrimaryURL && entry.APKInspect.Inspected {
						insp = entry.APKInspect
					} else if client.apkBudget.Add(1) <= maxAPKInspectPerRun {
						if got, err := client.inspectRemoteAPK(it.PrimaryURL, now); err == nil && got != nil {
							insp = got
							entry.APKInspect = got
							dirty = true
						}
					}
					if insp != nil {
						it.APKInspected = insp.Inspected
						if it.PackageName == "" && insp.PackageName != "" {
							it.PackageName = insp.PackageName
						}
						if insp.VersionName != "" {
							it.VersionName = insp.VersionName
						}
						if insp.VersionCode > 0 {
							it.VersionCode = insp.VersionCode
						}
						if it.MinSDK == 0 && insp.MinSDK > 0 {
							it.MinSDK = insp.MinSDK
						}
						if it.TargetSDK == 0 && insp.TargetSDK > 0 {
							it.TargetSDK = insp.TargetSDK
						}
						if len(insp.Permissions) > 0 {
							it.Permissions = insp.Permissions
							it.SensitivePerms = insp.SensitivePerms
							it.NoInternetVerified = insp.NoInternetVerif
							it.PermissionDetails = buildPermissionDetails(insp.Permissions)
						} else if insp.Inspected {
							it.NoInternetVerified = true
						}
						if len(entry.PrevPerms) > 0 && insp.Inspected && entry.PrevTag != "" && it.Tag != "" && entry.PrevTag != it.Tag {
							added, removed := computeStringSliceDiff(entry.PrevPerms, insp.Permissions)
							it.AddedPerms = added
							it.RemovedPerms = removed
						}
						if insp.Inspected && len(insp.Permissions) > 0 && (len(entry.PrevPerms) == 0 || (entry.PrevTag != "" && entry.PrevTag != it.Tag)) {
							entry.PrevPerms = insp.Permissions
							dirty = true
						}
						if entry.PrevPackageName != "" && it.PackageName != "" && entry.PrevPackageName != it.PackageName {
							it.PackageChanged = true
						} else if entry.PrevPackageName == "" && it.PackageName != "" {
							entry.PrevPackageName = it.PackageName
							dirty = true
						}
						if insp.TechStack != "" {
							it.TechStack = insp.TechStack
						}
						if len(insp.RuntimeBadges) > 0 {
							it.RuntimeBadges = insp.RuntimeBadges
						}
						if len(insp.VerifiedABIs) > 0 {
							it.APKABIs = uniqueSortedStrings(append(it.APKABIs, insp.VerifiedABIs...))
						}
						it.SigScheme = detectV4SignatureScheme(it.Assets, insp.SigScheme)
						if insp.CertSHA256 != "" {
							it.CertSHA256 = insp.CertSHA256
							it.CertSubject = insp.CertSubject
							entry.CertHistory = recordCertHistory(entry.CertHistory, insp.CertSHA256, insp.CertSubject, it.SigScheme, it.Tag, nowISO)
							it.CertHistory = entry.CertHistory
							dirty = true
							if entry.PrevCertSHA256 != "" && entry.PrevCertSHA256 != insp.CertSHA256 {
								it.SignatureChanged = true
								it.SignatureStatus = "cert_changed_alert"
							} else if entry.PrevCertSHA256 == insp.CertSHA256 {
								it.SignatureStatus = "cert_verified_consistent"
							} else {
								it.SignatureStatus = "cert_extracted"
								entry.PrevCertSHA256 = insp.CertSHA256
								dirty = true
							}
						}
					}
				}

				// 2. Fastlane & README.md Visual Enrichment (only when missing Icon or Screenshots)
				needIcon := it.IconURL == ""
				needShots := len(it.Screenshots) == 0
				if (needIcon || needShots) && it.SourceForge == "github" {
					var vc *VisualCache
					if entry.Visual != nil {
						if t, ok := parseISO(entry.Visual.CheckedAt); ok && now.Sub(t) < visualCacheTTL {
							vc = entry.Visual
						}
					}
					if vc == nil && client.visualBudget.Add(1) <= maxVisualEnrichPerRun {
						got := client.enrichVisualsFromRepo(it.SourceForge, it.FullName, needIcon, needShots, now)
						vc = &got
						entry.Visual = vc
						dirty = true
					}
					if vc != nil {
						if needIcon && vc.IconURL != "" {
							it.IconURL = vc.IconURL
							if it.VisualSource == "" {
								it.VisualSource = vc.Source
							}
						}
						if needShots && len(vc.Screenshots) > 0 {
							it.Screenshots = vc.Screenshots
							if it.VisualSource == "" {
								it.VisualSource = vc.Source
							}
						}
					}
				}

				if entry.HasPrevReleaseMeta && entry.PrevTag != "" && it.Tag != "" && entry.PrevTag != it.Tag {
					it.PrevTag = entry.PrevTag
					it.PrevAPKSizeMB = entry.PrevAPKSizeMB
					if !entry.PrevPrerelease && it.Prerelease {
						it.ChannelRegression = true
					}
				}
				entry.ReleaseHistory = appendReleaseHistory(entry.ReleaseHistory, *it)
				it.ReleaseHistory = entry.ReleaseHistory
				if it.HasRelease && it.Tag != "" && (!entry.HasPrevReleaseMeta || entry.PrevTag != it.Tag) {
					entry.PrevTag = it.Tag
					entry.PrevAPKSizeMB = it.APKSizeMB
					entry.PrevPrerelease = it.Prerelease
					entry.HasPrevReleaseMeta = true
					dirty = true
				}
				if it.PackageName != "" && it.HasAPK {
					it.ExodusURL = "https://reports.exodus-privacy.eu.org/en/reports/search/" + url.PathEscape(it.PackageName) + "/"
					var ec *ExodusCache
					if entry.Exodus != nil && entry.Exodus.PackageName == it.PackageName {
						ttl := exodusCacheTTL
						if entry.Exodus.Status == "api_error" {
							ttl = exodusErrCacheTTL
						}
						if t, ok := parseISO(entry.Exodus.CheckedAt); ok && now.Sub(t) < ttl {
							ec = entry.Exodus
						}
					}
					if ec == nil && client.flags.Enabled("exodus_enrichment") && client.exodusBudget.Add(1) <= maxExodusPerRun {
						got := client.fetchExodusPrivacy(it.PackageName, now)
						ec = &got
						entry.Exodus = ec
						dirty = true
					}
					if ec != nil {
						it.ExodusStatus = ec.Status
						it.TrackersCount = ec.Count
						it.Trackers = ec.Trackers
						if ec.ReportURL != "" {
							it.ExodusURL = ec.ReportURL
						}
					}
				}
				if entry.IssueStats != nil {
					it.Closed90 = entry.IssueStats.Closed90
					it.Opened90 = entry.IssueStats.Opened90
				}
				it.AlternativeTo = matchAlternativeTargets(*it, altsCfg)
				if client.flags.Enabled("checksum_verify") && it.HasAPK && len(it.Assets) > 0 {
					h, matched, hSrc := client.verifyPublishedChecksum(it.Assets, it.Assets[0])
					if h != "" && it.PrimarySHA256 == "" {
						it.PrimarySHA256 = h
					}
					it.ChecksumMatched = matched
					if hSrc != "" {
						it.HashSource = hSrc
					}
				}
				_, vRel := checkVersionSanity(it.Tag, it.VersionName, it.VersionCode)
				it.VersionReliable = vRel
				setProvenance(it, "version", staticForgeLabel(it.SourceForge), nowISO)
				if it.License != "" {
					setProvenance(it, "license", staticForgeLabel(it.SourceForge), nowISO)
				}
				if it.MinSDK > 0 {
					setProvenance(it, "min_sdk", "apk_inspector", nowISO)
				}
				if len(it.APKABIs) > 0 {
					setProvenance(it, "abis", "apk_inspector", nowISO)
				}
				if it.PrimarySHA256 != "" {
					setProvenance(it, "hash", it.HashSource, nowISO)
				}
				computeIntegrityAndWarnings(it, entry, now)
				it.SourceConfidence = computeSourceConfidence(*it)
				if dirty {
					entry.UpdatedAt = nowISO
					client.setCache(it.ID, entry)
				}
			}
		}()
	}
	for i := range items {
		enrichIdxCh <- i
	}
	close(enrichIdxCh)
	enrichWG.Wait()

	// Phase 2 & 3: Unified Multi-Signal Deduplication + Full Store Catalog Ingestion (thousands of verified apps!)
	validCats := make(map[string]bool, len(cfg.Categories))
	for _, c := range cfg.Categories {
		validCats[c.ID] = true
	}
	dedup := newDedupCatalog()
	quarantinedCount := 0
	var quarantineRecs []QuarantineRecord
	for _, it := range items {
		if ok, reason := validateQualityGate(it, validCats); !ok {
			quarantinedCount++
			quarantineRecs = append(quarantineRecs, QuarantineRecord{ID: it.ID, Reason: "qc:" + reason, FirstSeen: nowISO})
			if len(pending) < maxPendingItems {
				pending = append(pending, DiscoveryCandidate{
					FullName: it.FullName, HTMLURL: it.HTMLURL, Description: it.Description,
					Stars: it.Stars, HasAPK: it.HasAPK, Categories: it.Categories,
					Reason: "qc:" + reason, Status: "Quarantined Quality Gate", CheckedAt: nowISO,
				})
			}
			continue
		}
		dedup.AddOrMerge(it, staticForgeLabel(it.SourceForge), nowISO)
	}

	ingestStoreRecords := func(records []StoreCatalogRecord, sourceName string) {
		for _, rec := range records {
			cand, accepted, rejReason := storeRecordToOutputItem(rec, cfg.Categories, catByID, now)
			if !accepted {
				quarantinedCount++
				quarantineRecs = append(quarantineRecs, QuarantineRecord{ID: rec.PackageName, Reason: rejReason, FirstSeen: nowISO})
				if len(pending) < maxPendingItems && !rec.Archived {
					pending = append(pending, DiscoveryCandidate{
						FullName: rec.PackageName, HTMLURL: rec.StoreURL, Description: rec.Summary,
						HasAPK: rec.APKURL != "", Categories: rec.StoreCategories,
						Reason: rejReason, Status: "Pending Classification Review", CheckedAt: nowISO,
					})
				}
				continue
			}
			if ok, qcReason := validateQualityGate(cand, validCats); !ok {
				quarantinedCount++
				quarantineRecs = append(quarantineRecs, QuarantineRecord{ID: cand.ID, Reason: "qc:" + qcReason, FirstSeen: nowISO})
				continue
			}
			cand.AlternativeTo = matchAlternativeTargets(cand, altsCfg)
			computeIntegrityAndWarnings(&cand, cacheEntry{}, now)
			cand.SourceConfidence = computeSourceConfidence(cand)
			dedup.AddOrMerge(cand, sourceName, nowISO)
		}
	}
	ingestStoreRecords(fdroidFullCache.Records, "F-Droid")
	ingestStoreRecords(izzyFullCache.Records, "IzzyOnDroid")
	ingestStoreRecords(fdroidArchCache.Records, "F-Droid Archive")
	items = dedup.Items

	activeCount, lowActCount, archivedCount, unknownMaintCount, conflictsCount := 0, 0, 0, 0, 0
	for i := range items {
		it := &items[i]
		entry, _ := client.getCache(it.ID)
		hasIssues := entry.IssueStats != nil
		var expl ScoreExplanation
		var ovPtr *OverrideEntry
		if ov, ok := overrides.Entries[strings.ToLower(it.FullName)]; ok {
			ovCopy := ov
			ovPtr = &ovCopy
			if ov.PrimaryCategory != "" {
				it.PrimaryCategory = ov.PrimaryCategory
			}
			if len(ov.Categories) > 0 {
				it.Categories = ov.Categories
				it.ClassificationConfidence = 1.0
			}
		}
		it.DisplayName = computeDisplayName(it.Name, it.Owner, it.StoreTitle, ovPtr)
		_, vRel := checkVersionSanity(it.Tag, it.VersionName, it.VersionCode)
		it.VersionReliable = vRel
		it.IntegrityLabelAR, it.IntegrityLabelEN = integrityLabels(it.IntegrityStatus)
		it.RadarScore, it.ScoreLabel, it.ScoreBreakdown, it.HealthLabel, expl, it.DataConfidence = computeRadarScoreV4(*it, it.Closed90, it.Opened90, hasIssues, now)
		it.ScoringProfile = expl.Profile
		it.ScoreExplanation = &expl
		it.DiscoveryTags = computeDiscoveryTags(*it, now)
		if it.ExodusStatus == "checked_clean" || it.ExodusStatus == "checked_trackers" {
			exodusCheckedCount++
			if it.ExodusStatus == "checked_clean" {
				trackerFreeCount++
			}
		}
		integrityWarningsCount += len(it.IntegrityWarnings)
		if len(it.SourceConflicts) > 0 {
			conflictsCount++
		}
		if it.MaintenanceStatus == "" {
			it.MaintenanceStatus = classifyMaintenanceStatus(*it, false, now)
		}
		switch it.MaintenanceStatus {
		case "active":
			activeCount++
		case "low_activity":
			lowActCount++
		case "archived":
			archivedCount++
		default:
			unknownMaintCount++
		}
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
		if len(it.Screenshots) > 0 {
			withScreenshots++
		}
		if it.VisualSource == "fastlane" || it.VisualSource == "readme" {
			visualEnriched++
		}
		if it.APKInspected {
			apkInspectedCount++
		}
		if it.NoInternetVerified {
			noInternetCount++
		}
		if it.SignatureChanged {
			certAlertCount++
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
		if items[i].ReleaseDate != items[j].ReleaseDate {
			return items[i].ReleaseDate > items[j].ReleaseDate
		}
		return items[i].ID < items[j].ID
	})

	sort.Slice(pending, func(i, j int) bool {
		return pending[i].Stars > pending[j].Stars
	})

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

	// Assign deterministic static SEO slugs & generate /app/<slug>/, sitemap.xml, robots.txt, and /obtainium/*.json
	assignStaticSlugs(items)
	catCoverage := computeCategoryCoverage(cfg.Categories, items, pending, prevIDs, dedup.DupCounts)
	prevCatCounts := make(map[string]int, len(catCoverage))
	for _, cc := range catCoverage {
		prevCatCounts[cc.ID] = cc.TotalDiscovered
	}
	client.cache.PrevCatCounts = prevCatCounts
	if client.cache.QuarantineSeen == nil {
		client.cache.QuarantineSeen = make(map[string]string)
	}
	quarantineReasons, _ := writeQuarantineReport(quarantineRecs, client.cache.QuarantineSeen, nowISO)
	for _, qr := range quarantineRecs {
		if _, exists := client.cache.QuarantineSeen[qr.ID]; !exists {
			client.cache.QuarantineSeen[qr.ID] = nowISO
		}
	}
	aotw := (*AppOfTheWeek)(nil)
	if flags.Enabled("app_of_the_week") {
		aotw = pickAppOfTheWeek(items, now)
	}
	preStats := OutputStats{
		Total: len(items), AppsCount: appsCount, EnginesCount: enginesCount,
		CategoriesCount: len(outCats), AvgScore: avgScore, ExodusCheckedCount: exodusCheckedCount,
	}
	_ = generateOGImages(items, preStats, flags.Enabled("og_png"))
	_ = generateBadgesSVG(items, flags.Enabled("badges_svg"))
	_ = generateAtomFeeds(items, outCats, now, flags.Enabled("per_app_feeds"))
	digestURL := generateWeeklyDigest(items, prevIDs, now, flags.Enabled("weekly_digest"))
	_ = generateStaticAPIv1(items, outCats, now, flags.Enabled("static_api_v1"))
	shardsManifest, shardErr := writeShardsAndAnalytics(items, cfg.Categories, catCoverage, now)
	if shardErr != nil {
		slog.Warn("shards write failed", "err", shardErr)
	}
	staticPages, alternativePages, obtainiumPacks, genErr := generateStaticSiteAndPacks(items, outCats, altsCfg, preStats, aotw, digestURL, now)
	if genErr != nil {
		slog.Warn("static gen warning", "err", genErr)
	}

	// Build RSS 2.0 feed.xml
	feedBytes, feedCount, err := buildRSSFeed(items, catLabels, now)
	if err != nil {
		fmt.Fprintf(os.Stderr, "feed warning: %v\n", err)
	} else if err := writeFileAtomic(feedFile, feedBytes); err != nil {
		fmt.Fprintf(os.Stderr, "failed writing %s: %v\n", feedFile, err)
	}

	// Write pending_review.json
	prOut := PendingReviewOutput{
		GeneratedAt: nowISO,
		Engine:      engineVersion,
		Count:       len(pending),
		Candidates:  pending,
	}
	if pb, err := json.MarshalIndent(prOut, "", "  "); err == nil {
		_ = writeFileAtomic(pendingReviewFile, pb)
	}

	// Persist history.json and .radar-cache.json
	client.cache.History.UpdatedAt = nowISO
	pruneHistory(&client.cache.History, now)
	if hb, err := json.Marshal(client.cache.History); err == nil {
		_ = writeFileAtomic(historyFile, hb)
	}
	currRunIDs := make([]string, 0, len(items))
	for _, it := range items {
		currRunIDs = append(currRunIDs, it.ID)
	}
	sort.Strings(currRunIDs)
	client.cache.LastRunIDs = currRunIDs
	client.cache.Version = cacheVersion
	if cb, err := json.Marshal(client.cache); err == nil {
		_ = writeFileAtomic(cacheFile, cb)
	}

	stats := OutputStats{
		Total:              len(items),
		AppsCount:          appsCount,
		EnginesCount:       enginesCount,
		WithAPKCount:       withAPKCount,
		PinnedCount:        pinnedCount,
		Released24h:        released24h,
		Released7d:         released7d,
		RisingCount:        risingCount,
		HistoryDays:        len(client.cache.History.Snapshots),
		CategoriesCount:    len(outCats),
		FeedItems:          feedCount,
		StoreEnriched:      storeEnriched,
		VisualEnriched:     visualEnriched,
		WithScreenshots:    withScreenshots,
		APKInspectedCount:  apkInspectedCount,
		NoInternetCount:    noInternetCount,
		ExternalForgeCount: externalForgeCount,
		CertAlertCount:     certAlertCount,
		StaticPages:            staticPages,
		AlternativePages:       alternativePages,
		ObtainiumPacks:         obtainiumPacks,
		ExodusCheckedCount:     exodusCheckedCount,
		TrackerFreeCount:       trackerFreeCount,
		IntegrityWarningsCount: integrityWarningsCount,
		ActiveCount:            activeCount,
		LowActivityCount:       lowActCount,
		ArchivedCount:          archivedCount,
		UnknownMaintCount:      unknownMaintCount,
		ShardsCount:            len(shardsManifest.Shards),
		ConflictsCount:         conflictsCount,
		QuarantinedCount:       quarantinedCount,
		QuarantineReasons:      quarantineReasons,
		Metrics: RunMetrics{
			APICalls:    client.apiCalls.Load(),
			ETag304Hits: client.etagHits.Load(),
			Rate304Pct:  math.Round(float64(client.etagHits.Load())*1000.0/math.Max(1, float64(client.apiCalls.Load()+client.etagHits.Load()))) / 10.0,
			DurationMs:  time.Since(start).Milliseconds(),
			Adapters:    []AdapterHealth{fdAdapter.Health(), archAdapter.Health(), izzyAdapter.Health(), client.ghBreaker.Health(), client.exodusBreaker.Health()},
		},
		Adapters:               []AdapterRunReport{repFDroid, repArch, repIzzy, repComm},
		FailedChecks:       failedChecks,
		PendingDiscoveries: len(pending),
		Freshness:          freshDist,
		RateLimitRemaining: int(client.rateRemaining.Load()),
		SearchIndexVersion: searchIndexVersion,
		ETagHits:           client.etagHits.Load(),
		APICalls:           client.apiCalls.Load(),
		DurationMs:         time.Since(start).Milliseconds(),
		AvgScore:           avgScore,
	}

	out := RadarOutput{
		SchemaVersion: schemaVersion,
		GeneratedAt:   nowISO,
		Engine:        engineVersion,
		FeedURL:          siteURL + feedFile,
		ShardsManifest:   siteURL + shardsManifestRel,
		IndexMinURL:      siteURL + indexMinFile,
		StatusURL:        siteURL + statusFile,
		DigestURL:        digestURL,
		AppOfTheWeek:     aotw,
		Stats:            stats,
		CategoryCoverage: catCoverage,
		Groups:        cfg.Groups,
		Categories:    outCats,
		Apps:          items,
	}

	// Keep monolithic apps.json fast & compact on mobile (full verbose details live in data/shards/cat-<id>.json!)
	if len(out.Apps) > 1500 {
		compactApps := make([]OutputItem, len(out.Apps))
		for i, a := range out.Apps {
			if i >= 250 {
				a.PermissionDetails = nil
				if len(a.Screenshots) > 2 {
					a.Screenshots = a.Screenshots[:2]
				}
				if len(a.Assets) > 2 {
					a.Assets = a.Assets[:2]
				}
			}
			compactApps[i] = a
		}
		out.Apps = compactApps
	}
	outBytes, err := json.Marshal(out)
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal failed: %v\n", err)
		os.Exit(1)
	}
	diffMD := buildDiffReportMarkdown(prevIDs, items, stats, now)
	_ = writeFileAtomic(diffReportFile, []byte(diffMD))
	if err := writeFileAtomic(outputFile, outBytes); err != nil {
		fmt.Fprintf(os.Stderr, "failed writing %s: %v\n", outputFile, err)
		os.Exit(1)
	}
	if flags.Enabled("status_json") {
		_ = writeStatusJSON(stats, catCoverage, nowISO)
	}
	if err := generateIndexMinJSON(out, flags.Enabled("index_min")); err != nil {
		slog.Warn("index.min.json warning", "err", err)
	}
	_ = injectHomepageSSR("index.html", items, outCats, stats, aotw)

	fmt.Printf(
		"Saved %d items (%d apps, %d engines, %d store, %d visual, %d apk-insp, %d offline, %d exodus, %d seo, %d alts, %d obt, avg %.1f) in %dms | API: %d | 304: %d\n",
		stats.Total, stats.AppsCount, stats.EnginesCount, stats.StoreEnriched, stats.VisualEnriched,
		stats.APKInspectedCount, stats.NoInternetCount, stats.ExodusCheckedCount, stats.StaticPages,
		stats.AlternativePages, stats.ObtainiumPacks, stats.AvgScore, stats.DurationMs, stats.APICalls, stats.ETagHits,
	)
}
