package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	ogDir           = "og"
	badgeDir        = "badge"
	catFeedDir      = "feed"
	digestDir       = "digest"
	apiV1Dir        = "api/v1"
	indexMinFile    = "index.min.json"
	maxOGImages     = 80
	maxBadgesSVG    = 600
	maxAppAtomFeeds = 300
	maxAPIv1Apps    = 600
)

var bitmapFont5x7 = map[rune][7]uint8{
	'A': {0x0E, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11}, 'B': {0x1E, 0x11, 0x11, 0x1E, 0x11, 0x11, 0x1E},
	'C': {0x0E, 0x11, 0x10, 0x10, 0x10, 0x11, 0x0E}, 'D': {0x1C, 0x12, 0x11, 0x11, 0x11, 0x12, 0x1C},
	'E': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x1F}, 'F': {0x1F, 0x10, 0x10, 0x1E, 0x10, 0x10, 0x10},
	'G': {0x0E, 0x11, 0x10, 0x17, 0x11, 0x11, 0x0F}, 'H': {0x11, 0x11, 0x11, 0x1F, 0x11, 0x11, 0x11},
	'I': {0x0E, 0x04, 0x04, 0x04, 0x04, 0x04, 0x0E}, 'J': {0x07, 0x02, 0x02, 0x02, 0x12, 0x12, 0x0C},
	'K': {0x11, 0x12, 0x14, 0x18, 0x14, 0x12, 0x11}, 'L': {0x10, 0x10, 0x10, 0x10, 0x10, 0x10, 0x1F},
	'M': {0x11, 0x1B, 0x15, 0x15, 0x11, 0x11, 0x11}, 'N': {0x11, 0x19, 0x15, 0x13, 0x11, 0x11, 0x11},
	'O': {0x0E, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E}, 'P': {0x1E, 0x11, 0x11, 0x1E, 0x10, 0x10, 0x10},
	'Q': {0x0E, 0x11, 0x11, 0x11, 0x15, 0x12, 0x0D}, 'R': {0x1E, 0x11, 0x11, 0x1E, 0x14, 0x12, 0x11},
	'S': {0x0F, 0x10, 0x10, 0x0E, 0x01, 0x01, 0x1E}, 'T': {0x1F, 0x04, 0x04, 0x04, 0x04, 0x04, 0x04},
	'U': {0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x0E}, 'V': {0x11, 0x11, 0x11, 0x11, 0x11, 0x0A, 0x04},
	'W': {0x11, 0x11, 0x11, 0x15, 0x15, 0x1B, 0x11}, 'X': {0x11, 0x11, 0x0A, 0x04, 0x0A, 0x11, 0x11},
	'Y': {0x11, 0x11, 0x0A, 0x04, 0x04, 0x04, 0x04}, 'Z': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x10, 0x1F},
	'0': {0x0E, 0x11, 0x13, 0x15, 0x19, 0x11, 0x0E}, '1': {0x04, 0x0C, 0x04, 0x04, 0x04, 0x04, 0x0E},
	'2': {0x0E, 0x11, 0x01, 0x02, 0x04, 0x08, 0x1F}, '3': {0x1E, 0x01, 0x01, 0x0E, 0x01, 0x01, 0x1E},
	'4': {0x02, 0x06, 0x0A, 0x12, 0x1F, 0x02, 0x02}, '5': {0x1F, 0x10, 0x1E, 0x01, 0x01, 0x11, 0x0E},
	'6': {0x06, 0x08, 0x10, 0x1E, 0x11, 0x11, 0x0E}, '7': {0x1F, 0x01, 0x02, 0x04, 0x08, 0x08, 0x08},
	'8': {0x0E, 0x11, 0x11, 0x0E, 0x11, 0x11, 0x0E}, '9': {0x0E, 0x11, 0x11, 0x0F, 0x01, 0x02, 0x0C},
	'-': {0x00, 0x00, 0x00, 0x1F, 0x00, 0x00, 0x00}, '.': {0x00, 0x00, 0x00, 0x00, 0x00, 0x0C, 0x0C},
	'/': {0x01, 0x02, 0x02, 0x04, 0x08, 0x08, 0x10}, ':': {0x00, 0x0C, 0x0C, 0x00, 0x0C, 0x0C, 0x00},
	'+': {0x00, 0x04, 0x04, 0x1F, 0x04, 0x04, 0x00}, ' ': {0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00},
}

func drawBitmapText(img *image.RGBA, text string, x, y, scale int, col color.RGBA) {
	cx := x
	for _, r := range strings.ToUpper(text) {
		glyph, ok := bitmapFont5x7[r]
		if !ok {
			if r >= ' ' {
				glyph = bitmapFont5x7[' ']
			} else {
				continue
			}
		}
		for row := 0; row < 7; row++ {
			bits := glyph[row]
			for colIdx := 0; colIdx < 5; colIdx++ {
				if (bits & (1 << uint(4-colIdx))) != 0 {
					for dy := 0; dy < scale; dy++ {
						for dx := 0; dx < scale; dx++ {
							px, py := cx+colIdx*scale+dx, y+row*scale+dy
							if px >= 0 && px < img.Bounds().Dx() && py >= 0 && py < img.Bounds().Dy() {
								img.SetRGBA(px, py, col)
							}
						}
					}
				}
			}
		}
		cx += 6 * scale
	}
}

func asciiSafeTitle(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 32 && r <= 126 {
			b.WriteRune(r)
		} else if r == '·' || r == '•' || r == '—' {
			b.WriteRune('-')
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "OPEN ANDROID RADAR"
	}
	return out
}

func renderOGCardPNG(title, subtitle, metricLine string, score int) ([]byte, error) {
	const W, H = 1200, 630
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	rcx, rcy := 940.0, 315.0
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			dx, dy := float64(x)-rcx, float64(y)-rcy
			glow := math.Exp(-math.Sqrt(dx*dx+dy*dy) / 260.0)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(math.Min(255, 7+glow*24)),
				G: uint8(math.Min(255, 11+glow*56)),
				B: uint8(math.Min(255, 20+glow*115)), A: 255,
			})
		}
	}
	borderCol := color.RGBA{R: 49, G: 70, B: 100, A: 255}
	for x := 24; x < W-24; x++ {
		img.SetRGBA(x, 24, borderCol)
		img.SetRGBA(x, H-24, borderCol)
	}
	for y := 24; y < H-24; y++ {
		img.SetRGBA(24, y, borderCol)
		img.SetRGBA(W-24, y, borderCol)
	}
	ringCol := color.RGBA{R: 73, G: 155, B: 255, A: 255}
	for _, rad := range []float64{65, 125, 185, 245} {
		for deg := 0; deg < 720; deg++ {
			ang := float64(deg) * math.Pi / 360.0
			px, py := int(rcx+math.Cos(ang)*rad), int(rcy+math.Sin(ang)*rad)
			if px >= 30 && px < W-30 && py >= 30 && py < H-30 {
				img.SetRGBA(px, py, ringCol)
			}
		}
	}
	for t := 0.0; t < 245.0; t += 1.0 {
		px, py := int(rcx+math.Cos(-0.65)*t), int(rcy+math.Sin(-0.65)*t)
		if px >= 30 && px < W-30 && py >= 30 && py < H-30 {
			img.SetRGBA(px, py, color.RGBA{R: 52, G: 228, B: 164, A: 255})
			img.SetRGBA(px+1, py, color.RGBA{R: 52, G: 228, B: 164, A: 255})
		}
	}
	barX, barY, barW, barH := 76, 468, 520, 18
	for y := barY; y < barY+barH; y++ {
		for x := barX; x < barX+barW; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 26, G: 38, B: 61, A: 255})
		}
	}
	fillW := barW * clamp0to100(score) / 100
	fillCol := color.RGBA{R: 73, G: 155, B: 255, A: 255}
	if score >= 80 {
		fillCol = color.RGBA{R: 52, G: 228, B: 164, A: 255}
	} else if score < 55 {
		fillCol = color.RGBA{R: 255, G: 188, B: 67, A: 255}
	}
	for y := barY; y < barY+barH; y++ {
		for x := barX; x < barX+fillW; x++ {
			img.SetRGBA(x, y, fillCol)
		}
	}
	drawBitmapText(img, "OPEN ANDROID RADAR", 76, 86, 4, color.RGBA{R: 73, G: 155, B: 255, A: 255})
	drawBitmapText(img, staticTruncateRunes(asciiSafeTitle(title), 22), 76, 190, 6, color.RGBA{R: 245, G: 248, B: 255, A: 255})
	drawBitmapText(img, staticTruncateRunes(asciiSafeTitle(subtitle), 42), 76, 305, 3, color.RGBA{R: 154, G: 168, B: 191, A: 255})
	drawBitmapText(img, staticTruncateRunes(asciiSafeTitle(metricLine), 38), 76, 405, 3, color.RGBA{R: 52, G: 228, B: 164, A: 255})
	drawBitmapText(img, "AHMEDX512.GITHUB.IO/ANDROID-RADAR", 76, 540, 2, color.RGBA{R: 130, G: 150, B: 180, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func generateOGImages(items []OutputItem, stats OutputStats, enabled bool) int {
	if !enabled {
		return 0
	}
	_ = os.RemoveAll(ogDir)
	if os.MkdirAll(ogDir, 0755) != nil {
		return 0
	}
	count := 0
	if sitePNG, err := renderOGCardPNG("ANDROID RADAR", fmt.Sprintf("%d OPEN SOURCE APPS", stats.Total), fmt.Sprintf("AVG SCORE %.1f - %d CATEGORIES", stats.AvgScore, stats.CategoriesCount), int(math.Round(stats.AvgScore))); err == nil && writeFileAtomic(filepath.Join(ogDir, "site.png"), sitePNG) == nil {
		count++
	}
	for i := range items {
		if i >= maxOGImages {
			break
		}
		it := &items[i]
		if it.Slug == "" {
			continue
		}
		name := it.DisplayName
		if name == "" {
			name = it.Name
		}
		if pngB, err := renderOGCardPNG(name, it.FullName, fmt.Sprintf("SCORE %d/100 - CONF %d - %s", it.RadarScore, it.DataConfidence, it.Tag), it.RadarScore); err == nil && writeFileAtomic(filepath.Join(ogDir, it.Slug+".png"), pngB) == nil {
			it.OGImageURL = siteURL + ogDir + "/" + it.Slug + ".png"
			count++
		}
	}
	return count
}

func renderScoreBadgeSVG(score int, label string) string {
	colorHex := "#64748b"
	switch {
	case score >= 80:
		colorHex = "#10b981"
	case score >= 65:
		colorHex = "#0ea5e9"
	case score >= 45:
		colorHex = "#f59e0b"
	}
	rightText := fmt.Sprintf("%d/100", score)
	if label != "" {
		enLbl := "Rising"
		switch label {
		case "ممتاز":
			enLbl = "Excellent"
		case "قوي":
			enLbl = "Strong"
		case "جيد":
			enLbl = "Good"
		}
		rightText = fmt.Sprintf("%d/100 %s", score, enLbl)
	}
	lw, rw := 88, len(rightText)*7+18
	if rw < 72 {
		rw = 72
	}
	tw := lw + rw
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="20" role="img" aria-label="Radar Score: %s"><title>Radar Score: %s</title><linearGradient id="s" x2="0" y2="100%%"><stop offset="0" stop-color="#fff" stop-opacity=".12"/><stop offset="1" stop-opacity=".12"/></linearGradient><clipPath id="r"><rect width="%d" height="20" rx="4" fill="#fff"/></clipPath><g clip-path="url(#r)"><rect width="%d" height="20" fill="#0e1522"/><rect x="%d" width="%d" height="20" fill="%s"/><rect width="%d" height="20" fill="url(#s)"/></g><g fill="#fff" text-anchor="middle" font-family="Verdana,Geneva,DejaVu Sans,sans-serif" font-size="11"><text x="%d" y="14">Radar Score</text><text x="%d" y="14" font-weight="bold">%s</text></g></svg>`,
		tw, html.EscapeString(rightText), html.EscapeString(rightText), tw, lw, lw, rw, colorHex, tw, lw/2, lw+rw/2, html.EscapeString(rightText))
}

func generateBadgesSVG(items []OutputItem, enabled bool) int {
	if !enabled {
		return 0
	}
	_ = os.RemoveAll(badgeDir)
	if os.MkdirAll(badgeDir, 0755) != nil {
		return 0
	}
	count := 0
	for i := range items {
		if i >= maxBadgesSVG {
			break
		}
		it := &items[i]
		if it.Slug == "" {
			continue
		}
		if writeFileAtomic(filepath.Join(badgeDir, it.Slug+".svg"), []byte(renderScoreBadgeSVG(it.RadarScore, it.ScoreLabel))) == nil {
			it.BadgeURL = siteURL + badgeDir + "/" + it.Slug + ".svg"
			count++
		}
	}
	return count
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr,omitempty"`
	Type string `xml:"type,attr,omitempty"`
}

type atomEntry struct {
	Title   string   `xml:"title"`
	ID      string   `xml:"id"`
	Updated string   `xml:"updated"`
	Link    atomLink `xml:"link"`
	Summary string   `xml:"summary"`
}

type atomFeed struct {
	XMLName xml.Name    `xml:"feed"`
	Xmlns   string      `xml:"xmlns,attr"`
	Title   string      `xml:"title"`
	ID      string      `xml:"id"`
	Updated string      `xml:"updated"`
	Links   []atomLink  `xml:"link"`
	Entries []atomEntry `xml:"entry"`
}

func marshalAtomFeed(f atomFeed) ([]byte, error) {
	b, err := xml.MarshalIndent(f, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), b...), nil
}

func generateAtomFeeds(items []OutputItem, cats []OutputCategory, now time.Time, enabled bool) int {
	if !enabled {
		return 0
	}
	nowISO := now.UTC().Format(time.RFC3339)
	_ = os.RemoveAll(catFeedDir)
	_ = os.MkdirAll(catFeedDir, 0755)
	count := 0
	for i := range items {
		if i >= maxAppAtomFeeds {
			break
		}
		it := &items[i]
		if it.Slug == "" {
			continue
		}
		dir := filepath.Join(staticAppDir, it.Slug)
		if os.MkdirAll(dir, 0755) != nil {
			continue
		}
		name := it.DisplayName
		if name == "" {
			name = it.Name
		}
		var entries []atomEntry
		if len(it.ReleaseHistory) > 0 {
			for _, rh := range it.ReleaseHistory {
				upd := rh.Date
				if upd == "" {
					upd = nowISO
				}
				lnk := rh.URL
				if !strings.HasPrefix(lnk, "https://") {
					lnk = it.HTMLURL
				}
				entries = append(entries, atomEntry{Title: fmt.Sprintf("%s %s", name, rh.Tag), ID: fmt.Sprintf("%sapp/%s/#%s", siteURL, it.Slug, rh.Tag), Updated: upd, Link: atomLink{Href: lnk, Rel: "alternate"}, Summary: fmt.Sprintf("Version %s • Score %d/100 • Confidence %d%%", rh.Tag, it.RadarScore, it.DataConfidence)})
			}
		} else if it.Tag != "" {
			upd := it.ReleaseDate
			if upd == "" {
				upd = nowISO
			}
			entries = append(entries, atomEntry{Title: fmt.Sprintf("%s %s", name, it.Tag), ID: fmt.Sprintf("%sapp/%s/#%s", siteURL, it.Slug, it.Tag), Updated: upd, Link: atomLink{Href: it.PrimaryURL, Rel: "alternate"}, Summary: it.Description})
		}
		feedURL := siteURL + staticAppDir + "/" + it.Slug + "/feed.xml"
		af := atomFeed{Xmlns: "http://www.w3.org/2005/Atom", Title: fmt.Sprintf("%s — Open Android Radar", name), ID: feedURL, Updated: nowISO, Links: []atomLink{{Href: feedURL, Rel: "self", Type: "application/atom+xml"}, {Href: it.StaticURL, Rel: "alternate"}}, Entries: entries}
		if b, err := marshalAtomFeed(af); err == nil && writeFileAtomic(filepath.Join(dir, "feed.xml"), b) == nil {
			it.FeedURL = feedURL
			count++
		}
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
		sort.Slice(bucket, func(i, j int) bool { return bucket[i].ReleaseDate > bucket[j].ReleaseDate })
		if len(bucket) > 30 {
			bucket = bucket[:30]
		}
		var entries []atomEntry
		for _, it := range bucket {
			upd := it.ReleaseDate
			if upd == "" {
				upd = nowISO
			}
			name := it.DisplayName
			if name == "" {
				name = it.Name
			}
			lnk := it.StaticURL
			if lnk == "" {
				lnk = it.HTMLURL
			}
			entries = append(entries, atomEntry{Title: fmt.Sprintf("%s %s", name, it.Tag), ID: fmt.Sprintf("%s#%s@%s", siteURL, it.ID, it.Tag), Updated: upd, Link: atomLink{Href: lnk, Rel: "alternate"}, Summary: staticTruncateRunes(it.Description, 220)})
		}
		feedURL := siteURL + catFeedDir + "/" + c.ID + ".xml"
		af := atomFeed{Xmlns: "http://www.w3.org/2005/Atom", Title: fmt.Sprintf("%s — Open Android Radar", c.Label), ID: feedURL, Updated: nowISO, Links: []atomLink{{Href: feedURL, Rel: "self", Type: "application/atom+xml"}, {Href: siteURL + "?cat=" + c.ID, Rel: "alternate"}}, Entries: entries}
		if b, err := marshalAtomFeed(af); err == nil && writeFileAtomic(filepath.Join(catFeedDir, c.ID+".xml"), b) == nil {
			count++
		}
	}
	return count
}

func generateWeeklyDigest(items []OutputItem, prevIDs map[string]bool, now time.Time, enabled bool) string {
	if !enabled {
		return ""
	}
	yr, wk := now.UTC().ISOWeek()
	weekSlug := fmt.Sprintf("%04d-W%02d", yr, wk)
	arURL := siteURL + digestDir + "/" + weekSlug + "/"
	enURL := siteURL + staticENDir + "/" + digestDir + "/" + weekSlug + "/"

	currSet := make(map[string]bool, len(items))
	var newRels, rising, added, certs []OutputItem
	for _, it := range items {
		currSet[it.ID] = true
		if days, st := safeDaysSince(it.ReleaseDate, now); st == "ok" && days <= 7 && it.HasRelease {
			newRels = append(newRels, it)
		}
		if it.Stars7d != nil && *it.Stars7d >= 15 {
			rising = append(rising, it)
		}
		if len(prevIDs) > 0 && !prevIDs[it.ID] {
			added = append(added, it)
		}
		if it.SignatureChanged {
			certs = append(certs, it)
		}
	}
	var removed []string
	for id := range prevIDs {
		if !currSet[id] {
			removed = append(removed, id)
		}
	}
	sort.Strings(removed)
	sort.Slice(newRels, func(i, j int) bool { return newRels[i].ReleaseDate > newRels[j].ReleaseDate })
	sort.Slice(rising, func(i, j int) bool {
		ai, aj := 0, 0
		if rising[i].Stars7d != nil {
			ai = *rising[i].Stars7d
		}
		if rising[j].Stars7d != nil {
			aj = *rising[j].Stars7d
		}
		return ai > aj
	})
	if len(newRels) > 25 {
		newRels = newRels[:25]
	}
	if len(rising) > 15 {
		rising = rising[:15]
	}
	if len(added) > 20 {
		added = added[:20]
	}
	if len(removed) > 20 {
		removed = removed[:20]
	}

	renderDigest := func(lang string) string {
		isEN := lang == "en"
		dir, rootRel, canon, altHref := "rtl", "../../", arURL, "../../en/digest/"+weekSlug+"/"
		title, h1 := fmt.Sprintf("النشرة الأسبوعية %s | رادار المصادر المفتوحة", weekSlug), fmt.Sprintf("النشرة الأسبوعية — %s", weekSlug)
		if isEN {
			dir, rootRel, canon, altHref = "ltr", "../../../", enURL, "../../../digest/"+weekSlug+"/"
			title, h1 = fmt.Sprintf("Weekly Digest %s | Open Android Radar", weekSlug), fmt.Sprintf("Weekly Digest — %s", weekSlug)
		}
		var b strings.Builder
		fmt.Fprintf(&b, "<!doctype html>\n<html lang=\"%s\" dir=\"%s\"><head><meta charset=\"utf-8\" /><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /><title>%s</title><link rel=\"canonical\" href=\"%s\" />\n", lang, dir, html.EscapeString(title), html.EscapeString(canon))
		writeHreflangTags(&b, arURL, enURL)
		fmt.Fprintf(&b, "<meta property=\"og:image\" content=\"%sog/site.png\" /><meta name=\"twitter:card\" content=\"summary_large_image\" /><style>%s</style></head><body><div class=\"wrap\">", siteURL, staticPageCSS)
		fmt.Fprintf(&b, "<div class=\"topbar\"><nav class=\"crumb\"><a href=\"%s\">Radar</a> › <span>%s</span></nav><a class=\"lang-sw\" href=\"%s\">%s</a></div>", rootRel, html.EscapeString(h1), html.EscapeString(altHref), map[bool]string{true: "العربية", false: "English"}[isEN])
		fmt.Fprintf(&b, "<section class=\"card\"><h1>%s</h1><p class=\"desc\">%s</p></section>", html.EscapeString(h1), now.UTC().Format("2006-01-02"))
		writeList := func(arH, enH string, list []OutputItem) {
			if len(list) == 0 {
				return
			}
			hd := arH
			if isEN {
				hd = enH
			}
			fmt.Fprintf(&b, "<section class=\"card\"><h2>%s (%d)</h2><div class=\"dir-grid\">", hd, len(list))
			for _, it := range list {
				nm := it.DisplayName
				if nm == "" {
					nm = it.Name
				}
				href := it.HTMLURL
				if it.StaticURL != "" {
					if isEN {
						href = rootRel + "en/app/" + it.Slug + "/"
					} else {
						href = rootRel + "app/" + it.Slug + "/"
					}
				}
				fmt.Fprintf(&b, "<a class=\"sim-card\" href=\"%s\"><strong class=\"ltr\">%s</strong><span>%s • %d/100</span></a>", html.EscapeString(href), html.EscapeString(nm), html.EscapeString(it.Tag), it.RadarScore)
			}
			b.WriteString("</div></section>")
		}
		writeList("أحدث الإصدارات هذا الأسبوع", "New Releases This Week", newRels)
		writeList("مشاريع صاعدة (تريند)", "Rising Projects", rising)
		writeList("إضافات جديدة للفهرس", "New Catalog Entries", added)
		writeList("تنبيهات تغيّر شهادة التوقيع", "Signing Certificate Alerts", certs)
		if len(removed) > 0 {
			hd := "مشاريع تمت إزالتها / فرزها"
			if isEN {
				hd = "Removed / Filtered Entries"
			}
			fmt.Fprintf(&b, "<section class=\"card\"><h2>%s (%d)</h2><div class=\"pills\">", hd, len(removed))
			for _, id := range removed {
				fmt.Fprintf(&b, "<span class=\"pill ltr\">%s</span>", html.EscapeString(id))
			}
			b.WriteString("</div></section>")
		}
		fmt.Fprintf(&b, "<footer class=\"foot\">%s • <a href=\"%s\">Home</a> • <a href=\"%ssitemap.xml\">Sitemap</a></footer></div></body></html>\n", html.EscapeString(engineVersion), rootRel, rootRel)
		return b.String()
	}

	arDir, enDir := filepath.Join(digestDir, weekSlug), filepath.Join(staticENDir, digestDir, weekSlug)
	_ = os.MkdirAll(arDir, 0755)
	_ = os.MkdirAll(enDir, 0755)
	_ = writeFileAtomic(filepath.Join(arDir, "index.html"), []byte(renderDigest("ar")))
	_ = writeFileAtomic(filepath.Join(enDir, "index.html"), []byte(renderDigest("en")))
	_ = writeFileAtomic(filepath.Join(digestDir, "index.html"), []byte(renderDigest("ar")))
	if jb, err := json.MarshalIndent(map[string]interface{}{
		"week": weekSlug, "generated_at": now.UTC().Format(time.RFC3339), "url_ar": arURL, "url_en": enURL,
		"new_releases_count": len(newRels), "rising_count": len(rising), "new_entries_count": len(added),
		"removed_count": len(removed), "cert_alerts_count": len(certs),
	}, "", "  "); err == nil {
		_ = writeFileAtomic(filepath.Join(digestDir, "latest.json"), jb)
	}
	return arURL
}

type SearchIndexEntry struct {
	ID    string   `json:"id"`
	Slug  string   `json:"slug"`
	Name  string   `json:"n"`
	Pkg   string   `json:"p,omitempty"`
	Cats  []string `json:"c"`
	Score int      `json:"s"`
	Desc  string   `json:"d,omitempty"`
}

func generateStaticAPIv1(items []OutputItem, cats []OutputCategory, now time.Time, enabled bool) int {
	if !enabled {
		return 0
	}
	nowISO := now.UTC().Format(time.RFC3339)
	appsDir, catsDir := filepath.Join(apiV1Dir, "apps"), filepath.Join(apiV1Dir, "categories")
	_ = os.RemoveAll(apiV1Dir)
	_ = os.MkdirAll(appsDir, 0755)
	_ = os.MkdirAll(catsDir, 0755)
	count := 0
	for i := range items {
		it := &items[i]
		if it.Slug == "" {
			continue
		}
		if i < maxAPIv1Apps || it.Pinned {
			it.APIURL = siteURL + apiV1Dir + "/apps/" + it.Slug + ".json"
			if b, err := json.Marshal(it); err == nil && writeFileAtomic(filepath.Join(appsDir, it.Slug+".json"), b) == nil {
				count++
			}
		}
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
		if b, err := json.Marshal(map[string]interface{}{"schema_version": schemaVersion, "generated_at": nowISO, "category": c, "count": len(bucket), "apps": bucket}); err == nil && writeFileAtomic(filepath.Join(catsDir, c.ID+".json"), b) == nil {
			count++
		}
	}
	sIdx := make([]SearchIndexEntry, 0, len(items))
	for _, it := range items {
		nm := it.DisplayName
		if nm == "" {
			nm = it.Name
		}
		sIdx = append(sIdx, SearchIndexEntry{ID: it.ID, Slug: it.Slug, Name: nm, Pkg: it.PackageName, Cats: it.Categories, Score: it.RadarScore, Desc: staticTruncateRunes(it.Description, 90)})
	}
	if sb, err := json.Marshal(map[string]interface{}{"schema_version": schemaVersion, "generated_at": nowISO, "count": len(sIdx), "items": sIdx}); err == nil {
		_ = writeFileAtomic(filepath.Join(apiV1Dir, "search-index.json"), sb)
		count++
	}
	return count
}

type MinAppRecord struct {
	ID             string   `json:"id"`
	Slug           string   `json:"slug,omitempty"`
	Name           string   `json:"name"`
	FullName       string   `json:"full_name"`
	Owner          string   `json:"owner,omitempty"`
	Desc           string   `json:"description,omitempty"`
	HTMLURL        string   `json:"html_url"`
	PrimaryURL     string   `json:"primary_url,omitempty"`
	Score          int      `json:"radar_score"`
	Label          string   `json:"score_label,omitempty"`
	Health         string   `json:"health_label,omitempty"`
	Conf           int      `json:"data_confidence"`
	Icon           string   `json:"icon_url,omitempty"`
	ABIs           []string `json:"apk_abis,omitempty"`
	Variants       []string `json:"apk_variants,omitempty"`
	Flags          uint16   `json:"flags,omitempty"`
	AntiFeatures   []string `json:"anti_features,omitempty"`
	Stars          int      `json:"stars,omitempty"`
	Stars24h       *int     `json:"stars_24h,omitempty"`
	Stars7d        *int     `json:"stars_7d,omitempty"`
	Trend          *string  `json:"trend_label,omitempty"`
	Categories     []string `json:"categories"`
	Subcategories  []string `json:"subcategories,omitempty"`
	SizeMB         float64  `json:"apk_size_mb,omitempty"`
	ReleaseDate    string   `json:"release_date,omitempty"`
	Tag            string   `json:"tag,omitempty"`
	Type           string   `json:"type"`
	Maint          string   `json:"maintenance_status,omitempty"`
	Sources        []string `json:"distribution_sources,omitempty"`
	Forge          string   `json:"source_forge,omitempty"`
	Pkg            string   `json:"package_name,omitempty"`
	MinSDK         int      `json:"min_sdk,omitempty"`
	TechStack      string   `json:"tech_stack,omitempty"`
	RuntimeBadges  []string `json:"runtime_badges,omitempty"`
	AlternativeTo  []string `json:"alternative_to,omitempty"`
	IntegrityState string   `json:"integrity_status,omitempty"`
	IntegrityAR    string   `json:"integrity_label_ar,omitempty"`
	IntegrityEN    string   `json:"integrity_label_en,omitempty"`
	Lang           string   `json:"language,omitempty"`
	APIURL         string   `json:"api_url,omitempty"`
	BadgeURL       string   `json:"badge_url,omitempty"`
}

func generateIndexMinJSON(out RadarOutput, enabled bool) error {
	if !enabled {
		return nil
	}
	minApps := make([]MinAppRecord, 0, len(out.Apps))
	for _, it := range out.Apps {
		var fl uint16
		if it.HasAPK {
			fl |= 1
		}
		if it.Pinned {
			fl |= 2
		}
		if it.IsNew24h {
			fl |= 4
		}
		if it.NoInternetVerified {
			fl |= 8
		}
		if it.SignatureChanged {
			fl |= 16
		}
		if it.ExodusStatus == "checked_clean" {
			fl |= 32
		}
		if len(it.AddedPerms) > 0 {
			fl |= 64
		}
		if it.Prerelease {
			fl |= 128
		}
		nm := it.DisplayName
		if nm == "" {
			nm = it.Name
		}
		minApps = append(minApps, MinAppRecord{
			ID: it.ID, Slug: it.Slug, Name: nm, FullName: it.FullName, Owner: it.Owner,
			Desc: staticTruncateRunes(it.Description, 120), HTMLURL: it.HTMLURL, PrimaryURL: it.PrimaryURL,
			Score: it.RadarScore, Label: it.ScoreLabel, Health: it.HealthLabel, Conf: it.DataConfidence,
			Icon: it.IconURL, ABIs: it.APKABIs, Variants: it.APKVariants, Flags: fl,
			AntiFeatures: it.AntiFeatures, Stars: it.Stars, Stars24h: it.Stars24h, Stars7d: it.Stars7d,
			Trend: it.TrendLabel, Categories: it.Categories, Subcategories: it.Subcategories,
			SizeMB: it.APKSizeMB, ReleaseDate: it.ReleaseDate, Tag: it.Tag, Type: it.Type,
			Maint: it.MaintenanceStatus, Sources: it.DistributionSources, Forge: it.SourceForge,
			Pkg: it.PackageName, MinSDK: it.MinSDK, TechStack: it.TechStack, RuntimeBadges: it.RuntimeBadges,
			AlternativeTo: it.AlternativeTo, IntegrityState: it.IntegrityStatus,
			IntegrityAR: it.IntegrityLabelAR, IntegrityEN: it.IntegrityLabelEN,
			Lang: it.Language, APIURL: it.APIURL, BadgeURL: it.BadgeURL,
		})
	}
	b, err := json.Marshal(map[string]interface{}{
		"schema_version": out.SchemaVersion, "generated_at": out.GeneratedAt, "engine": out.Engine,
		"feed_url": out.FeedURL, "status_url": out.StatusURL, "digest_url": out.DigestURL,
		"shards_manifest": out.ShardsManifest, "app_of_the_week": out.AppOfTheWeek,
		"stats": out.Stats, "groups": out.Groups, "categories": out.Categories,
		"category_coverage": out.CategoryCoverage, "apps": minApps,
	})
	if err != nil {
		return err
	}
	return writeFileAtomic(indexMinFile, b)
}

func injectHomepageSSR(indexPath string, items []OutputItem, cats []OutputCategory, stats OutputStats, aotw *AppOfTheWeek) error {
	raw, err := os.ReadFile(indexPath)
	if err != nil {
		return err
	}
	s := string(raw)
	s = replaceBetween(s, "<!-- SSR:STATUS:START -->", "<!-- SSR:STATUS:END -->", fmt.Sprintf("%s • %d مشروع", engineVersion, stats.Total))
	s = replaceBetween(s, "<!-- SSR:TOTAL:START -->", "<!-- SSR:TOTAL:END -->", fmt.Sprintf("%d", stats.Total))
	s = replaceBetween(s, "<!-- SSR:APPS:START -->", "<!-- SSR:APPS:END -->", fmt.Sprintf("%d", stats.AppsCount))
	s = replaceBetween(s, "<!-- SSR:ENGINES:START -->", "<!-- SSR:ENGINES:END -->", fmt.Sprintf("%d", stats.EnginesCount))
	s = replaceBetween(s, "<!-- SSR:CATS:START -->", "<!-- SSR:CATS:END -->", fmt.Sprintf("%d", stats.CategoriesCount))

	var sb strings.Builder
	sb.WriteString(`<div class="ssr-grid">`)
	limit := minInt(50, len(items))
	var itemListElems []map[string]interface{}
	for i := 0; i < limit; i++ {
		it := items[i]
		nm := it.DisplayName
		if nm == "" {
			nm = it.Name
		}
		href := it.HTMLURL
		if it.StaticURL != "" {
			href = "./app/" + it.Slug + "/"
		}
		fmt.Fprintf(&sb, `<a class="alt-chip" href="%s"><strong class="ltr">%s</strong><span>%d/100 • %s</span></a>`, html.EscapeString(href), html.EscapeString(nm), it.RadarScore, html.EscapeString(it.Tag))
		itemListElems = append(itemListElems, map[string]interface{}{"@type": "ListItem", "position": i + 1, "name": nm, "url": staticSafeHTTPS(it.StaticURL, it.HTMLURL)})
	}
	sb.WriteString(`</div><div class="ssr-cats" style="display:flex;flex-wrap:wrap;gap:6px;margin-block-start:12px">`)
	for _, c := range cats {
		fmt.Fprintf(&sb, `<a class="chip-action" href="./app/category/%s/page-1.html">%s</a>`, html.EscapeString(c.ID), html.EscapeString(c.Label))
	}
	sb.WriteString(`</div>`)
	s = replaceBetween(s, "<!-- SSR:TOP50:START -->", "<!-- SSR:TOP50:END -->", sb.String())

	ld := map[string]interface{}{
		"@context": "https://schema.org",
		"@graph": []interface{}{
			map[string]interface{}{
				"@type": "WebSite", "name": "Open Android Radar", "alternateName": "رادار المصادر المفتوحة",
				"url": siteURL, "inLanguage": []string{"ar", "en"},
				"potentialAction": map[string]interface{}{"@type": "SearchAction", "target": siteURL + "?q={search_term_string}", "query-input": "required name=search_term_string"},
			},
			map[string]interface{}{"@type": "ItemList", "name": "Top Open-Source Android Applications", "numberOfItems": len(itemListElems), "itemListElement": itemListElems},
		},
	}
	s = replaceBetween(s, "<!-- SSR:JSONLD:START -->", "<!-- SSR:JSONLD:END -->", staticJSONLD(ld))
	_ = aotw
	return writeFileAtomic(indexPath, []byte(s))
}

func replaceBetween(src, startMark, endMark, replacement string) string {
	si, ei := strings.Index(src, startMark), strings.Index(src, endMark)
	if si < 0 || ei < 0 || ei < si {
		return src
	}
	return src[:si+len(startMark)] + replacement + src[ei:]
}
