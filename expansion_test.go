package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestFDroidFullAdapterAndPartialFailureIsolation(t *testing.T) {
	sampleV2 := `{
		"packages": {
			"org.example.quran": {
				"metadata": {
					"name": {"en-US": "Open Mushaf"},
					"summary": {"en-US": "Offline Quran reader with Tafsir and Tajweed"},
					"categories": ["Reading"],
					"license": "GPL-3.0-only",
					"authorName": "QuranDev",
					"sourceCode": "https://github.com/qurandev/open-mushaf",
					"webSite": "https://openmushaf.org",
					"lastUpdated": 1766000000000
				},
				"versions": {
					"h1": {
						"added": 1766000000000,
						"file": {"name": "/org.example.quran_10.apk", "sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "size": 10485760},
						"manifest": {
							"versionName": "2.1.0",
							"versionCode": 10,
							"usesSdk": {"minSdkVersion": 24, "targetSdkVersion": 35},
							"nativecode": ["arm64-v8a", "armeabi-v7a"],
							"usesPermission": [{"name": "android.permission.VIBRATE"}]
						}
					}
				}
			},
			"org.example.app.debug": {
				"metadata": {"name": {"en-US": "Debug Build"}},
				"versions": {}
			}
		}
	}`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			if r.Header.Get("If-None-Match") == `"fd-etag-1"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"fd-etag-1"`)
			_, _ = w.Write([]byte(sampleV2))
		default:
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer srv.Close()

	client := &radarClient{http: srv.Client(), storeHTTP: srv.Client()}
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

	cache1, rep1 := client.fetchFullStoreAdapter("F-Droid", srv.URL+"/ok", "https://f-droid.org/repo", "https://f-droid.org/packages/", false, 0, 4<<20, FullStoreCache{}, now)
	if rep1.Status != "ok" || len(cache1.Records) != 1 {
		t.Fatalf("expected 1 non-debug record, got status=%s count=%d", rep1.Status, len(cache1.Records))
	}
	rec := cache1.Records[0]
	if rec.PackageName != "org.example.quran" || rec.RepoKey != "qurandev/open-mushaf" || rec.MinSDK != 24 || len(rec.ABIs) != 2 {
		t.Fatalf("unexpected parsed record: %+v", rec)
	}

	// ETag 304 cache hit test
	cache2, rep2 := client.fetchFullStoreAdapter("F-Droid", srv.URL+"/ok", "https://f-droid.org/repo", "https://f-droid.org/packages/", false, 0, 4<<20, cache1, now)
	if rep2.Status != "cached_304" || len(cache2.Records) != 1 {
		t.Fatalf("expected 304 cached hit, got %+v", rep2)
	}

	// Partial failure must preserve previous cache cleanly and report error without crashing
	cache3, rep3 := client.fetchFullStoreAdapter("F-Droid Archive", srv.URL+"/fail", "https://f-droid.org/archive", "https://f-droid.org/packages/", true, 100, 4<<20, cache1, now)
	if rep3.Status != "error" || len(cache3.Records) != 1 {
		t.Fatalf("partial failure fallback failed: status=%s count=%d", rep3.Status, len(cache3.Records))
	}
}

func TestMultiSignalDedupAndConflictPreservation(t *testing.T) {
	nowISO := "2026-12-21T12:00:00Z"
	d := newDedupCatalog()

	// App 1 from GitHub
	gh := OutputItem{
		ID: "dev/notes", Name: "Notes", FullName: "dev/notes", HTMLURL: "https://github.com/dev/notes",
		PackageName: "org.dev.notes", License: "MIT", MinSDK: 24, Tag: "v2.0",
		Categories: []string{"productivity"}, DistributionSources: []string{"GitHub"},
		SourceRepositories: []string{"https://github.com/dev/notes"}, MaintenanceStatus: "active",
	}
	// Same app from F-Droid with conflicting license & minSDK
	fd := OutputItem{
		ID: "org.dev.notes", Name: "Notes FOSS", FullName: "dev/notes", HTMLURL: "https://github.com/dev/notes",
		PackageName: "org.dev.notes", License: "GPL-3.0", MinSDK: 26, Tag: "1.9",
		StoreSource: "F-Droid", StoreURL: "https://f-droid.org/packages/org.dev.notes",
		Categories: []string{"productivity"}, DistributionSources: []string{"F-Droid"},
		SourceRepositories: []string{"https://github.com/dev/notes"}, MaintenanceStatus: "archived",
	}
	// Completely DIFFERENT app that happens to share the exact same name "Notes"!
	other := OutputItem{
		ID: "other/notes", Name: "Notes", FullName: "other/notes", HTMLURL: "https://github.com/other/notes",
		PackageName: "com.other.notes", License: "Apache-2.0", Categories: []string{"productivity"},
		DistributionSources: []string{"GitHub"}, MaintenanceStatus: "active",
	}

	if !d.AddOrMerge(gh, "GitHub", nowISO) {
		t.Fatal("first insert should be new")
	}
	if d.AddOrMerge(fd, "F-Droid", nowISO) {
		t.Fatal("same package_name should merge into existing record")
	}
	if !d.AddOrMerge(other, "GitHub", nowISO) {
		t.Fatal("same Name alone must NEVER merge distinct apps!")
	}
	if len(d.Items) != 2 {
		t.Fatalf("expected 2 distinct apps, got %d", len(d.Items))
	}
	merged := d.Items[0]
	if len(merged.DistributionSources) != 2 {
		t.Fatalf("expected both GitHub and F-Droid attribution, got %v", merged.DistributionSources)
	}
	if len(merged.SourceConflicts) < 2 {
		t.Fatalf("expected license & min_sdk conflicts preserved, got %+v", merged.SourceConflicts)
	}
	if merged.MaintenanceStatus != "active" {
		t.Fatalf("active status should not be downgraded by archive merge: %q", merged.MaintenanceStatus)
	}
}

func TestCategoryClassificationBenchmarkPrecisionRecall(t *testing.T) {
	b, err := os.ReadFile("categories.json")
	if err != nil {
		t.Fatalf("read categories.json: %v", err)
	}
	var cfg CategoriesFile
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatalf("parse categories.json: %v", err)
	}
	if len(cfg.Categories) < 40 {
		t.Fatalf("expected >= 40 categories, got %d", len(cfg.Categories))
	}

	// Manually verified representative benchmark dataset
	samples := []struct {
		item      OutputItem
		storeCats []string
		wantCat   string
	}{
		{OutputItem{Name: "Quran Android", PackageName: "com.quran.labs.androidquran", Description: "Offline Mushaf Quran reader with Tafsir and Tajweed"}, []string{"Reading"}, "quran-apps"},
		{OutputItem{Name: "KeePassDX", PackageName: "com.kunzisoft.keepass.free", Description: "Open source password manager and passkey vault"}, []string{"Security"}, "security-tools"},
		{OutputItem{Name: "Organic Maps", PackageName: "app.organicmaps", Description: "Offline OpenStreetMap GPS navigation maps"}, []string{"Navigation"}, "maps-navigation"},
		{OutputItem{Name: "Breezy Weather", PackageName: "org.breezyweather", Description: "Open source weather forecast and air quality radar"}, []string{"Navigation"}, "weather-climate"},
		{OutputItem{Name: "OpenCalc", PackageName: "com.darkempire78.opencalculator", Description: "Scientific graphing calculator for math equations"}, []string{"Science & Education"}, "mathematics"},
		{OutputItem{Name: "medTimer", PackageName: "com.futsch1.medtimer", Description: "Medication pill reminder and clinical dosage tracker"}, []string{"Sports & Health"}, "medical-healthcare"},
		{OutputItem{Name: "Catima", PackageName: "protect.card_locker", Description: "Offline loyalty card and barcode scanner wallet"}, []string{"Money"}, "shopping-utilities"},
		{OutputItem{Name: "LibreSudoku", PackageName: "com.kaajjo.libresudoku", Description: "Clean open-source Sudoku logic puzzle game"}, []string{"Games"}, "puzzles-board"},
		{OutputItem{Name: "ReadYou", PackageName: "me.ash.reader", Description: "Modern RSS and Atom news feed reader"}, []string{"Reading"}, "news-rss"},
		{OutputItem{Name: "Tusky", PackageName: "com.keylesspalace.tusky", Description: "Mastodon Fediverse social network client"}, []string{"Internet"}, "social-networking"},
		{OutputItem{Name: "MyExpenses", PackageName: "org.totschnig.myexpenses", Description: "Personal finance budget and expense ledger manager"}, []string{"Money"}, "finance-money"},
		{OutputItem{Name: "PocketPal AI", PackageName: "com.pocketpal.ai", Description: "Run local LLM GGUF chatbot on-device offline"}, []string{"Science & Education"}, "local-ai"},
	}

	hits := 0
	for _, s := range samples {
		res := classifyItemCategories(s.item, s.storeCats, cfg.Categories, nil)
		matched := false
		for _, c := range res.AllCategories {
			if c == s.wantCat {
				matched = true
				break
			}
		}
		if matched {
			hits++
		} else {
			t.Errorf("misclassified %q: got %v (conf=%.2f), want %q", s.item.Name, res.AllCategories, res.Confidence, s.wantCat)
		}
	}
	recall := float64(hits) / float64(len(samples))
	if recall < 0.85 {
		t.Fatalf("classification recall below threshold: %.2f (%d/%d)", recall, hits, len(samples))
	}

	// Ensure gibberish/unknown record gets LowConfidence instead of forced unrelated category
	unk := classifyItemCategories(OutputItem{Name: "Xyz123", Description: "misc blob"}, nil, cfg.Categories, nil)
	if !unk.LowConfidence {
		t.Errorf("expected LowConfidence for unclassifiable item, got %+v", unk)
	}
}

func TestQualityGateMaintenanceAndCoverageAnalytics(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	validCats := map[string]bool{"productivity": true, "weather-climate": true}

	badURL := OutputItem{ID: "x", Name: "X", HTMLURL: "http://insecure.example", Categories: []string{"productivity"}}
	if ok, _ := validateQualityGate(badURL, validCats); ok {
		t.Fatal("expected non-HTTPS URL to be rejected by QC gate")
	}
	badPkg := OutputItem{ID: "x", Name: "X", HTMLURL: "https://example.com", PackageName: "not a package", Categories: []string{"productivity"}}
	if ok, _ := validateQualityGate(badPkg, validCats); ok {
		t.Fatal("expected malformed package_name to be rejected by QC gate")
	}

	if st := classifyMaintenanceStatus(OutputItem{ReleaseDate: now.AddDate(0, 0, -20).Format(time.RFC3339)}, false, now); st != "active" {
		t.Errorf("want active, got %q", st)
	}
	if st := classifyMaintenanceStatus(OutputItem{ReleaseDate: now.AddDate(-1, 0, 0).Format(time.RFC3339)}, false, now); st != "low_activity" {
		t.Errorf("want low_activity, got %q", st)
	}
	if st := classifyMaintenanceStatus(OutputItem{}, true, now); st != "archived" {
		t.Errorf("want archived, got %q", st)
	}
	if st := classifyMaintenanceStatus(OutputItem{}, false, now); st != "unknown" {
		t.Errorf("want unknown, got %q", st)
	}

	cats := []CategoryConfig{
		{ID: "productivity", Label: "الإنتاجية"},
		{ID: "weather-climate", Label: "الطقس"},
	}
	items := []OutputItem{
		{ID: "a", Name: "A", Categories: []string{"productivity"}, HasAPK: true, MaintenanceStatus: "active", DataConfidence: 80},
		{ID: "b", Name: "B", Categories: []string{"productivity"}, HasAPK: true, MaintenanceStatus: "archived", DataConfidence: 70},
	}
	cov := computeCategoryCoverage(cats, items, nil, map[string]bool{"a": true}, nil)
	if len(cov) != 2 || cov[0].ActiveProjects != 1 || cov[0].ArchivedProjects != 1 || cov[0].NewDiscoveries != 1 {
		t.Fatalf("unexpected coverage analytics: %+v", cov)
	}
	if cov[1].UnderrepresentedScore <= cov[0].UnderrepresentedScore && cov[1].TotalDiscovered == 0 {
		// Weather has 0 items, so prioritizeUnderrepresentedCategories must put it first!
		ordered := prioritizeUnderrepresentedCategories(cats, map[string]int{"productivity": 20, "weather-climate": 0})
		if ordered[0].ID != "weather-climate" {
			t.Fatalf("expected weather-climate prioritized first, got %s", ordered[0].ID)
		}
	}
	if !strings.Contains(normalizeWebsiteSignal("https://www.OrganicMaps.app/"), "organicmaps.app") {
		t.Fatal("website normalization failed")
	}
	if normalizeWebsiteSignal("https://github.com/foo/bar") != "" {
		t.Fatal("generic github host must not be used as website dedup key")
	}
}
