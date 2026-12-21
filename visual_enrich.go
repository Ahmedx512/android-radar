package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	visualTimeout         = 6 * time.Second
	maxVisualEnrichPerRun = 160
	visualCacheTTL        = 14 * 24 * time.Hour
	maxReadmeBytes        = 256 << 10
)

var (
	reMDImgExtract   = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	reHTMLImgExtract = regexp.MustCompile(`(?i)<img[^>]+src\s*=\s*["']([^"']+)["'][^>]*>`)
	reHTMLAltExtract = regexp.MustCompile(`(?i)alt\s*=\s*["']([^"']*)["']`)
)

type VisualCache struct {
	IconURL     string   `json:"icon_url,omitempty"`
	Screenshots []string `json:"screenshots,omitempty"`
	CheckedAt   string   `json:"checked_at,omitempty"`
	Source      string   `json:"source,omitempty"`
}

type ghContentItem struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	DownloadURL string `json:"download_url"`
}

var blockedImageHosts = []string{
	"shields.io",
	"badgen.net",
	"codecov.io",
	"coveralls.io",
	"travis-ci.org",
	"travis-ci.com",
	"circleci.com",
	"star-history.com",
	"repobeats.axiom.co",
	"contrib.rocks",
	"ko-fi.com",
	"buymeacoffee.com",
	"liberapay.com",
	"patreon.com",
	"paypalobjects.com",
	"opencollective.com",
	"visitorbadge.io",
	"komarev.com",
	"github-readme-stats",
	"hits.seeyoufarm.com",
	"play.google.com/intl",
	"f-droid.org/badge",
	"apt.izzysoft.de/shared/assets",
	"izzysoft.de/assets",
	"hosted.weblate.org/widgets",
	"crowdin.com/badges",
	"api.producthunt.com",
	"vercel.com/button",
	"img.youtube.com",
}

var blockedImageSubstrings = []string{
	"badge",
	"shield",
	"sponsor",
	"donate",
	"get-it-on",
	"get_it_on",
	"google-play",
	"google_play",
	"fdroid-badge",
	"github.com/badges",
	"/workflows/",
	"actions/workflows",
	"buy-me-a-coffee",
	"kofi",
	"paypal",
	"liberapay",
	"weblate",
}

func isValidVisualExt(u string) bool {
	low := strings.ToLower(u)
	if idx := strings.IndexAny(low, "?#"); idx >= 0 {
		low = low[:idx]
	}
	if strings.HasSuffix(low, ".svg") {
		return false
	}
	for _, ext := range []string{".png", ".jpg", ".jpeg", ".webp", ".gif"} {
		if strings.HasSuffix(low, ext) {
			return true
		}
	}
	// GitHub user-attachments / user-images don't always carry file extension
	if strings.Contains(low, "github.com/user-attachments/assets/") ||
		strings.Contains(low, "user-images.githubusercontent.com/") ||
		strings.Contains(low, "private-user-images.githubusercontent.com/") {
		return true
	}
	return false
}

func isBlockedImageURL(u string) bool {
	low := strings.ToLower(strings.TrimSpace(u))
	if !strings.HasPrefix(low, "https://") {
		return true
	}
	for _, h := range blockedImageHosts {
		if strings.Contains(low, h) {
			return true
		}
	}
	for _, sub := range blockedImageSubstrings {
		if strings.Contains(low, sub) {
			return true
		}
	}
	return false
}

func resolveRepoImageURL(rawBase, rawRef string) string {
	u := strings.TrimSpace(rawRef)
	if u == "" || strings.HasPrefix(u, "data:") || strings.HasPrefix(u, "#") {
		return ""
	}
	if strings.HasPrefix(u, "https://") {
		// Rewrite github.com/owner/repo/blob/branch/path -> raw.githubusercontent.com/owner/repo/branch/path
		if strings.Contains(u, "github.com/") && strings.Contains(u, "/blob/") {
			u = strings.Replace(u, "https://github.com/", "https://raw.githubusercontent.com/", 1)
			u = strings.Replace(u, "/blob/", "/", 1)
		}
		return u
	}
	if strings.HasPrefix(u, "http://") {
		return ""
	}
	clean := strings.TrimLeft(u, "./")
	if clean == "" || strings.Contains(clean, "..") {
		return ""
	}
	return strings.TrimRight(rawBase, "/") + "/" + clean
}

func isIconHint(alt, imgURL string) bool {
	low := strings.ToLower(alt + " " + imgURL)
	for _, kw := range []string{"ic_launcher", "app_icon", "app-icon", "/icon.png", "/logo.png", "icon.webp", "logo.webp"} {
		if strings.Contains(low, kw) {
			return true
		}
	}
	return false
}

func extractImagesFromReadme(readme, rawBase string) (icon string, screenshots []string) {
	seen := make(map[string]bool)
	addCandidate := func(alt, rawRef string) {
		resolved := resolveRepoImageURL(rawBase, rawRef)
		if resolved == "" || seen[resolved] || isBlockedImageURL(resolved) || !isValidVisualExt(resolved) {
			return
		}
		seen[resolved] = true
		if isIconHint(alt, resolved) {
			if icon == "" {
				icon = resolved
			}
			return
		}
		if len(screenshots) < maxScreenshots {
			screenshots = append(screenshots, resolved)
		}
	}

	for _, m := range reMDImgExtract.FindAllStringSubmatch(readme, 40) {
		if len(m) >= 3 {
			addCandidate(m[1], m[2])
		}
	}
	for _, m := range reHTMLImgExtract.FindAllStringSubmatch(readme, 40) {
		if len(m) >= 2 {
			alt := ""
			if am := reHTMLAltExtract.FindStringSubmatch(m[0]); len(am) >= 2 {
				alt = am[1]
			}
			addCandidate(alt, m[1])
		}
	}
	return icon, screenshots
}

func (c *radarClient) headOK(rawURL string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), visualTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, rawURL, nil)
	if err != nil {
		return false
	}
	req.Header.Set("User-Agent", "open-android-radar/"+engineVersion)
	resp, err := c.http.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func (c *radarClient) fetchRawText(rawURL string, maxBytes int64) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), visualTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", false
	}
	req.Header.Set("User-Agent", "open-android-radar/"+engineVersion)
	resp, err := c.http.Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", false
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
	if err != nil {
		return "", false
	}
	return string(b), true
}

func (c *radarClient) enrichVisualsFromRepo(forge, fullName string, needIcon, needShots bool, now time.Time) VisualCache {
	vc := VisualCache{CheckedAt: now.Format(time.RFC3339)}
	if forge != "github" {
		return vc
	}
	parts := strings.Split(fullName, "/")
	if len(parts) != 2 {
		return vc
	}
	ownerEsc := url.PathEscape(parts[0])
	repoEsc := url.PathEscape(parts[1])
	rawBase := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/HEAD", ownerEsc, repoEsc)

	// 1. Fastlane icon probe (zero GitHub API quota)
	fastlaneBase := ""
	for _, base := range []string{"fastlane/metadata/android/en-US/images", "metadata/en-US/images"} {
		iconCandidate := rawBase + "/" + base + "/icon.png"
		if c.headOK(iconCandidate) {
			fastlaneBase = base
			if needIcon {
				vc.IconURL = iconCandidate
				vc.Source = "fastlane"
			}
			break
		}
	}

	// 2. Fastlane phoneScreenshots listing (only if fastlane was detected & screenshots needed)
	if fastlaneBase != "" && needShots {
		listURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s/phoneScreenshots", ownerEsc, repoEsc, fastlaneBase)
		code, body, _, err := c.doGET(listURL, "")
		if err == nil && code == http.StatusOK {
			var files []ghContentItem
			if json.Unmarshal(body, &files) == nil {
				for _, f := range files {
					if f.Type == "file" && strings.HasPrefix(f.DownloadURL, "https://") && isValidVisualExt(f.DownloadURL) {
						vc.Screenshots = append(vc.Screenshots, f.DownloadURL)
						if len(vc.Screenshots) >= maxScreenshots {
							break
						}
					}
				}
				if len(vc.Screenshots) > 0 && vc.Source == "" {
					vc.Source = "fastlane"
				}
			}
		}
	}

	// 3. Fallback: README.md parsing via raw.githubusercontent.com (zero GitHub API quota)
	stillNeedIcon := needIcon && vc.IconURL == ""
	stillNeedShots := needShots && len(vc.Screenshots) == 0
	if stillNeedIcon || stillNeedShots {
		readme, ok := c.fetchRawText(rawBase+"/README.md", maxReadmeBytes)
		if !ok {
			readme, ok = c.fetchRawText(rawBase+"/readme.md", maxReadmeBytes)
		}
		if ok && readme != "" {
			rIcon, rShots := extractImagesFromReadme(readme, rawBase)
			if stillNeedIcon && rIcon != "" {
				vc.IconURL = rIcon
				if vc.Source == "" {
					vc.Source = "readme"
				}
			}
			if stillNeedShots && len(rShots) > 0 {
				vc.Screenshots = rShots
				if vc.Source == "" {
					vc.Source = "readme"
				}
			}
		}
	}

	return vc
}
