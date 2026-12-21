package main

import (
	"testing"
	"time"
)

func TestNormalizeRepoSlug(t *testing.T) {
	cases := map[string]string{
		"https://github.com/ImranR98/Obtainium":     "ImranR98/Obtainium",
		"https://github.com/quran/quran_android/":   "quran/quran_android",
		"http://github.com/skylot/jadx.git":         "skylot/jadx",
		"mihonapp/mihon":                            "mihonapp/mihon",
		"invalid":                                   "",
		"":                                          "",
	}
	for in, want := range cases {
		if got := normalizeRepoSlug(in); got != want {
			t.Errorf("normalizeRepoSlug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDetectAPKMeta(t *testing.T) {
	abi, variant := detectAPKMeta("app-arm64-v8a-fdroid-release.apk")
	if abi != "arm64-v8a" || variant != "F-Droid" {
		t.Fatalf("got (%q, %q), want (arm64-v8a, F-Droid)", abi, variant)
	}
	abi2, var2 := detectAPKMeta("quran-3.6.5-no-google.apk")
	if abi2 != "" || var2 != "NoGMS" {
		t.Fatalf("got (%q, %q), want ('', NoGMS)", abi2, var2)
	}
	abi3, _ := detectAPKMeta("MyApp-universal-release.apk")
	if abi3 != "universal" {
		t.Fatalf("got abi %q, want universal", abi3)
	}
}

func TestComputeTrendV2StrictWindows(t *testing.T) {
	h := HistoryStore{
		Snapshots: map[string]map[string]int{
			"2026-12-17": {"dev/app": 100, "gh:42": 100},
			"2026-12-20": {"dev/app": 150, "gh:42": 150},
		},
	}
	// Gap is 3 days -> 24h MUST stay 0 (never mislabel 3 days as 24h)
	tm := computeTrendV2("dev/app", 42, 150, "2026-12-20", h)
	if tm.Stars24h != 0 || tm.Stars24hDays != 0 {
		t.Errorf("expected 0 24h delta for 3-day gap, got %+v", tm)
	}
	if tm.Stars7d != 50 || tm.StarsDeltaDays != 3 {
		t.Errorf("expected 50 delta over 3 actual days, got %+v", tm)
	}

	// Add exact 1-day-ago snapshot
	h.Snapshots["2026-12-19"] = map[string]int{"gh:42": 135}
	tm2 := computeTrendV2("dev/renamed-app", 42, 150, "2026-12-20", h)
	if tm2.Stars24h != 15 || tm2.Stars24hDays != 1 {
		t.Errorf("expected 15 over 1 day via stable gh:42 ID, got %+v", tm2)
	}

	// Single snapshot -> insufficient_history
	hSingle := HistoryStore{Snapshots: map[string]map[string]int{"2026-12-20": {"dev/app": 100}}}
	tm3 := computeTrendV2("dev/app", 42, 100, "2026-12-20", hSingle)
	if tm3.TrendStatus != "insufficient_history" {
		t.Errorf("expected insufficient_history, got %q", tm3.TrendStatus)
	}
}

func TestComputeRadarScoreV2Decoupled(t *testing.T) {
	now := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	healthySmall := OutputItem{
		Type:         "app",
		HasRelease:   true,
		HasAPK:       true,
		ReleaseDate:  now.AddDate(0, 0, -3).Format(time.RFC3339),
		PushedAt:     now.AddDate(0, 0, -2).Format(time.RFC3339),
		Description:  "Offline Quran reader with Tafsir and zero trackers.",
		License:      "GPL-3.0",
		Topics:       []string{"quran", "android", "offline"},
		APKABIs:      []string{"arm64-v8a"},
		StoreSource:  "F-Droid",
		PackageName:  "com.example.quran",
		ReleaseNotes: "Improved search and offline audio.",
		Assets:       []OutputAsset{{Name: "app.apk", URL: "https://example.com/a.apk", SizeMB: 10}},
		Stars:        80,
		Forks:        12,
	}
	sc, _, bd, health := computeRadarScoreV2(healthySmall, now)
	if bd.Maintenance < 90 || bd.InstallReadiness < 80 {
		t.Errorf("expected high maintenance & install readiness, got %+v", bd)
	}
	if bd.Popularity >= bd.Maintenance {
		t.Errorf("popularity (%d) should stay decoupled below maintenance (%d) for small healthy app", bd.Popularity, bd.Maintenance)
	}
	if health != "صحي ونشط" || sc < 70 {
		t.Errorf("expected healthy active app score >= 70, got score=%d health=%q", sc, health)
	}
}

func TestClassifyDataFreshness(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	if got := classifyDataFreshness("ok", now.Add(-2*time.Hour).Format(time.RFC3339), now); got != "fresh" {
		t.Errorf("got %q, want fresh", got)
	}
	if got := classifyDataFreshness("cached_fallback", now.Add(-48*time.Hour).Format(time.RFC3339), now); got != "stale" {
		t.Errorf("got %q, want stale", got)
	}
	if got := classifyDataFreshness("error", "", now); got != "error" {
		t.Errorf("got %q, want error", got)
	}
}

func TestParseAssetDigestAndBodySHA(t *testing.T) {
	hex64 := "80441b51dc5077e7f44f088d97a39595c0d3d0da434cb255c9cb44c9e9f3b5e0"
	if got := parseAssetDigest("sha256:" + hex64); got != hex64 {
		t.Errorf("parseAssetDigest failed: got %q", got)
	}
	if got := extractBodySHA256("SHA-256: " + hex64); got != hex64 {
		t.Errorf("extractBodySHA256 failed: got %q", got)
	}
}
