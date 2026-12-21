package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

var (
	reMDAPKLink = regexp.MustCompile(`\[([^\]]+\.apk[^\]]*)\]\((https?://[^)\s]+|/uploads/[^)\s]+)\)`)
)

// cleanForgeSegments extracts a clean repository slug from URL path segments.
func cleanGitLabSegments(rawPath string) string {
	trimmed := strings.Trim(strings.TrimSpace(rawPath), "/")
	if trimmed == "" {
		return ""
	}
	parts := strings.Split(trimmed, "/")
	var kept []string
	for _, seg := range parts {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		// GitLab uses "/-/" (or trailing "/-") to separate project path from sub-resources
		if seg == "-" {
			break
		}
		kept = append(kept, seg)
	}
	if len(kept) < 2 {
		return ""
	}
	last := len(kept) - 1
	kept[last] = strings.TrimSuffix(kept[last], ".git")
	if kept[last] == "" {
		return ""
	}
	return strings.Join(kept, "/")
}

func cleanCodebergSegments(rawPath string) string {
	trimmed := strings.Trim(strings.TrimSpace(rawPath), "/")
	if trimmed == "" {
		return ""
	}
	parts := strings.Split(trimmed, "/")
	if len(parts) < 2 {
		return ""
	}
	owner := strings.TrimSpace(parts[0])
	repo := strings.TrimSuffix(strings.TrimSpace(parts[1]), ".git")
	if owner == "" || repo == "" {
		return ""
	}
	return owner + "/" + repo
}

func parseForgeURL(raw string) (forge string, slug string) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", ""
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "", ""
	}
	host := strings.ToLower(strings.TrimPrefix(u.Hostname(), "www."))
	switch host {
	case "codeberg.org":
		if p := cleanCodebergSegments(u.Path); p != "" {
			return "codeberg", p
		}
	case "gitlab.com":
		if p := cleanGitLabSegments(u.Path); p != "" {
			return "gitlab", p
		}
	case "github.com":
		if p := normalizeRepoSlug(s); p != "" {
			return "github", p
		}
	}
	return "", ""
}

// Parse any repo reference:
//   "owner/repo" -> ("github", "owner/repo")
//   "https://github.com/owner/repo" -> ("github", "owner/repo")
//   "https://codeberg.org/owner/repo" -> ("codeberg", "owner/repo")
//   "https://gitlab.com/group/repo" -> ("gitlab", "group/repo")
func parseForgeRef(raw string) (forge string, slug string) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", ""
	}
	if strings.HasPrefix(strings.ToLower(s), "http://") || strings.HasPrefix(strings.ToLower(s), "https://") {
		if f, sl := parseForgeURL(s); f != "" && sl != "" {
			return f, sl
		}
		return "", ""
	}
	if ghSlug := normalizeRepoSlug(s); ghSlug != "" {
		return "github", ghSlug
	}
	return "", ""
}

func makeJobKey(forge, slug string) string {
	low := strings.ToLower(strings.TrimSpace(slug))
	if forge == "" || forge == "github" {
		return low
	}
	return forge + ":" + low
}

// Extract canonical forge key from F-Droid / IzzyOnDroid sourceCode URLs (supports GitHub, Codeberg, GitLab)
func extractStoreRepoKey(urls ...string) string {
	for _, raw := range urls {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if slug := extractGitHubSlug(s); slug != "" {
			return slug
		}
		if f, sl := parseForgeURL(s); f != "" && sl != "" {
			return makeJobKey(f, sl)
		}
	}
	return ""
}

// Codeberg (Gitea/Forgejo API v1) structs
type cbRepo struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	FullName    string `json:"full_name"`
	Description string `json:"description"`
	HTMLURL     string `json:"html_url"`
	Website     string `json:"website"`
	Archived    bool   `json:"archived"`
	Fork        bool   `json:"fork"`
	Stars       int    `json:"stars_count"`
	Forks       int    `json:"forks_count"`
	OpenIssues  int    `json:"open_issues_count"`
	Language    string `json:"language"`
	UpdatedAt   string `json:"updated_at"`
	CreatedAt   string `json:"created_at"`
}

type cbTopicsResp struct {
	Topics []string `json:"topics"`
}

type cbAsset struct {
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	DownloadURL string `json:"browser_download_url"`
}

type cbRelease struct {
	TagName     string    `json:"tag_name"`
	HTMLURL     string    `json:"html_url"`
	PublishedAt string    `json:"published_at"`
	CreatedAt   string    `json:"created_at"`
	Prerelease  bool      `json:"prerelease"`
	Draft       bool      `json:"draft"`
	Body        string    `json:"body"`
	Assets      []cbAsset `json:"assets"`
}

// GitLab REST API v4 structs
type glProject struct {
	ID           int64    `json:"id"`
	Name         string   `json:"name"`
	PathWithNS   string   `json:"path_with_namespace"`
	Description  string   `json:"description"`
	WebURL       string   `json:"web_url"`
	Archived     bool     `json:"archived"`
	Stars        int      `json:"star_count"`
	Forks        int      `json:"forks_count"`
	OpenIssues   int      `json:"open_issues_count"`
	Topics       []string `json:"topics"`
	LastActivity string   `json:"last_activity_at"`
	CreatedAt    string   `json:"created_at"`
}

type glReleaseLink struct {
	Name           string `json:"name"`
	URL            string `json:"url"`
	DirectAssetURL string `json:"direct_asset_url"`
}

type glRelease struct {
	TagName     string `json:"tag_name"`
	Description string `json:"description"`
	ReleasedAt  string `json:"released_at"`
	CreatedAt   string `json:"created_at"`
	Links       struct {
		Self string `json:"self"`
	} `json:"_links"`
	Assets struct {
		Links []glReleaseLink `json:"links"`
	} `json:"assets"`
}

func (c *radarClient) doExternalGET(endpoint, etag string) (int, []byte, string, error) {
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			cancel()
			return 0, nil, "", err
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "open-android-radar/"+engineVersion)
		if etag != "" {
			req.Header.Set("If-None-Match", etag)
		}
		resp, err := c.http.Do(req)
		if err != nil {
			cancel()
			lastErr = err
			if attempt == 0 {
				time.Sleep(700 * time.Millisecond)
				continue
			}
			return 0, nil, "", lastErr
		}
		newETag := strings.TrimSpace(resp.Header.Get("ETag"))
		if resp.StatusCode == http.StatusNotModified {
			resp.Body.Close()
			cancel()
			c.etagHits.Add(1)
			return resp.StatusCode, nil, etag, nil
		}
		body, rErr := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
		resp.Body.Close()
		cancel()

		if (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500) && attempt == 0 {
			lastErr = fmt.Errorf("external HTTP %d", resp.StatusCode)
			time.Sleep(1500 * time.Millisecond)
			continue
		}
		return resp.StatusCode, body, newETag, rErr
	}
	return 0, nil, "", lastErr
}

func (c *radarClient) processExternalJob(job *repoJob, now time.Time) jobResult {
	switch job.forge {
	case "codeberg":
		return c.processCodebergJob(job, now)
	case "gitlab":
		return c.processGitLabJob(job, now)
	default:
		return jobResult{job: job, checkStatus: "error", err: errors.New("unsupported forge")}
	}
}

func (c *radarClient) processCodebergJob(job *repoJob, now time.Time) jobResult {
	nowISO := now.Format(time.RFC3339)
	res := jobResult{job: job, checkStatus: "ok"}
	entry, hasCache := c.getCache(job.key)

	parts := strings.Split(job.fullName, "/")
	if len(parts) != 2 {
		res.checkStatus = "error"
		res.err = errors.New("invalid codeberg slug")
		return res
	}
	oEsc, rEsc := url.PathEscape(parts[0]), url.PathEscape(parts[1])

	repoURL := fmt.Sprintf("https://codeberg.org/api/v1/repos/%s/%s", oEsc, rEsc)
	code, body, newETag, err := c.doExternalGET(repoURL, entry.RepoETag)
	repoOK := false
	switch {
	case code == http.StatusNotModified && hasCache && entry.Repo != nil:
		res.repo = entry.Repo
		repoOK = true
	case code == http.StatusOK:
		var r cbRepo
		if json.Unmarshal(body, &r) == nil {
			fn := strings.TrimSpace(r.FullName)
			if fn == "" {
				fn = job.fullName
			}
			nm := strings.TrimSpace(r.Name)
			if nm == "" {
				nm = parts[1]
			}
			htmlLink := sanitizeHTTPS(r.HTMLURL)
			if htmlLink == "" {
				htmlLink = "https://codeberg.org/" + fn
			}
			gh := &ghRepo{
				ID:          r.ID,
				Name:        nm,
				FullName:    fn,
				Description: r.Description,
				HTMLURL:     htmlLink,
				Homepage:    r.Website,
				Archived:    r.Archived,
				Fork:        r.Fork,
				Stars:       r.Stars,
				Forks:       r.Forks,
				OpenIssues:  r.OpenIssues,
				Language:    r.Language,
				PushedAt:    r.UpdatedAt,
				CreatedAt:   r.CreatedAt,
			}
			// Optional topics fetch
			tCode, tBody, _, tErr := c.doExternalGET(repoURL+"/topics", "")
			if tErr == nil && tCode == http.StatusOK {
				var tr cbTopicsResp
				if json.Unmarshal(tBody, &tr) == nil {
					gh.Topics = tr.Topics
				}
			}
			res.repo = gh
			entry.Repo = gh
			entry.RepoETag = newETag
			repoOK = true
		}
	case hasCache && entry.Repo != nil:
		res.repo = entry.Repo
		res.checkStatus = "cached_fallback"
	default:
		res.checkStatus = "error"
		res.err = fmt.Errorf("codeberg repo HTTP %d: %v", code, err)
		return res
	}

	if res.repo == nil || res.repo.Archived {
		return res
	}

	relURL := fmt.Sprintf("https://codeberg.org/api/v1/repos/%s/%s/releases?limit=6", oEsc, rEsc)
	rCode, rBody, rETag, _ := c.doExternalGET(relURL, entry.ReleasesETag)
	relOK := false
	var picked *cachedRelease
	switch {
	case rCode == http.StatusNotModified && entry.Release != nil:
		picked = entry.Release
		relOK = true
	case rCode == http.StatusOK:
		relOK = true
		entry.ReleasesETag = rETag
		var list []cbRelease
		if json.Unmarshal(rBody, &list) == nil {
			var ghList []ghRelease
			for _, cr := range list {
				var gAssets []ghAsset
				for _, a := range cr.Assets {
					gAssets = append(gAssets, ghAsset{Name: a.Name, Size: a.Size, DownloadURL: a.DownloadURL})
				}
				ghList = append(ghList, ghRelease{
					TagName:     cr.TagName,
					HTMLURL:     cr.HTMLURL,
					PublishedAt: cr.PublishedAt,
					CreatedAt:   cr.CreatedAt,
					Prerelease:  cr.Prerelease,
					Draft:       cr.Draft,
					Body:        cr.Body,
					Assets:      gAssets,
				})
			}
			if best := pickBestRelease(ghList); best != nil {
				picked = convertRelease(*best)
			}
		}
	default:
		if entry.Release != nil {
			picked = entry.Release
			res.checkStatus = "cached_fallback"
		}
	}

	if picked != nil {
		entry.ReleaseFound = true
		entry.Release = picked
		res.rel = picked
	}
	if repoOK && relOK {
		entry.LastSuccessfulCheck = nowISO
		res.lastSuccessfulCheck = nowISO
	} else {
		res.lastSuccessfulCheck = entry.LastSuccessfulCheck
	}
	entry.UpdatedAt = nowISO
	c.setCache(job.key, entry)
	return res
}

func (c *radarClient) processGitLabJob(job *repoJob, now time.Time) jobResult {
	nowISO := now.Format(time.RFC3339)
	res := jobResult{job: job, checkStatus: "ok"}
	entry, hasCache := c.getCache(job.key)

	encPath := url.PathEscape(job.fullName)
	projURL := fmt.Sprintf("https://gitlab.com/api/v4/projects/%s", encPath)
	code, body, newETag, err := c.doExternalGET(projURL, entry.RepoETag)
	repoOK := false
	switch {
	case code == http.StatusNotModified && hasCache && entry.Repo != nil:
		res.repo = entry.Repo
		repoOK = true
	case code == http.StatusOK:
		var p glProject
		if json.Unmarshal(body, &p) == nil {
			fn := strings.TrimSpace(p.PathWithNS)
			if fn == "" {
				fn = job.fullName
			}
			nm := strings.TrimSpace(p.Name)
			if nm == "" {
				segs := strings.Split(fn, "/")
				nm = segs[len(segs)-1]
			}
			webLink := sanitizeHTTPS(p.WebURL)
			if webLink == "" {
				webLink = "https://gitlab.com/" + fn
			}
			gh := &ghRepo{
				ID:          p.ID,
				Name:        nm,
				FullName:    fn,
				Description: p.Description,
				HTMLURL:     webLink,
				Archived:    p.Archived,
				Stars:       p.Stars,
				Forks:       p.Forks,
				OpenIssues:  p.OpenIssues,
				Topics:      p.Topics,
				PushedAt:    p.LastActivity,
				CreatedAt:   p.CreatedAt,
			}
			res.repo = gh
			entry.Repo = gh
			entry.RepoETag = newETag
			repoOK = true
		}
	case hasCache && entry.Repo != nil:
		res.repo = entry.Repo
		res.checkStatus = "cached_fallback"
	default:
		res.checkStatus = "error"
		res.err = fmt.Errorf("gitlab project HTTP %d: %v", code, err)
		return res
	}

	if res.repo == nil || res.repo.Archived {
		return res
	}

	relURL := fmt.Sprintf("https://gitlab.com/api/v4/projects/%s/releases?per_page=6", encPath)
	rCode, rBody, rETag, _ := c.doExternalGET(relURL, entry.ReleasesETag)
	relOK := false
	var picked *cachedRelease
	switch {
	case rCode == http.StatusNotModified && entry.Release != nil:
		picked = entry.Release
		relOK = true
	case rCode == http.StatusOK:
		relOK = true
		entry.ReleasesETag = rETag
		var list []glRelease
		if json.Unmarshal(rBody, &list) == nil {
			for _, gr := range list {
				cand := convertGitLabRelease(gr, res.repo.HTMLURL)
				if picked == nil || (releaseHasAPK(cand) && !releaseHasAPK(picked)) {
					picked = cand
				}
				if releaseHasAPK(picked) {
					break
				}
			}
		}
	default:
		if entry.Release != nil {
			picked = entry.Release
			res.checkStatus = "cached_fallback"
		}
	}

	if picked != nil {
		entry.ReleaseFound = true
		entry.Release = picked
		res.rel = picked
	}
	if repoOK && relOK {
		entry.LastSuccessfulCheck = nowISO
		res.lastSuccessfulCheck = nowISO
	} else {
		res.lastSuccessfulCheck = entry.LastSuccessfulCheck
	}
	entry.UpdatedAt = nowISO
	c.setCache(job.key, entry)
	return res
}

func convertGitLabRelease(gr glRelease, webURL string) *cachedRelease {
	pub := strings.TrimSpace(gr.ReleasedAt)
	if pub == "" {
		pub = strings.TrimSpace(gr.CreatedAt)
	}
	seen := make(map[string]bool)
	var apks []OutputAsset
	addAPK := func(name, dl string) {
		dl = strings.TrimSpace(dl)
		if strings.HasPrefix(dl, "/uploads/") && webURL != "" {
			dl = strings.TrimRight(webURL, "/") + dl
		}
		if !strings.HasPrefix(dl, "https://") || seen[dl] {
			return
		}
		cleanName := strings.TrimSpace(name)
		if !strings.HasSuffix(strings.ToLower(cleanName), ".apk") {
			if idx := strings.LastIndex(dl, "/"); idx >= 0 {
				cleanName = dl[idx+1:]
			}
		}
		if idx := strings.IndexAny(cleanName, "?#"); idx >= 0 {
			cleanName = cleanName[:idx]
		}
		if !strings.HasSuffix(strings.ToLower(cleanName), ".apk") {
			return
		}
		seen[dl] = true
		abi, variant := detectAPKMeta(cleanName)
		apks = append(apks, OutputAsset{
			Name:    cleanName,
			URL:     dl,
			SizeMB:  0,
			ABI:     abi,
			Variant: variant,
		})
	}

	for _, lk := range gr.Assets.Links {
		dl := lk.DirectAssetURL
		if dl == "" {
			dl = lk.URL
		}
		addAPK(lk.Name, dl)
	}
	for _, m := range reMDAPKLink.FindAllStringSubmatch(gr.Description, 12) {
		if len(m) >= 3 {
			addAPK(m[1], m[2])
		}
	}

	sort.Slice(apks, func(i, j int) bool {
		si, sj := scoreAPKAsset(apks[i]), scoreAPKAsset(apks[j])
		if si != sj {
			return si > sj
		}
		return apks[i].Name < apks[j].Name
	})
	if len(apks) > 10 {
		apks = apks[:10]
	}

	htmlLink := gr.Links.Self
	if !strings.HasPrefix(htmlLink, "https://") && webURL != "" {
		htmlLink = strings.TrimRight(webURL, "/") + "/-/releases/" + url.PathEscape(gr.TagName)
	}
	lowTag := strings.ToLower(gr.TagName)
	isPre := strings.Contains(lowTag, "alpha") || strings.Contains(lowTag, "beta") || strings.Contains(lowTag, "rc") || strings.Contains(lowTag, "nightly")

	return &cachedRelease{
		TagName:     gr.TagName,
		HTMLURL:     htmlLink,
		PublishedAt: pub,
		Prerelease:  isPre,
		Notes:       cleanReleaseNotes(gr.Description),
		BodySHA256:  extractBodySHA256(gr.Description),
		Assets:      apks,
	}
}
