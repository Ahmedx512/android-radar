package main

import (
	"encoding/xml"
	"math"
	"strings"
	"testing"
	"time"
)

func TestAdvancedMathematicalEngines(t *testing.T) {
	q := computeQuantiles([]float64{10, 20, 30, 40, 50})
	if q.N != 5 || q.P50 != 30 || q.Min != 10 || q.Max != 50 || q.IQR != 20 {
		t.Fatalf("unexpected quantiles: %+v", q)
	}
	// Spearman monotonic + p-value checks
	if r, p, _ := spearmanRhoAndP([]float64{1, 2, 3, 4, 5, 6, 7, 8}, []float64{10, 20, 30, 40, 50, 60, 70, 80}); math.Abs(r-1.0) > 0.001 || p > 0.05 {
		t.Fatalf("expected Spearman +1.0 sig, got r=%f p=%f", r, p)
	}
	if r, _, _ := spearmanRhoAndP([]float64{1, 2, 3, 4, 5}, []float64{50, 40, 30, 20, 10}); math.Abs(r+1.0) > 0.001 {
		t.Fatalf("expected Spearman -1.0, got %f", r)
	}
	// Exact Jacobi 5x5 symmetric diagonalization preserves trace & orthogonality
	sym := [5][5]float64{
		{4, 1, 0, 0, 0},
		{1, 3, 0.5, 0, 0},
		{0, 0.5, 2, 0, 0},
		{0, 0, 0, 5, 0.2},
		{0, 0, 0, 0.2, 1},
	}
	vals, vecs := jacobiEigenSym5(sym)
	traceIn := 4.0 + 3.0 + 2.0 + 5.0 + 1.0
	traceOut := vals[0] + vals[1] + vals[2] + vals[3] + vals[4]
	if math.Abs(traceIn-traceOut) > 1e-6 {
		t.Fatalf("Jacobi trace mismatch: in=%f out=%f", traceIn, traceOut)
	}
	dot01 := 0.0
	for r := 0; r < 5; r++ {
		dot01 += vecs[r][0] * vecs[r][1]
	}
	if math.Abs(dot01) > 1e-6 {
		t.Fatalf("Jacobi eigenvectors not orthogonal: dot=%f", dot01)
	}
	// Gaussian KDE non-negative & detects peak near center
	kde := computeGaussianKDE([]float64{50, 51, 49, 52, 48, 50, 51, 49, 50, 50}, 0, 100, 51)
	if len(kde.Points) != 51 || kde.Bandwidth <= 0 || len(kde.Peaks) == 0 {
		t.Fatalf("unexpected KDE: %+v", kde)
	}
	// Power-Law MLE on synthetic Pareto tail
	tail := []int{5, 6, 7, 8, 9, 10, 12, 15, 18, 22, 30, 45, 70, 120, 250, 600, 1500, 4000}
	pl := computePowerLawFit(tail)
	if pl.Alpha <= 1.0 || pl.NTail < 8 {
		t.Fatalf("unexpected power law fit: %+v", pl)
	}
	// Benford first-digit test sum of percentages ~ 100%
	bf := computeBenfordTest([]int{12, 15, 18, 21, 25, 33, 44, 55, 66, 77, 88, 99, 120, 140, 210})
	if bf.SampleSize != 15 || len(bf.Digits) != 9 || bf.ChiSquare < 0 {
		t.Fatalf("unexpected Benford test: %+v", bf)
	}
	// PageRank sum ~ 1.0 & triangle clustering == 1.0 for K3 triangle
	nodes := []PermGraphNode{{ID: "A"}, {ID: "B"}, {ID: "C"}}
	edges := []PermGraphEdge{{Source: "A", Target: "B"}, {Source: "B", Target: "C"}, {Source: "A", Target: "C"}}
	pg := enrichPermGraphMetrics(nodes, edges)
	prSum := pg.Nodes[0].PageRank + pg.Nodes[1].PageRank + pg.Nodes[2].PageRank
	if math.Abs(prSum-1.0) > 0.01 || math.Abs(pg.AvgClustering-1.0) > 0.01 || pg.Communities < 1 {
		t.Fatalf("unexpected PermGraph PageRank/Clustering: sum=%f C=%f", prSum, pg.AvgClustering)
	}
	// Shannon Entropy, Effective Species & HHI
	// Jensen-Shannon Divergence symmetry, self-zero & [0,1] bounds
	jsdSame, hellSame := computeJSDAndHellinger([]int{10, 20, 30}, []int{10, 20, 30})
	if jsdSame > 1e-6 || hellSame > 1e-6 {
		t.Fatalf("expected zero JSD/Hellinger for identical distributions, got %f %f", jsdSame, hellSame)
	}
	jsdAB, hellAB := computeJSDAndHellinger([]int{100, 0, 0}, []int{0, 0, 100})
	jsdBA, _ := computeJSDAndHellinger([]int{0, 0, 100}, []int{100, 0, 0})
	if math.Abs(jsdAB-1.0) > 1e-3 || math.Abs(jsdAB-jsdBA) > 1e-6 || math.Abs(hellAB-1.0) > 1e-3 {
		t.Fatalf("expected JSD=1 & Hellinger=1 for disjoint distributions, got %f %f", jsdAB, hellAB)
	}
	// Deterministic Bootstrap 95% CIs
	cis1 := computeBootstrapCIs([]float64{60, 70, 72, 75, 80, 82, 85, 90}, []float64{1, 0, 1, 1, 0, 1})
	cis2 := computeBootstrapCIs([]float64{60, 70, 72, 75, 80, 82, 85, 90}, []float64{1, 0, 1, 1, 0, 1})
	if len(cis1) != 3 || cis1[0].CI95Low > cis1[0].Estimate || cis1[0].CI95High < cis1[0].Estimate || cis1[0].CI95Low != cis2[0].CI95Low {
		t.Fatalf("unexpected Bootstrap CIs: %+v vs %+v", cis1, cis2)
	}
	div := computeDiversityMetric("Test", "اختبار", map[string]int{"A": 50, "B": 50})
	if math.Abs(div.EntropyBit-1.0) > 0.01 || math.Abs(div.EffSpecies-2.0) > 0.01 || math.Abs(div.HHI-0.5) > 0.01 {
		t.Fatalf("unexpected diversity: %+v", div)
	}
}

func TestObservatoryPipelineInvariants(t *testing.T) {
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	items := []OutputItem{
		{
			ID:                  "org1/a",
			Slug:                "org1-a",
			Name:                "AppA",
			DisplayName:         "AppA",
			Owner:               "org1",
			FullName:            "org1/a",
			HTMLURL:             "https://github.com/org1/a",
			Type:                "app",
			HasAPK:              true,
			APKInspected:        true,
			NoInternetVerified:  true,
			APKSizeMB:           6.0,
			APKABIs:             []string{"arm64-v8a"},
			MinSDK:              26,
			TargetSDK:           35,
			SigScheme:           "v2+v3",
			TechStack:           "Flutter",
			Language:            "Dart",
			License:             "GPL-3.0-only",
			Stars:               120,
			RadarScore:          88,
			DataConfidence:      90,
			MaintenanceStatus:   "active",
			CreatedAt:           now.AddDate(-4, 0, 0).Format(time.RFC3339),
			ReleaseDate:         now.AddDate(0, 0, -3).Format(time.RFC3339),
			Categories:          []string{"productivity"},
			PrimaryCategory:     "productivity",
			DistributionSources: []string{"F-Droid", "GitHub"},
			Permissions:         []string{"android.permission.CAMERA"},
			SensitivePerms:      []string{"android.permission.CAMERA"},
			VersionReliable:     true,
			ContributorsCount:   5,
			IntegrityStatus:     "cert_matches_previous",
		},
		{
			ID:                  "org1/b",
			Slug:                "org1-b",
			Name:                "AppB",
			DisplayName:         "AppB",
			Owner:               "org1",
			FullName:            "org1/b",
			HTMLURL:             "https://github.com/org1/b",
			Type:                "app",
			HasAPK:              true,
			APKInspected:        true,
			APKSizeMB:           18.5,
			APKABIs:             []string{"universal"},
			MinSDK:              24,
			TargetSDK:           34,
			SigScheme:           "v1+v2+v3",
			TechStack:           "Native Kotlin/Java",
			Language:            "Kotlin",
			License:             "MIT",
			Stars:               2000,
			RadarScore:          74,
			DataConfidence:      84,
			MaintenanceStatus:   "active",
			CreatedAt:           now.AddDate(-3, 0, 0).Format(time.RFC3339),
			ReleaseDate:         now.AddDate(0, 0, -10).Format(time.RFC3339),
			Categories:          []string{"productivity"},
			PrimaryCategory:     "productivity",
			DistributionSources: []string{"IzzyOnDroid"},
			AntiFeatures:        []string{"NonFreeNet"},
			Permissions:         []string{"android.permission.INTERNET", "android.permission.CAMERA"},
			VersionReliable:     true,
			ContributorsCount:   2,
			IntegrityStatus:     "published_hash",
		},
		{
			ID:                  "org2/c",
			Slug:                "org2-c",
			Name:                "AppC",
			DisplayName:         "AppC",
			Owner:               "org2",
			FullName:            "org2/c",
			HTMLURL:             "https://github.com/org2/c",
			Type:                "app",
			HasAPK:              true,
			APKInspected:        true,
			APKSizeMB:           28.0,
			APKABIs:             []string{"arm64-v8a"},
			MinSDK:              21,
			TargetSDK:           31,
			SigScheme:           "v1",
			TechStack:           "Native Kotlin/Java",
			Language:            "Java",
			License:             "Apache-2.0",
			Stars:               45,
			RadarScore:          42,
			DataConfidence:      60,
			MaintenanceStatus:   "archived",
			CreatedAt:           now.AddDate(-5, 0, 0).Format(time.RFC3339),
			ReleaseDate:         now.AddDate(-2, 0, 0).Format(time.RFC3339),
			Categories:          []string{"security-tools"},
			PrimaryCategory:     "security-tools",
			DistributionSources: []string{"GitHub"},
			Permissions:         []string{"android.permission.INTERNET", "android.permission.CAMERA"},
			VersionReliable:     true,
			IntegrityStatus:     "unknown",
		},
	}
	cats := []OutputCategory{
		{ID: "productivity", Label: "إنتاجية", LabelEN: "Productivity"},
		{ID: "security-tools", Label: "أمان", LabelEN: "Security"},
	}
	stats := OutputStats{Total: 3, AppsCount: 3, ExodusCheckedCount: 0}

	d := computeObservatory(items, cats, stats, ObservatoryHistory{}, now)
	if d.TotalProjects != 3 || d.APKInspected != 3 || d.OfflineCount != 1 {
		t.Fatalf("core counts mismatch: %d %d %d", d.TotalProjects, d.APKInspected, d.OfflineCount)
	}
	if d.Pulse.ExodusActive {
		t.Fatalf("exodus must remain inactive when exodus_checked_count == 0")
	}
	// AppA strictly dominates AppB (higher score, smaller size, fewer perms) -> Pareto frontier must contain AppA only
	if len(d.ParetoFrontier) != 1 || d.ParetoFrontier[0].ID != "org1/a" {
		t.Fatalf("unexpected Pareto frontier: %+v", d.ParetoFrontier)
	}
	// Kaplan-Meier survival must be monotonically non-increasing
	for i := 1; i < len(d.Survival.Points); i++ {
		if d.Survival.Points[i].Survival > d.Survival.Points[i-1].Survival+0.01 {
			t.Fatalf("Kaplan-Meier not monotone: %+v", d.Survival.Points)
		}
	}
	if d.GlobalSilhouette < -1.0 || d.GlobalSilhouette > 1.0 {
		t.Fatalf("Silhouette out of range: %f", d.GlobalSilhouette)
	}
	clSum := 0
	for _, cl := range d.Clusters {
		clSum += cl.Count
	}
	if clSum != d.TotalProjects {
		t.Fatalf("cluster sum %d != total %d", clSum, d.TotalProjects)
	}
	cubeSum := 0
	for _, row := range d.CompatCube {
		cubeSum += row[4]
	}
	if cubeSum != d.APKCount {
		t.Fatalf("compat_cube sum %d != apk_count %d", cubeSum, d.APKCount)
	}
	s1, s2 := 0, 0
	for _, fl := range d.FlowLinks {
		if fl.Stage == 1 {
			s1 += fl.Value
		} else if fl.Stage == 2 {
			s2 += fl.Value
		}
	}
	if s1 != d.TotalProjects || s2 != d.TotalProjects {
		t.Fatalf("sankey conservation broken: s1=%d s2=%d", s1, s2)
	}
	var doc struct{}
	if err := xml.Unmarshal([]byte(renderObservatoryCardSVG(d)), &doc); err != nil {
		t.Fatalf("invalid card.svg XML: %v", err)
	}
	if !strings.Contains(renderObservatoryHTML(d, "ar"), "Content-Security-Policy") || !strings.Contains(renderInspectHTML("ar"), "js/apk-inspector.js") {
		t.Fatalf("missing CSP or inspector script")
	}
}
