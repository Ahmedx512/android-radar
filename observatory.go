package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"
)

const (
	observatoryDir         = "observatory"
	observatoryJSONFile    = "observatory/observatory.json"
	observatoryHistoryFile = "observatory/history.json"
	observatoryCardFile    = "observatory/card.svg"
	observatoryOGFile      = "observatory/og.png"
	maxObservatoryHistDays = 365
)

type ObservatoryPulse struct {
	Vitality       int    `json:"vitality"`
	Privacy        int    `json:"privacy"`
	Modernity      int    `json:"modernity"`
	VitalityGrade  string `json:"vitality_grade"`
	PrivacyGrade   string `json:"privacy_grade"`
	ModernityGrade string `json:"modernity_grade"`
	ExodusActive   bool   `json:"exodus_active"`
	ConfidenceAvg  int    `json:"confidence_avg"`
	MalwareNoteAR  string `json:"malware_note_ar"`
	MalwareNoteEN  string `json:"malware_note_en"`
}

type QuantileStats struct {
	N        int     `json:"n"`
	Min      float64 `json:"min"`
	P10      float64 `json:"p10"`
	P25      float64 `json:"p25"`
	P50      float64 `json:"p50"`
	P75      float64 `json:"p75"`
	P90      float64 `json:"p90"`
	P95      float64 `json:"p95"`
	P99      float64 `json:"p99"`
	Max      float64 `json:"max"`
	Mean     float64 `json:"mean"`
	StdDev   float64 `json:"std_dev"`
	IQR      float64 `json:"iqr"`
	Skewness float64 `json:"skewness"`
	Kurtosis float64 `json:"kurtosis"`
}

type ObsBin struct {
	Label   string  `json:"label"`
	LabelAR string  `json:"label_ar,omitempty"`
	Count   int     `json:"count"`
	Pct     float64 `json:"pct"`
}

type KDEPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type KDESeries struct {
	Bandwidth float64    `json:"bandwidth"`
	Peaks     []float64  `json:"peaks"`
	Points    []KDEPoint `json:"points"`
}

type LorenzPoint struct {
	PctProjects float64 `json:"pct_projects"`
	PctStars    float64 `json:"pct_stars"`
}

type StarInequality struct {
	TotalStars int           `json:"total_stars"`
	Gini       float64       `json:"gini"`
	Top1Pct    float64       `json:"top_1_pct_share"`
	Top10Pct   float64       `json:"top_10_pct_share"`
	Top20Pct   float64       `json:"top_20_pct_share"`
	ZeroStars  int           `json:"zero_stars_count"`
	Lorenz     []LorenzPoint `json:"lorenz"`
}

type PowerLawPoint struct {
	LogX    float64 `json:"log_x"`
	LogCCDF float64 `json:"log_ccdf"`
	FitCCDF float64 `json:"fit_ccdf"`
}

type PowerLawFit struct {
	Alpha      float64         `json:"alpha"`
	SigmaAlpha float64         `json:"sigma_alpha"`
	XMin       int             `json:"x_min"`
	NTail      int             `json:"n_tail"`
	KSStat     float64         `json:"ks_stat"`
	RegimeAR   string          `json:"regime_ar"`
	RegimeEN   string          `json:"regime_en"`
	Points     []PowerLawPoint `json:"points"`
}

type BenfordDigit struct {
	Digit       int     `json:"digit"`
	ObservedPct float64 `json:"observed_pct"`
	ExpectedPct float64 `json:"expected_pct"`
	Count       int     `json:"count"`
}

type BenfordTest struct {
	SampleSize int            `json:"sample_size"`
	ChiSquare  float64        `json:"chi_square"`
	MAD        float64        `json:"mad"`
	VerdictAR  string         `json:"verdict_ar"`
	VerdictEN  string         `json:"verdict_en"`
	Digits     []BenfordDigit `json:"digits"`
}

type CorrelationCell struct {
	Row    int     `json:"row"`
	Col    int     `json:"col"`
	Rho    float64 `json:"rho"`
	PValue float64 `json:"p_value"`
	Sig    string  `json:"sig"`
	Sample int     `json:"sample"`
}

type SpearmanMatrix struct {
	Variables   []string          `json:"variables"`
	VariablesAR []string          `json:"variables_ar"`
	Cells       []CorrelationCell `json:"cells"`
	TopPairAR   string            `json:"top_pair_ar"`
	TopPairEN   string            `json:"top_pair_en"`
}

type SurvivalPoint struct {
	Years     float64 `json:"years"`
	Label     string  `json:"label"`
	AtRisk    int     `json:"at_risk"`
	Events    int     `json:"events"`
	Survival  float64 `json:"survival"`
	CI95Low   float64 `json:"ci95_low"`
	CI95High  float64 `json:"ci95_high"`
	CumHazard float64 `json:"cum_hazard"`
}

type SurvivalSummary struct {
	SampleSize       int             `json:"sample_size"`
	AbandonedEvents  int             `json:"abandoned_events"`
	CensoredAlive    int             `json:"censored_alive"`
	MedianLifespanYr float64         `json:"median_lifespan_yr"`
	Points           []SurvivalPoint `json:"points"`
}

type DiversityMetric struct {
	Axis       string  `json:"axis"`
	AxisAR     string  `json:"axis_ar"`
	Distinct   int     `json:"distinct"`
	EntropyBit float64 `json:"entropy_bits"`
	EffSpecies float64 `json:"effective_species"`
	Evenness   float64 `json:"evenness"`
	HHI        float64 `json:"hhi"`
	RegimeAR   string  `json:"regime_ar"`
	RegimeEN   string  `json:"regime_en"`
}

type ClusterArchetype struct {
	ID           int         `json:"id"`
	NameAR       string      `json:"name_ar"`
	NameEN       string      `json:"name_en"`
	Color        string      `json:"color"`
	Count        int         `json:"count"`
	SharePct     float64     `json:"share_pct"`
	AvgScore     float64     `json:"avg_score"`
	MedianStars  int         `json:"median_stars"`
	MedianSizeMB float64     `json:"median_size_mb"`
	OfflinePct   float64     `json:"offline_pct"`
	ActivePct    float64     `json:"active_pct"`
	Silhouette   float64     `json:"silhouette"`
	Exemplars    []ObsAppRef `json:"exemplars"`
}

type PCACategoryPoint struct {
	ID      string  `json:"id"`
	LabelAR string  `json:"label_ar"`
	LabelEN string  `json:"label_en"`
	PC1     float64 `json:"pc1"`
	PC2     float64 `json:"pc2"`
	Total   int     `json:"total"`
}

type PCASummary struct {
	Method      string             `json:"method"`
	Eigenvalues []float64          `json:"eigenvalues"`
	PC1VarPct   float64            `json:"pc1_var_pct"`
	PC2VarPct   float64            `json:"pc2_var_pct"`
	TotalVarPct float64            `json:"total_var_pct"`
	Features    []string           `json:"features"`
	PC1Loadings []float64          `json:"pc1_loadings"`
	PC2Loadings []float64          `json:"pc2_loadings"`
	Points      []PCACategoryPoint `json:"points"`
}

type OrgConcentration struct {
	Owner      string  `json:"owner"`
	AppsCount  int     `json:"apps_count"`
	SharePct   float64 `json:"share_pct"`
	TotalStars int     `json:"total_stars"`
	AvgScore   float64 `json:"avg_score"`
}

type ChannelDivergence struct {
	ChannelA  string  `json:"channel_a"`
	ChannelB  string  `json:"channel_b"`
	JSDBits   float64 `json:"jsd_bits"`
	Hellinger float64 `json:"hellinger"`
	CountA    int     `json:"count_a"`
	CountB    int     `json:"count_b"`
	VerdictAR string  `json:"verdict_ar"`
	VerdictEN string  `json:"verdict_en"`
}

type BootstrapCI struct {
	Metric   string  `json:"metric"`
	MetricAR string  `json:"metric_ar"`
	Estimate float64 `json:"estimate"`
	CI95Low  float64 `json:"ci95_low"`
	CI95High float64 `json:"ci95_high"`
	Samples  int     `json:"samples"`
	Unit     string  `json:"unit,omitempty"`
}

type PermGraphNode struct {
	ID        string  `json:"id"`
	LabelAR   string  `json:"label_ar"`
	Count     int     `json:"count"`
	Pct       float64 `json:"pct"`
	Sensitive bool    `json:"sensitive"`
	Degree    int     `json:"degree"`
	PageRank  float64 `json:"pagerank"`
	Community int     `json:"community"`
}

type PermGraphEdge struct {
	Source  string  `json:"source"`
	Target  string  `json:"target"`
	Count   int     `json:"count"`
	Jaccard float64 `json:"jaccard"`
	Lift    float64 `json:"lift"`
	PMI     float64 `json:"pmi"`
}

type PermGraph struct {
	Density       float64         `json:"density"`
	AvgClustering float64         `json:"avg_clustering"`
	ModularityQ   float64         `json:"modularity_q"`
	Communities   int             `json:"communities"`
	Nodes         []PermGraphNode `json:"nodes"`
	Edges         []PermGraphEdge `json:"edges"`
}

type ScoreConfCell struct {
	ScoreBin string `json:"score_bin"`
	ConfBin  string `json:"conf_bin"`
	Count    int    `json:"count"`
	Row      int    `json:"row"`
	Col      int    `json:"col"`
}

type FrameworkStat struct {
	Name           string  `json:"name"`
	Count          int     `json:"count"`
	SharePct       float64 `json:"share_pct"`
	MedianSizeMB   float64 `json:"median_size_mb"`
	AvgSizeMB      float64 `json:"avg_size_mb"`
	MedianScore    float64 `json:"median_score"`
	OfflinePct     float64 `json:"offline_pct"`
	ActivePct      float64 `json:"active_pct"`
	AvgMinSDK      float64 `json:"avg_min_sdk"`
	AvgTargetSDK   float64 `json:"avg_target_sdk"`
	V3PlusPct      float64 `json:"v3_plus_pct"`
	CleanAntiPct   float64 `json:"clean_anti_pct"`
	InspectedCount int     `json:"inspected_count"`
}

type LangStat struct {
	Language    string  `json:"language"`
	Count       int     `json:"count"`
	SharePct    float64 `json:"share_pct"`
	MedianScore float64 `json:"median_score"`
	MedianStars int     `json:"median_stars"`
}

type SDKReachPoint struct {
	API        int     `json:"api"`
	AndroidVer string  `json:"android_ver"`
	ExactCount int     `json:"exact_count"`
	ReachCount int     `json:"reach_count"`
	ReachPct   float64 `json:"reach_pct"`
}

type SourceOverlap struct {
	FDroidTotal int `json:"fdroid_total"`
	IzzyTotal   int `json:"izzy_total"`
	ForgeTotal  int `json:"forge_total"`
	Archive     int `json:"archive_total"`
	FDroidOnly  int `json:"fdroid_only"`
	IzzyOnly    int `json:"izzy_only"`
	ForgeOnly   int `json:"forge_only"`
	FDroidIzzy  int `json:"fdroid_izzy"`
	FDroidForge int `json:"fdroid_forge"`
	IzzyForge   int `json:"izzy_forge"`
	AllThree    int `json:"all_three"`
}

type FlowLink struct {
	Stage  int    `json:"stage"`
	Source string `json:"source"`
	Target string `json:"target"`
	Value  int    `json:"value"`
}

type LicenseSummary struct {
	OSICount        int      `json:"osi_count"`
	OSIPct          float64  `json:"osi_pct"`
	CopyleftCount   int      `json:"copyleft_count"`
	PermissiveCount int      `json:"permissive_count"`
	OtherCount      int      `json:"other_count"`
	UnknownCount    int      `json:"unknown_count"`
	Top             []ObsBin `json:"top"`
}

type PermStat struct {
	Name      string  `json:"name"`
	LabelAR   string  `json:"label_ar"`
	Count     int     `json:"count"`
	Pct       float64 `json:"pct"`
	Sensitive bool    `json:"sensitive"`
}

type PermPair struct {
	A       string  `json:"a"`
	B       string  `json:"b"`
	Count   int     `json:"count"`
	Pct     float64 `json:"pct"`
	Jaccard float64 `json:"jaccard"`
	Lift    float64 `json:"lift"`
	PMI     float64 `json:"pmi"`
}

type ObsCategoryMetric struct {
	ID             string  `json:"id"`
	LabelAR        string  `json:"label_ar"`
	LabelEN        string  `json:"label_en"`
	Total          int     `json:"total"`
	APKCount       int     `json:"apk_count"`
	AvgScore       float64 `json:"avg_score"`
	MedianScore    float64 `json:"median_score"`
	MedianSizeMB   float64 `json:"median_size_mb"`
	OfflinePct     float64 `json:"offline_pct"`
	ActivePct      float64 `json:"active_pct"`
	AntiFeaturePct float64 `json:"anti_feature_pct"`
	OSIPct         float64 `json:"osi_pct"`
	TopLang        string  `json:"top_lang"`
	TopAppSlug     string  `json:"top_app_slug,omitempty"`
	TopAppName     string  `json:"top_app_name,omitempty"`
	TopAppScore    int     `json:"top_app_score,omitempty"`
	HealthGrade    string  `json:"health_grade"`
	PC1            float64 `json:"pc1"`
	PC2            float64 `json:"pc2"`
}

type ObsAppRef struct {
	ID         string  `json:"id"`
	Slug       string  `json:"slug,omitempty"`
	Name       string  `json:"name"`
	FullName   string  `json:"full_name"`
	Score      int     `json:"score"`
	Confidence int     `json:"confidence"`
	Stars      int     `json:"stars"`
	SizeMB     float64 `json:"size_mb,omitempty"`
	Tag        string  `json:"tag,omitempty"`
	Reason     string  `json:"reason,omitempty"`
	StaticURL  string  `json:"static_url,omitempty"`
	HTMLURL    string  `json:"html_url"`
	PrimaryCat string  `json:"primary_cat,omitempty"`
}

type ObsHistoryPoint struct {
	Date        string  `json:"date"`
	Total       int     `json:"total"`
	APKCount    int     `json:"apk_count"`
	Inspected   int     `json:"inspected"`
	AvgScore    float64 `json:"avg_score"`
	MedianScore float64 `json:"median_score"`
	OfflinePct  float64 `json:"offline_pct"`
	ActivePct   float64 `json:"active_pct"`
	V3PlusPct   float64 `json:"v3_plus_pct"`
	Target34Pct float64 `json:"target34_pct"`
	GiniStars   float64 `json:"gini_stars"`
	OSIPct      float64 `json:"osi_pct"`
}

type ObservatoryHistory struct {
	UpdatedAt string            `json:"updated_at"`
	Points    []ObsHistoryPoint `json:"points"`
}

type ObservatoryData struct {
	SchemaVersion     int                 `json:"schema_version"`
	Engine            string              `json:"engine"`
	GeneratedAt       string              `json:"generated_at"`
	TotalProjects     int                 `json:"total_projects"`
	AppsCount         int                 `json:"apps_count"`
	EnginesCount      int                 `json:"engines_count"`
	APKCount          int                 `json:"apk_count"`
	APKInspected      int                 `json:"apk_inspected"`
	OfflineCount      int                 `json:"offline_count"`
	HistoryDays       int                 `json:"history_days"`
	GlobalSilhouette  float64             `json:"global_silhouette"`
	Pulse             ObservatoryPulse    `json:"pulse"`
	ScoreStats        QuantileStats       `json:"score_stats"`
	ConfidenceStats   QuantileStats       `json:"confidence_stats"`
	SizeStats         QuantileStats       `json:"size_stats"`
	StarsStats        QuantileStats       `json:"stars_stats"`
	ScoreKDE          KDESeries           `json:"score_kde"`
	LogSizeKDE        KDESeries           `json:"log_size_kde"`
	ScoreHistogram    []ObsBin            `json:"score_histogram"`
	SizeHistogram     []ObsBin            `json:"size_histogram"`
	FreshnessCurve    []ObsBin            `json:"freshness_curve"`
	ScoreConfMatrix   []ScoreConfCell     `json:"score_conf_matrix"`
	StarConcentration StarInequality      `json:"star_concentration"`
	PowerLaw          PowerLawFit         `json:"power_law"`
	Benford           BenfordTest         `json:"benford"`
	Spearman          SpearmanMatrix      `json:"spearman"`
	Survival          SurvivalSummary     `json:"survival"`
	Diversity         []DiversityMetric   `json:"diversity"`
	ChannelJSD        []ChannelDivergence `json:"channel_jsd"`
	BootstrapCIs      []BootstrapCI       `json:"bootstrap_cis"`
	Clusters          []ClusterArchetype  `json:"clusters"`
	PCA               PCASummary          `json:"pca"`
	TopOrgs           []OrgConcentration  `json:"top_orgs"`
	PermGraph         PermGraph           `json:"perm_graph"`
	Frameworks        []FrameworkStat     `json:"frameworks"`
	Languages         []LangStat          `json:"languages"`
	SDKReach          []SDKReachPoint     `json:"sdk_reach"`
	TargetSDKDist     []ObsBin            `json:"target_sdk_dist"`
	ABIDist           []ObsBin            `json:"abi_dist"`
	SigSchemes        []ObsBin            `json:"sig_schemes"`
	IntegrityStates   []ObsBin            `json:"integrity_states"`
	Licenses          LicenseSummary      `json:"licenses"`
	SourceOverlap     SourceOverlap       `json:"source_overlap"`
	FlowLinks         []FlowLink          `json:"flow_links"`
	TopPermissions    []PermStat          `json:"top_permissions"`
	PermPairs         []PermPair          `json:"perm_pairs"`
	AntiFeatures      []ObsBin            `json:"anti_features"`
	Categories        []ObsCategoryMetric `json:"categories"`
	ParetoFrontier    []ObsAppRef         `json:"pareto_frontier"`
	OfflineHallOfFame []ObsAppRef         `json:"offline_hall_of_fame"`
	SlimmestApps      []ObsAppRef         `json:"slimmest_apps"`
	HiddenGems        []ObsAppRef         `json:"hidden_gems"`
	DataAnomalies     []ObsAppRef         `json:"data_anomalies"`
	MADOutliers       []ObsAppRef         `json:"mad_outliers"`
	CompatCube        [][5]int            `json:"compat_cube"`
	FindingsAR        []string            `json:"findings_ar"`
	FindingsEN        []string            `json:"findings_en"`
	HistoryPoints     []ObsHistoryPoint   `json:"history_points"`
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}

func obsGetBool(v interface{}, name string) bool {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return false
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return false
	}
	f := rv.FieldByName(name)
	return f.IsValid() && f.Kind() == reflect.Bool && f.Bool()
}

func obsGetInt(v interface{}, name string) int {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return 0
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return 0
	}
	f := rv.FieldByName(name)
	if !f.IsValid() {
		return 0
	}
	switch f.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return int(f.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return int(f.Uint())
	}
	return 0
}

func obsGetStr(v interface{}, name string) string {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return ""
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return ""
	}
	f := rv.FieldByName(name)
	if f.IsValid() && f.Kind() == reflect.String {
		return f.String()
	}
	return ""
}

func obsGetStrSlice(v interface{}, name string) []string {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil
	}
	f := rv.FieldByName(name)
	if !f.IsValid() || f.Kind() != reflect.Slice {
		return nil
	}
	out, _ := f.Interface().([]string)
	return out
}

func obsMaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func obsClamp100(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func obsNormalizeSPDX(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || strings.EqualFold(s, "NOASSERTION") || strings.EqualFold(s, "unknown") {
		return ""
	}
	return s
}

func obsIsOSILicense(raw string) bool {
	s := strings.ToUpper(obsNormalizeSPDX(raw))
	if s == "" {
		return false
	}
	for _, pref := range []string{"MIT", "APACHE-2.0", "GPL-", "AGPL-", "LGPL-", "BSD-", "MPL-", "ISC", "EPL-", "EUPL-", "ZLIB", "BSL-", "ARTISTIC-", "CDDL-", "CC0-", "UNLICENSE"} {
		if strings.HasPrefix(s, pref) {
			return true
		}
	}
	return false
}

func obsRenderOGPNG(vitality int) ([]byte, error) {
	const w, h = 1200, 630
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r := uint8(7 + (x*12)/w)
			g := uint8(11 + (y*16)/h)
			b := uint8(20 + ((x+y)*28)/(w+h))
			if x%48 == 0 || y%48 == 0 {
				r += 6
				g += 10
				b += 18
			}
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	// Draw crisp radar scope rings on right side
	cx, cy := 890, 315
	for _, rad := range []int{70, 140, 210} {
		for deg := 0; deg < 720; deg++ {
			ang := float64(deg) * math.Pi / 360.0
			px := cx + int(math.Round(float64(rad)*math.Cos(ang)))
			py := cy + int(math.Round(float64(rad)*math.Sin(ang)))
			if px >= 0 && px < w && py >= 0 && py < h {
				img.SetRGBA(px, py, color.RGBA{R: 73, G: 155, B: 255, A: 255})
			}
		}
	}
	// Draw vitality progress bar on left
	barW := 520 * obsClamp100(vitality) / 100
	for y := 470; y < 492; y++ {
		for x := 72; x < 72+520; x++ {
			col := color.RGBA{R: 26, G: 38, B: 61, A: 255}
			if x < 72+barW {
				col = color.RGBA{R: 52, G: 228, B: 164, A: 255}
			}
			img.SetRGBA(x, y, col)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func pctOf(part, whole int) float64 {
	if whole <= 0 {
		return 0
	}
	return round1(float64(part) * 100.0 / float64(whole))
}

func linearQuantile(sorted []float64, p float64) float64 {
	n := len(sorted)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return sorted[0]
	}
	idx := p * float64(n-1)
	lo := int(math.Floor(idx))
	hi := int(math.Ceil(idx))
	if lo == hi {
		return sorted[lo]
	}
	return sorted[lo] + (idx-float64(lo))*(sorted[hi]-sorted[lo])
}

func computeQuantiles(vals []float64) QuantileStats {
	n := len(vals)
	if n == 0 {
		return QuantileStats{}
	}
	sorted := append([]float64(nil), vals...)
	sort.Float64s(sorted)
	sum := 0.0
	for _, v := range sorted {
		sum += v
	}
	mean := sum / float64(n)
	m2, m3, m4 := 0.0, 0.0, 0.0
	for _, v := range sorted {
		d := v - mean
		d2 := d * d
		m2 += d2
		m3 += d2 * d
		m4 += d2 * d2
	}
	variance := m2 / float64(n)
	std := math.Sqrt(variance)
	skew, kurt := 0.0, 0.0
	if std > 1e-9 {
		skew = (m3 / float64(n)) / (std * std * std)
		kurt = (m4/float64(n))/(variance*variance) - 3.0
	}
	p25 := linearQuantile(sorted, 0.25)
	p75 := linearQuantile(sorted, 0.75)
	return QuantileStats{
		N:        n,
		Min:      round2(sorted[0]),
		P10:      round2(linearQuantile(sorted, 0.10)),
		P25:      round2(p25),
		P50:      round2(linearQuantile(sorted, 0.50)),
		P75:      round2(p75),
		P90:      round2(linearQuantile(sorted, 0.90)),
		P95:      round2(linearQuantile(sorted, 0.95)),
		P99:      round2(linearQuantile(sorted, 0.99)),
		Max:      round2(sorted[n-1]),
		Mean:     round2(mean),
		StdDev:   round2(std),
		IQR:      round2(p75 - p25),
		Skewness: round2(skew),
		Kurtosis: round2(kurt),
	}
}

// computeGaussianKDE evaluates a Gaussian Kernel Density Estimator with Silverman's bandwidth.
func computeGaussianKDE(vals []float64, lo, hi float64, gridN int) KDESeries {
	n := len(vals)
	if n < 2 || gridN < 8 || hi <= lo {
		return KDESeries{}
	}
	q := computeQuantiles(vals)
	spread := q.StdDev
	if q.IQR > 0 && q.IQR/1.34 < spread {
		spread = q.IQR / 1.34
	}
	if spread < 1e-6 {
		spread = (hi - lo) / 10.0
	}
	h := 0.9 * spread * math.Pow(float64(n), -0.2)
	if h < (hi-lo)/40.0 {
		h = (hi - lo) / 40.0
	}
	invSqrt2Pi := 1.0 / math.Sqrt(2.0*math.Pi)
	norm := invSqrt2Pi / (float64(n) * h)
	step := (hi - lo) / float64(gridN-1)
	pts := make([]KDEPoint, gridN)
	for i := 0; i < gridN; i++ {
		x := lo + float64(i)*step
		sum := 0.0
		for _, v := range vals {
			z := (x - v) / h
			if z > -6 && z < 6 {
				sum += math.Exp(-0.5 * z * z)
			}
		}
		pts[i] = KDEPoint{X: round2(x), Y: round4(sum * norm)}
	}
	var peaks []float64
	for i := 1; i < gridN-1; i++ {
		if pts[i].Y > pts[i-1].Y && pts[i].Y >= pts[i+1].Y && pts[i].Y > 1e-4 {
			peaks = append(peaks, pts[i].X)
		}
	}
	if len(peaks) > 4 {
		peaks = peaks[:4]
	}
	return KDESeries{Bandwidth: round3(h), Peaks: peaks, Points: pts}
}

// computePowerLawFit implements Clauset-Shalizi-Newman MLE with KS-minimal x_min selection.
func computePowerLawFit(starsList []int) PowerLawFit {
	var pos []int
	for _, s := range starsList {
		if s >= 1 {
			pos = append(pos, s)
		}
	}
	if len(pos) < 10 {
		return PowerLawFit{}
	}
	sort.Ints(pos)
	n := len(pos)
	candidates := []int{5, 10, 20, 50, 100, 250, 500}
	bestKS := math.MaxFloat64
	bestAlpha := 2.0
	bestXMin := pos[0]
	bestTailStart := 0

	for _, xm := range candidates {
		start := sort.SearchInts(pos, xm)
		nt := n - start
		if nt < 8 {
			continue
		}
		sumLog := 0.0
		xminF := float64(xm) - 0.5
		if xminF < 0.5 {
			xminF = 0.5
		}
		for i := start; i < n; i++ {
			sumLog += math.Log(float64(pos[i]) / xminF)
		}
		if sumLog <= 1e-9 {
			continue
		}
		alpha := 1.0 + float64(nt)/sumLog
		if alpha <= 1.05 || alpha > 8.0 {
			continue
		}
		ks := 0.0
		for i := start; i < n; i++ {
			empCDF := float64(i-start+1) / float64(nt)
			modCDF := 1.0 - math.Pow(float64(pos[i])/float64(xm), 1.0-alpha)
			d := math.Abs(empCDF - modCDF)
			if d > ks {
				ks = d
			}
		}
		if ks < bestKS {
			bestKS = ks
			bestAlpha = alpha
			bestXMin = xm
			bestTailStart = start
		}
	}
	if bestKS == math.MaxFloat64 {
		bestXMin = pos[0]
		bestTailStart = 0
		sumLog := 0.0
		for _, v := range pos {
			sumLog += math.Log(float64(v) / math.Max(0.5, float64(bestXMin)-0.5))
		}
		if sumLog > 0 {
			bestAlpha = 1.0 + float64(n)/sumLog
		}
		bestKS = 0.1
	}
	nt := n - bestTailStart
	sigma := (bestAlpha - 1.0) / math.Sqrt(float64(obsMaxInt(1, nt)))

	// Sample 18 log-spaced points along the tail CCDF for smooth log-log plotting
	pts := make([]PowerLawPoint, 0, 18)
	step := obsMaxInt(1, nt/18)
	for i := bestTailStart; i < n; i += step {
		x := float64(pos[i])
		empCCDF := float64(n-i) / float64(nt)
		fitCCDF := math.Pow(x/float64(bestXMin), 1.0-bestAlpha)
		if empCCDF > 0 && fitCCDF > 0 {
			pts = append(pts, PowerLawPoint{
				LogX:    round3(math.Log10(x)),
				LogCCDF: round3(math.Log10(empCCDF)),
				FitCCDF: round3(math.Log10(fitCCDF)),
			})
		}
	}
	regAR, regEN := "توزيع ثقيل الذيل (Scale-Free)", "Scale-Free Heavy Tail"
	if bestAlpha < 2.0 {
		regAR, regEN = "تطرّف نجمي فائق (تباين لا نهائي)", "Extreme Winner-Take-All (α < 2)"
	} else if bestAlpha > 3.0 {
		regAR, regEN = "ذيل معتدل (تباين محدود)", "Moderate Tail (Finite Variance)"
	}
	return PowerLawFit{
		Alpha:      round3(bestAlpha),
		SigmaAlpha: round3(sigma),
		XMin:       bestXMin,
		NTail:      nt,
		KSStat:     round4(bestKS),
		RegimeAR:   regAR,
		RegimeEN:   regEN,
		Points:     pts,
	}
}

// computeBenfordTest checks Newcomb-Benford first-digit conformity on stars >= 10.
func computeBenfordTest(starsList []int) BenfordTest {
	counts := [10]int{}
	n := 0
	for _, s := range starsList {
		if s < 10 {
			continue
		}
		x := s
		for x >= 10 {
			x /= 10
		}
		if x >= 1 && x <= 9 {
			counts[x]++
			n++
		}
	}
	if n == 0 {
		return BenfordTest{}
	}
	digits := make([]BenfordDigit, 0, 9)
	chi2 := 0.0
	madSum := 0.0
	for d := 1; d <= 9; d++ {
		expProb := math.Log10(1.0 + 1.0/float64(d))
		obsProb := float64(counts[d]) / float64(n)
		expCnt := expProb * float64(n)
		if expCnt > 0 {
			diff := float64(counts[d]) - expCnt
			chi2 += (diff * diff) / expCnt
		}
		madSum += math.Abs(obsProb - expProb)
		digits = append(digits, BenfordDigit{
			Digit:       d,
			ObservedPct: round2(obsProb * 100.0),
			ExpectedPct: round2(expProb * 100.0),
			Count:       counts[d],
		})
	}
	mad := madSum / 9.0
	vAR, vEN := "توافق طبيعي ممتاز مع قانون بنفورد", "Close Conformity (Organic Growth)"
	if mad > 0.015 {
		vAR, vEN = "انحراف ملحوظ عن قانون بنفورد (تأثير عتبات الاختيار)", "Non-Conformity (Selection Threshold Effect)"
	} else if mad > 0.008 {
		vAR, vEN = "توافق مقبول مع قانون بنفورد", "Acceptable Conformity"
	}
	return BenfordTest{
		SampleSize: n,
		ChiSquare:  round2(chi2),
		MAD:        round4(mad),
		VerdictAR:  vAR,
		VerdictEN:  vEN,
		Digits:     digits,
	}
}

func computeRanks(xs []float64) []float64 {
	n := len(xs)
	idx := make([]int, n)
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(i, j int) bool {
		if xs[idx[i]] != xs[idx[j]] {
			return xs[idx[i]] < xs[idx[j]]
		}
		return idx[i] < idx[j]
	})
	ranks := make([]float64, n)
	for i := 0; i < n; {
		j := i + 1
		for j < n && xs[idx[j]] == xs[idx[i]] {
			j++
		}
		avgRank := float64(i+j+1) / 2.0
		for k := i; k < j; k++ {
			ranks[idx[k]] = avgRank
		}
		i = j
	}
	return ranks
}

func spearmanRhoAndP(xs, ys []float64) (float64, float64, string) {
	n := len(xs)
	if n < 3 || len(ys) != n {
		return 0, 1.0, ""
	}
	rx := computeRanks(xs)
	ry := computeRanks(ys)
	mx, my := 0.0, 0.0
	for i := 0; i < n; i++ {
		mx += rx[i]
		my += ry[i]
	}
	mx /= float64(n)
	my /= float64(n)
	num, dx2, dy2 := 0.0, 0.0, 0.0
	for i := 0; i < n; i++ {
		dx := rx[i] - mx
		dy := ry[i] - my
		num += dx * dy
		dx2 += dx * dx
		dy2 += dy * dy
	}
	den := math.Sqrt(dx2 * dy2)
	if den <= 1e-12 {
		return 0, 1.0, ""
	}
	r := math.Max(-1, math.Min(1, num/den))
	// Normal/Fisher-z two-tailed p-value approximation for Spearman rank correlation
	z := math.Abs(r) * math.Sqrt(float64(n-1))
	p := math.Erfc(z / math.Sqrt2)
	sig := ""
	switch {
	case p < 0.001:
		sig = "***"
	case p < 0.01:
		sig = "**"
	case p < 0.05:
		sig = "*"
	}
	return round3(r), round4(p), sig
}

func computeSpearmanMatrix(items []OutputItem, now time.Time) SpearmanMatrix {
	vars := []string{"Score", "Stars", "APK MB", "MinSDK", "Confidence", "Freshness"}
	varsAR := []string{"التقييم", "النجوم", "حجم APK", "MinSDK", "الثقة", "الحداثة"}
	extract := func(it OutputItem, k int) (float64, bool) {
		switch k {
		case 0:
			return float64(it.RadarScore), true
		case 1:
			return float64(it.Stars), it.Stars > 0
		case 2:
			return it.APKSizeMB, it.APKSizeMB > 0
		case 3:
			return float64(it.MinSDK), it.MinSDK > 0
		case 4:
			return float64(it.DataConfidence), it.DataConfidence > 0
		case 5:
			ref := it.ReleaseDate
			if ref == "" {
				ref = it.PushedAt
			}
			d, st := safeDaysSince(ref, now)
			if st != "ok" {
				return 0, false
			}
			return -float64(d), true
		}
		return 0, false
	}

	cells := make([]CorrelationCell, 0, 36)
	bestAbs := 0.0
	bestI, bestJ := 0, 1
	bestRho := 0.0
	for i := 0; i < 6; i++ {
		for j := 0; j < 6; j++ {
			if i == j {
				cells = append(cells, CorrelationCell{Row: i, Col: j, Rho: 1.0, PValue: 0, Sig: "", Sample: len(items)})
				continue
			}
			xs := make([]float64, 0, len(items))
			ys := make([]float64, 0, len(items))
			for _, it := range items {
				vx, okx := extract(it, i)
				vy, oky := extract(it, j)
				if okx && oky {
					xs = append(xs, vx)
					ys = append(ys, vy)
				}
			}
			r, pv, sig := spearmanRhoAndP(xs, ys)
			cells = append(cells, CorrelationCell{Row: i, Col: j, Rho: r, PValue: pv, Sig: sig, Sample: len(xs)})
			if j > i && math.Abs(r) > bestAbs && len(xs) >= 15 {
				bestAbs = math.Abs(r)
				bestI, bestJ, bestRho = i, j, r
			}
		}
	}
	dirAR, dirEN := "طردي", "positive"
	if bestRho < 0 {
		dirAR, dirEN = "عكسي", "negative"
	}
	return SpearmanMatrix{
		Variables:   vars,
		VariablesAR: varsAR,
		Cells:       cells,
		TopPairAR:   fmt.Sprintf("أقوى ارتباط رتبي: %s × %s (ρ = %+.2f — %s)", varsAR[bestI], varsAR[bestJ], bestRho, dirAR),
		TopPairEN:   fmt.Sprintf("Strongest rank correlation: %s × %s (ρ = %+.2f — %s)", vars[bestI], vars[bestJ], bestRho, dirEN),
	}
}

// computeKaplanMeier computes Kaplan-Meier survival S(t), 95% Greenwood CI, and Nelson-Aalen H(t).
func computeKaplanMeier(items []OutputItem, now time.Time) SurvivalSummary {
	type obs struct {
		ageYr     float64
		abandoned bool
	}
	var cohort []obs
	evTotal, aliveTotal := 0, 0
	for _, it := range items {
		createdD, stC := safeDaysSince(it.CreatedAt, now)
		if stC != "ok" || createdD < 1 {
			continue
		}
		ref := it.ReleaseDate
		if ref == "" {
			ref = it.PushedAt
		}
		inactD, stI := safeDaysSince(ref, now)
		abandoned := it.MaintenanceStatus == "archived" || (stI == "ok" && inactD > 365)
		ageD := createdD
		if abandoned && stI == "ok" && createdD > inactD {
			ageD = createdD - inactD
			if ageD < 30 {
				ageD = 30
			}
		}
		cohort = append(cohort, obs{ageYr: float64(ageD) / 365.25, abandoned: abandoned})
		if abandoned {
			evTotal++
		} else {
			aliveTotal++
		}
	}
	if len(cohort) == 0 {
		return SurvivalSummary{}
	}
	sort.Slice(cohort, func(i, j int) bool { return cohort[i].ageYr < cohort[j].ageYr })

	milestones := []struct {
		yr    float64
		label string
	}{
		{0.5, "6m"}, {1, "1y"}, {2, "2y"}, {3, "3y"},
		{4, "4y"}, {5, "5y"}, {7, "7y"}, {10, "10y"},
	}

	s, greenwood, cumHaz := 1.0, 0.0, 0.0
	nAtRisk := len(cohort)
	idx := 0
	medianYr := 0.0
	pts := make([]SurvivalPoint, 0, len(milestones))

	for _, m := range milestones {
		bucketEvents := 0
		atRiskStart := nAtRisk
		for idx < len(cohort) && cohort[idx].ageYr <= m.yr {
			tVal := cohort[idx].ageYr
			d, c := 0, 0
			for idx < len(cohort) && math.Abs(cohort[idx].ageYr-tVal) < 0.02 {
				if cohort[idx].abandoned {
					d++
				} else {
					c++
				}
				idx++
			}
			if d > 0 && nAtRisk > 0 {
				s *= 1.0 - float64(d)/float64(nAtRisk)
				cumHaz += float64(d) / float64(nAtRisk)
				if nAtRisk > d {
					greenwood += float64(d) / (float64(nAtRisk) * float64(nAtRisk-d))
				}
				bucketEvents += d
				if medianYr == 0 && s <= 0.5 {
					medianYr = round2(tVal)
				}
			}
			nAtRisk -= d + c
		}
		se := s * math.Sqrt(greenwood)
		pts = append(pts, SurvivalPoint{
			Years:     m.yr,
			Label:     m.label,
			AtRisk:    atRiskStart,
			Events:    bucketEvents,
			Survival:  round1(s * 100),
			CI95Low:   round1(math.Max(0, s-1.96*se) * 100),
			CI95High:  round1(math.Min(1, s+1.96*se) * 100),
			CumHazard: round3(cumHaz),
		})
	}
	return SurvivalSummary{
		SampleSize:       len(cohort),
		AbandonedEvents:  evTotal,
		CensoredAlive:    aliveTotal,
		MedianLifespanYr: medianYr,
		Points:           pts,
	}
}

func computeDiversityMetric(axis, axisAR string, counts map[string]int) DiversityMetric {
	total, distinct := 0, 0
	for _, c := range counts {
		if c > 0 {
			total += c
			distinct++
		}
	}
	if total == 0 || distinct == 0 {
		return DiversityMetric{Axis: axis, AxisAR: axisAR}
	}
	h, hhi := 0.0, 0.0
	for _, c := range counts {
		if c <= 0 {
			continue
		}
		p := float64(c) / float64(total)
		h -= p * math.Log2(p)
		hhi += p * p
	}
	even := 1.0
	if distinct > 1 {
		even = h / math.Log2(float64(distinct))
	}
	regAR, regEN := "متنوّع ومتوازن", "Diverse & Balanced"
	if hhi >= 0.45 {
		regAR, regEN = "تركّز عالٍ جدًا", "High Concentration"
	} else if hhi >= 0.25 {
		regAR, regEN = "تركّز متوسط", "Moderate Concentration"
	}
	return DiversityMetric{
		Axis:       axis,
		AxisAR:     axisAR,
		Distinct:   distinct,
		EntropyBit: round2(h),
		EffSpecies: round2(math.Pow(2.0, h)),
		Evenness:   round3(even),
		HHI:        round3(hhi),
		RegimeAR:   regAR,
		RegimeEN:   regEN,
	}
}

// jacobiEigenSym5 computes all exact eigenvalues & orthonormal eigenvectors of a 5x5 symmetric matrix.
func jacobiEigenSym5(a [5][5]float64) ([5]float64, [5][5]float64) {
	var v [5][5]float64
	for i := 0; i < 5; i++ {
		v[i][i] = 1.0
	}
	for iter := 0; iter < 100; iter++ {
		p, q := 0, 1
		maxOff := 0.0
		for i := 0; i < 5; i++ {
			for j := i + 1; j < 5; j++ {
				if math.Abs(a[i][j]) > maxOff {
					maxOff = math.Abs(a[i][j])
					p, q = i, j
				}
			}
		}
		if maxOff < 1e-11 {
			break
		}
		tau := (a[q][q] - a[p][p]) / (2.0 * a[p][q])
		t := 1.0 / (math.Abs(tau) + math.Sqrt(1.0+tau*tau))
		if tau < 0 {
			t = -t
		}
		c := 1.0 / math.Sqrt(1.0+t*t)
		s := t * c
		app, aqq, apq := a[p][p], a[q][q], a[p][q]
		a[p][p] = c*c*app - 2*s*c*apq + s*s*aqq
		a[q][q] = s*s*app + 2*s*c*apq + c*c*aqq
		a[p][q], a[q][p] = 0, 0
		for r := 0; r < 5; r++ {
			if r != p && r != q {
				arp, arq := a[r][p], a[r][q]
				a[r][p] = c*arp - s*arq
				a[p][r] = a[r][p]
				a[r][q] = s*arp + c*arq
				a[q][r] = a[r][q]
			}
			vrp, vrq := v[r][p], v[r][q]
			v[r][p] = c*vrp - s*vrq
			v[r][q] = s*vrp + c*vrq
		}
	}
	var vals [5]float64
	for i := 0; i < 5; i++ {
		vals[i] = math.Max(0, a[i][i])
	}
	return vals, v
}

func computePCAForCategories(cats []ObsCategoryMetric) PCASummary {
	feats := []string{"MedianScore", "Active%", "Offline%", "OSI%", "LogScale"}
	n := len(cats)
	if n < 2 {
		return PCASummary{Method: "Jacobi-5x5", Features: feats}
	}
	X := make([][5]float64, n)
	var means, stds [5]float64
	for i, c := range cats {
		X[i] = [5]float64{c.MedianScore, c.ActivePct, c.OfflinePct, c.OSIPct, math.Log10(float64(c.Total + 1))}
		for d := 0; d < 5; d++ {
			means[d] += X[i][d]
		}
	}
	for d := 0; d < 5; d++ {
		means[d] /= float64(n)
	}
	for i := 0; i < n; i++ {
		for d := 0; d < 5; d++ {
			diff := X[i][d] - means[d]
			stds[d] += diff * diff
		}
	}
	for d := 0; d < 5; d++ {
		stds[d] = math.Sqrt(stds[d] / float64(n))
		if stds[d] < 1e-9 {
			stds[d] = 1
		}
	}
	Z := make([][5]float64, n)
	for i := 0; i < n; i++ {
		for d := 0; d < 5; d++ {
			Z[i][d] = (X[i][d] - means[d]) / stds[d]
		}
	}
	var cov [5][5]float64
	for a := 0; a < 5; a++ {
		for b := 0; b < 5; b++ {
			s := 0.0
			for i := 0; i < n; i++ {
				s += Z[i][a] * Z[i][b]
			}
			cov[a][b] = s / float64(n)
		}
	}
	eigVals, eigVecs := jacobiEigenSym5(cov)
	order := []int{0, 1, 2, 3, 4}
	sort.Slice(order, func(i, j int) bool { return eigVals[order[i]] > eigVals[order[j]] })
	trace := 0.0
	sortedEig := make([]float64, 5)
	for i, idx := range order {
		sortedEig[i] = round3(eigVals[idx])
		trace += eigVals[idx]
	}
	if trace <= 1e-9 {
		trace = 1
	}
	i1, i2 := order[0], order[1]
	load1, load2 := make([]float64, 5), make([]float64, 5)
	for d := 0; d < 5; d++ {
		load1[d] = round3(eigVecs[d][i1])
		load2[d] = round3(eigVecs[d][i2])
	}
	pts := make([]PCACategoryPoint, n)
	for i, c := range cats {
		p1, p2 := 0.0, 0.0
		for d := 0; d < 5; d++ {
			p1 += Z[i][d] * eigVecs[d][i1]
			p2 += Z[i][d] * eigVecs[d][i2]
		}
		pts[i] = PCACategoryPoint{ID: c.ID, LabelAR: c.LabelAR, LabelEN: c.LabelEN, PC1: round3(p1), PC2: round3(p2), Total: c.Total}
	}
	v1 := round1(eigVals[i1] * 100.0 / trace)
	v2 := round1(eigVals[i2] * 100.0 / trace)
	return PCASummary{
		Method:      "Jacobi-5x5",
		Eigenvalues: sortedEig,
		PC1VarPct:   v1,
		PC2VarPct:   v2,
		TotalVarPct: round1(math.Min(100, v1+v2)),
		Features:    feats,
		PC1Loadings: load1,
		PC2Loadings: load2,
		Points:      pts,
	}
}

// computeKMeansArchetypes runs deterministic K-Means++ (k=5) + exact Silhouette validation.
func computeKMeansArchetypes(items []OutputItem, now time.Time) ([]ClusterArchetype, float64) {
	n := len(items)
	if n == 0 {
		return nil, 0
	}
	k := 5
	if n < k {
		k = n
	}
	raw := make([][5]float64, n)
	var means, stds [5]float64
	for i, it := range items {
		fresh := 0.1
		if it.MaintenanceStatus != "archived" {
			ref := it.ReleaseDate
			if ref == "" {
				ref = it.PushedAt
			}
			if d, st := safeDaysSince(ref, now); st == "ok" {
				fresh = math.Exp(-float64(d) / 180.0)
			}
		}
		off := 0.0
		if it.NoInternetVerified {
			off = 1.0
		}
		raw[i] = [5]float64{float64(it.RadarScore), math.Log10(float64(it.Stars + 1)), math.Log10(it.APKSizeMB + 1.0), fresh, off}
		for d := 0; d < 5; d++ {
			means[d] += raw[i][d]
		}
	}
	for d := 0; d < 5; d++ {
		means[d] /= float64(n)
	}
	for i := 0; i < n; i++ {
		for d := 0; d < 5; d++ {
			diff := raw[i][d] - means[d]
			stds[d] += diff * diff
		}
	}
	for d := 0; d < 5; d++ {
		stds[d] = math.Sqrt(stds[d] / float64(n))
		if stds[d] < 1e-9 {
			stds[d] = 1
		}
	}
	Z := make([][5]float64, n)
	for i := 0; i < n; i++ {
		for d := 0; d < 5; d++ {
			Z[i][d] = (raw[i][d] - means[d]) / stds[d]
		}
	}
	dist := func(a, b [5]float64) float64 {
		s := 0.0
		for d := 0; d < 5; d++ {
			x := a[d] - b[d]
			s += x * x
		}
		return math.Sqrt(s)
	}
	dist2 := func(a, b [5]float64) float64 {
		s := 0.0
		for d := 0; d < 5; d++ {
			x := a[d] - b[d]
			s += x * x
		}
		return s
	}

	centers := make([][5]float64, k)
	firstIdx := 0
	for i := 1; i < n; i++ {
		if items[i].RadarScore > items[firstIdx].RadarScore {
			firstIdx = i
		}
	}
	centers[0] = Z[firstIdx]
	for c := 1; c < k; c++ {
		bestIdx, bestD := 0, -1.0
		for i := 0; i < n; i++ {
			minD := math.MaxFloat64
			for p := 0; p < c; p++ {
				if dd := dist2(Z[i], centers[p]); dd < minD {
					minD = dd
				}
			}
			if minD > bestD {
				bestD = minD
				bestIdx = i
			}
		}
		centers[c] = Z[bestIdx]
	}

	assign := make([]int, n)
	for iter := 0; iter < 25; iter++ {
		changed := false
		for i := 0; i < n; i++ {
			bestC, bestD := 0, math.MaxFloat64
			for c := 0; c < k; c++ {
				if dd := dist2(Z[i], centers[c]); dd < bestD {
					bestD = dd
					bestC = c
				}
			}
			if assign[i] != bestC {
				assign[i] = bestC
				changed = true
			}
		}
		if !changed && iter > 0 {
			break
		}
		sums := make([][5]float64, k)
		cnts := make([]int, k)
		for i := 0; i < n; i++ {
			c := assign[i]
			cnts[c]++
			for d := 0; d < 5; d++ {
				sums[c][d] += Z[i][d]
			}
		}
		for c := 0; c < k; c++ {
			if cnts[c] > 0 {
				for d := 0; d < 5; d++ {
					centers[c][d] = sums[c][d] / float64(cnts[c])
				}
			}
		}
	}

	// Compute simplified Silhouette coefficient s_i = (b_i - a_i) / max(a_i, b_i) using centroids (O(N*K))
	silSum := make([]float64, k)
	silCnt := make([]int, k)
	globalSilSum := 0.0
	for i := 0; i < n; i++ {
		ci := assign[i]
		ai := dist(Z[i], centers[ci])
		bi := math.MaxFloat64
		for c := 0; c < k; c++ {
			if c == ci {
				continue
			}
			if dd := dist(Z[i], centers[c]); dd < bi {
				bi = dd
			}
		}
		si := 0.0
		if bi < math.MaxFloat64 && math.Max(ai, bi) > 1e-9 {
			si = (bi - ai) / math.Max(ai, bi)
		}
		silSum[ci] += si
		silCnt[ci]++
		globalSilSum += si
	}
	globalSil := round3(globalSilSum / float64(n))

	palette := []string{"#34e4a4", "#499bff", "#a78bfa", "#ffbc43", "#ff7b82"}
	clusters := make([]ClusterArchetype, 0, k)
	for c := 0; c < k; c++ {
		var members []OutputItem
		var sc, st, sz []float64
		offC, actC := 0, 0
		for i := 0; i < n; i++ {
			if assign[i] != c {
				continue
			}
			it := items[i]
			members = append(members, it)
			sc = append(sc, float64(it.RadarScore))
			st = append(st, float64(it.Stars))
			if it.APKSizeMB > 0 {
				sz = append(sz, it.APKSizeMB)
			}
			if it.NoInternetVerified {
				offC++
			}
			if it.MaintenanceStatus == "active" {
				actC++
			}
		}
		if len(members) == 0 {
			continue
		}
		avgSc := round1(computeQuantiles(sc).Mean)
		medSt := int(math.Round(computeQuantiles(st).P50))
		medSz := round1(computeQuantiles(sz).P50)
		offPct := pctOf(offC, len(members))
		actPct := pctOf(actC, len(members))

		nameAR, nameEN := "أدوات نشطة متخصصة", "Active Niche Utilities"
		switch {
		case offPct >= 55:
			nameAR, nameEN = "جواهر الأوفلاين النقي", "Pure Offline Gems"
		case medSt >= 800 || (avgSc >= 75 && actPct >= 70):
			nameAR, nameEN = "العمالقة الرائدون", "Flagship Titans"
		case medSz >= 35:
			nameAR, nameEN = "تطبيقات ضخمة / متعددة المنصات", "Heavy Cross-Platform"
		case actPct < 35 || avgSc < 52:
			nameAR, nameEN = "مشاريع هادئة أو إرثية", "Dormant / Legacy Pool"
		}

		sort.Slice(members, func(i, j int) bool {
			if members[i].RadarScore != members[j].RadarScore {
				return members[i].RadarScore > members[j].RadarScore
			}
			return members[i].Stars > members[j].Stars
		})
		exCount := minInt(4, len(members))
		ex := make([]ObsAppRef, 0, exCount)
		for i := 0; i < exCount; i++ {
			ex = append(ex, toObsRef(members[i], fmt.Sprintf("Score %d • ★ %d", members[i].RadarScore, members[i].Stars)))
		}
		cSil := 0.0
		if silCnt[c] > 0 {
			cSil = round3(silSum[c] / float64(silCnt[c]))
		}
		clusters = append(clusters, ClusterArchetype{
			ID:           c,
			NameAR:       nameAR,
			NameEN:       nameEN,
			Color:        palette[c%len(palette)],
			Count:        len(members),
			SharePct:     pctOf(len(members), n),
			AvgScore:     avgSc,
			MedianStars:  medSt,
			MedianSizeMB: medSz,
			OfflinePct:   offPct,
			ActivePct:    actPct,
			Silhouette:   cSil,
			Exemplars:    ex,
		})
	}
	sort.Slice(clusters, func(i, j int) bool {
		if clusters[i].AvgScore != clusters[j].AvgScore {
			return clusters[i].AvgScore > clusters[j].AvgScore
		}
		return clusters[i].Count > clusters[j].Count
	})
	return clusters, globalSil
}

// computeParetoFrontier finds mathematically undominated active APK apps across
// 3 conflicting objectives: maximize RadarScore, minimize APKSizeMB, minimize len(Permissions).
func computeParetoFrontier(items []OutputItem) []ObsAppRef {
	var pool []OutputItem
	for _, it := range items {
		if it.HasAPK && it.APKInspected && it.APKSizeMB > 0 && it.MaintenanceStatus == "active" && it.DataConfidence >= 70 {
			pool = append(pool, it)
		}
	}
	var frontier []OutputItem
	for i, a := range pool {
		dominated := false
		for j, b := range pool {
			if i == j {
				continue
			}
			geScore := b.RadarScore >= a.RadarScore
			leSize := b.APKSizeMB <= a.APKSizeMB
			lePerm := len(b.Permissions) <= len(a.Permissions)
			strict := b.RadarScore > a.RadarScore || b.APKSizeMB < a.APKSizeMB || len(b.Permissions) < len(a.Permissions)
			if geScore && leSize && lePerm && strict {
				dominated = true
				break
			}
		}
		if !dominated {
			frontier = append(frontier, a)
		}
	}
	sort.Slice(frontier, func(i, j int) bool {
		if frontier[i].RadarScore != frontier[j].RadarScore {
			return frontier[i].RadarScore > frontier[j].RadarScore
		}
		return frontier[i].APKSizeMB < frontier[j].APKSizeMB
	})
	return buildObsRefs(frontier, 12, func(it OutputItem) string {
		return fmt.Sprintf("Score %d • %.1f MB • %d perms", it.RadarScore, it.APKSizeMB, len(it.Permissions))
	})
}

// computeJSDAndHellinger calculates exact Jensen-Shannon Divergence (in bits, [0,1]) and Hellinger distance.
func computeJSDAndHellinger(countsA, countsB []int) (float64, float64) {
	sumA, sumB := 0.0, 0.0
	for i := range countsA {
		sumA += float64(countsA[i])
		sumB += float64(countsB[i])
	}
	if sumA <= 0 || sumB <= 0 {
		return 0, 0
	}
	klAM, klBM, hellSum := 0.0, 0.0, 0.0
	for i := range countsA {
		p := float64(countsA[i]) / sumA
		q := float64(countsB[i]) / sumB
		m := 0.5 * (p + q)
		if p > 0 && m > 0 {
			klAM += p * math.Log2(p/m)
		}
		if q > 0 && m > 0 {
			klBM += q * math.Log2(q/m)
		}
		d := math.Sqrt(p) - math.Sqrt(q)
		hellSum += d * d
	}
	jsd := math.Max(0, math.Min(1, 0.5*(klAM+klBM)))
	hell := math.Max(0, math.Min(1, math.Sqrt(hellSum)/math.Sqrt2))
	return round4(jsd), round4(hell)
}

func computeChannelDivergence(fdBins, izzyBins, forgeBins []int) []ChannelDivergence {
	sumOf := func(a []int) int {
		s := 0
		for _, v := range a {
			s += v
		}
		return s
	}
	pairs := []struct {
		a, b   string
		ba, bb []int
	}{
		{"F-Droid", "IzzyOnDroid", fdBins, izzyBins},
		{"F-Droid", "GitHub / Forges", fdBins, forgeBins},
		{"IzzyOnDroid", "GitHub / Forges", izzyBins, forgeBins},
	}
	out := make([]ChannelDivergence, 0, len(pairs))
	for _, pr := range pairs {
		jsd, hell := computeJSDAndHellinger(pr.ba, pr.bb)
		vAR, vEN := "توزيعات متقاربة جدًا", "Highly Similar Distributions"
		if jsd >= 0.25 {
			vAR, vEN = "تباعد بنيوي واضح", "Strong Structural Divergence"
		} else if jsd >= 0.10 {
			vAR, vEN = "تباعد متوسط", "Moderate Divergence"
		}
		out = append(out, ChannelDivergence{
			ChannelA:  pr.a,
			ChannelB:  pr.b,
			JSDBits:   jsd,
			Hellinger: hell,
			CountA:    sumOf(pr.ba),
			CountB:    sumOf(pr.bb),
			VerdictAR: vAR,
			VerdictEN: vEN,
		})
	}
	return out
}

// computeBootstrapCIs runs deterministic Xorshift64* percentile bootstrap (B=500) for uncertainty bands.
func computeBootstrapCIs(scores []float64, offlineFlags []float64) []BootstrapCI {
	const B = 500
	xorshift := func(state *uint64) uint64 {
		x := *state
		x ^= x >> 12
		x ^= x << 25
		x ^= x >> 27
		*state = x
		return x * 2685821657736338717
	}
	runBoot := func(vals []float64, seed uint64, statFn func([]float64) float64) (float64, float64, float64) {
		n := len(vals)
		if n == 0 {
			return 0, 0, 0
		}
		est := statFn(vals)
		if n < 3 {
			return round2(est), round2(est), round2(est)
		}
		state := seed
		buf := make([]float64, n)
		reps := make([]float64, B)
		for b := 0; b < B; b++ {
			for i := 0; i < n; i++ {
				idx := int(xorshift(&state) % uint64(n))
				buf[i] = vals[idx]
			}
			reps[b] = statFn(buf)
		}
		sort.Float64s(reps)
		return round2(est), round2(linearQuantile(reps, 0.025)), round2(linearQuantile(reps, 0.975))
	}
	meanFn := func(v []float64) float64 {
		s := 0.0
		for _, x := range v {
			s += x
		}
		return s / float64(len(v))
	}
	medFn := func(v []float64) float64 {
		cp := append([]float64(nil), v...)
		sort.Float64s(cp)
		return linearQuantile(cp, 0.50)
	}
	pctFn := func(v []float64) float64 {
		return meanFn(v) * 100.0
	}

	var out []BootstrapCI
	if len(scores) > 0 {
		est, lo, hi := runBoot(scores, 0x9E3779B97F4A7C15, medFn)
		out = append(out, BootstrapCI{Metric: "Median Score", MetricAR: "وسيط التقييم", Estimate: est, CI95Low: lo, CI95High: hi, Samples: B})
		estM, loM, hiM := runBoot(scores, 0xBF58476D1CE4E5B9, meanFn)
		out = append(out, BootstrapCI{Metric: "Mean Score", MetricAR: "متوسط التقييم", Estimate: estM, CI95Low: loM, CI95High: hiM, Samples: B})
	}
	if len(offlineFlags) > 0 {
		estO, loO, hiO := runBoot(offlineFlags, 0x94D049BB133111EB, pctFn)
		out = append(out, BootstrapCI{Metric: "Offline Verified %", MetricAR: "نسبة الأوفلاين النقي", Estimate: estO, CI95Low: loO, CI95High: hiO, Samples: B, Unit: "%"})
	}
	return out
}

// enrichPermGraphMetrics computes PageRank, Graph Density, and Average Clustering Coefficient.
func enrichPermGraphMetrics(nodes []PermGraphNode, edges []PermGraphEdge) PermGraph {
	n := len(nodes)
	if n == 0 {
		return PermGraph{}
	}
	idxOf := make(map[string]int, n)
	for i, nd := range nodes {
		idxOf[nd.ID] = i
	}
	adj := make([][]int, n)
	adjSet := make([]map[int]bool, n)
	for i := range adjSet {
		adjSet[i] = map[int]bool{}
	}
	for _, e := range edges {
		u, oku := idxOf[e.Source]
		v, okv := idxOf[e.Target]
		if oku && okv && u != v && !adjSet[u][v] {
			adj[u] = append(adj[u], v)
			adj[v] = append(adj[v], u)
			adjSet[u][v] = true
			adjSet[v][u] = true
		}
	}
	// Power-iteration PageRank (damping = 0.85, 35 iterations)
	pr := make([]float64, n)
	for i := range pr {
		pr[i] = 1.0 / float64(n)
	}
	const damp = 0.85
	for iter := 0; iter < 35; iter++ {
		next := make([]float64, n)
		dangling := 0.0
		for i := 0; i < n; i++ {
			if len(adj[i]) == 0 {
				dangling += pr[i]
			} else {
				share := damp * pr[i] / float64(len(adj[i]))
				for _, nb := range adj[i] {
					next[nb] += share
				}
			}
		}
		base := (1.0-damp+damp*dangling) / float64(n)
		for i := 0; i < n; i++ {
			pr[i] = next[i] + base
		}
	}
	// Average local clustering coefficient C_i = 2*triangles / (deg*(deg-1))
	clustSum := 0.0
	for i := 0; i < n; i++ {
		nodes[i].Degree = len(adj[i])
		nodes[i].PageRank = round4(pr[i])
		deg := len(adj[i])
		if deg < 2 {
			continue
		}
		tri := 0
		for a := 0; a < deg; a++ {
			for b := a + 1; b < deg; b++ {
				if adjSet[adj[i][a]][adj[i][b]] {
					tri++
				}
			}
		}
		clustSum += float64(2*tri) / float64(deg*(deg-1))
	}
	// Deterministic Weighted Label Propagation for community detection
	wMat := make([][]float64, n)
	for i := range wMat {
		wMat[i] = make([]float64, n)
	}
	degW := make([]float64, n)
	totalW := 0.0
	for _, e := range edges {
		u, oku := idxOf[e.Source]
		v, okv := idxOf[e.Target]
		if oku && okv && u != v {
			w := math.Max(0.1, e.Jaccard+0.05)
			wMat[u][v] = w
			wMat[v][u] = w
			degW[u] += w
			degW[v] += w
			totalW += w
		}
	}
	comm := make([]int, n)
	for i := range comm {
		comm[i] = i
	}
	for iter := 0; iter < 15; iter++ {
		changed := false
		for i := 0; i < n; i++ {
			if len(adj[i]) == 0 {
				continue
			}
			wByC := map[int]float64{}
			for _, nb := range adj[i] {
				wByC[comm[nb]] += wMat[i][nb]
			}
			bestC := comm[i]
			bestW := -1.0
			for cid, cw := range wByC {
				if cw > bestW+1e-9 || (math.Abs(cw-bestW) <= 1e-9 && cid < bestC) {
					bestW = cw
					bestC = cid
				}
			}
			if bestC != comm[i] {
				comm[i] = bestC
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	// Compact community IDs 0..k-1 and compute Newman-Girvan Modularity Q
	cRemap := map[int]int{}
	nextCID := 0
	for i := 0; i < n; i++ {
		if _, ok := cRemap[comm[i]]; !ok {
			cRemap[comm[i]] = nextCID
			nextCID++
		}
		nodes[i].Community = cRemap[comm[i]]
	}
	modQ := 0.0
	if totalW > 0 {
		twoM := 2.0 * totalW
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if nodes[i].Community == nodes[j].Community {
					modQ += wMat[i][j] - (degW[i]*degW[j])/twoM
				}
			}
		}
		modQ /= twoM
	}
	density := 0.0
	if n > 1 {
		density = float64(2*len(edges)) / float64(n*(n-1))
	}
	return PermGraph{
		Density:       round3(density),
		AvgClustering: round3(clustSum / float64(n)),
		ModularityQ:   round3(modQ),
		Communities:   nextCID,
		Nodes:         nodes,
		Edges:         edges,
	}
}

func computeMADSizeOutliers(items []OutputItem) []ObsAppRef {
	byFW := map[string][]OutputItem{}
	for _, it := range items {
		if it.HasAPK && it.APKSizeMB > 0 {
			byFW[classifyPrimaryRuntime(it)] = append(byFW[classifyPrimaryRuntime(it)], it)
		}
	}
	type scoredOut struct {
		it     OutputItem
		modZ   float64
		fw     string
		median float64
	}
	var found []scoredOut
	for fw, list := range byFW {
		if len(list) < 5 {
			continue
		}
		vals := make([]float64, len(list))
		for i, it := range list {
			vals[i] = it.APKSizeMB
		}
		med := computeQuantiles(vals).P50
		devs := make([]float64, len(list))
		for i, v := range vals {
			devs[i] = math.Abs(v - med)
		}
		mad := computeQuantiles(devs).P50
		if mad < 0.5 {
			mad = 0.5
		}
		for _, it := range list {
			mz := 0.6745 * (it.APKSizeMB - med) / mad
			if mz >= 4.5 && it.APKSizeMB >= 30 {
				found = append(found, scoredOut{it: it, modZ: mz, fw: fw, median: med})
			}
		}
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].modZ != found[j].modZ {
			return found[i].modZ > found[j].modZ
		}
		return found[i].it.APKSizeMB > found[j].it.APKSizeMB
	})
	limit := minInt(12, len(found))
	out := make([]ObsAppRef, 0, limit)
	for i := 0; i < limit; i++ {
		f := found[i]
		out = append(out, toObsRef(f.it, fmt.Sprintf("%.1f MB vs %s med %.1f MB (Z=%.1f)", f.it.APKSizeMB, f.fw, f.median, f.modZ)))
	}
	return out
}

func computeStarInequality(starsList []int) StarInequality {
	n := len(starsList)
	if n == 0 {
		return StarInequality{Lorenz: []LorenzPoint{{0, 0}, {100, 100}}}
	}
	sorted := append([]int(nil), starsList...)
	sort.Ints(sorted)
	total, zeros := 0, 0
	for _, s := range sorted {
		if s < 0 {
			s = 0
		}
		total += s
		if s == 0 {
			zeros++
		}
	}
	if total == 0 {
		pts := make([]LorenzPoint, 21)
		for i := 0; i <= 20; i++ {
			p := float64(i * 5)
			pts[i] = LorenzPoint{PctProjects: p, PctStars: p}
		}
		return StarInequality{ZeroStars: zeros, Lorenz: pts}
	}
	weightedSum := 0.0
	for i, s := range sorted {
		if s < 0 {
			s = 0
		}
		weightedSum += float64(i+1) * float64(s)
	}
	gini := math.Max(0, math.Min(1, (2.0*weightedSum)/(float64(n)*float64(total))-float64(n+1)/float64(n)))
	prefix := make([]int, n+1)
	for i := 0; i < n; i++ {
		s := sorted[i]
		if s < 0 {
			s = 0
		}
		prefix[i+1] = prefix[i] + s
	}
	lorenz := make([]LorenzPoint, 21)
	for i := 0; i <= 20; i++ {
		p := float64(i * 5)
		idx := minInt(n, int(math.Round(float64(n)*p/100.0)))
		lorenz[i] = LorenzPoint{PctProjects: p, PctStars: round2(float64(prefix[idx]) * 100.0 / float64(total))}
	}
	topShare := func(frac float64) float64 {
		k := minInt(n, obsMaxInt(1, int(math.Ceil(float64(n)*frac))))
		return round1(float64(total-prefix[n-k]) * 100.0 / float64(total))
	}
	return StarInequality{
		TotalStars: total,
		Gini:       round3(gini),
		Top1Pct:    topShare(0.01),
		Top10Pct:   topShare(0.10),
		Top20Pct:   topShare(0.20),
		ZeroStars:  zeros,
		Lorenz:     lorenz,
	}
}

func gradeFromScore(v int) string {
	switch {
	case v >= 85:
		return "A+"
	case v >= 75:
		return "A"
	case v >= 65:
		return "B"
	case v >= 50:
		return "C"
	default:
		return "D"
	}
}

func classifyPrimaryRuntime(it OutputItem) string {
	badges := make(map[string]bool)
	for _, b := range it.RuntimeBadges {
		badges[strings.ToLower(strings.TrimSpace(b))] = true
	}
	ts := strings.ToLower(it.TechStack)
	if badges["flutter"] || strings.Contains(ts, "flutter") {
		return "Flutter"
	}
	if badges["react native"] || badges["react-native"] || strings.Contains(ts, "react native") {
		return "React Native"
	}
	if badges["godot"] || strings.Contains(ts, "godot") {
		return "Godot"
	}
	if badges["unity"] || strings.Contains(ts, "unity") {
		return "Unity"
	}
	if badges[".net"] || badges["maui"] || strings.Contains(ts, ".net") || strings.Contains(ts, "xamarin") {
		return ".NET / MAUI"
	}
	if badges["rust"] || strings.Contains(ts, "rust") {
		return "Rust / NDK"
	}
	if badges["compose"] || badges["jetpack compose"] || strings.Contains(ts, "compose") {
		return "Jetpack Compose"
	}
	if it.APKInspected || strings.Contains(ts, "native") || strings.Contains(ts, "kotlin") || strings.Contains(ts, "java") {
		return "Native Kotlin/Java"
	}
	return "Uninspected"
}

func classifySigBucket(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" || s == "unknown" {
		return "unknown"
	}
	if strings.Contains(s, "v4") {
		return "v4 (.idsig)"
	}
	hasV1 := strings.Contains(s, "v1")
	hasV2 := strings.Contains(s, "v2")
	hasV3 := strings.Contains(s, "v3")
	switch {
	case hasV1 && hasV2 && hasV3:
		return "v1+v2+v3"
	case hasV2 && hasV3:
		return "v2+v3"
	case hasV1 && hasV2:
		return "v1+v2"
	case hasV3:
		return "v3"
	case hasV2:
		return "v2"
	case hasV1:
		return "v1 only"
	default:
		return s
	}
}

var obsPermAR = map[string]string{
	"INTERNET":                             "الاتصال بالإنترنت",
	"ACCESS_NETWORK_STATE":                 "معرفة حالة الشبكة",
	"ACCESS_WIFI_STATE":                    "معرفة حالة الواي فاي",
	"WAKE_LOCK":                            "منع الجهاز من النوم",
	"POST_NOTIFICATIONS":                   "إرسال الإشعارات",
	"FOREGROUND_SERVICE":                   "تشغيل خدمة بالخلفية",
	"RECEIVE_BOOT_COMPLETED":               "التشغيل عند إقلاع الجهاز",
	"VIBRATE":                              "الاهتزاز",
	"CAMERA":                               "الكاميرا",
	"RECORD_AUDIO":                         "تسجيل الصوت",
	"ACCESS_FINE_LOCATION":                 "الموقع الجغرافي الدقيق",
	"ACCESS_COARSE_LOCATION":               "الموقع الجغرافي التقريبي",
	"ACCESS_BACKGROUND_LOCATION":           "الموقع في الخلفية",
	"READ_EXTERNAL_STORAGE":                "قراءة التخزين",
	"WRITE_EXTERNAL_STORAGE":               "الكتابة على التخزين",
	"MANAGE_EXTERNAL_STORAGE":              "إدارة كل ملفات الجهاز",
	"READ_MEDIA_IMAGES":                    "قراءة الصور",
	"READ_MEDIA_VIDEO":                     "قراءة الفيديو",
	"READ_MEDIA_AUDIO":                     "قراءة الصوتيات",
	"REQUEST_INSTALL_PACKAGES":             "طلب تثبيت تطبيقات",
	"REQUEST_DELETE_PACKAGES":              "طلب إزالة تطبيقات",
	"QUERY_ALL_PACKAGES":                   "رؤية كل التطبيقات المثبّتة",
	"READ_CONTACTS":                        "قراءة جهات الاتصال",
	"WRITE_CONTACTS":                       "تعديل جهات الاتصال",
	"READ_PHONE_STATE":                     "قراءة حالة الهاتف",
	"USE_BIOMETRIC":                        "المصادقة الحيوية",
	"USE_FINGERPRINT":                      "مستشعر البصمة",
	"BLUETOOTH":                            "البلوتوث",
	"BLUETOOTH_CONNECT":                    "الاتصال بالبلوتوث",
	"NEARBY_WIFI_DEVICES":                  "أجهزة Wi-Fi القريبة",
	"MODIFY_AUDIO_SETTINGS":                "تعديل إعدادات الصوت",
	"SYSTEM_ALERT_WINDOW":                  "الظهور فوق التطبيقات",
	"REQUEST_IGNORE_BATTERY_OPTIMIZATIONS": "تجاوز تحسين البطارية",
	"SCHEDULE_EXACT_ALARM":                 "جدولة منبّهات دقيقة",
	"FOREGROUND_SERVICE_MEDIA_PLAYBACK":    "تشغيل وسائط بالخلفية",
	"FOREGROUND_SERVICE_DATA_SYNC":         "مزامنة بيانات بالخلفية",
}

func shortPermName(raw string) string {
	return strings.TrimPrefix(strings.TrimSpace(raw), "android.permission.")
}

func isCopyleftSPDX(spdx string) bool {
	return strings.HasPrefix(spdx, "GPL-") || strings.HasPrefix(spdx, "AGPL-") || strings.HasPrefix(spdx, "LGPL-") || spdx == "MPL-2.0" || spdx == "EUPL-1.2" || spdx == "EPL-2.0"
}

func isPermissiveSPDX(spdx string) bool {
	switch spdx {
	case "MIT", "Apache-2.0", "BSD-2-Clause", "BSD-3-Clause", "ISC", "Unlicense", "Zlib", "CC0-1.0", "BSL-1.0":
		return true
	}
	return false
}

func apiToAndroidVer(api int) string {
	switch api {
	case 21:
		return "5.0"
	case 22:
		return "5.1"
	case 23:
		return "6.0"
	case 24:
		return "7.0"
	case 25:
		return "7.1"
	case 26:
		return "8.0"
	case 27:
		return "8.1"
	case 28:
		return "9"
	case 29:
		return "10"
	case 30:
		return "11"
	case 31:
		return "12"
	case 32:
		return "12L"
	case 33:
		return "13"
	case 34:
		return "14"
	case 35:
		return "15"
	case 36:
		return "16"
	default:
		return fmt.Sprintf("API %d", api)
	}
}

func minSDKToBucket(sdk int) int {
	switch {
	case sdk <= 0:
		return 0
	case sdk <= 21:
		return 1
	case sdk <= 23:
		return 2
	case sdk <= 25:
		return 3
	case sdk <= 27:
		return 4
	case sdk == 28:
		return 5
	case sdk == 29:
		return 6
	case sdk == 30:
		return 7
	case sdk <= 32:
		return 8
	case sdk == 33:
		return 9
	case sdk == 34:
		return 10
	default:
		return 11
	}
}

func sizeToBucket(mb float64) int {
	switch {
	case mb <= 0:
		return 0
	case mb <= 5:
		return 1
	case mb <= 15:
		return 2
	case mb <= 30:
		return 3
	case mb <= 60:
		return 4
	case mb <= 120:
		return 5
	case mb <= 250:
		return 6
	default:
		return 7
	}
}

func abiListToMask(abis []string) int {
	mask := 0
	for _, a := range abis {
		switch strings.ToLower(strings.TrimSpace(a)) {
		case "arm64-v8a":
			mask |= 1
		case "armeabi-v7a":
			mask |= 2
		case "x86_64":
			mask |= 4
		case "x86":
			mask |= 8
		case "universal":
			mask |= 16
		}
	}
	return mask
}

func obsAppName(it OutputItem) string {
	if dn := strings.TrimSpace(obsGetStr(it, "DisplayName")); dn != "" {
		return dn
	}
	return it.Name
}

func toObsRef(it OutputItem, reason string) ObsAppRef {
	cat := it.PrimaryCategory
	if cat == "" && len(it.Categories) > 0 {
		cat = it.Categories[0]
	}
	return ObsAppRef{
		ID:         it.ID,
		Slug:       it.Slug,
		Name:       obsAppName(it),
		FullName:   it.FullName,
		Score:      it.RadarScore,
		Confidence: it.DataConfidence,
		Stars:      it.Stars,
		SizeMB:     round1(it.APKSizeMB),
		Tag:        it.Tag,
		Reason:     reason,
		StaticURL:  it.StaticURL,
		HTMLURL:    it.HTMLURL,
		PrimaryCat: cat,
	}
}

func loadObservatoryHistory() ObservatoryHistory {
	var h ObservatoryHistory
	b, err := os.ReadFile(observatoryHistoryFile)
	if err != nil {
		return h
	}
	_ = json.Unmarshal(b, &h)
	return h
}

func computeObservatory(items []OutputItem, cats []OutputCategory, stats OutputStats, prevHist ObservatoryHistory, now time.Time) ObservatoryData {
	nowISO := now.UTC().Format(time.RFC3339)
	total := len(items)
	exodusActive := obsGetInt(stats, "ExodusCheckedCount") > 0

	scores := make([]float64, 0, total)
	confs := make([]float64, 0, total)
	sizes := make([]float64, 0, total)
	logSizes := make([]float64, 0, total)
	stars := make([]int, 0, total)
	starsFloat := make([]float64, 0, total)

	scoreBins := make([]int, 10)
	fdScoreBins := make([]int, 10)
	izzyScoreBins := make([]int, 10)
	forgeScoreBins := make([]int, 10)
	offlineFlags := make([]float64, 0, total)
	sizeBins := make([]int, 8)
	freshLabels := []struct{ en, ar string }{
		{"<=24h", "آخر 24 ساعة"},
		{"2-7d", "2–7 أيام"},
		{"8-30d", "8–30 يومًا"},
		{"31-90d", "1–3 أشهر"},
		{"91-180d", "3–6 أشهر"},
		{"181-365d", "6–12 شهرًا"},
		{"1-2y", "1–2 سنة"},
		{">2y", "أكثر من سنتين"},
		{"archived", "مؤرشف"},
		{"unknown", "غير معروف"},
	}
	freshCounts := make([]int, len(freshLabels))

	scoreBandLabels := []string{"0-39", "40-59", "60-69", "70-79", "80-100"}
	confBandLabels := []string{"0-39", "40-59", "60-74", "75-89", "90-100"}
	matrix := [5][5]int{}

	appsCount, enginesCount, apkCount, inspectedCount, offlineCount := 0, 0, 0, 0, 0
	activeCount, fresh90Count, multiContribCount, cleanAntiCount := 0, 0, 0, 0
	arm64OrUnivCount, v2PlusCount, v3PlusCount, target34Count, exodusCleanCount := 0, 0, 0, 0, 0

	type fwAccum struct {
		count, inspected, offline, active, v3plus, cleanAnti int
		sizes, scores, minSDKs, targetSDKs                   []float64
	}
	fwMap := map[string]*fwAccum{}

	type langAccum struct {
		count  int
		scores []float64
		stars  []int
	}
	langMap := map[string]*langAccum{}

	type orgAccum struct {
		count, stars, scoreSum int
	}
	orgMap := map[string]*orgAccum{}

	minSDKExact := map[int]int{}
	targetBuckets := []string{"<28", "28-30", "31-32", "33", "34", "35", "36+", "unknown"}
	targetCounts := map[string]int{}
	abiCounts := map[string]int{}
	sigCounts := map[string]int{}
	integCounts := map[string]int{}
	licCounts := map[string]int{}
	catDivCounts := map[string]int{}
	langDivCounts := map[string]int{}
	osiCount, copyleftCount, permissiveCount, otherLicCount, unknownLicCount := 0, 0, 0, 0, 0
	antiCounts := map[string]int{}
	permCounts := map[string]int{}
	permSens := map[string]bool{}
	pairCounts := map[string]int{}

	var ov SourceOverlap
	flowS1 := map[string]int{}
	flowS2 := map[string]int{}
	cubeMap := map[[4]int]int{}

	var offlinePool, slimPool, gemPool, anomalyPool []OutputItem

	for _, it := range items {
		scores = append(scores, float64(it.RadarScore))
		confs = append(confs, float64(it.DataConfidence))
		stars = append(stars, it.Stars)
		starsFloat = append(starsFloat, float64(it.Stars))

		if it.Type == "app" {
			appsCount++
		} else {
			enginesCount++
		}
		if it.HasAPK {
			apkCount++
		}
		if it.APKInspected {
			inspectedCount++
			if it.NoInternetVerified {
				offlineFlags = append(offlineFlags, 1.0)
			} else {
				offlineFlags = append(offlineFlags, 0.0)
			}
		}
		if it.NoInternetVerified {
			offlineCount++
			offlinePool = append(offlinePool, it)
		}
		if it.MaintenanceStatus == "active" {
			activeCount++
		}
		if obsGetInt(it, "ContributorsCount") >= 3 {
			multiContribCount++
		}
		if len(obsGetStrSlice(it, "AntiFeatures")) == 0 {
			cleanAntiCount++
		}
		if exodusActive && obsGetStr(it, "ExodusStatus") == "checked_clean" {
			exodusCleanCount++
		}
		if it.APKSizeMB > 0 {
			sizes = append(sizes, it.APKSizeMB)
			logSizes = append(logSizes, math.Log10(it.APKSizeMB))
			sb := sizeToBucket(it.APKSizeMB)
			if sb >= 1 {
				sizeBins[sb-1]++
			}
			if it.HasAPK && it.MaintenanceStatus == "active" {
				slimPool = append(slimPool, it)
			}
		}

		if ow := strings.TrimSpace(obsGetStr(it, "Owner")); ow != "" {
			oa := orgMap[ow]
			if oa == nil {
				oa = &orgAccum{}
				orgMap[ow] = oa
			}
			oa.count++
			oa.stars += it.Stars
			oa.scoreSum += it.RadarScore
		}
		if pc := it.PrimaryCategory; pc != "" {
			catDivCounts[pc]++
		} else if len(it.Categories) > 0 {
			catDivCounts[it.Categories[0]]++
		}

		si := minInt(9, obsMaxInt(0, it.RadarScore/10))
		scoreBins[si]++

		row := 0
		switch {
		case it.RadarScore >= 80:
			row = 4
		case it.RadarScore >= 70:
			row = 3
		case it.RadarScore >= 60:
			row = 2
		case it.RadarScore >= 40:
			row = 1
		}
		col := 0
		switch {
		case it.DataConfidence >= 90:
			col = 4
		case it.DataConfidence >= 75:
			col = 3
		case it.DataConfidence >= 60:
			col = 2
		case it.DataConfidence >= 40:
			col = 1
		}
		matrix[row][col]++

		if it.MaintenanceStatus == "archived" {
			freshCounts[8]++
		} else {
			refDate := it.ReleaseDate
			if refDate == "" {
				refDate = it.PushedAt
			}
			days, st := safeDaysSince(refDate, now)
			switch {
			case st != "ok":
				freshCounts[9]++
			case days <= 1:
				freshCounts[0]++
				fresh90Count++
			case days <= 7:
				freshCounts[1]++
				fresh90Count++
			case days <= 30:
				freshCounts[2]++
				fresh90Count++
			case days <= 90:
				freshCounts[3]++
				fresh90Count++
			case days <= 180:
				freshCounts[4]++
			case days <= 365:
				freshCounts[5]++
			case days <= 730:
				freshCounts[6]++
			default:
				freshCounts[7]++
			}
		}

		fw := classifyPrimaryRuntime(it)
		fa := fwMap[fw]
		if fa == nil {
			fa = &fwAccum{}
			fwMap[fw] = fa
		}
		fa.count++
		if it.APKInspected {
			fa.inspected++
		}
		if it.NoInternetVerified {
			fa.offline++
		}
		if it.MaintenanceStatus == "active" {
			fa.active++
		}
		if len(obsGetStrSlice(it, "AntiFeatures")) == 0 {
			fa.cleanAnti++
		}
		if it.APKSizeMB > 0 {
			fa.sizes = append(fa.sizes, it.APKSizeMB)
		}
		fa.scores = append(fa.scores, float64(it.RadarScore))
		if it.MinSDK > 0 {
			fa.minSDKs = append(fa.minSDKs, float64(it.MinSDK))
		}
		if obsGetInt(it, "TargetSDK") > 0 {
			fa.targetSDKs = append(fa.targetSDKs, float64(obsGetInt(it, "TargetSDK")))
		}
		sigB := classifySigBucket(obsGetStr(it, "SigScheme"))
		if strings.Contains(sigB, "v3") || strings.Contains(sigB, "v4") {
			fa.v3plus++
			v3PlusCount++
			v2PlusCount++
		} else if strings.Contains(sigB, "v2") {
			v2PlusCount++
		}
		sigCounts[sigB]++

		lang := strings.TrimSpace(obsGetStr(it, "Language"))
		if lang == "" {
			lang = "Unknown"
		} else {
			langDivCounts[lang]++
		}
		la := langMap[lang]
		if la == nil {
			la = &langAccum{}
			langMap[lang] = la
		}
		la.count++
		la.scores = append(la.scores, float64(it.RadarScore))
		la.stars = append(la.stars, it.Stars)

		if it.MinSDK > 0 {
			minSDKExact[it.MinSDK]++
		}
		switch {
		case obsGetInt(it, "TargetSDK") <= 0:
			targetCounts["unknown"]++
		case obsGetInt(it, "TargetSDK") < 28:
			targetCounts["<28"]++
		case obsGetInt(it, "TargetSDK") <= 30:
			targetCounts["28-30"]++
		case obsGetInt(it, "TargetSDK") <= 32:
			targetCounts["31-32"]++
		case obsGetInt(it, "TargetSDK") == 33:
			targetCounts["33"]++
		case obsGetInt(it, "TargetSDK") == 34:
			targetCounts["34"]++
			target34Count++
		case obsGetInt(it, "TargetSDK") == 35:
			targetCounts["35"]++
			target34Count++
		default:
			targetCounts["36+"]++
			target34Count++
		}
		hasArm64OrUniv := false
		if len(obsGetStrSlice(it, "APKABIs")) == 0 {
			abiCounts["unknown"]++
		} else {
			for _, ab := range obsGetStrSlice(it, "APKABIs") {
				low := strings.ToLower(strings.TrimSpace(ab))
				abiCounts[low]++
				if low == "arm64-v8a" || low == "universal" {
					hasArm64OrUniv = true
				}
			}
		}
		if hasArm64OrUniv {
			arm64OrUnivCount++
		}

		integKey := strings.TrimSpace(obsGetStr(it, "IntegrityStatus"))
		if integKey == "" {
			integKey = "unknown"
		}
		integCounts[integKey]++

		normLic := obsNormalizeSPDX(obsGetStr(it, "License"))
		if normLic == "" {
			unknownLicCount++
			licCounts["Unknown"]++
		} else {
			licCounts[normLic]++
			if obsIsOSILicense(normLic) {
				osiCount++
			}
			switch {
			case isCopyleftSPDX(normLic):
				copyleftCount++
			case isPermissiveSPDX(normLic):
				permissiveCount++
			default:
				otherLicCount++
			}
		}

		for _, af := range obsGetStrSlice(it, "AntiFeatures") {
			af = strings.TrimSpace(af)
			if af != "" {
				antiCounts[af]++
			}
		}

		sensMap := make(map[string]bool, len(obsGetStrSlice(it, "SensitivePerms")))
		for _, sp := range obsGetStrSlice(it, "SensitivePerms") {
			sensMap[shortPermName(sp)] = true
		}
		if it.APKInspected {
			seenP := map[string]bool{}
			var interesting []string
			for _, rp := range it.Permissions {
				if strings.Contains(rp, "DYNAMIC_RECEIVER_NOT_EXPORTED_PERMISSION") {
					continue
				}
				if strings.Contains(rp, ".") && !strings.HasPrefix(rp, "android.permission.") {
					continue
				}
				sp := shortPermName(rp)
				if sp == "" || seenP[sp] {
					continue
				}
				seenP[sp] = true
				permCounts[sp]++
				if sensMap[sp] {
					permSens[sp] = true
				}
				interesting = append(interesting, sp)
			}
			sort.Strings(interesting)
			if len(interesting) > 18 {
				interesting = interesting[:18]
			}
			for i := 0; i < len(interesting); i++ {
				for j := i + 1; j < len(interesting); j++ {
					pairCounts[interesting[i]+"|"+interesting[j]]++
				}
			}
		}

		hasFD, hasIzzy, hasArch, hasForge := false, false, false, false
		for _, src := range obsGetStrSlice(it, "DistributionSources") {
			low := strings.ToLower(src)
			switch {
			case strings.Contains(low, "archive"):
				hasArch = true
			case strings.Contains(low, "f-droid"):
				hasFD = true
			case strings.Contains(low, "izzy"):
				hasIzzy = true
			default:
				hasForge = true
			}
		}
		if obsGetStr(it, "SourceForge") != "" && !strings.Contains(strings.ToLower(obsGetStr(it, "SourceForge")), "fdroid") && !strings.Contains(strings.ToLower(obsGetStr(it, "SourceForge")), "izzy") {
			hasForge = true
		}
		if hasFD {
			ov.FDroidTotal++
			fdScoreBins[si]++
		}
		if hasIzzy {
			ov.IzzyTotal++
			izzyScoreBins[si]++
		}
		if hasForge {
			ov.ForgeTotal++
			forgeScoreBins[si]++
		}
		if hasArch {
			ov.Archive++
		}
		switch {
		case hasFD && hasIzzy && hasForge:
			ov.AllThree++
		case hasFD && hasIzzy:
			ov.FDroidIzzy++
		case hasFD && hasForge:
			ov.FDroidForge++
		case hasIzzy && hasForge:
			ov.IzzyForge++
		case hasFD:
			ov.FDroidOnly++
		case hasIzzy:
			ov.IzzyOnly++
		default:
			ov.ForgeOnly++
		}

		srcLabel := "GitHub / Forges"
		if hasFD {
			srcLabel = "F-Droid"
		} else if hasIzzy {
			srcLabel = "IzzyOnDroid"
		}
		stackLabel := "Native Kotlin/Java"
		if it.Type != "app" {
			stackLabel = "Engine / Library"
		} else if fw == "Flutter" || fw == "React Native" || fw == "Godot" || fw == "Unity" || fw == ".NET / MAUI" {
			stackLabel = "Cross-Platform"
		} else if fw == "Jetpack Compose" {
			stackLabel = "Jetpack Compose"
		} else if fw == "Uninspected" {
			stackLabel = "Uninspected"
		}
		privLabel := "Uninspected"
		if it.NoInternetVerified {
			privLabel = "Offline Verified"
		} else if len(obsGetStrSlice(it, "AntiFeatures")) > 0 {
			privLabel = "Has Anti-Features"
		} else if it.APKInspected || hasFD || hasIzzy {
			privLabel = "Clean / Inspected"
		}
		flowS1[srcLabel+"|"+stackLabel]++
		flowS2[stackLabel+"|"+privLabel]++

		if it.HasAPK {
			fl := 0
			if it.NoInternetVerified {
				fl |= 1
			}
			if len(obsGetStrSlice(it, "AntiFeatures")) == 0 {
				fl |= 2
			}
			if it.MaintenanceStatus == "active" {
				fl |= 4
			}
			cubeMap[[4]int{minSDKToBucket(it.MinSDK), abiListToMask(obsGetStrSlice(it, "APKABIs")), sizeToBucket(it.APKSizeMB), fl}]++
		}

		if it.HasAPK && it.RadarScore >= 75 && it.DataConfidence >= 75 && it.MaintenanceStatus == "active" && it.Stars < 500 {
			gemPool = append(gemPool, it)
		}
		if (it.HasAPK && !obsGetBool(it, "VersionReliable") && obsGetStr(it, "VersionName") == "1.0") || obsGetBool(it, "SignatureChanged") || obsGetStr(it, "IntegrityStatus") == "hash_mismatch" || obsGetInt(it, "SizeJumpPct") >= 50 {
			anomalyPool = append(anomalyPool, it)
		}
	}

	scoreStats := computeQuantiles(scores)
	confStats := computeQuantiles(confs)
	sizeStats := computeQuantiles(sizes)
	starsStats := computeQuantiles(starsFloat)
	scoreKDE := computeGaussianKDE(scores, 0, 100, 51)
	logSizeKDE := computeGaussianKDE(logSizes, -0.5, 2.6, 51)
	starIneq := computeStarInequality(stars)
	powerLaw := computePowerLawFit(stars)
	benford := computeBenfordTest(stars)
	spearman := computeSpearmanMatrix(items, now)
	survival := computeKaplanMeier(items, now)
	clusters, globalSil := computeKMeansArchetypes(items, now)
	pareto := computeParetoFrontier(items)
	madOutliers := computeMADSizeOutliers(items)
	channelJSD := computeChannelDivergence(fdScoreBins, izzyScoreBins, forgeScoreBins)
	bootstrapCIs := computeBootstrapCIs(scores, offlineFlags)

	licNoUnknown := map[string]int{}
	for k, v := range licCounts {
		if k != "Unknown" {
			licNoUnknown[k] = v
		}
	}
	sigNoUnknown := map[string]int{}
	for k, v := range sigCounts {
		if k != "unknown" {
			sigNoUnknown[k] = v
		}
	}
	diversity := []DiversityMetric{
		computeDiversityMetric("Languages", "لغات البرمجة", langDivCounts),
		computeDiversityMetric("SPDX Licenses", "الرخص المفتوحة", licNoUnknown),
		computeDiversityMetric("Categories", "التصنيفات", catDivCounts),
		computeDiversityMetric("Signing Schemes", "أنظمة التوقيع", sigNoUnknown),
	}

	topOrgs := make([]OrgConcentration, 0, len(orgMap))
	for ow, oa := range orgMap {
		if oa.count < 2 {
			continue
		}
		topOrgs = append(topOrgs, OrgConcentration{
			Owner:      ow,
			AppsCount:  oa.count,
			SharePct:   pctOf(oa.count, total),
			TotalStars: oa.stars,
			AvgScore:   round1(float64(oa.scoreSum) / float64(oa.count)),
		})
	}
	sort.Slice(topOrgs, func(i, j int) bool {
		if topOrgs[i].AppsCount != topOrgs[j].AppsCount {
			return topOrgs[i].AppsCount > topOrgs[j].AppsCount
		}
		return topOrgs[i].TotalStars > topOrgs[j].TotalStars
	})
	if len(topOrgs) > 15 {
		topOrgs = topOrgs[:15]
	}

	scoreHist := make([]ObsBin, 10)
	for i := 0; i < 10; i++ {
		lbl := fmt.Sprintf("%d-%d", i*10, i*10+9)
		if i == 9 {
			lbl = "90-100"
		}
		scoreHist[i] = ObsBin{Label: lbl, Count: scoreBins[i], Pct: pctOf(scoreBins[i], total)}
	}
	sizeNames := []string{"<5 MB", "5-15 MB", "15-30 MB", "30-60 MB", "60-120 MB", "120-250 MB", ">250 MB"}
	sizeHist := make([]ObsBin, len(sizeNames))
	for i := range sizeNames {
		sizeHist[i] = ObsBin{Label: sizeNames[i], Count: sizeBins[i], Pct: pctOf(sizeBins[i], len(sizes))}
	}
	freshCurve := make([]ObsBin, len(freshLabels))
	for i, fl := range freshLabels {
		freshCurve[i] = ObsBin{Label: fl.en, LabelAR: fl.ar, Count: freshCounts[i], Pct: pctOf(freshCounts[i], total)}
	}
	scCells := make([]ScoreConfCell, 0, 25)
	for r := 0; r < 5; r++ {
		for c := 0; c < 5; c++ {
			scCells = append(scCells, ScoreConfCell{ScoreBin: scoreBandLabels[r], ConfBin: confBandLabels[c], Count: matrix[r][c], Row: r, Col: c})
		}
	}

	fwList := make([]FrameworkStat, 0, len(fwMap))
	for name, fa := range fwMap {
		fwList = append(fwList, FrameworkStat{
			Name:           name,
			Count:          fa.count,
			SharePct:       pctOf(fa.count, total),
			MedianSizeMB:   round1(computeQuantiles(fa.sizes).P50),
			AvgSizeMB:      round1(computeQuantiles(fa.sizes).Mean),
			MedianScore:    round1(computeQuantiles(fa.scores).P50),
			OfflinePct:     pctOf(fa.offline, obsMaxInt(1, fa.inspected)),
			ActivePct:      pctOf(fa.active, fa.count),
			AvgMinSDK:      round1(computeQuantiles(fa.minSDKs).Mean),
			AvgTargetSDK:   round1(computeQuantiles(fa.targetSDKs).Mean),
			V3PlusPct:      pctOf(fa.v3plus, obsMaxInt(1, fa.inspected)),
			CleanAntiPct:   pctOf(fa.cleanAnti, fa.count),
			InspectedCount: fa.inspected,
		})
	}
	sort.Slice(fwList, func(i, j int) bool {
		if fwList[i].Count != fwList[j].Count {
			return fwList[i].Count > fwList[j].Count
		}
		return fwList[i].Name < fwList[j].Name
	})

	langList := make([]LangStat, 0, len(langMap))
	for name, la := range langMap {
		stFloat := make([]float64, len(la.stars))
		for i, v := range la.stars {
			stFloat[i] = float64(v)
		}
		langList = append(langList, LangStat{
			Language:    name,
			Count:       la.count,
			SharePct:    pctOf(la.count, total),
			MedianScore: round1(computeQuantiles(la.scores).P50),
			MedianStars: int(math.Round(computeQuantiles(stFloat).P50)),
		})
	}
	sort.Slice(langList, func(i, j int) bool {
		if langList[i].Count != langList[j].Count {
			return langList[i].Count > langList[j].Count
		}
		return langList[i].Language < langList[j].Language
	})
	if len(langList) > 15 {
		langList = langList[:15]
	}

	sdkKeys := make([]int, 0, len(minSDKExact))
	sdkTotal := 0
	for k, c := range minSDKExact {
		sdkKeys = append(sdkKeys, k)
		sdkTotal += c
	}
	sort.Ints(sdkKeys)
	cum := 0
	sdkReach := make([]SDKReachPoint, 0, len(sdkKeys))
	for _, k := range sdkKeys {
		cum += minSDKExact[k]
		sdkReach = append(sdkReach, SDKReachPoint{API: k, AndroidVer: apiToAndroidVer(k), ExactCount: minSDKExact[k], ReachCount: cum, ReachPct: pctOf(cum, sdkTotal)})
	}

	targetDist := make([]ObsBin, 0, len(targetBuckets))
	for _, tb := range targetBuckets {
		targetDist = append(targetDist, ObsBin{Label: tb, Count: targetCounts[tb], Pct: pctOf(targetCounts[tb], total)})
	}
	abiDist := mapToSortedBins(abiCounts, apkCount)
	sigDist := mapToSortedBins(sigCounts, total)
	integDist := mapToSortedBins(integCounts, total)
	antiDist := mapToSortedBins(antiCounts, total)
	topLic := mapToSortedBins(licCounts, total)
	if len(topLic) > 12 {
		topLic = topLic[:12]
	}

	flowLinks := make([]FlowLink, 0, len(flowS1)+len(flowS2))
	for k, v := range flowS1 {
		p := strings.SplitN(k, "|", 2)
		flowLinks = append(flowLinks, FlowLink{Stage: 1, Source: p[0], Target: p[1], Value: v})
	}
	for k, v := range flowS2 {
		p := strings.SplitN(k, "|", 2)
		flowLinks = append(flowLinks, FlowLink{Stage: 2, Source: p[0], Target: p[1], Value: v})
	}
	sort.Slice(flowLinks, func(i, j int) bool {
		if flowLinks[i].Stage != flowLinks[j].Stage {
			return flowLinks[i].Stage < flowLinks[j].Stage
		}
		if flowLinks[i].Value != flowLinks[j].Value {
			return flowLinks[i].Value > flowLinks[j].Value
		}
		return flowLinks[i].Source+flowLinks[i].Target < flowLinks[j].Source+flowLinks[j].Target
	})

	permList := make([]PermStat, 0, len(permCounts))
	for p, cnt := range permCounts {
		ar := obsPermAR[p]
		if ar == "" {
			ar = p
		}
		permList = append(permList, PermStat{Name: p, LabelAR: ar, Count: cnt, Pct: pctOf(cnt, obsMaxInt(1, inspectedCount)), Sensitive: permSens[p]})
	}
	sort.Slice(permList, func(i, j int) bool {
		if permList[i].Count != permList[j].Count {
			return permList[i].Count > permList[j].Count
		}
		return permList[i].Name < permList[j].Name
	})
	if len(permList) > 25 {
		permList = permList[:25]
	}

	topNodeSet := make(map[string]bool, 20)
	graphNodes := make([]PermGraphNode, 0, 20)
	for i, ps := range permList {
		if i >= 20 {
			break
		}
		topNodeSet[ps.Name] = true
		graphNodes = append(graphNodes, PermGraphNode{ID: ps.Name, LabelAR: ps.LabelAR, Count: ps.Count, Pct: ps.Pct, Sensitive: ps.Sensitive})
	}

	pairList := make([]PermPair, 0, len(pairCounts))
	graphEdges := make([]PermGraphEdge, 0, 40)
	denom := float64(obsMaxInt(1, inspectedCount))
	for k, cnt := range pairCounts {
		if cnt < 2 {
			continue
		}
		parts := strings.SplitN(k, "|", 2)
		cA, cB := permCounts[parts[0]], permCounts[parts[1]]
		union := cA + cB - cnt
		jacc := 0.0
		if union > 0 {
			jacc = float64(cnt) / float64(union)
		}
		pA, pB, pAB := float64(cA)/denom, float64(cB)/denom, float64(cnt)/denom
		lift, pmi := 1.0, 0.0
		if pA*pB > 0 {
			lift = pAB / (pA * pB)
			if lift > 0 {
				pmi = math.Log2(lift)
			}
		}
		pairList = append(pairList, PermPair{A: parts[0], B: parts[1], Count: cnt, Pct: round1(pAB * 100), Jaccard: round3(jacc), Lift: round2(lift), PMI: round2(pmi)})
		if topNodeSet[parts[0]] && topNodeSet[parts[1]] {
			graphEdges = append(graphEdges, PermGraphEdge{Source: parts[0], Target: parts[1], Count: cnt, Jaccard: round3(jacc), Lift: round2(lift), PMI: round2(pmi)})
		}
	}
	sort.Slice(pairList, func(i, j int) bool {
		if pairList[i].Count != pairList[j].Count {
			return pairList[i].Count > pairList[j].Count
		}
		return pairList[i].A+pairList[i].B < pairList[j].A+pairList[j].B
	})
	if len(pairList) > 15 {
		pairList = pairList[:15]
	}
	sort.Slice(graphEdges, func(i, j int) bool {
		if graphEdges[i].Count != graphEdges[j].Count {
			return graphEdges[i].Count > graphEdges[j].Count
		}
		return graphEdges[i].PMI > graphEdges[j].PMI
	})
	if len(graphEdges) > 36 {
		graphEdges = graphEdges[:36]
	}
	permGraph := enrichPermGraphMetrics(graphNodes, graphEdges)

	catMetrics := make([]ObsCategoryMetric, 0, len(cats))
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
		if len(bucket) == 0 {
			continue
		}
		cScores := make([]float64, 0, len(bucket))
		cSizes := make([]float64, 0, len(bucket))
		cAPK, cInsp, cOff, cAct, cAnti, cOSI := 0, 0, 0, 0, 0, 0
		lFreq := map[string]int{}
		topApp := bucket[0]
		for _, it := range bucket {
			cScores = append(cScores, float64(it.RadarScore))
			if it.APKSizeMB > 0 {
				cSizes = append(cSizes, it.APKSizeMB)
			}
			if it.HasAPK {
				cAPK++
			}
			if it.APKInspected {
				cInsp++
			}
			if it.NoInternetVerified {
				cOff++
			}
			if it.MaintenanceStatus == "active" {
				cAct++
			}
			if len(obsGetStrSlice(it, "AntiFeatures")) > 0 {
				cAnti++
			}
			if obsIsOSILicense(obsGetStr(it, "License")) {
				cOSI++
			}
			if obsGetStr(it, "Language") != "" {
				lFreq[obsGetStr(it, "Language")]++
			}
			if it.RadarScore > topApp.RadarScore || (it.RadarScore == topApp.RadarScore && it.DataConfidence > topApp.DataConfidence) {
				topApp = it
			}
		}
		topLang, topLC := "", 0
		for l, cnt := range lFreq {
			if cnt > topLC || (cnt == topLC && l < topLang) {
				topLang = l
				topLC = cnt
			}
		}
		qs := computeQuantiles(cScores)
		actPct := pctOf(cAct, len(bucket))
		offPct := pctOf(cOff, obsMaxInt(1, cInsp))
		osiPct := pctOf(cOSI, len(bucket))
		healthNum := int(math.Round(qs.P50*0.45 + actPct*0.30 + osiPct*0.15 + offPct*0.10))
		lblEN := obsGetStr(c, "LabelEN")
		if lblEN == "" {
			lblEN = c.Label
		}
		catMetrics = append(catMetrics, ObsCategoryMetric{
			ID:             c.ID,
			LabelAR:        c.Label,
			LabelEN:        lblEN,
			Total:          len(bucket),
			APKCount:       cAPK,
			AvgScore:       round1(qs.Mean),
			MedianScore:    round1(qs.P50),
			MedianSizeMB:   round1(computeQuantiles(cSizes).P50),
			OfflinePct:     offPct,
			ActivePct:      actPct,
			AntiFeaturePct: pctOf(cAnti, len(bucket)),
			OSIPct:         osiPct,
			TopLang:        topLang,
			TopAppSlug:     topApp.Slug,
			TopAppName:     obsAppName(topApp),
			TopAppScore:    topApp.RadarScore,
			HealthGrade:    gradeFromScore(healthNum),
		})
	}
	sort.Slice(catMetrics, func(i, j int) bool {
		if catMetrics[i].Total != catMetrics[j].Total {
			return catMetrics[i].Total > catMetrics[j].Total
		}
		return catMetrics[i].ID < catMetrics[j].ID
	})

	pca := computePCAForCategories(catMetrics)
	pcaByID := make(map[string]PCACategoryPoint, len(pca.Points))
	for _, p := range pca.Points {
		pcaByID[p.ID] = p
	}
	for i := range catMetrics {
		if p, ok := pcaByID[catMetrics[i].ID]; ok {
			catMetrics[i].PC1 = p.PC1
			catMetrics[i].PC2 = p.PC2
		}
	}

	sort.Slice(offlinePool, func(i, j int) bool {
		if offlinePool[i].RadarScore != offlinePool[j].RadarScore {
			return offlinePool[i].RadarScore > offlinePool[j].RadarScore
		}
		return offlinePool[i].DataConfidence > offlinePool[j].DataConfidence
	})
	sort.Slice(slimPool, func(i, j int) bool {
		if slimPool[i].APKSizeMB != slimPool[j].APKSizeMB {
			return slimPool[i].APKSizeMB < slimPool[j].APKSizeMB
		}
		return slimPool[i].RadarScore > slimPool[j].RadarScore
	})
	sort.Slice(gemPool, func(i, j int) bool {
		if gemPool[i].RadarScore != gemPool[j].RadarScore {
			return gemPool[i].RadarScore > gemPool[j].RadarScore
		}
		return gemPool[i].Stars < gemPool[j].Stars
	})
	sort.Slice(anomalyPool, func(i, j int) bool {
		ai, aj := 0, 0
		if obsGetBool(anomalyPool[i], "SignatureChanged") || obsGetStr(anomalyPool[i], "IntegrityStatus") == "hash_mismatch" {
			ai += 100
		}
		if obsGetBool(anomalyPool[j], "SignatureChanged") || obsGetStr(anomalyPool[j], "IntegrityStatus") == "hash_mismatch" {
			aj += 100
		}
		if ai != aj {
			return ai > aj
		}
		return obsGetInt(anomalyPool[i], "SizeJumpPct") > obsGetInt(anomalyPool[j], "SizeJumpPct")
	})

	offlineHOF := buildObsRefs(offlinePool, 12, func(it OutputItem) string { return "بدون صلاحية إنترنت" })
	slimmest := buildObsRefs(slimPool, 12, func(it OutputItem) string { return fmt.Sprintf("%.2f MB", it.APKSizeMB) })
	hiddenGems := buildObsRefs(gemPool, 12, func(it OutputItem) string { return fmt.Sprintf("★ %d • Score %d", it.Stars, it.RadarScore) })
	anomalies := buildObsRefs(anomalyPool, 12, func(it OutputItem) string {
		if obsGetBool(it, "SignatureChanged") {
			return "تغيّرت شهادة التوقيع"
		}
		if obsGetStr(it, "IntegrityStatus") == "hash_mismatch" {
			return "عدم تطابق البصمة"
		}
		if obsGetInt(it, "SizeJumpPct") >= 50 {
			return fmt.Sprintf("قفزة حجم +%d%%", obsGetInt(it, "SizeJumpPct"))
		}
		return "versionName=1.0 vs tag"
	})

	cube := make([][5]int, 0, len(cubeMap))
	for k, cnt := range cubeMap {
		cube = append(cube, [5]int{k[0], k[1], k[2], k[3], cnt})
	}
	sort.Slice(cube, func(i, j int) bool {
		for idx := 0; idx < 4; idx++ {
			if cube[i][idx] != cube[j][idx] {
				return cube[i][idx] < cube[j][idx]
			}
		}
		return false
	})

	vitality := obsClamp100(int(math.Round(pctOf(activeCount, total)*0.35 + pctOf(fresh90Count, total)*0.25 + scoreStats.P50*0.25 + pctOf(multiContribCount, total)*0.15)))
	privDenom := obsMaxInt(1, inspectedCount)
	privScore := pctOf(offlineCount, privDenom)*0.35 + pctOf(cleanAntiCount, total)*0.40 + pctOf(osiCount, total)*0.25
	if exodusActive {
		privScore = pctOf(offlineCount, privDenom)*0.25 + pctOf(cleanAntiCount, total)*0.30 + pctOf(osiCount, total)*0.20 + pctOf(exodusCleanCount, obsMaxInt(1, obsGetInt(stats, "ExodusCheckedCount")))*0.25
	}
	privacy := obsClamp100(int(math.Round(privScore)))
	modernity := obsClamp100(int(math.Round(pctOf(arm64OrUnivCount, obsMaxInt(1, apkCount))*0.35 + pctOf(v2PlusCount, obsMaxInt(1, inspectedCount))*0.25 + pctOf(target34Count, obsMaxInt(1, inspectedCount))*0.25 + pctOf(inspectedCount, obsMaxInt(1, apkCount))*0.15)))

	pulse := ObservatoryPulse{
		Vitality:       vitality,
		Privacy:        privacy,
		Modernity:      modernity,
		VitalityGrade:  gradeFromScore(vitality),
		PrivacyGrade:   gradeFromScore(privacy),
		ModernityGrade: gradeFromScore(modernity),
		ExodusActive:   exodusActive,
		ConfidenceAvg:  int(math.Round(confStats.Mean)),
		MalwareNoteAR:  "المؤشرات مبنية على تحليل البيانات الوصفية وAndroidManifest.xml وشهادات التوقيع فقط، ولا تعني فحصًا ضد البرمجيات الخبيثة.",
		MalwareNoteEN:  "Metrics derive strictly from metadata, AndroidManifest.xml, and signing certificates — not malware scanning.",
	}

	today := now.UTC().Format("2006-01-02")
	todayPt := ObsHistoryPoint{
		Date:        today,
		Total:       total,
		APKCount:    apkCount,
		Inspected:   inspectedCount,
		AvgScore:    round1(scoreStats.Mean),
		MedianScore: round1(scoreStats.P50),
		OfflinePct:  pctOf(offlineCount, obsMaxInt(1, inspectedCount)),
		ActivePct:   pctOf(activeCount, total),
		V3PlusPct:   pctOf(v3PlusCount, obsMaxInt(1, inspectedCount)),
		Target34Pct: pctOf(target34Count, obsMaxInt(1, inspectedCount)),
		GiniStars:   starIneq.Gini,
		OSIPct:      pctOf(osiCount, total),
	}
	histPts := make([]ObsHistoryPoint, 0, len(prevHist.Points)+1)
	replaced := false
	for _, p := range prevHist.Points {
		if p.Date == today {
			histPts = append(histPts, todayPt)
			replaced = true
		} else {
			histPts = append(histPts, p)
		}
	}
	if !replaced {
		histPts = append(histPts, todayPt)
	}
	sort.Slice(histPts, func(i, j int) bool { return histPts[i].Date < histPts[j].Date })
	if len(histPts) > maxObservatoryHistDays {
		histPts = histPts[len(histPts)-maxObservatoryHistDays:]
	}

	var fAR, fEN []string
	fAR = append(fAR, fmt.Sprintf("نسبة %.1f%% من التطبيقات المفحوصة (%d من %d) بلا صلاحية إنترنت نهائيًا.", pctOf(offlineCount, obsMaxInt(1, inspectedCount)), offlineCount, inspectedCount))
	fEN = append(fEN, fmt.Sprintf("%.1f%% of inspected APKs (%d of %d) request zero INTERNET permission.", pctOf(offlineCount, obsMaxInt(1, inspectedCount)), offlineCount, inspectedCount))
	if powerLaw.Alpha > 0 {
		fAR = append(fAR, fmt.Sprintf("أُس قانون القوة للنجوم (Clauset-Shalizi-Newman MLE): α = %.2f ± %.2f (x_min=%d, KS=%.3f) — %s.", powerLaw.Alpha, powerLaw.SigmaAlpha, powerLaw.XMin, powerLaw.KSStat, powerLaw.RegimeAR))
		fEN = append(fEN, fmt.Sprintf("Power-Law star tail (CSN MLE): α = %.2f ± %.2f (x_min=%d, KS=%.3f) — %s.", powerLaw.Alpha, powerLaw.SigmaAlpha, powerLaw.XMin, powerLaw.KSStat, powerLaw.RegimeEN))
	}
	fAR = append(fAR, spearman.TopPairAR)
	fEN = append(fEN, spearman.TopPairEN)
	if len(survival.Points) >= 4 {
		fAR = append(fAR, fmt.Sprintf("تحليل البقاء Kaplan-Meier: %.1f%% من المشاريع تبقى نشطة بعد 3 سنوات (الخطر التراكمي H=%.2f).", survival.Points[3].Survival, survival.Points[3].CumHazard))
		fEN = append(fEN, fmt.Sprintf("Kaplan-Meier survival: %.1f%% remain active at 3 years (Nelson-Aalen H=%.2f).", survival.Points[3].Survival, survival.Points[3].CumHazard))
	}
	if pca.TotalVarPct > 0 {
		fAR = append(fAR, fmt.Sprintf("تحليل Jacobi-PCA الدقيق يفسّر %.1f%% من تباين الـ %d تصنيفًا في بُعدين، ومعامل Silhouette للعنقدة = %.2f.", pca.TotalVarPct, len(catMetrics), globalSil))
		fEN = append(fEN, fmt.Sprintf("Exact Jacobi-PCA captures %.1f%% of variance across %d categories; K-Means++ Silhouette = %.2f.", pca.TotalVarPct, len(catMetrics), globalSil))
	}

	return ObservatoryData{
		SchemaVersion:     schemaVersion,
		Engine:            engineVersion,
		GeneratedAt:       nowISO,
		TotalProjects:     total,
		AppsCount:         appsCount,
		EnginesCount:      enginesCount,
		APKCount:          apkCount,
		APKInspected:      inspectedCount,
		OfflineCount:      offlineCount,
		HistoryDays:       len(histPts),
		GlobalSilhouette:  globalSil,
		Pulse:             pulse,
		ScoreStats:        scoreStats,
		ConfidenceStats:   confStats,
		SizeStats:         sizeStats,
		StarsStats:        starsStats,
		ScoreKDE:          scoreKDE,
		LogSizeKDE:        logSizeKDE,
		ScoreHistogram:    scoreHist,
		SizeHistogram:     sizeHist,
		FreshnessCurve:    freshCurve,
		ScoreConfMatrix:   scCells,
		StarConcentration: starIneq,
		PowerLaw:          powerLaw,
		Benford:           benford,
		Spearman:          spearman,
		Survival:          survival,
		Diversity:         diversity,
		ChannelJSD:        channelJSD,
		BootstrapCIs:      bootstrapCIs,
		Clusters:          clusters,
		PCA:               pca,
		TopOrgs:           topOrgs,
		PermGraph:         permGraph,
		Frameworks:        fwList,
		Languages:         langList,
		SDKReach:          sdkReach,
		TargetSDKDist:     targetDist,
		ABIDist:           abiDist,
		SigSchemes:        sigDist,
		IntegrityStates:   integDist,
		Licenses: LicenseSummary{
			OSICount:        osiCount,
			OSIPct:          pctOf(osiCount, total),
			CopyleftCount:   copyleftCount,
			PermissiveCount: permissiveCount,
			OtherCount:      otherLicCount,
			UnknownCount:    unknownLicCount,
			Top:             topLic,
		},
		SourceOverlap:     ov,
		FlowLinks:         flowLinks,
		TopPermissions:    permList,
		PermPairs:         pairList,
		AntiFeatures:      antiDist,
		Categories:        catMetrics,
		ParetoFrontier:    pareto,
		OfflineHallOfFame: offlineHOF,
		SlimmestApps:      slimmest,
		HiddenGems:        hiddenGems,
		DataAnomalies:     anomalies,
		MADOutliers:       madOutliers,
		CompatCube:        cube,
		FindingsAR:        fAR,
		FindingsEN:        fEN,
		HistoryPoints:     histPts,
	}
}

func mapToSortedBins(m map[string]int, denom int) []ObsBin {
	out := make([]ObsBin, 0, len(m))
	for k, c := range m {
		out = append(out, ObsBin{Label: k, Count: c, Pct: pctOf(c, denom)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Label < out[j].Label
	})
	return out
}

func buildObsRefs(pool []OutputItem, limit int, reasonFn func(OutputItem) string) []ObsAppRef {
	if len(pool) < limit {
		limit = len(pool)
	}
	out := make([]ObsAppRef, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, toObsRef(pool[i], reasonFn(pool[i])))
	}
	return out
}

func renderObservatoryCardSVG(d ObservatoryData) string {
	const w, h = 1200, 380
	bar := func(x, y, bw, val int, col string) string {
		fill := bw * obsClamp100(val) / 100
		return fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="10" rx="5" fill="#1a263d"/><rect x="%d" y="%d" width="%d" height="10" rx="5" fill="%s"/>`, x, y, bw, x, y, fill, col)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="Open Android Radar FOSS Observatory">
  <defs>
    <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1"><stop offset="0%%" stop-color="#070b14"/><stop offset="100%%" stop-color="#0e182b"/></linearGradient>
    <radialGradient id="gl" cx="85%%" cy="30%%" r="45%%"><stop offset="0%%" stop-color="#499bff" stop-opacity="0.28"/><stop offset="100%%" stop-color="#070b14" stop-opacity="0"/></radialGradient>
  </defs>
  <rect width="%d" height="%d" rx="22" fill="url(#bg)"/>
  <rect width="%d" height="%d" rx="22" fill="url(#gl)"/>
  <rect x="1.5" y="1.5" width="%d" height="%d" rx="21" fill="none" stroke="#314664" stroke-width="2"/>
  <g fill="#499bff" font-family="system-ui,-apple-system,Segoe UI,sans-serif" font-size="16" font-weight="700" letter-spacing="1.5">
    <text x="52" y="56">OPEN ANDROID RADAR • FOSS OBSERVATORY 2.0</text>
  </g>
  <g fill="#f5f8ff" font-family="system-ui,-apple-system,Segoe UI,sans-serif">
    <text x="52" y="114" font-size="42" font-weight="800">%d Projects • %d APKs Inspected</text>
    <text x="52" y="150" font-size="18" fill="#9aa8bf">Median %.1f • Jacobi-PCA %.0f%% • Power-Law α=%.2f • Gini %.2f • Sil=%.2f</text>
  </g>
  <g font-family="system-ui,-apple-system,Segoe UI,sans-serif" font-size="17" fill="#cfd9eb">
    <text x="52" y="218" font-weight="700">Vitality Pulse</text><text x="355" y="218" fill="#34e4a4" font-weight="800">%d (%s)</text>%s
    <text x="52" y="274" font-weight="700">Privacy &amp; Offline</text><text x="355" y="274" fill="#499bff" font-weight="800">%d (%s)</text>%s
    <text x="52" y="330" font-weight="700">Modernity &amp; Signing</text><text x="355" y="330" fill="#ffbc43" font-weight="800">%d (%s)</text>%s
  </g>
  <g transform="translate(880,190)" fill="none" stroke="#499bff" stroke-opacity="0.35">
    <circle r="48"/><circle r="92"/><circle r="136"/>
    <line x1="-136" y1="0" x2="136" y2="0"/><line x1="0" y1="-136" x2="0" y2="136"/>
    <path d="M0 0 L95 -95" stroke="#34e4a4" stroke-width="2.5" stroke-opacity="0.85"/>
    <circle cx="52" cy="-58" r="5" fill="#34e4a4" stroke="none"/>
    <circle cx="-64" cy="-30" r="4" fill="#499bff" stroke="none"/>
    <circle cx="28" cy="70" r="4" fill="#ffbc43" stroke="none"/>
  </g>
  <text x="1148" y="346" text-anchor="end" fill="#6f84a3" font-family="monospace" font-size="14">%s • %s</text>
</svg>
`, w, h, w, h, w, h, w, h, w-3, h-3,
		d.TotalProjects, d.APKInspected,
		d.ScoreStats.P50, d.PCA.TotalVarPct, d.PowerLaw.Alpha, d.StarConcentration.Gini, d.GlobalSilhouette,
		d.Pulse.Vitality, d.Pulse.VitalityGrade, bar(52, 232, 360, d.Pulse.Vitality, "#34e4a4"),
		d.Pulse.Privacy, d.Pulse.PrivacyGrade, bar(52, 288, 360, d.Pulse.Privacy, "#499bff"),
		d.Pulse.Modernity, d.Pulse.ModernityGrade, bar(52, 344, 360, d.Pulse.Modernity, "#ffbc43"),
		html.EscapeString(d.Engine), html.EscapeString(d.GeneratedAt[:minInt(10, len(d.GeneratedAt))]))
}

func renderObservatoryHTML(d ObservatoryData, lang string) string {
	isEN := lang == "en"
	dir, rootRel := "rtl", "../"
	canon := siteURL + observatoryDir + "/"
	arURL := canon
	enURL := siteURL + staticENDir + "/" + observatoryDir + "/"
	altHref := "../en/observatory/"
	title := "مرصد المصادر المفتوحة 2.0 | FOSS Observatory — Open Android Radar"
	desc := fmt.Sprintf("مرصد رياضي وهندسي حيّ لـ %d مشروع: Jacobi-PCA، Kaplan-Meier، Power-Law MLE، قانون Benford، K-Means++ Silhouette، جبهة Pareto، PageRank للصلاحيات، وفاحص APK محلي.", d.TotalProjects)
	h1 := "مرصد المصادر المفتوحة 2.0"
	sub := "محرك رياضي وإحصائي كامل بـ Go القياسي (Jacobi-PCA • Kaplan-Meier • Power-Law MLE • Benford • K-Means++ • Gaussian KDE • Pareto • PageRank) — صفر سيرفرات وصفر مكتبات خارجية."
	if isEN {
		dir, rootRel = "ltr", "../../"
		canon = enURL
		altHref = "../../observatory/"
		title = "FOSS Observatory 2.0 — Scientific Android FOSS Telemetry | Open Android Radar"
		desc = fmt.Sprintf("Zero-server mathematical telemetry for %d Android FOSS projects: Jacobi-PCA, Kaplan-Meier, Power-Law MLE, Benford χ², K-Means++ Silhouette, Pareto Frontier, Permission PageRank & local APK lab.", d.TotalProjects)
		h1 = "FOSS Observatory 2.0"
		sub = "Pure Go-stdlib mathematical observatory (Jacobi-PCA • Kaplan-Meier • Power-Law MLE • Benford • K-Means++ • Gaussian KDE • Pareto Frontier • PageRank) — zero servers, zero external libs."
	}

	ld := map[string]interface{}{
		"@context":     "https://schema.org",
		"@type":        "Dataset",
		"name":         h1,
		"description":  desc,
		"url":          canon,
		"license":      "https://opensource.org/licenses/MIT",
		"creator":      map[string]interface{}{"@type": "Organization", "name": "Open Android Radar", "url": siteURL},
		"dateModified": d.GeneratedAt,
		"distribution": []map[string]interface{}{
			{"@type": "DataDownload", "encodingFormat": "application/json", "contentUrl": siteURL + observatoryJSONFile},
		},
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<!doctype html>
<html lang="%s" dir="%s" data-theme="obsidian">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>%s</title>
  <meta name="description" content="%s" />
  <meta name="theme-color" content="#070b14" id="meta-theme-color" />
  <meta http-equiv="Content-Security-Policy" content="default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' https: data:; connect-src 'self'; object-src 'none'; base-uri 'self';" />
  <link rel="canonical" href="%s" />
`, lang, dir, html.EscapeString(title), html.EscapeString(desc), html.EscapeString(canon))
	writeHreflangTags(&b, arURL, enURL)
	fmt.Fprintf(&b, `  <meta property="og:type" content="website" />
  <meta property="og:title" content="%s" />
  <meta property="og:description" content="%s" />
  <meta property="og:image" content="%s%s" />
  <meta name="twitter:card" content="summary_large_image" />
  <link rel="icon" type="image/svg+xml" href="%sicon.svg" />
  <link rel="stylesheet" href="%sfonts/fonts.css" />
  <link rel="stylesheet" href="%sstyle.css?v=14.1" />
  <link rel="stylesheet" href="%sobservatory.css?v=14.1" />
  <script type="application/ld+json">%s</script>
  <script src="%sjs/boot.js?v=14.1"></script>
</head>
<body class="obs-body" data-obs-lang="%s" data-obs-root="%s">
  <div class="obs-ambient" aria-hidden="true"><div class="obs-aurora obs-aurora-1"></div><div class="obs-aurora obs-aurora-2"></div><div class="obs-aurora obs-aurora-3"></div></div>
  <div class="obs-scanline" aria-hidden="true"></div>
  <header class="site-header">
    <div class="wrap top-nav">
      <a class="brand-btn" href="%s">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.1" width="22" height="22" aria-hidden="true"><circle cx="12" cy="12" r="9" stroke-opacity=".35"/><circle cx="12" cy="12" r="5" stroke-opacity=".6"/><path d="M12 12L18 6"/></svg>
        <span class="brand-meta"><span>%s</span><span class="status-line"><span class="pulse-dot"></span><span>%s • %d</span></span></span>
      </a>
      <nav class="obs-nav-pills" aria-label="Observatory Sections">
        <a href="#sec-pulse">%s</a>
        <a href="#sec-map">%s</a>
        <a href="#sec-science">%s</a>
        <a href="#sec-powerlaw">%s</a>
        <a href="#sec-clusters">%s</a>
        <a href="#sec-perms">%s</a>
        <a href="#sec-sim">%s</a>
        <a href="%s%s">%s</a>
      </nav>
      <div class="obs-actions">
        <button type="button" class="icon-btn" id="obs-theme-btn" title="Theme" aria-label="Switch Theme">◐</button>
        <a class="chip-action" href="%s">%s</a>
      </div>
    </div>
  </header>

  <main class="wrap obs-main">
    <section class="obs-hero">
      <div class="obs-hero-text">
        <span class="obs-kicker">%s</span>
        <h1>%s</h1>
        <p>%s</p>
        <div class="obs-hero-btns">
          <a class="btn btn-primary" href="%s%s">%s</a>
          <button type="button" class="btn" id="obs-export-csv">%s</button>
          <a class="btn" href="%sobservatory/observatory.json" download="observatory.json">%s</a>
          <button type="button" class="btn" id="obs-copy-badge">%s</button>
        </div>
      </div>
      <div class="obs-hero-kpis" id="obs-hero-kpis">
        <div class="obs-kpi"><span class="obs-kpi-val">%d</span><span class="obs-kpi-lbl">%s</span></div>
        <div class="obs-kpi"><span class="obs-kpi-val">%d</span><span class="obs-kpi-lbl">%s</span></div>
        <div class="obs-kpi"><span class="obs-kpi-val">%.1f</span><span class="obs-kpi-lbl">%s</span></div>
        <div class="obs-kpi"><span class="obs-kpi-val">%.2f</span><span class="obs-kpi-lbl">%s</span></div>
        <div class="obs-kpi"><span class="obs-kpi-val">%.2f</span><span class="obs-kpi-lbl">%s</span></div>
        <div class="obs-kpi"><span class="obs-kpi-val">%.0f%%</span><span class="obs-kpi-lbl">%s</span></div>
      </div>
    </section>

    <div class="obs-ticker" aria-label="Live Telemetry Ticker"><div class="obs-ticker-track" id="obs-ticker-track"><span>● OPEN ANDROID RADAR v14.1</span><span>● JACOBI-5x5 PCA EIGEN-CORE</span><span>● CLAUSE-SHALIZI-NEWMAN POWER-LAW MLE</span><span>● KAPLAN-MEIER SURVIVAL ANALYSIS</span><span>● ZERO-UPLOAD ELF64 16KB FORENSIC LAB</span><span>● SHANNON ENTROPY SCANNER</span><span>● NEWMAN-GIRVAN MODULARITY Q</span><span>● DETERMINISTIC BOOTSTRAP 95%% CI</span></div></div>
    <div class="obs-callout" id="obs-disclaimer">%s</div>

    <div id="obs-root">
      <noscript><p>%s</p></noscript>
      <div class="obs-loading">%s</div>
    </div>
  </main>

  <footer class="site-footer wrap">
    %s • <a href="%s">%s</a> • <a href="%s%s">%s</a> • <a href="%sstatus.json">Status</a> • <a href="%sobservatory/card.svg">card.svg</a> • <a href="%sobservatory/observatory.json">observatory.json</a>
  </footer>
  <div id="obs-tooltip" class="obs-tooltip" role="tooltip" hidden></div>
  <script src="%sjs/observatory.js?v=14.1" defer></script>
</body>
</html>
`,
		html.EscapeString(title), html.EscapeString(desc), siteURL, observatoryOGFile,
		rootRel, rootRel, rootRel, rootRel, staticJSONLD(ld), rootRel,
		lang, rootRel, rootRel,
		map[bool]string{true: "Observatory 2.0", false: "المرصد 2.0"}[isEN],
		html.EscapeString(d.Engine), d.TotalProjects,
		map[bool]string{true: "Pulse", false: "النبض"}[isEN],
		map[bool]string{true: "Jacobi-PCA", false: "PCA"}[isEN],
		map[bool]string{true: "Survival & ρ", false: "البقاء والارتباط"}[isEN],
		map[bool]string{true: "PowerLaw/Benford", false: "القوة وبنفورد"}[isEN],
		map[bool]string{true: "K-Means++", false: "العنقدة"}[isEN],
		map[bool]string{true: "Perm Graph", false: "الشبكة"}[isEN],
		map[bool]string{true: "Simulator", false: "المحاكي"}[isEN],
		rootRel, map[bool]string{true: "en/inspect/", false: "inspect/"}[isEN],
		map[bool]string{true: "APK Lab", false: "فاحص APK"}[isEN],
		html.EscapeString(altHref), map[bool]string{true: "العربية", false: "English"}[isEN],
		map[bool]string{true: "ZERO-SERVER SCIENTIFIC TELEMETRY • GO 14.0", false: "مرصد رياضي وهندسي بلا سيرفر • GO 14.0"}[isEN],
		html.EscapeString(h1), html.EscapeString(sub),
		rootRel, map[bool]string{true: "en/inspect/", false: "inspect/"}[isEN],
		map[bool]string{true: "Open Local APK Forensic Lab", false: "افتح فاحص APK الجنائي المحلي"}[isEN],
		map[bool]string{true: "Export CSV", false: "تصدير CSV"}[isEN],
		rootRel,
		map[bool]string{true: "JSON Snapshot", false: "تحميل JSON"}[isEN],
		map[bool]string{true: "Copy README Card", false: "نسخ بطاقة README"}[isEN],
		d.TotalProjects, map[bool]string{true: "Projects", false: "إجمالي المشاريع"}[isEN],
		d.APKInspected, map[bool]string{true: "APKs Inspected", false: "APK مفحوص"}[isEN],
		d.ScoreStats.P50, map[bool]string{true: "Median Score", false: "وسيط التقييم"}[isEN],
		d.PowerLaw.Alpha, map[bool]string{true: "Power-Law α", false: "أُس قانون القوة α"}[isEN],
		d.GlobalSilhouette, map[bool]string{true: "K-Means Sil", false: "جودة العنقدة Sil"}[isEN],
		d.PCA.TotalVarPct, map[bool]string{true: "Jacobi-PCA Var", false: "تباين Jacobi-PCA"}[isEN],
		html.EscapeString(map[bool]string{true: d.Pulse.MalwareNoteEN, false: d.Pulse.MalwareNoteAR}[isEN]),
		map[bool]string{true: "Enable JavaScript for interactive charts, or download observatory.json directly.", false: "فعّل JavaScript للرسوم التفاعلية أو حمّل ملف observatory.json مباشرةً."}[isEN],
		map[bool]string{true: "Loading scientific telemetry snapshot...", false: "جاري تحميل بيانات المرصد الرياضي..."}[isEN],
		html.EscapeString(d.Engine), rootRel, map[bool]string{true: "Home", false: "الرئيسية"}[isEN],
		rootRel, map[bool]string{true: "en/inspect/", false: "inspect/"}[isEN],
		map[bool]string{true: "Local APK Lab", false: "فاحص APK المحلي"}[isEN],
		rootRel, rootRel, rootRel, rootRel,
	)
	return b.String()
}

func generateObservatory(items []OutputItem, cats []OutputCategory, stats OutputStats, now time.Time, enabled bool) string {
	if !enabled {
		return ""
	}
	prevHist := loadObservatoryHistory()
	data := computeObservatory(items, cats, stats, prevHist, now)

	_ = os.MkdirAll(observatoryDir, 0755)
	_ = os.MkdirAll(filepath.Join(staticENDir, observatoryDir), 0755)

	if jb, err := json.Marshal(data); err == nil {
		_ = writeFileAtomic(observatoryJSONFile, jb)
	}
	histPayload := ObservatoryHistory{UpdatedAt: data.GeneratedAt, Points: data.HistoryPoints}
	if hb, err := json.MarshalIndent(histPayload, "", "  "); err == nil {
		_ = writeFileAtomic(observatoryHistoryFile, hb)
	}
	_ = writeFileAtomic(observatoryCardFile, []byte(renderObservatoryCardSVG(data)))

	if ogPNG, err := obsRenderOGPNG(data.Pulse.Vitality); err == nil {
		_ = writeFileAtomic(observatoryOGFile, ogPNG)
	}
	_ = writeFileAtomic(filepath.Join(observatoryDir, "index.html"), []byte(renderObservatoryHTML(data, "ar")))
	_ = writeFileAtomic(filepath.Join(staticENDir, observatoryDir, "index.html"), []byte(renderObservatoryHTML(data, "en")))
	return siteURL + observatoryDir + "/"
}
