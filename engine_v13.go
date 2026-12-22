package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	featuresFile   = "config/features.json"
	overridesFile  = "data/overrides.json"
	quarantineFile = "data/quarantine.json"
	statusFile     = "status.json"
	maxChecksumRaw = 256 << 10
)

var (
	reAssetTokenSplit = regexp.MustCompile(`[^a-z0-9]+`)
	reChecksumPair    = regexp.MustCompile(`(?i)\b([0-9a-f]{64})\b(?:\s+\*?(\S+))?`)
)

type FeatureFlags struct {
	Version string          `json:"version"`
	Flags   map[string]bool `json:"flags"`
}

func loadFeatureFlags() FeatureFlags {
	ff := FeatureFlags{Version: "13.0.0", Flags: map[string]bool{}}
	if b, err := os.ReadFile(featuresFile); err == nil {
		_ = json.Unmarshal(b, &ff)
	}
	if ff.Flags == nil {
		ff.Flags = map[string]bool{}
	}
	return ff
}

func (f FeatureFlags) Enabled(key string) bool {
	if f.Flags == nil {
		return true
	}
	if v, ok := f.Flags[key]; ok {
		return v
	}
	return true
}

type OverrideEntry struct {
	DisplayName        string   `json:"display_name,omitempty"`
	PrimaryCategory    string   `json:"primary_category,omitempty"`
	Categories         []string `json:"categories,omitempty"`
	PreferAssetTokens  []string `json:"prefer_asset_tokens,omitempty"`
	ExcludeAssetTokens []string `json:"exclude_asset_tokens,omitempty"`
	Reason             string   `json:"reason,omitempty"`
}

type OverridesFile struct {
	Version string                   `json:"version"`
	Entries map[string]OverrideEntry `json:"entries"`
}

func loadManualOverrides() OverridesFile {
	of := OverridesFile{Entries: map[string]OverrideEntry{}}
	if b, err := os.ReadFile(overridesFile); err == nil {
		_ = json.Unmarshal(b, &of)
	}
	norm := make(map[string]OverrideEntry, len(of.Entries))
	for k, v := range of.Entries {
		norm[strings.ToLower(strings.TrimSpace(k))] = v
	}
	of.Entries = norm
	return of
}

type AdapterHealth struct {
	Name            string  `json:"name"`
	State           string  `json:"circuit_state"`
	ConsecutiveFail int     `json:"consecutive_failures"`
	TotalCalls      int64   `json:"total_calls"`
	Failures        int64   `json:"failures"`
	Cache304Hits    int64   `json:"cache_304_hits"`
	Rate304Pct      float64 `json:"rate_304_pct"`
	AvgLatencyMs    int64   `json:"avg_latency_ms"`
	LastError       string  `json:"last_error,omitempty"`
}

type SourceAdapter interface {
	Name() string
	Discover(ctx context.Context) ([]StoreCatalogRecord, error)
	Fetch(ctx context.Context, id string) (*StoreCatalogRecord, error)
	Health() AdapterHealth
}

type CircuitBreaker struct {
	mu               sync.Mutex
	name             string
	threshold        int
	cooldown         time.Duration
	state            string
	consecutiveFails int
	openedAt         time.Time
	totalCalls       int64
	failures         int64
	hits304          int64
	totalLatencyMs   int64
	lastErr          string
}

func newCircuitBreaker(name string, threshold int, cooldown time.Duration) *CircuitBreaker {
	if threshold <= 0 {
		threshold = 5
	}
	if cooldown <= 0 {
		cooldown = 30 * time.Second
	}
	return &CircuitBreaker{name: name, threshold: threshold, cooldown: cooldown, state: "closed"}
}

func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	if cb.state == "open" {
		if time.Since(cb.openedAt) >= cb.cooldown {
			cb.state = "half_open"
			return true
		}
		return false
	}
	return true
}

func (cb *CircuitBreaker) RecordSuccess(latencyMs int64, is304 bool) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.totalCalls++
	cb.totalLatencyMs += latencyMs
	if is304 {
		cb.hits304++
	}
	cb.consecutiveFails = 0
	cb.state = "closed"
}

func (cb *CircuitBreaker) RecordFailure(latencyMs int64, errMsg string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.totalCalls++
	cb.totalLatencyMs += latencyMs
	cb.failures++
	cb.consecutiveFails++
	cb.lastErr = errMsg
	if cb.consecutiveFails >= cb.threshold || cb.state == "half_open" {
		cb.state = "open"
		cb.openedAt = time.Now()
	}
}

func (cb *CircuitBreaker) Health() AdapterHealth {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	avg, pct304 := int64(0), 0.0
	if cb.totalCalls > 0 {
		avg = cb.totalLatencyMs / cb.totalCalls
		pct304 = float64(cb.hits304) * 100.0 / float64(cb.totalCalls)
	}
	return AdapterHealth{
		Name: cb.name, State: cb.state, ConsecutiveFail: cb.consecutiveFails,
		TotalCalls: cb.totalCalls, Failures: cb.failures, Cache304Hits: cb.hits304,
		Rate304Pct: float64(int(pct304*10)) / 10.0, AvgLatencyMs: avg, LastError: cb.lastErr,
	}
}

func jitteredBackoff(base time.Duration, attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	} else if attempt > 4 {
		attempt = 4
	}
	wait := base * time.Duration(1<<attempt)
	if n, err := rand.Int(rand.Reader, big.NewInt(250)); err == nil {
		wait += time.Duration(n.Int64()) * time.Millisecond
	}
	return wait
}

func parseRetryDelay(hdr http.Header, fallback time.Duration) time.Duration {
	if ra := strings.TrimSpace(hdr.Get("Retry-After")); ra != "" {
		if secs, err := strconv.Atoi(ra); err == nil && secs > 0 {
			if secs > 30 {
				secs = 30
			}
			return time.Duration(secs) * time.Second
		}
	}
	if strings.TrimSpace(hdr.Get("X-RateLimit-Remaining")) == "0" {
		if resetStr := strings.TrimSpace(hdr.Get("X-RateLimit-Reset")); resetStr != "" {
			if unixTs, err := strconv.ParseInt(resetStr, 10, 64); err == nil {
				until := time.Until(time.Unix(unixTs, 0))
				if until > 0 && until <= 35*time.Second {
					return until + 500*time.Millisecond
				}
			}
		}
	}
	return fallback
}

type StoreIndexAdapter struct {
	name      string
	indexURL  string
	repoBase  string
	pageBase  string
	isArchive bool
	maxLimit  int
	maxBytes  int64
	client    *radarClient
	breaker   *CircuitBreaker
	cache     FullStoreCache
	byPkg     map[string]*StoreCatalogRecord
}

func newStoreIndexAdapter(name, indexURL, repoBase, pageBase string, isArchive bool, maxLimit int, maxBytes int64, client *radarClient, prev FullStoreCache) *StoreIndexAdapter {
	return &StoreIndexAdapter{
		name: name, indexURL: indexURL, repoBase: repoBase, pageBase: pageBase,
		isArchive: isArchive, maxLimit: maxLimit, maxBytes: maxBytes,
		client: client, breaker: newCircuitBreaker(name, 3, 20*time.Second), cache: prev,
	}
}

func (a *StoreIndexAdapter) Name() string { return a.name }

func (a *StoreIndexAdapter) Discover(ctx context.Context) ([]StoreCatalogRecord, error) {
	if !a.breaker.Allow() {
		return a.cache.Records, fmt.Errorf("circuit breaker open for %s", a.name)
	}
	t0 := time.Now()
	nextCache, rep := a.client.fetchFullStoreAdapter(a.name, a.indexURL, a.repoBase, a.pageBase, a.isArchive, a.maxLimit, a.maxBytes, a.cache, time.Now().UTC())
	dur := time.Since(t0).Milliseconds()
	a.cache = nextCache
	if rep.Status == "error" {
		a.breaker.RecordFailure(dur, rep.Error)
		slog.Warn("store adapter failed", "adapter", a.name, "err", rep.Error, "cached_fallback", len(a.cache.Records))
		return a.cache.Records, fmt.Errorf("%s: %s", a.name, rep.Error)
	}
	a.breaker.RecordSuccess(dur, rep.Status == "cached_304")
	a.byPkg = make(map[string]*StoreCatalogRecord, len(a.cache.Records))
	for i := range a.cache.Records {
		r := &a.cache.Records[i]
		a.byPkg[strings.ToLower(r.PackageName)] = r
	}
	return a.cache.Records, nil
}

func (a *StoreIndexAdapter) Fetch(ctx context.Context, pkg string) (*StoreCatalogRecord, error) {
	if a.byPkg == nil {
		return nil, fmt.Errorf("adapter %s not indexed", a.name)
	}
	if r, ok := a.byPkg[strings.ToLower(pkg)]; ok {
		return r, nil
	}
	return nil, fmt.Errorf("package %s not found in %s", pkg, a.name)
}

func (a *StoreIndexAdapter) Health() AdapterHealth { return a.breaker.Health() }

func shouldRefreshJob(job *repoJob, entry cacheEntry, hasCache bool, now time.Time, tieredEnabled bool) bool {
	if !tieredEnabled || !hasCache || entry.Repo == nil || job.pinned {
		return true
	}
	if entry.NextCheckAt != "" {
		if nextT, ok := parseISO(entry.NextCheckAt); ok && now.Before(nextT) {
			return false
		}
	}
	return true
}

func computeNextCheckAt(job *repoJob, repo *ghRepo, rel *cachedRelease, now time.Time) string {
	if job.pinned {
		return now.Add(3 * time.Hour).UTC().Format(time.RFC3339)
	}
	ref := ""
	if rel != nil && rel.PublishedAt != "" {
		ref = rel.PublishedAt
	} else if repo != nil {
		ref = repo.PushedAt
	}
	if days, st := safeDaysSince(ref, now); st == "ok" && days <= 30 {
		return now.Add(3 * time.Hour).UTC().Format(time.RFC3339)
	}
	var h uint32 = 2166136261
	for i := 0; i < len(job.key); i++ {
		h ^= uint32(job.key[i])
		h *= 16777619
	}
	return now.Add(time.Duration(18+int(h%7)) * time.Hour).UTC().Format(time.RFC3339)
}

var osiApprovedSPDX = map[string]bool{
	"MIT": true, "Apache-2.0": true, "GPL-2.0": true, "GPL-3.0": true,
	"LGPL-2.1": true, "LGPL-3.0": true, "AGPL-3.0": true, "MPL-2.0": true,
	"BSD-2-Clause": true, "BSD-3-Clause": true, "ISC": true, "Unlicense": true,
	"Zlib": true, "CC0-1.0": true, "EPL-2.0": true, "EUPL-1.2": true, "BSL-1.0": true,
}

func normalizeSPDX(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || strings.EqualFold(s, "NOASSERTION") || strings.EqualFold(s, "NONE") || strings.EqualFold(s, "UNKNOWN") {
		return ""
	}
	s = strings.TrimSuffix(s, "-only")
	s = strings.TrimSuffix(s, "-or-later")
	s = strings.TrimSuffix(s, "+")
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "gplv3", "gpl3", "gpl-3", "gpl 3.0", "gnu general public license v3.0":
		return "GPL-3.0"
	case "gplv2", "gpl2", "gpl-2", "gpl 2.0":
		return "GPL-2.0"
	case "agplv3", "agpl3", "agpl-3":
		return "AGPL-3.0"
	case "lgplv3", "lgpl3", "lgpl-3":
		return "LGPL-3.0"
	case "lgplv2.1", "lgpl2.1", "lgpl-2.1":
		return "LGPL-2.1"
	case "apache 2.0", "apache2", "apache-2", "asl 2.0":
		return "Apache-2.0"
	case "mit license", "expat":
		return "MIT"
	case "mpl2", "mpl 2.0":
		return "MPL-2.0"
	case "bsd3", "bsd-3":
		return "BSD-3-Clause"
	case "bsd2", "bsd-2":
		return "BSD-2-Clause"
	}
	return s
}

func isOSILicense(raw string) bool { return osiApprovedSPDX[normalizeSPDX(raw)] }

func normalizePackageKey(pkg string) string {
	low := strings.ToLower(strings.TrimSpace(pkg))
	if low == "" {
		return ""
	}
	for _, suf := range []string{".fdroid", ".foss", ".libre", ".beta", ".alpha", ".nightly", ".debug", ".dev", ".play", ".gms", ".nogms"} {
		if strings.HasSuffix(low, suf) && strings.Count(low, ".") >= 2 {
			low = strings.TrimSuffix(low, suf)
		}
	}
	return low
}

var sourcePriorityTable = map[string]int{
	"F-Droid": 100, "IzzyOnDroid": 90, "GitHub": 80, "Codeberg": 78, "GitLab": 78, "F-Droid Archive": 30,
}

func sourcePriority(src string) int {
	for k, p := range sourcePriorityTable {
		if strings.EqualFold(strings.TrimSpace(src), k) {
			return p
		}
	}
	if strings.Contains(src, "F-Droid") && !strings.Contains(src, "Archive") {
		return 95
	}
	if strings.Contains(src, "Izzy") {
		return 88
	}
	return 50
}

type FieldProvenance struct {
	Source    string `json:"source"`
	CheckedAt string `json:"checked_at"`
}

func setProvenance(it *OutputItem, field, source, checkedAt string) {
	if field == "" || source == "" {
		return
	}
	if it.Provenance == nil {
		it.Provenance = make(map[string]FieldProvenance)
	}
	it.Provenance[field] = FieldProvenance{Source: source, CheckedAt: checkedAt}
}

type CertHistoryEntry struct {
	SHA256    string `json:"sha256"`
	Subject   string `json:"subject,omitempty"`
	Scheme    string `json:"scheme,omitempty"`
	Tag       string `json:"tag,omitempty"`
	FirstSeen string `json:"first_seen"`
	LastSeen  string `json:"last_seen"`
}

func recordCertHistory(hist []CertHistoryEntry, sha, subj, scheme, tag, nowISO string) []CertHistoryEntry {
	if sha == "" {
		return hist
	}
	for i := range hist {
		if hist[i].SHA256 == sha {
			hist[i].LastSeen = nowISO
			if hist[i].Scheme == "" && scheme != "" {
				hist[i].Scheme = scheme
			}
			return hist
		}
	}
	next := append([]CertHistoryEntry{{SHA256: sha, Subject: subj, Scheme: scheme, Tag: tag, FirstSeen: nowISO, LastSeen: nowISO}}, hist...)
	if len(next) > 8 {
		next = next[:8]
	}
	return next
}

func tokenizeAssetName(filename string) []string {
	low := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(filename), ".apk"))
	var out []string
	for _, t := range reAssetTokenSplit.Split(low, -1) {
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

func isDebugAssetName(filename string) bool {
	for _, t := range tokenizeAssetName(filename) {
		if t == "debug" || t == "unsigned" || t == "unaligned" {
			return true
		}
	}
	return false
}

func scoreAPKAssetV13(a OutputAsset, ov *OverrideEntry) int {
	tSet := make(map[string]bool)
	for _, t := range tokenizeAssetName(a.Name) {
		tSet[t] = true
	}
	s := 0
	switch a.ABI {
	case "arm64-v8a":
		s += 28
	case "universal":
		s += 24
	case "armeabi-v7a":
		s += 10
	case "x86_64":
		s += 4
	case "x86":
		s += 2
	}
	for _, pos := range []string{"fdroid", "foss", "oss", "nogms", "libre", "vanilla", "degoogled"} {
		if tSet[pos] {
			s += 20
			break
		}
	}
	if tSet["release"] || tSet["signed"] || tSet["standard"] {
		s += 8
	}
	for _, neg := range []string{"google", "gms", "play", "debug", "perfetto", "editor", "test", "unsigned", "unaligned", "instrumented"} {
		if tSet[neg] {
			s -= 30
		}
	}
	if tSet["wear"] || tSet["tv"] || tSet["androidtv"] || tSet["car"] || tSet["auto"] {
		s -= 15
	}
	if ov != nil {
		for _, pref := range ov.PreferAssetTokens {
			if tSet[strings.ToLower(pref)] {
				s += 35
			}
		}
		for _, excl := range ov.ExcludeAssetTokens {
			if tSet[strings.ToLower(excl)] {
				s -= 60
			}
		}
	}
	return s
}

func selectBestAPKAssets(apks []OutputAsset, ov *OverrideEntry) []OutputAsset {
	if len(apks) <= 1 {
		return apks
	}
	hasNonDebug := false
	for _, a := range apks {
		if !isDebugAssetName(a.Name) {
			hasNonDebug = true
			break
		}
	}
	out := append([]OutputAsset(nil), apks...)
	sort.SliceStable(out, func(i, j int) bool {
		if hasNonDebug {
			di, dj := isDebugAssetName(out[i].Name), isDebugAssetName(out[j].Name)
			if di != dj {
				return !di
			}
		}
		si, sj := scoreAPKAssetV13(out[i], ov), scoreAPKAssetV13(out[j], ov)
		if si != sj {
			return si > sj
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func checkVersionSanity(tag, versionName string, versionCode int64) (string, bool) {
	t, vn := strings.TrimSpace(tag), strings.TrimSpace(versionName)
	normTag := strings.TrimPrefix(strings.ToLower(t), "v")
	if vn == "1.0" && versionCode == 1 && normTag != "" && normTag != "1.0" && normTag != "1.0.0" {
		return t, false
	}
	if t != "" {
		return t, true
	}
	return vn, true
}

var genericRepoNames = map[string]bool{
	"android": true, "client": true, "app": true, "mobile": true, "notes": true,
	"clock": true, "launcher": true, "keyboard": true, "camera": true, "calendar": true,
	"files": true, "player": true, "sync": true, "reader": true, "browser": true,
	"wallet": true, "mail": true, "music": true, "gallery": true, "calculator": true,
	"contacts": true, "messages": true, "phone": true, "android-app": true,
	"android-client": true, "mobile-app": true, "application": true,
}

func computeDisplayName(repoName, owner, storeTitle string, ov *OverrideEntry) string {
	if ov != nil && strings.TrimSpace(ov.DisplayName) != "" {
		return strings.TrimSpace(ov.DisplayName)
	}
	rn := strings.TrimSpace(repoName)
	if genericRepoNames[strings.ToLower(rn)] {
		if st := strings.TrimSpace(storeTitle); st != "" && !genericRepoNames[strings.ToLower(st)] {
			return st
		}
		if ow := strings.TrimSpace(owner); ow != "" && !strings.EqualFold(ow, rn) {
			return ow + " · " + rn
		}
	}
	if rn == "" && storeTitle != "" {
		return strings.TrimSpace(storeTitle)
	}
	return rn
}

func (c *radarClient) verifyPublishedChecksum(assets []OutputAsset, primary OutputAsset) (string, bool, string) {
	var checksumAsset *OutputAsset
	for i := range assets {
		low := strings.ToLower(assets[i].Name)
		if (strings.HasSuffix(low, ".sha256") || strings.HasSuffix(low, ".sha256sum") || strings.Contains(low, "checksums") || strings.Contains(low, "sha256sums")) && strings.HasPrefix(assets[i].URL, "https://") {
			checksumAsset = &assets[i]
			break
		}
	}
	if checksumAsset == nil {
		if primary.SHA256 != "" {
			return primary.SHA256, false, "github_digest"
		}
		return "", false, ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, checksumAsset.URL, nil)
	if err != nil {
		return primary.SHA256, false, "github_digest"
	}
	req.Header.Set("User-Agent", "open-android-radar/"+engineVersion)
	resp, err := c.http.Do(req)
	if err != nil {
		return primary.SHA256, false, "github_digest"
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return primary.SHA256, false, "github_digest"
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxChecksumRaw))
	if err != nil {
		return primary.SHA256, false, "github_digest"
	}
	foundHash := parseChecksumForAsset(string(raw), primary.Name)
	if foundHash == "" {
		return primary.SHA256, false, "github_digest"
	}
	if primary.SHA256 != "" {
		return foundHash, strings.EqualFold(foundHash, primary.SHA256), "checksum_file"
	}
	return foundHash, false, "checksum_file"
}

func parseChecksumForAsset(content, assetName string) string {
	target := strings.ToLower(strings.TrimSpace(assetName))
	var singleHash string
	matches := reChecksumPair.FindAllStringSubmatch(content, 64)
	for _, m := range matches {
		h := strings.ToLower(m[1])
		fn := ""
		if len(m) >= 3 {
			fn = strings.ToLower(filepath.Base(strings.TrimSpace(m[2])))
		}
		if fn != "" && target != "" && fn == target {
			return h
		}
		if singleHash == "" {
			singleHash = h
		}
	}
	if len(matches) == 1 && singleHash != "" {
		return singleHash
	}
	return ""
}

func integrityLabels(status string) (ar, en string) {
	switch status {
	case "cert_matches_previous":
		return "شهادة التوقيع تطابق الإصدار السابق", "Certificate matches previous release"
	case "published_hash_matches":
		return "البصمة المنشورة تطابق ملف التحقق", "Published hash matches checksum file"
	case "published_hash":
		return "بصمة منشورة دون تحقق مستقل", "Published hash (not independently verified)"
	case "hash_mismatch", "mismatch":
		return "عدم تطابق في بصمة الملف أو شهادة التوقيع", "Hash or signing certificate mismatch"
	default:
		return "غير متاح حاليًا", "Unknown / unavailable"
	}
}

type QuarantineRecord struct {
	ID        string `json:"id"`
	Reason    string `json:"reason"`
	FirstSeen string `json:"first_seen"`
}

type QuarantineOutput struct {
	GeneratedAt string             `json:"generated_at"`
	Engine      string             `json:"engine"`
	Count       int                `json:"count"`
	Reasons     map[string]int     `json:"reasons"`
	Records     []QuarantineRecord `json:"records"`
}

func writeQuarantineReport(records []QuarantineRecord, prevFirstSeen map[string]string, nowISO string) (map[string]int, error) {
	reasons := make(map[string]int)
	outRecs := make([]QuarantineRecord, 0, len(records))
	seen := make(map[string]bool, len(records))
	for _, r := range records {
		key := r.ID + "|" + r.Reason
		if seen[key] {
			continue
		}
		seen[key] = true
		reasons[r.Reason]++
		fs := prevFirstSeen[r.ID]
		if fs == "" {
			fs = nowISO
		}
		outRecs = append(outRecs, QuarantineRecord{ID: r.ID, Reason: r.Reason, FirstSeen: fs})
	}
	sort.Slice(outRecs, func(i, j int) bool {
		if outRecs[i].Reason != outRecs[j].Reason {
			return outRecs[i].Reason < outRecs[j].Reason
		}
		return outRecs[i].ID < outRecs[j].ID
	})
	if err := os.MkdirAll(filepath.Dir(quarantineFile), 0755); err != nil {
		return reasons, err
	}
	b, err := json.MarshalIndent(QuarantineOutput{GeneratedAt: nowISO, Engine: engineVersion, Count: len(outRecs), Reasons: reasons, Records: outRecs}, "", "  ")
	if err != nil {
		return reasons, err
	}
	return reasons, writeFileAtomic(quarantineFile, b)
}

type RunMetrics struct {
	APICalls    int64           `json:"api_calls"`
	ETag304Hits int64           `json:"etag_304_hits"`
	Rate304Pct  float64         `json:"rate_304_pct"`
	DurationMs  int64           `json:"duration_ms"`
	Adapters    []AdapterHealth `json:"adapters"`
}

type StatusOutput struct {
	GeneratedAt      string             `json:"generated_at"`
	Engine           string             `json:"engine"`
	SchemaVersion    int                `json:"schema_version"`
	TotalProjects    int                `json:"total_projects"`
	Freshness        FreshnessDist      `json:"freshness_histogram"`
	Metrics          RunMetrics         `json:"metrics"`
	AdapterReports   []AdapterRunReport `json:"adapter_reports"`
	CategoryHealth   []CategoryCoverage `json:"category_completeness"`
	QuarantineReason map[string]int     `json:"quarantine_reasons"`
}

func writeStatusJSON(stats OutputStats, coverage []CategoryCoverage, nowISO string) error {
	b, err := json.MarshalIndent(StatusOutput{
		GeneratedAt: nowISO, Engine: engineVersion, SchemaVersion: schemaVersion,
		TotalProjects: stats.Total, Freshness: stats.Freshness, Metrics: stats.Metrics,
		AdapterReports: stats.Adapters, CategoryHealth: coverage, QuarantineReason: stats.QuarantineReasons,
	}, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(statusFile, b)
}

type AppOfTheWeek struct {
	Week        string `json:"week"`
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	DisplayName string `json:"display_name"`
	FullName    string `json:"full_name"`
	Description string `json:"description"`
	IconURL     string `json:"icon_url,omitempty"`
	RadarScore  int    `json:"radar_score"`
	Confidence  int    `json:"data_confidence"`
	Tag         string `json:"tag"`
	Category    string `json:"category"`
	StaticURL   string `json:"static_url,omitempty"`
	Algorithm   string `json:"algorithm"`
}

func pickAppOfTheWeek(items []OutputItem, now time.Time) *AppOfTheWeek {
	yr, wk := now.UTC().ISOWeek()
	weekStr := fmt.Sprintf("%04d-W%02d", yr, wk)
	var pool []OutputItem
	for _, it := range items {
		if !it.HasAPK || it.Type != "app" || it.MaintenanceStatus != "active" || it.RadarScore < 82 || it.DataConfidence < 80 || len(it.IntegrityWarnings) > 0 || len(it.AntiFeatures) > 0 {
			continue
		}
		if days, st := safeDaysSince(it.ReleaseDate, now); st != "ok" || days > 45 {
			continue
		}
		pool = append(pool, it)
	}
	if len(pool) == 0 {
		for _, it := range items {
			if it.HasAPK && it.Type == "app" && it.RadarScore >= 75 && it.DataConfidence >= 70 && len(it.AntiFeatures) == 0 {
				pool = append(pool, it)
			}
		}
	}
	if len(pool) == 0 {
		return nil
	}
	sort.Slice(pool, func(i, j int) bool {
		if pool[i].RadarScore != pool[j].RadarScore {
			return pool[i].RadarScore > pool[j].RadarScore
		}
		if pool[i].DataConfidence != pool[j].DataConfidence {
			return pool[i].DataConfidence > pool[j].DataConfidence
		}
		return pool[i].ID < pool[j].ID
	})
	topN := len(pool)
	if topN > 20 {
		topN = 20
	}
	chosen := pool[(yr*53+wk)%topN]
	name := chosen.DisplayName
	if name == "" {
		name = chosen.Name
	}
	cat := chosen.PrimaryCategory
	if cat == "" && len(chosen.Categories) > 0 {
		cat = chosen.Categories[0]
	}
	return &AppOfTheWeek{
		Week: weekStr, ID: chosen.ID, Slug: chosen.Slug, DisplayName: name, FullName: chosen.FullName,
		Description: staticTruncateRunes(chosen.Description, 220), IconURL: chosen.IconURL,
		RadarScore: chosen.RadarScore, Confidence: chosen.DataConfidence, Tag: chosen.Tag,
		Category: cat, StaticURL: chosen.StaticURL,
		Algorithm: "Deterministic ISO-week rotation over top 20 active APK apps (score>=82, confidence>=80, released<=45d, zero integrity warnings, zero anti-features).",
	}
}
