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
	"encoding/json"
	"encoding/xml"
	"math/big"
	"strings"
	"testing"
	"time"
)

func TestNormalizeRepoSlugAndForges(t *testing.T) {
	cases := []struct {
		in, forge, slug string
	}{
		{"https://github.com/ImranR98/Obtainium", "github", "ImranR98/Obtainium"},
		{"https://github.com/quran/quran_android/", "github", "quran/quran_android"},
		{"mihonapp/mihon", "github", "mihonapp/mihon"},
		{"https://codeberg.org/Freeyourgadget/Gadgetbridge", "codeberg", "Freeyourgadget/Gadgetbridge"},
		{"https://gitlab.com/AuroraOSS/AuroraStore.git", "gitlab", "AuroraOSS/AuroraStore"},
		{"https://gitlab.com/group/sub/project/-/releases", "gitlab", "group/sub/project"},
		{"https://gitlab.com/singleonly/-/issues", "", ""},
		{"invalid", "", ""},
	}
	for _, tc := range cases {
		if f, s := parseForgeRef(tc.in); f != tc.forge || s != tc.slug {
			t.Errorf("parseForgeRef(%q) = (%q, %q), want (%q, %q)", tc.in, f, s, tc.forge, tc.slug)
		}
	}
	if got := extractStoreRepoKey("https://codeberg.org/Freeyourgadget/Gadgetbridge"); got != "codeberg:freeyourgadget/gadgetbridge" {
		t.Errorf("codeberg key = %q", got)
	}
	if got := extractStoreRepoKey("https://gitlab.com/AuroraOSS/AuroraStore/-/issues"); got != "gitlab:auroraoss/aurorastore" {
		t.Errorf("gitlab key = %q", got)
	}
	if got := extractStoreRepoKey("https://gitlab.com/AuroraOSS/AuroraStore/-"); got != "gitlab:auroraoss/aurorastore" {
		t.Errorf("gitlab trailing /- key = %q", got)
	}
}

func TestDetectAPKMeta(t *testing.T) {
	if a, v := detectAPKMeta("app-arm64-v8a-fdroid-release.apk"); a != "arm64-v8a" || v != "F-Droid" {
		t.Fatalf("got (%q, %q)", a, v)
	}
	if a, v := detectAPKMeta("quran-3.6.5-no-google.apk"); a != "" || v != "NoGMS" {
		t.Fatalf("got (%q, %q)", a, v)
	}
}

func TestHealthScoreAndFutureTimestamps(t *testing.T) {
	if got := healthScore(10, 10, 10); got != 100 {
		t.Errorf("want 100, got %d", got)
	}
	if got := healthScore(10, 0, 0); got != 90 {
		t.Errorf("want 90, got %d", got)
	}
	if got := healthScore(-15, 10, 10); got > 70 {
		t.Errorf("future date must not get recency bonus: %d", got)
	}
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	future := OutputItem{Name: "Future", Type: "app", HasRelease: true, HasAPK: true, Categories: []string{"privacy-security"}, ReleaseDate: now.AddDate(1, 0, 0).Format(time.RFC3339), PushedAt: now.AddDate(1, 0, 0).Format(time.RFC3339)}
	_, _, bd, hLbl, expl, _ := computeRadarScoreV3(future, 0, 0, false, now)
	if bd.Maintenance > 20 || hLbl != "تاريخ غير منطقي" || len(expl.Penalties) == 0 {
		t.Errorf("future date not penalized: maint=%d lbl=%q pen=%v", bd.Maintenance, hLbl, expl.Penalties)
	}
}

func TestRadarScoreV3AndIntegrityHonesty(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	it := OutputItem{Name: "HashOnly", PrimarySHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", PrimaryURL: "https://example.com/a.apk"}
	computeIntegrityAndWarnings(&it, cacheEntry{}, now)
	if it.IntegrityStatus != "published_hash" {
		t.Errorf("copied hash must be published_hash, got %q", it.IntegrityStatus)
	}
	added, removed := computeStringSliceDiff([]string{"VIBRATE"}, []string{"INTERNET", "CAMERA"})
	if len(added) != 2 || len(removed) != 1 {
		t.Fatalf("perm diff failed: +%v -%v", added, removed)
	}
}

func buildTestAXML(pkg string, minSDK, targetSDK int, perm string) []byte {
	pool := []string{"manifest", "package", pkg, "versionName", "2.4.1", "uses-sdk", "minSdkVersion", "targetSdkVersion", "uses-permission", "name", perm}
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
	stringsStart := uint32(28 + len(pool)*4)
	var sp bytes.Buffer
	_ = binary.Write(&sp, binary.LittleEndian, uint16(0x0001))
	_ = binary.Write(&sp, binary.LittleEndian, uint16(28))
	_ = binary.Write(&sp, binary.LittleEndian, stringsStart+uint32(strData.Len()))
	_ = binary.Write(&sp, binary.LittleEndian, uint32(len(pool)))
	_ = binary.Write(&sp, binary.LittleEndian, uint32(0))
	_ = binary.Write(&sp, binary.LittleEndian, uint32(0x00000100))
	_ = binary.Write(&sp, binary.LittleEndian, stringsStart)
	_ = binary.Write(&sp, binary.LittleEndian, uint32(0))
	for _, o := range offsets {
		_ = binary.Write(&sp, binary.LittleEndian, o)
	}
	sp.Write(strData.Bytes())

	writeStart := func(buf *bytes.Buffer, nameIdx int32, attrs [][4]uint32) {
		_ = binary.Write(buf, binary.LittleEndian, uint16(0x0102))
		_ = binary.Write(buf, binary.LittleEndian, uint16(16))
		_ = binary.Write(buf, binary.LittleEndian, uint32(16+20+len(attrs)*20))
		_ = binary.Write(buf, binary.LittleEndian, uint32(1))
		_ = binary.Write(buf, binary.LittleEndian, int32(-1))
		_ = binary.Write(buf, binary.LittleEndian, int32(-1))
		_ = binary.Write(buf, binary.LittleEndian, nameIdx)
		_ = binary.Write(buf, binary.LittleEndian, uint16(20))
		_ = binary.Write(buf, binary.LittleEndian, uint16(20))
		_ = binary.Write(buf, binary.LittleEndian, uint16(len(attrs)))
		_ = binary.Write(buf, binary.LittleEndian, uint16(0))
		_ = binary.Write(buf, binary.LittleEndian, uint16(0))
		_ = binary.Write(buf, binary.LittleEndian, uint16(0))
		for _, a := range attrs {
			_ = binary.Write(buf, binary.LittleEndian, int32(-1))
			_ = binary.Write(buf, binary.LittleEndian, int32(a[0]))
			_ = binary.Write(buf, binary.LittleEndian, int32(a[1]))
			_ = binary.Write(buf, binary.LittleEndian, uint16(8))
			_ = binary.Write(buf, binary.LittleEndian, uint8(0))
			_ = binary.Write(buf, binary.LittleEndian, uint8(a[2]))
			_ = binary.Write(buf, binary.LittleEndian, uint32(a[3]))
		}
	}
	var elems bytes.Buffer
	writeStart(&elems, 0, [][4]uint32{{1, 2, 0x03, 2}, {3, 4, 0x03, 4}})
	writeStart(&elems, 5, [][4]uint32{{6, 0xffffffff, 0x10, uint32(minSDK)}, {7, 0xffffffff, 0x10, uint32(targetSDK)}})
	writeStart(&elems, 8, [][4]uint32{{9, 10, 0x03, 10}})
	var out bytes.Buffer
	_ = binary.Write(&out, binary.LittleEndian, uint16(0x0003))
	_ = binary.Write(&out, binary.LittleEndian, uint16(8))
	_ = binary.Write(&out, binary.LittleEndian, uint32(8+sp.Len()+elems.Len()))
	out.Write(sp.Bytes())
	out.Write(elems.Bytes())
	return out.Bytes()
}

func TestParseAXMLAndZipAndCert(t *testing.T) {
	axml := buildTestAXML("com.radar.offlinequran", 24, 35, "android.permission.CAMERA")
	meta, err := parseAXMLManifestFull(axml)
	if err != nil || meta.PackageName != "com.radar.offlinequran" || meta.VersionName != "2.4.1" || meta.MinSDK != 24 || meta.TargetSDK != 35 {
		t.Fatalf("manifest fail: %+v err=%v", meta, err)
	}
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Radar Test"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	certDER, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	w1, _ := zw.Create("AndroidManifest.xml")
	_, _ = w1.Write(axml)
	w2, _ := zw.Create("META-INF/CERT.RSA")
	_, _ = w2.Write(certDER)
	_ = zw.Close()
	zBytes := zb.Bytes()
	cdSize, cdOff, ok := findZipEOCD(zBytes)
	if !ok {
		t.Fatal("eocd fail")
	}
	entries := parseZipCentralDir(zBytes[cdOff : cdOff+cdSize])
	rawCert, err := extractLocalZipEntry(zBytes[entries[1].LocalHeaderOffset:], entries[1], 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if fp, subj, err := extractCertFingerprintFromPKCS7(rawCert); err != nil || len(fp) != 64 || subj != "Radar Test" {
		t.Fatalf("cert fail: %q %q %v", fp, subj, err)
	}
}

func TestBilingualStaticGenAndDiffReport(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	items := []OutputItem{{
		ID: "mihonapp/mihon", Name: "Mihon", FullName: "mihonapp/mihon", Owner: "mihonapp",
		Description: `Manga </script><img src=x onerror=alert(1)>`, HTMLURL: "https://github.com/mihonapp/mihon",
		PrimaryURL: "https://github.com/mihonapp/mihon/releases/download/v0.19/m.apk", Type: "app", HasRelease: true, HasAPK: true,
		Stars: 12000, Tag: "v0.19", ReleaseDate: "2026-12-20T10:00:00Z", Categories: []string{"manga-novels"},
		PackageName: "app.mihon", RadarScore: 92, DataConfidence: 88, ExodusStatus: "checked_clean", AlternativeTo: []string{"tachiyomi"},
	}}
	assignStaticSlugs(items)
	alts := []AlternativeTarget{{Slug: "tachiyomi", Name: "Tachiyomi", NameAR: "تاتشيومي", DescAR: "بدائل", DescEN: "Alternatives"}}
	arHTML := renderStaticAppHTMLLang(items[0], map[string]OutputCategory{"manga-novels": {ID: "manga-novels", Label: "مانجا"}}, nil, map[string]AlternativeTarget{"tachiyomi": alts[0]}, "ar", true, now)
	if strings.Contains(arHTML, "</script><img") || !strings.Contains(arHTML, `hreflang="en"`) {
		t.Fatal("static HTML XSS or hreflang check failed")
	}
	obt := buildObtainiumPayload(items, "Manga")
	var extra map[string]interface{}
	if err := json.Unmarshal([]byte(obt.Apps[0].AdditionalSettings), &extra); err != nil {
		t.Fatal(err)
	}
	sb, err := buildSitemapXML(items, alts, now)
	if err != nil {
		t.Fatal(err)
	}
	var parsed sitemapURLSet
	if err := xml.Unmarshal(sb, &parsed); err != nil {
		t.Fatal(err)
	}
	diffMD := buildDiffReportMarkdown(map[string]bool{"old/app": true}, items, OutputStats{Total: 1}, now)
	if !strings.Contains(diffMD, "New Projects Added (1)") || !strings.Contains(diffMD, "old/app") {
		t.Fatalf("diff report fail: %s", diffMD)
	}
}

func TestDetectAPKTechAndABIsAndV2SigningBlock(t *testing.T) {
	entries := []zipCDEntry{
		{Name: "lib/arm64-v8a/libflutter.so"},
		{Name: "lib/armeabi-v7a/libapp.so"},
	}
	stack, abis := detectAPKTechAndABIs(entries)
	if stack != "Flutter" || len(abis) != 2 || abis[0] != "arm64-v8a" {
		t.Fatalf("unexpected tech/abis: %q %v", stack, abis)
	}

	// Build a minimal synthetic APK Signature Scheme v2 Signing Block with a real ECDSA X.509 cert
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(7), Subject: pkix.Name{CommonName: "V2 Signer"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	certDER, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}

	putLenPref := func(b []byte) []byte {
		var buf bytes.Buffer
		_ = binary.Write(&buf, binary.LittleEndian, uint32(len(b)))
		buf.Write(b)
		return buf.Bytes()
	}
	certsSeq := putLenPref(putLenPref(certDER))
	signedData := append(append(putLenPref(nil), certsSeq...), putLenPref(nil)...)
	signer := append(append(putLenPref(signedData), putLenPref(nil)...), putLenPref(nil)...)
	v2Val := putLenPref(putLenPref(signer))

	var pair bytes.Buffer
	_ = binary.Write(&pair, binary.LittleEndian, uint64(4+len(v2Val)))
	_ = binary.Write(&pair, binary.LittleEndian, uint32(0x7109871a))
	pair.Write(v2Val)

	sizeField := uint64(pair.Len() + 24)
	var block bytes.Buffer
	_ = binary.Write(&block, binary.LittleEndian, sizeField)
	block.Write(pair.Bytes())
	_ = binary.Write(&block, binary.LittleEndian, sizeField)
	block.WriteString("APK Sig Block 42")

	fp, subj, scheme, err := extractV2V3CertFromSigningBlock(block.Bytes())
	if err != nil || scheme != "v2" || subj != "V2 Signer" || len(fp) != 64 {
		t.Fatalf("v2 cert extraction failed: fp=%q subj=%q scheme=%q err=%v", fp, subj, scheme, err)
	}
}
