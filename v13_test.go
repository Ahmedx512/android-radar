package main

import (
	"bytes"
	"encoding/xml"
	"image/png"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestPrimaryAssetSelectionConnectBotAndGodot(t *testing.T) {
	cbAssets := []OutputAsset{
		{Name: "ConnectBot-git-v1.9.10-google.apk", URL: "https://example.com/google.apk", ABI: "universal"},
		{Name: "ConnectBot-git-v1.9.10-oss.apk", URL: "https://example.com/oss.apk", ABI: "universal"},
		{Name: "ConnectBot-git-v1.9.10-debug.apk", URL: "https://example.com/debug.apk", ABI: "universal"},
	}
	if picked := selectBestAPKAssets(cbAssets, nil); !strings.Contains(picked[0].Name, "-oss.apk") {
		t.Fatalf("ConnectBot picked %q, want -oss.apk", picked[0].Name)
	}
	godotAssets := []OutputAsset{
		{Name: "Godot_v4.3-stable_android_perfetto.apk", URL: "https://example.com/perfetto.apk"},
		{Name: "Godot_v4.3-stable_android_editor_debug.apk", URL: "https://example.com/debug.apk"},
		{Name: "Godot_v4.3-stable_android_arm64-v8a_release.apk", URL: "https://example.com/release.apk", ABI: "arm64-v8a"},
	}
	pickedGodot := selectBestAPKAssets(godotAssets, &OverrideEntry{ExcludeAssetTokens: []string{"perfetto", "debug"}})
	if strings.Contains(strings.ToLower(pickedGodot[0].Name), "perfetto") || strings.Contains(strings.ToLower(pickedGodot[0].Name), "debug") {
		t.Fatalf("Godot picked undesirable asset: %q", pickedGodot[0].Name)
	}
}

func TestVersionSanityAndDisplayNames(t *testing.T) {
	if disp, rel := checkVersionSanity("v4.3-stable", "1.0", 1); rel || disp != "v4.3-stable" {
		t.Fatalf("got disp=%q rel=%v", disp, rel)
	}
	if got := computeDisplayName("android", "bitwarden", "Bitwarden Password Manager", nil); got != "Bitwarden Password Manager" {
		t.Errorf("got %q", got)
	}
	if got := computeDisplayName("client", "Droid-ify", "", nil); got != "Droid-ify · client" {
		t.Errorf("got %q", got)
	}
}

func TestTrendIntegrityNullWhenHistoryUnder7Days(t *testing.T) {
	h3 := HistoryStore{Snapshots: map[string]map[string]int{"2026-12-20": {"dev/app": 100}, "2026-12-21": {"dev/app": 141}, "2026-12-22": {"dev/app": 282}}}
	tm := computeTrendV2("dev/app", 0, 282, "2026-12-22", h3)
	if tm.Stars24h == nil || *tm.Stars24h != 141 {
		t.Fatalf("expected stars_24h=141, got %v", tm.Stars24h)
	}
	if tm.Stars7d != nil || tm.TrendLabel != nil || tm.TrendStatus != "insufficient_history" {
		t.Fatalf("stars_7d & trend_label must be nil when history_days < 7, got %+v", tm)
	}
	h8 := HistoryStore{Snapshots: map[string]map[string]int{
		"2026-12-15": {"dev/app": 100}, "2026-12-16": {"dev/app": 110}, "2026-12-17": {"dev/app": 120},
		"2026-12-18": {"dev/app": 130}, "2026-12-19": {"dev/app": 140}, "2026-12-20": {"dev/app": 150},
		"2026-12-21": {"dev/app": 160}, "2026-12-22": {"dev/app": 220},
	}}
	if tm8 := computeTrendV2("dev/app", 0, 220, "2026-12-22", h8); tm8.Stars7d == nil || *tm8.Stars7d != 120 || tm8.TrendLabel == nil {
		t.Fatalf("expected stars_7d=120 with 8d history, got %+v", tm8)
	}
}

func TestSPDXConflictReductionAndPackageSuffixes(t *testing.T) {
	if normalizeSPDX("GPL-3.0-only") != "GPL-3.0" || normalizePackageKey("org.x.app.fdroid") != "org.x.app" {
		t.Fatal("normalization failed")
	}
	d := newDedupCatalog()
	d.AddOrMerge(OutputItem{ID: "dev/x", Name: "X", HTMLURL: "https://github.com/dev/x", PackageName: "org.dev.x", License: "GPL-3.0", Tag: "v2.0", Categories: []string{"productivity"}, MaintenanceStatus: "active"}, "GitHub", "2026-12-22T00:00:00Z")
	d.AddOrMerge(OutputItem{ID: "org.dev.x.fdroid", Name: "X", HTMLURL: "https://github.com/dev/x", PackageName: "org.dev.x.fdroid", License: "GPL-3.0-only", StoreSource: "F-Droid", Tag: "2.0", Categories: []string{"productivity"}}, "F-Droid", "2026-12-22T00:00:00Z")
	d.AddOrMerge(OutputItem{ID: "org.dev.x", Name: "X", HTMLURL: "https://github.com/dev/x", PackageName: "org.dev.x", StoreSource: "F-Droid Archive", Tag: "1.0", Categories: []string{"productivity"}, MaintenanceStatus: "archived"}, "F-Droid Archive", "2026-12-22T00:00:00Z")
	if len(d.Items) != 1 || len(d.Items[0].SourceConflicts) != 0 {
		t.Fatalf("expected 1 merged entity & 0 false conflicts, got n=%d conflicts=%+v", len(d.Items), d.Items[0].SourceConflicts)
	}
}

func TestScore4CalibrationAndGolden30Fixtures(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	mk := func(days int, hasIss bool, c90, o90 int, hasRel, pre, apk, abis bool, store, pkg string, sdk int, desc, lic string, topics int, notes, home, shots bool, contrib, stars, forks int, ex string, noNet bool, af []string, conf int, arch bool, rh int) OutputItem {
		var tps, abiList, shotList []string
		for i := 0; i < topics; i++ {
			tps = append(tps, "topic")
		}
		if abis {
			abiList = []string{"arm64-v8a"}
		}
		var assets []OutputAsset
		if apk {
			assets = []OutputAsset{{Name: "app.apk", URL: "https://example.com/a.apk"}}
		}
		if shots {
			shotList = []string{"https://example.com/1.png"}
		}
		var hist []ReleaseHistoryItem
		for i := 0; i < rh; i++ {
			hist = append(hist, ReleaseHistoryItem{Tag: "v1"})
		}
		ms, rn, hp, integ := "active", "", "", "unknown"
		if arch {
			ms = "archived"
		}
		if notes {
			rn = "Fixes"
		}
		if home {
			hp = "https://example.org"
		}
		if conf >= 90 {
			integ = "cert_matches_previous"
		}
		return OutputItem{
			Name: "Fixture", Type: "app", Categories: []string{"productivity"}, HasRelease: hasRel, Prerelease: pre, HasAPK: apk,
			Assets: assets, APKABIs: abiList, StoreSource: store, PackageName: pkg, MinSDK: sdk, Description: desc, License: lic,
			Topics: tps, ReleaseNotes: rn, Homepage: hp, Screenshots: shotList, ContributorsCount: contrib, Stars: stars, Forks: forks,
			ExodusStatus: ex, NoInternetVerified: noNet, AntiFeatures: af, MaintenanceStatus: ms, ReleaseHistory: hist, IntegrityStatus: integ,
			ReleaseDate: now.AddDate(0, 0, -days).Format(time.RFC3339), PushedAt: now.AddDate(0, 0, -days).Format(time.RFC3339),
			SourceConfidence: SourceConfidence{Score: conf},
		}
	}
	longD, medD, shortD := "A comprehensive open-source Android utility built for everyday reliability.", "Open-source Android tool for files.", "Short app."
	type spec struct {
		it     OutputItem
		hasIss bool
		c90    int
		o90    int
	}
	specs := []spec{
		{mk(5, true, 45, 50, true, false, true, true, "F-Droid", "org.a1", 24, longD, "GPL-3.0", 4, true, true, true, 50, 15000, 1200, "checked_clean", false, nil, 95, false, 5), true, 45, 50},
		{mk(8, true, 30, 35, true, false, true, true, "F-Droid", "org.a2", 24, longD, "MIT", 4, true, true, true, 30, 12000, 900, "unchecked", true, nil, 92, false, 4), true, 30, 35},
		{mk(12, true, 20, 22, true, false, true, true, "F-Droid", "org.a3", 24, longD, "Apache-2.0", 3, true, true, true, 25, 8000, 500, "unchecked", true, nil, 90, false, 4), true, 20, 22},
		{mk(18, true, 18, 20, true, false, true, true, "F-Droid", "org.a4", 24, longD, "GPL-3.0", 3, true, true, true, 15, 5000, 300, "checked_clean", false, nil, 88, false, 3), true, 18, 20},
		{mk(20, false, 0, 0, true, false, true, true, "F-Droid", "org.a5", 24, longD, "MIT", 3, true, true, true, 10, 2000, 150, "unchecked", false, nil, 85, false, 3), false, 0, 0},
		{mk(25, false, 0, 0, true, false, true, true, "F-Droid", "org.a6", 24, longD, "GPL-3.0", 2, true, false, true, 5, 800, 60, "unchecked", true, nil, 82, false, 2), false, 0, 0},
		{mk(40, false, 0, 0, true, false, true, true, "F-Droid", "org.a7", 24, longD, "MIT", 2, true, true, false, 4, 400, 35, "unchecked", false, nil, 80, false, 2), false, 0, 0},
		{mk(55, false, 0, 0, true, false, true, true, "F-Droid", "org.a8", 24, longD, "GPL-3.0", 2, false, false, true, 3, 250, 20, "unchecked", false, nil, 78, false, 1), false, 0, 0},
		{mk(60, false, 0, 0, true, false, true, true, "F-Droid", "org.a9", 24, longD, "MIT", 1, false, true, false, 2, 180, 15, "unchecked", false, []string{"NonFreeNet"}, 75, false, 1), false, 0, 0},
		{mk(75, false, 0, 0, true, false, true, false, "F-Droid", "org.a10", 24, longD, "GPL-3.0", 1, false, false, true, 1, 90, 8, "unchecked", false, nil, 75, false, 1), false, 0, 0},
		{mk(110, false, 0, 0, true, false, true, false, "F-Droid", "org.a11", 24, medD, "GPL-3.0", 1, false, false, true, 0, 40, 5, "unchecked", false, nil, 70, false, 1), false, 0, 0},
		{mk(120, false, 0, 0, true, false, true, false, "F-Droid", "org.a12", 24, medD, "MIT", 1, false, false, false, 0, 20, 2, "unchecked", false, nil, 70, false, 1), false, 0, 0},
		{mk(140, false, 0, 0, true, false, true, false, "F-Droid", "org.a13", 24, medD, "MIT", 1, false, false, true, 0, 0, 0, "unchecked", true, nil, 68, false, 1), false, 0, 0},
		{mk(160, false, 0, 0, true, false, true, false, "F-Droid", "org.a14", 24, medD, "MIT", 1, false, false, false, 0, 0, 0, "unchecked", false, nil, 68, false, 1), false, 0, 0},
		{mk(170, false, 0, 0, true, false, true, false, "F-Droid", "org.a15", 24, medD, "MIT", 1, false, false, false, 0, 0, 0, "unchecked", false, nil, 65, false, 1), false, 0, 0},
		{mk(200, false, 0, 0, true, false, true, false, "F-Droid", "org.a16", 24, medD, "MIT", 1, false, false, true, 0, 0, 0, "unchecked", false, nil, 65, false, 1), false, 0, 0},
		{mk(240, false, 0, 0, true, false, true, false, "F-Droid", "org.a17", 24, medD, "MIT", 1, false, false, false, 0, 0, 0, "unchecked", false, []string{"Tracking"}, 65, false, 1), false, 0, 0},
		{mk(280, false, 0, 0, true, false, true, false, "F-Droid", "org.a18", 24, medD, "MIT", 1, false, false, false, 0, 0, 0, "unchecked", false, nil, 62, false, 1), false, 0, 0},
		{mk(310, false, 0, 0, true, false, true, false, "F-Droid", "org.a19", 24, medD, "MIT", 1, false, false, false, 0, 5, 0, "unchecked", false, nil, 60, false, 1), false, 0, 0},
		{mk(340, false, 0, 0, true, false, true, false, "F-Droid", "org.a20", 24, medD, "", 1, false, false, false, 0, 0, 0, "unchecked", false, nil, 58, false, 1), false, 0, 0},
		{mk(400, false, 0, 0, true, false, true, false, "F-Droid", "org.a21", 24, medD, "MIT", 1, false, false, false, 0, 0, 0, "unchecked", false, nil, 58, false, 1), false, 0, 0},
		{mk(450, false, 0, 0, true, false, true, false, "F-Droid", "org.a22", 0, medD, "MIT", 0, false, false, false, 0, 0, 0, "unchecked", false, nil, 55, false, 1), false, 0, 0},
		{mk(500, false, 0, 0, true, true, true, false, "", "", 0, medD, "MIT", 1, false, false, false, 0, 15, 1, "unchecked", false, nil, 50, false, 1), false, 0, 0},
		{mk(600, false, 0, 0, true, false, true, false, "", "", 0, shortD, "", 0, false, false, false, 0, 8, 0, "unchecked", false, nil, 45, false, 1), false, 0, 0},
		{mk(700, false, 0, 0, false, false, false, false, "", "", 0, medD, "MIT", 1, false, false, false, 0, 3, 0, "unchecked", false, nil, 42, false, 0), false, 0, 0},
		{mk(800, false, 0, 0, true, false, true, false, "F-Droid", "org.a26", 0, shortD, "", 0, false, false, false, 0, 0, 0, "unchecked", false, []string{"Ads", "Tracking"}, 50, false, 1), false, 0, 0},
		{mk(900, false, 0, 0, true, false, true, false, "F-Droid Archive", "org.a27", 24, medD, "MIT", 1, false, false, false, 0, 0, 0, "unchecked", false, nil, 55, true, 1), false, 0, 0},
		{mk(1000, false, 0, 0, true, false, true, false, "F-Droid Archive", "org.a28", 0, medD, "MIT", 0, false, false, false, 0, 0, 0, "unchecked", false, nil, 50, true, 1), false, 0, 0},
		{mk(1200, false, 0, 0, true, false, true, false, "F-Droid Archive", "org.a29", 0, shortD, "", 0, false, false, false, 0, 0, 0, "unchecked", false, nil, 45, true, 1), false, 0, 0},
		{mk(1500, false, 0, 0, false, false, false, false, "", "", 0, shortD, "", 0, false, false, false, 0, 0, 0, "unchecked", false, nil, 35, true, 0), false, 0, 0},
	}
	scores := make([]int, 0, len(specs))
	for i, sp := range specs {
		sc, lbl, _, _, expl, _ := computeRadarScoreV4(sp.it, sp.c90, sp.o90, sp.hasIss, now)
		scores = append(scores, sc)
		if i == 0 && (sc < 85 || lbl != "ممتاز") {
			t.Errorf("flagship #0 expected >=85 & ممتاز, got %d %q", sc, lbl)
		}
		if i == 22 && !expl.PrivacyDropped {
			t.Errorf("fixture #22 must drop privacy axis")
		}
	}
	sort.Ints(scores)
	median := float64(scores[14]+scores[15]) / 2.0
	p90 := scores[27]
	t.Logf("Score 4.0 calibration (30 fixtures): min=%d median=%.1f p90=%d max=%d", scores[0], median, p90, scores[len(scores)-1])
	if median < 55 || median > 65 || p90 < 85 {
		t.Fatalf("calibration out of target: median=%.1f p90=%d", median, p90)
	}
	lowStar := mk(5, true, 10, 10, true, false, true, true, "F-Droid", "org.tiny", 24, longD, "MIT", 3, true, true, true, 5, 4, 1, "unchecked", true, nil, 70, false, 3)
	if scCap, lblCap, _, _, explCap, _ := computeRadarScoreV4(lowStar, 10, 10, true, now); scCap > 70 || lblCap == "ممتاز" || len(explCap.Penalties) == 0 {
		t.Fatalf("cap failed: %d %q %v", scCap, lblCap, explCap.Penalties)
	}
}

func TestOGPNGAndBadgeAndAtomAndBreakerAndChecksum(t *testing.T) {
	pngB, err := renderOGCardPNG("Mihon", "mihonapp/mihon", "SCORE 92/100", 92)
	if err != nil {
		t.Fatal(err)
	}
	if cfg, err := png.DecodeConfig(bytes.NewReader(pngB)); err != nil || cfg.Width != 1200 || cfg.Height != 630 {
		t.Fatalf("bad PNG: %+v %v", cfg, err)
	}
	if svg := renderScoreBadgeSVG(88, "ممتاز"); !strings.Contains(svg, "<svg") || !strings.Contains(svg, "88/100 Excellent") {
		t.Fatalf("bad badge: %s", svg)
	}
	ab, err := marshalAtomFeed(atomFeed{Xmlns: "http://www.w3.org/2005/Atom", Title: "T", ID: "https://e.com/f", Updated: "2026-12-22T00:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	var parsed atomFeed
	if err := xml.Unmarshal(ab, &parsed); err != nil {
		t.Fatal(err)
	}
	cb := newCircuitBreaker("t", 2, 10*time.Millisecond)
	cb.RecordFailure(5, "e1")
	cb.RecordFailure(5, "e2")
	if cb.Allow() {
		t.Fatal("breaker should be open")
	}
	time.Sleep(15 * time.Millisecond)
	if !cb.Allow() {
		t.Fatal("breaker should be half-open")
	}
	cb.RecordSuccess(3, false)
	if cb.Health().State != "closed" {
		t.Fatal("breaker should close")
	}
	if got := parseChecksumForAsset("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef  a.apk\n", "a.apk"); len(got) != 64 {
		t.Fatalf("checksum failed: %q", got)
	}
}

func BenchmarkParseAXMLManifest(b *testing.B) {
	axml := buildTestAXML("com.radar.bench", 24, 35, "android.permission.CAMERA")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = parseAXMLManifestFull(axml)
	}
}
