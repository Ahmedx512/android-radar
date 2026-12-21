package main

import (
	"archive/zip"
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"math/big"
	"testing"
	"time"
)

func TestNormalizeRepoSlugAndForges(t *testing.T) {
	cases := []struct {
		in    string
		forge string
		slug  string
	}{
		{"https://github.com/ImranR98/Obtainium", "github", "ImranR98/Obtainium"},
		{"https://github.com/quran/quran_android/", "github", "quran/quran_android"},
		{"mihonapp/mihon", "github", "mihonapp/mihon"},
		{"https://codeberg.org/Freeyourgadget/Gadgetbridge", "codeberg", "Freeyourgadget/Gadgetbridge"},
		{"https://gitlab.com/AuroraOSS/AuroraStore.git", "gitlab", "AuroraOSS/AuroraStore"},
		{"invalid", "", ""},
	}
	for _, tc := range cases {
		f, s := parseForgeRef(tc.in)
		if f != tc.forge || s != tc.slug {
			t.Errorf("parseForgeRef(%q) = (%q, %q), want (%q, %q)", tc.in, f, s, tc.forge, tc.slug)
		}
	}

	if got := extractStoreRepoKey("https://codeberg.org/Freeyourgadget/Gadgetbridge"); got != "codeberg:freeyourgadget/gadgetbridge" {
		t.Errorf("extractStoreRepoKey codeberg = %q", got)
	}
	if got := extractStoreRepoKey("https://gitlab.com/AuroraOSS/AuroraStore/-/issues"); got != "gitlab:auroraoss/aurorastore" {
		t.Errorf("extractStoreRepoKey gitlab = %q", got)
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
}

func TestComputeTrendV2StrictWindows(t *testing.T) {
	h := HistoryStore{
		Snapshots: map[string]map[string]int{
			"2026-12-17": {"dev/app": 100, "gh:42": 100},
			"2026-12-20": {"dev/app": 150, "gh:42": 150},
		},
	}
	tm := computeTrendV2("dev/app", 42, 150, "2026-12-20", h)
	if tm.Stars24h != 0 || tm.Stars24hDays != 0 {
		t.Errorf("expected 0 24h delta for 3-day gap, got %+v", tm)
	}
	if tm.Stars7d != 50 || tm.StarsDeltaDays != 3 {
		t.Errorf("expected 50 delta over 3 actual days, got %+v", tm)
	}
	h.Snapshots["2026-12-19"] = map[string]int{"gh:42": 135}
	tm2 := computeTrendV2("dev/renamed-app", 42, 150, "2026-12-20", h)
	if tm2.Stars24h != 15 || tm2.Stars24hDays != 1 {
		t.Errorf("expected 15 over 1 day via stable gh:42 ID, got %+v", tm2)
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
	if health != "صحي ونشط" || sc < 70 {
		t.Errorf("expected healthy active app score >= 70, got score=%d health=%q", sc, health)
	}
}

// Helper: build a valid synthetic UTF-8 Android Binary XML (AXML) manifest buffer
func buildTestAXML(pkg string, minSDK, targetSDK int, perm string) []byte {
	pool := []string{
		"manifest", "package", pkg,
		"uses-sdk", "minSdkVersion", "targetSdkVersion",
		"uses-permission", "name", perm,
	}

	// Build UTF-8 string data & offsets
	var strData bytes.Buffer
	offsets := make([]uint32, len(pool))
	for i, s := range pool {
		offsets[i] = uint32(strData.Len())
		b := []byte(s)
		strData.WriteByte(byte(len(b)))
		strData.WriteByte(byte(len(b)))
		strData.Write(b)
		strData.WriteByte(0)
	}
	for strData.Len()%4 != 0 {
		strData.WriteByte(0)
	}

	// String pool chunk
	spHdr := uint16(28)
	stringsStart := uint32(28 + len(pool)*4)
	spSize := stringsStart + uint32(strData.Len())
	var sp bytes.Buffer
	_ = binary.Write(&sp, binary.LittleEndian, uint16(0x0001))
	_ = binary.Write(&sp, binary.LittleEndian, spHdr)
	_ = binary.Write(&sp, binary.LittleEndian, spSize)
	_ = binary.Write(&sp, binary.LittleEndian, uint32(len(pool)))
	_ = binary.Write(&sp, binary.LittleEndian, uint32(0))
	_ = binary.Write(&sp, binary.LittleEndian, uint32(0x00000100)) // UTF-8 flag
	_ = binary.Write(&sp, binary.LittleEndian, stringsStart)
	_ = binary.Write(&sp, binary.LittleEndian, uint32(0))
	for _, o := range offsets {
		_ = binary.Write(&sp, binary.LittleEndian, o)
	}
	sp.Write(strData.Bytes())

	writeStartElem := func(buf *bytes.Buffer, nameIdx int32, attrs [][4]uint32) {
		// attrs: {attrNameIdx, rawValIdx, dataType, data}
		chunkSize := uint32(16 + 20 + len(attrs)*20)
		_ = binary.Write(buf, binary.LittleEndian, uint16(0x0102))
		_ = binary.Write(buf, binary.LittleEndian, uint16(16))
		_ = binary.Write(buf, binary.LittleEndian, chunkSize)
		_ = binary.Write(buf, binary.LittleEndian, uint32(1))    // line
		_ = binary.Write(buf, binary.LittleEndian, int32(-1))    // comment
		_ = binary.Write(buf, binary.LittleEndian, int32(-1))    // ns
		_ = binary.Write(buf, binary.LittleEndian, nameIdx)      // name
		_ = binary.Write(buf, binary.LittleEndian, uint16(20))   // attrStart
		_ = binary.Write(buf, binary.LittleEndian, uint16(20))   // attrSize
		_ = binary.Write(buf, binary.LittleEndian, uint16(len(attrs)))
		_ = binary.Write(buf, binary.LittleEndian, uint16(0))
		_ = binary.Write(buf, binary.LittleEndian, uint16(0))
		_ = binary.Write(buf, binary.LittleEndian, uint16(0))
		for _, a := range attrs {
			_ = binary.Write(buf, binary.LittleEndian, int32(-1)) // ns
			_ = binary.Write(buf, binary.LittleEndian, int32(a[0]))
			_ = binary.Write(buf, binary.LittleEndian, int32(a[1]))
			_ = binary.Write(buf, binary.LittleEndian, uint16(8))
			_ = binary.Write(buf, binary.LittleEndian, uint8(0))
			_ = binary.Write(buf, binary.LittleEndian, uint8(a[2]))
			_ = binary.Write(buf, binary.LittleEndian, uint32(a[3]))
		}
	}

	var elems bytes.Buffer
	writeStartElem(&elems, 0, [][4]uint32{{1, 2, 0x03, 2}})
	writeStartElem(&elems, 3, [][4]uint32{{4, 0xffffffff, 0x10, uint32(minSDK)}, {5, 0xffffffff, 0x10, uint32(targetSDK)}})
	writeStartElem(&elems, 6, [][4]uint32{{7, 8, 0x03, 8}})

	totalSize := uint32(8 + sp.Len() + elems.Len())
	var out bytes.Buffer
	_ = binary.Write(&out, binary.LittleEndian, uint16(0x0003))
	_ = binary.Write(&out, binary.LittleEndian, uint16(8))
	_ = binary.Write(&out, binary.LittleEndian, totalSize)
	out.Write(sp.Bytes())
	out.Write(elems.Bytes())
	return out.Bytes()
}

func TestParseAXMLAndZipExtractionAndCert(t *testing.T) {
	axml := buildTestAXML("com.radar.offlinequran", 24, 35, "android.permission.CAMERA")
	pkg, minSDK, targetSDK, perms, err := parseAXMLManifest(axml)
	if err != nil {
		t.Fatalf("parseAXMLManifest failed: %v", err)
	}
	if pkg != "com.radar.offlinequran" || minSDK != 24 || targetSDK != 35 {
		t.Fatalf("unexpected manifest values: pkg=%q min=%d target=%d", pkg, minSDK, targetSDK)
	}
	shortAll, sens, hasNet := classifyPermissions(perms)
	if hasNet || len(shortAll) != 1 || len(sens) != 1 || sens[0] != "CAMERA" {
		t.Fatalf("unexpected permission classification: all=%v sens=%v hasNet=%v", shortAll, sens, hasNet)
	}

	// Create a real self-signed X.509 certificate and pack both into a ZIP archive
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "Android Radar Test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	certDER, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	w1, _ := zw.Create("AndroidManifest.xml")
	_, _ = w1.Write(axml)
	w2, _ := zw.Create("META-INF/CERT.RSA")
	_, _ = w2.Write(certDER)
	_ = zw.Close()

	zBytes := zipBuf.Bytes()
	cdSize, cdOff, ok := findZipEOCD(zBytes)
	if !ok {
		t.Fatal("findZipEOCD failed")
	}
	entries := parseZipCentralDir(zBytes[cdOff : cdOff+cdSize])
	if len(entries) != 2 {
		t.Fatalf("expected 2 zip entries, got %d", len(entries))
	}
	rawManifest, err := extractLocalZipEntry(zBytes[entries[0].LocalHeaderOffset:], entries[0], 1<<20)
	if err != nil || !bytes.Equal(rawManifest, axml) {
		t.Fatalf("manifest zip extraction failed: %v", err)
	}
	rawCert, err := extractLocalZipEntry(zBytes[entries[1].LocalHeaderOffset:], entries[1], 1<<20)
	if err != nil {
		t.Fatalf("cert zip extraction failed: %v", err)
	}
	fp, subj, err := extractCertFingerprintFromPKCS7(rawCert)
	if err != nil || len(fp) != 64 || subj != "Android Radar Test" {
		t.Fatalf("cert extraction failed: fp=%q subj=%q err=%v", fp, subj, err)
	}
}

func TestExtractImagesFromReadme(t *testing.T) {
	readme := `
![Build](https://img.shields.io/github/actions/workflow/status/a/b/ci.yml)
![Get it on F-Droid](https://f-droid.org/badge/get-it-on.png)
![Logo](./assets/app_icon.png)
![Home Screen](./screenshots/home.png)
<img src="https://github.com/dev/app/blob/main/docs/player.webp" alt="Player" />
<img src="https://example.com/icon.svg" />
`
	icon, shots := extractImagesFromReadme(readme, "https://raw.githubusercontent.com/dev/app/HEAD")
	if icon != "https://raw.githubusercontent.com/dev/app/HEAD/assets/app_icon.png" {
		t.Errorf("unexpected icon: %q", icon)
	}
	if len(shots) != 2 {
		t.Fatalf("expected 2 clean screenshots, got %d: %v", len(shots), shots)
	}
	if shots[1] != "https://raw.githubusercontent.com/dev/app/main/docs/player.webp" {
		t.Errorf("github blob URL not rewritten to raw: %q", shots[1])
	}
}
