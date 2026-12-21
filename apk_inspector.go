package main

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

const (
	apkInspectTimeout   = 10 * time.Second
	maxEOCDTailBytes    = 65557
	maxCentralDirBytes  = 4 << 20
	maxManifestCompSize = 2 << 20
	maxCertCompSize     = 512 << 10
	maxManifestRawSize  = 8 << 20
	maxAPKInspectPerRun = 90
)

type APKInspectResult struct {
	AssetURL          string   `json:"asset_url,omitempty"`
	PackageName       string   `json:"package_name,omitempty"`
	VersionName       string   `json:"version_name,omitempty"`
	VersionCode       int64    `json:"version_code,omitempty"`
	MinSDK            int      `json:"min_sdk,omitempty"`
	TargetSDK         int      `json:"target_sdk,omitempty"`
	Permissions       []string `json:"permissions,omitempty"`
	SensitivePerms    []string `json:"sensitive_perms,omitempty"`
	HasInternetPerm   bool     `json:"has_internet_perm"`
	NoInternetVerif   bool     `json:"no_internet_verified,omitempty"`
	CertSHA256        string   `json:"cert_sha256,omitempty"`
	CertSubject       string   `json:"cert_subject,omitempty"`
	InspectedAt       string   `json:"inspected_at,omitempty"`
	Inspected         bool     `json:"inspected"`
}

var sensitivePermSet = map[string]bool{
	"CAMERA":                    true,
	"RECORD_AUDIO":              true,
	"ACCESS_FINE_LOCATION":      true,
	"ACCESS_COARSE_LOCATION":    true,
	"ACCESS_BACKGROUND_LOCATION": true,
	"READ_CONTACTS":             true,
	"WRITE_CONTACTS":            true,
	"READ_SMS":                  true,
	"SEND_SMS":                  true,
	"READ_CALL_LOG":             true,
	"READ_PHONE_STATE":          true,
	"MANAGE_EXTERNAL_STORAGE":   true,
	"REQUEST_INSTALL_PACKAGES":  true,
	"QUERY_ALL_PACKAGES":        true,
	"SYSTEM_ALERT_WINDOW":       true,
	"BIND_ACCESSIBILITY_SERVICE": true,
	"READ_EXTERNAL_STORAGE":     true,
	"WRITE_EXTERNAL_STORAGE":    true,
}

type zipCDEntry struct {
	Name              string
	Method            uint16
	CompressedSize    uint32
	UncompressedSize  uint32
	LocalHeaderOffset uint32
}

func (c *radarClient) fetchRange(rawURL string, start, end int64) ([]byte, int64, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), apkInspectTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, 0, "", err
	}
	req.Header.Set("User-Agent", "open-android-radar/"+engineVersion)
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, "", err
	}
	defer resp.Body.Close()

	finalURL := rawURL
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}
	if resp.StatusCode != http.StatusPartialContent {
		return nil, 0, finalURL, fmt.Errorf("range unsupported (HTTP %d)", resp.StatusCode)
	}

	totalSize := parseContentRangeTotal(resp.Header.Get("Content-Range"))
	limit := (end - start) + 1024
	if limit < 4096 {
		limit = 4096
	}
	if limit > maxCentralDirBytes+4096 {
		limit = maxCentralDirBytes + 4096
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return nil, totalSize, finalURL, err
	}
	return data, totalSize, finalURL, nil
}

func parseContentRangeTotal(hdr string) int64 {
	// Format: "bytes 0-0/12345678"
	idx := strings.LastIndex(hdr, "/")
	if idx < 0 {
		return 0
	}
	s := strings.TrimSpace(hdr[idx+1:])
	if s == "*" || s == "" {
		return 0
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return 0
	}
	return n
}

func findZipEOCD(tail []byte) (cdSize uint32, cdOffset uint32, ok bool) {
	if len(tail) < 22 {
		return 0, 0, false
	}
	for i := len(tail) - 22; i >= 0; i-- {
		if tail[i] == 0x50 && tail[i+1] == 0x4b && tail[i+2] == 0x05 && tail[i+3] == 0x06 {
			commentLen := int(binary.LittleEndian.Uint16(tail[i+20 : i+22]))
			if i+22+commentLen == len(tail) {
				cdSize = binary.LittleEndian.Uint32(tail[i+12 : i+16])
				cdOffset = binary.LittleEndian.Uint32(tail[i+16 : i+20])
				if cdSize == 0xffffffff || cdOffset == 0xffffffff {
					return 0, 0, false
				}
				return cdSize, cdOffset, true
			}
		}
	}
	return 0, 0, false
}

func parseZipCentralDir(cd []byte) []zipCDEntry {
	var entries []zipCDEntry
	off := 0
	n := len(cd)
	for off+46 <= n {
		if binary.LittleEndian.Uint32(cd[off:off+4]) != 0x02014b50 {
			break
		}
		method := binary.LittleEndian.Uint16(cd[off+10 : off+12])
		compSize := binary.LittleEndian.Uint32(cd[off+20 : off+24])
		uncompSize := binary.LittleEndian.Uint32(cd[off+24 : off+28])
		nameLen := int(binary.LittleEndian.Uint16(cd[off+28 : off+30]))
		extraLen := int(binary.LittleEndian.Uint16(cd[off+30 : off+32]))
		commentLen := int(binary.LittleEndian.Uint16(cd[off+32 : off+34]))
		localOff := binary.LittleEndian.Uint32(cd[off+42 : off+46])

		next := off + 46 + nameLen + extraLen + commentLen
		if next > n {
			break
		}
		name := string(cd[off+46 : off+46+nameLen])
		entries = append(entries, zipCDEntry{
			Name:              name,
			Method:            method,
			CompressedSize:    compSize,
			UncompressedSize:  uncompSize,
			LocalHeaderOffset: localOff,
		})
		off = next
	}
	return entries
}

func extractLocalZipEntry(raw []byte, entry zipCDEntry, maxOut int64) ([]byte, error) {
	if len(raw) < 30 {
		return nil, errors.New("local header truncated")
	}
	if binary.LittleEndian.Uint32(raw[0:4]) != 0x04034b50 {
		return nil, errors.New("invalid local header signature")
	}
	nameLen := int(binary.LittleEndian.Uint16(raw[26:28]))
	extraLen := int(binary.LittleEndian.Uint16(raw[28:30]))
	dataStart := 30 + nameLen + extraLen
	dataEnd := dataStart + int(entry.CompressedSize)
	if dataStart < 30 || dataEnd > len(raw) {
		return nil, errors.New("zip entry data out of bounds")
	}
	payload := raw[dataStart:dataEnd]
	switch entry.Method {
	case 0:
		if int64(len(payload)) > maxOut {
			return nil, errors.New("entry exceeds max size")
		}
		return payload, nil
	case 8:
		r := flate.NewReader(bytes.NewReader(payload))
		defer r.Close()
		out, err := io.ReadAll(io.LimitReader(r, maxOut+1))
		if err != nil {
			return nil, err
		}
		if int64(len(out)) > maxOut {
			return nil, errors.New("decompressed entry exceeds max size")
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unsupported zip method %d", entry.Method)
	}
}

func isAPKCertEntry(name string) bool {
	up := strings.ToUpper(name)
	if !strings.HasPrefix(up, "META-INF/") || strings.Count(up, "/") != 1 {
		return false
	}
	return strings.HasSuffix(up, ".RSA") || strings.HasSuffix(up, ".DSA") || strings.HasSuffix(up, ".EC")
}

func (c *radarClient) inspectRemoteAPK(apkURL string, now time.Time) (outRes *APKInspectResult, outErr error) {
	defer func() {
		if rec := recover(); rec != nil {
			outRes = nil
			outErr = fmt.Errorf("apk inspect panic recovered: %v", rec)
		}
	}()
	if !strings.HasPrefix(apkURL, "https://") {
		return nil, errors.New("non-https apk url")
	}

	// Step 1: Probe total file size & resolve CDN redirect via 1-byte Range request
	_, totalSize, finalURL, err := c.fetchRange(apkURL, 0, 0)
	if err != nil || totalSize < 64 {
		return nil, fmt.Errorf("probe failed: %v", err)
	}

	// Step 2: Fetch EOCD tail
	tailLen := int64(maxEOCDTailBytes)
	if tailLen > totalSize {
		tailLen = totalSize
	}
	tailStart := totalSize - tailLen
	tail, _, _, err := c.fetchRange(finalURL, tailStart, totalSize-1)
	if err != nil {
		return nil, err
	}
	cdSize, cdOffset, ok := findZipEOCD(tail)
	if !ok || cdSize == 0 || int64(cdSize) > maxCentralDirBytes || int64(cdOffset)+int64(cdSize) > totalSize {
		return nil, errors.New("zip eocd not found")
	}

	// Step 3: Get Central Directory (reuse tail if already inside it)
	var cdBytes []byte
	if int64(cdOffset) >= tailStart && int64(cdOffset)-tailStart+int64(cdSize) <= int64(len(tail)) {
		rel := int64(cdOffset) - tailStart
		cdBytes = tail[rel : rel+int64(cdSize)]
	} else {
		cdBytes, _, _, err = c.fetchRange(finalURL, int64(cdOffset), int64(cdOffset)+int64(cdSize)-1)
		if err != nil {
			return nil, err
		}
	}

	entries := parseZipCentralDir(cdBytes)
	var manifestEntry *zipCDEntry
	var certEntry *zipCDEntry
	for i := range entries {
		e := &entries[i]
		if e.Name == "AndroidManifest.xml" && manifestEntry == nil {
			manifestEntry = e
		} else if certEntry == nil && isAPKCertEntry(e.Name) {
			certEntry = e
		}
	}
	if manifestEntry == nil {
		return nil, errors.New("AndroidManifest.xml not found in apk")
	}

	res := &APKInspectResult{
		AssetURL:    apkURL,
		InspectedAt: now.Format(time.RFC3339),
	}

	// Step 4: Fetch & parse AndroidManifest.xml (AXML)
	if manifestEntry.CompressedSize > 0 && manifestEntry.CompressedSize <= maxManifestCompSize {
		fetchEnd := int64(manifestEntry.LocalHeaderOffset) + 30 + int64(len(manifestEntry.Name)) + 512 + int64(manifestEntry.CompressedSize)
		if fetchEnd >= totalSize {
			fetchEnd = totalSize - 1
		}
		rawLocal, _, _, rErr := c.fetchRange(finalURL, int64(manifestEntry.LocalHeaderOffset), fetchEnd)
		if rErr == nil {
			if xmlBytes, zErr := extractLocalZipEntry(rawLocal, *manifestEntry, maxManifestRawSize); zErr == nil {
				meta, parseErr := parseAXMLManifestFull(xmlBytes)
				if parseErr == nil {
					pkg, minSDK, targetSDK, perms := meta.PackageName, meta.MinSDK, meta.TargetSDK, meta.Permissions
					res.PackageName = pkg
					res.VersionName = meta.VersionName
					res.VersionCode = meta.VersionCode
					res.MinSDK = minSDK
					res.TargetSDK = targetSDK
					res.Permissions, res.SensitivePerms, res.HasInternetPerm = classifyPermissions(perms)
					res.NoInternetVerif = !res.HasInternetPerm
					res.Inspected = true
				}
			}
		}
	}

	// Step 5: Fetch & extract signing certificate SHA-256 fingerprint from META-INF/*.RSA/.DSA/.EC
	if certEntry != nil && certEntry.CompressedSize > 0 && certEntry.CompressedSize <= maxCertCompSize {
		fetchEnd := int64(certEntry.LocalHeaderOffset) + 30 + int64(len(certEntry.Name)) + 512 + int64(certEntry.CompressedSize)
		if fetchEnd >= totalSize {
			fetchEnd = totalSize - 1
		}
		rawLocal, _, _, rErr := c.fetchRange(finalURL, int64(certEntry.LocalHeaderOffset), fetchEnd)
		if rErr == nil {
			if certBytes, zErr := extractLocalZipEntry(rawLocal, *certEntry, maxCertCompSize*4); zErr == nil {
				if fp, subj, cErr := extractCertFingerprintFromPKCS7(certBytes); cErr == nil {
					res.CertSHA256 = fp
					res.CertSubject = subj
				}
			}
		}
	}

	if !res.Inspected && res.CertSHA256 == "" {
		return nil, errors.New("could not decode manifest or cert")
	}
	return res, nil
}

// Pure Go Android Binary XML (AXML) Parser

type AXMLManifestMeta struct {
	PackageName string
	VersionName string
	VersionCode int64
	MinSDK      int
	TargetSDK   int
	Permissions []string
}

func parseAXMLManifest(data []byte) (pkg string, minSDK int, targetSDK int, perms []string, err error) {
	m, err := parseAXMLManifestFull(data)
	if err != nil {
		return "", 0, 0, nil, err
	}
	return m.PackageName, m.MinSDK, m.TargetSDK, m.Permissions, nil
}

func parseAXMLManifestFull(data []byte) (meta AXMLManifestMeta, err error) {
	var pkg string
	var minSDK, targetSDK int
	var perms []string
	if len(data) < 16 {
		return meta, errors.New("axml too short")
	}
	if binary.LittleEndian.Uint16(data[0:2]) != 0x0003 {
		return meta, errors.New("not binary axml")
	}
	hdrSize := int(binary.LittleEndian.Uint16(data[2:4]))
	totalLen := int(binary.LittleEndian.Uint32(data[4:8]))
	if totalLen > len(data) || totalLen < hdrSize {
		totalLen = len(data)
	}

	var stringsPool []string
	var resIDs []uint32

	off := hdrSize
	for off+8 <= totalLen {
		chunkType := binary.LittleEndian.Uint16(data[off : off+2])
		chunkHdr := int(binary.LittleEndian.Uint16(data[off+2 : off+4]))
		chunkSize := int(binary.LittleEndian.Uint32(data[off+4 : off+8]))
		if chunkSize < 8 || off+chunkSize > totalLen {
			break
		}
		chunk := data[off : off+chunkSize]

		switch chunkType {
		case 0x0001: // RES_STRING_POOL_TYPE
			stringsPool = parseAXMLStringPool(chunk, chunkHdr)

		case 0x0180: // RES_XML_RESOURCE_MAP_TYPE
			count := (chunkSize - chunkHdr) / 4
			if count > 0 && chunkHdr+count*4 <= len(chunk) {
				resIDs = make([]uint32, count)
				for i := 0; i < count; i++ {
					resIDs[i] = binary.LittleEndian.Uint32(chunk[chunkHdr+i*4 : chunkHdr+(i+1)*4])
				}
			}

		case 0x0102: // RES_XML_START_ELEMENT_TYPE
			if chunkHdr+20 > len(chunk) {
				break
			}
			ext := chunk[chunkHdr:]
			nameIdx := int(int32(binary.LittleEndian.Uint32(ext[4:8])))
			attrStart := int(binary.LittleEndian.Uint16(ext[8:10]))
			attrSize := int(binary.LittleEndian.Uint16(ext[10:12]))
			attrCount := int(binary.LittleEndian.Uint16(ext[12:14]))
			if attrSize < 20 {
				attrSize = 20
			}
			elemName := axmlStr(stringsPool, nameIdx)

			for a := 0; a < attrCount; a++ {
				aOff := attrStart + a*attrSize
				if aOff+20 > len(ext) {
					break
				}
				attrNameIdx := int(int32(binary.LittleEndian.Uint32(ext[aOff+4 : aOff+8])))
				rawValIdx := int(int32(binary.LittleEndian.Uint32(ext[aOff+8 : aOff+12])))
				dataType := ext[aOff+15]
				valData := binary.LittleEndian.Uint32(ext[aOff+16 : aOff+20])

				attrName := axmlStr(stringsPool, attrNameIdx)
				var attrResID uint32
				if attrNameIdx >= 0 && attrNameIdx < len(resIDs) {
					attrResID = resIDs[attrNameIdx]
				}

				getStrVal := func() string {
					if dataType == 0x03 {
						return axmlStr(stringsPool, int(valData))
					}
					if rawValIdx >= 0 {
						return axmlStr(stringsPool, rawValIdx)
					}
					return ""
				}
				getIntVal := func() int {
					if dataType == 0x10 || dataType == 0x11 {
						return int(int32(valData))
					}
					if s := getStrVal(); s != "" {
						if v, e := strconv.Atoi(s); e == nil {
							return v
						}
					}
					return 0
				}

				switch elemName {
				case "manifest":
					if attrName == "package" && pkg == "" {
						pkg = strings.TrimSpace(getStrVal())
					} else if (attrName == "versionName" || attrResID == 0x0101021c) && meta.VersionName == "" {
						meta.VersionName = strings.TrimSpace(getStrVal())
					} else if (attrName == "versionCode" || attrResID == 0x0101021b) && meta.VersionCode == 0 {
						if v := getIntVal(); v > 0 {
							meta.VersionCode = int64(v)
						}
					}
				case "uses-sdk":
					if attrName == "minSdkVersion" || attrResID == 0x0101020c {
						if v := getIntVal(); v > 0 && v < 100 {
							minSDK = v
						}
					} else if attrName == "targetSdkVersion" || attrResID == 0x01010270 {
						if v := getIntVal(); v > 0 && v < 100 {
							targetSDK = v
						}
					}
				case "uses-permission", "uses-permission-sdk-23":
					if attrName == "name" || attrResID == 0x01010003 {
						if pv := strings.TrimSpace(getStrVal()); pv != "" {
							perms = append(perms, pv)
						}
					}
				}
			}
		}
		off += chunkSize
	}

	if pkg == "" && minSDK == 0 && len(perms) == 0 {
		return meta, errors.New("no manifest fields extracted")
	}
	meta.PackageName = pkg
	meta.MinSDK = minSDK
	meta.TargetSDK = targetSDK
	meta.Permissions = perms
	return meta, nil
}

func axmlStr(pool []string, idx int) string {
	if idx < 0 || idx >= len(pool) {
		return ""
	}
	return pool[idx]
}

func parseAXMLStringPool(chunk []byte, hdrSize int) []string {
	if len(chunk) < 28 || hdrSize < 28 {
		return nil
	}
	strCount := int(binary.LittleEndian.Uint32(chunk[8:12]))
	flags := binary.LittleEndian.Uint32(chunk[16:20])
	stringsStart := int(binary.LittleEndian.Uint32(chunk[20:24]))
	isUTF8 := (flags & 0x00000100) != 0

	if strCount <= 0 || strCount > 200000 || hdrSize+strCount*4 > len(chunk) || stringsStart >= len(chunk) {
		return nil
	}
	out := make([]string, strCount)
	for i := 0; i < strCount; i++ {
		relOff := int(binary.LittleEndian.Uint32(chunk[hdrSize+i*4 : hdrSize+(i+1)*4]))
		pos := stringsStart + relOff
		if pos < stringsStart || pos >= len(chunk) {
			continue
		}
		if isUTF8 {
			// Skip UTF-16 char count varint (1 or 2 bytes)
			if chunk[pos]&0x80 != 0 {
				pos += 2
			} else {
				pos++
			}
			if pos >= len(chunk) {
				continue
			}
			// Read UTF-8 byte length varint (1 or 2 bytes)
			byteLen := int(chunk[pos])
			if byteLen&0x80 != 0 {
				if pos+1 >= len(chunk) {
					continue
				}
				byteLen = ((byteLen & 0x7f) << 8) | int(chunk[pos+1])
				pos += 2
			} else {
				pos++
			}
			if byteLen >= 0 && pos+byteLen <= len(chunk) {
				out[i] = string(chunk[pos : pos+byteLen])
			}
		} else {
			if pos+2 > len(chunk) {
				continue
			}
			charLen := int(binary.LittleEndian.Uint16(chunk[pos : pos+2]))
			pos += 2
			if charLen&0x8000 != 0 {
				if pos+2 > len(chunk) {
					continue
				}
				charLen = ((charLen & 0x7fff) << 16) | int(binary.LittleEndian.Uint16(chunk[pos:pos+2]))
				pos += 2
			}
			byteLen := charLen * 2
			if byteLen >= 0 && pos+byteLen <= len(chunk) {
				u16 := make([]uint16, charLen)
				for k := 0; k < charLen; k++ {
					u16[k] = binary.LittleEndian.Uint16(chunk[pos+k*2 : pos+(k+1)*2])
				}
				out[i] = string(utf16.Decode(u16))
			}
		}
	}
	return out
}

func classifyPermissions(rawPerms []string) (shortAll []string, sensitive []string, hasInternet bool) {
	seen := make(map[string]bool, len(rawPerms))
	var sens []string
	for _, p := range rawPerms {
		clean := strings.TrimSpace(p)
		if clean == "" {
			continue
		}
		short := clean
		if strings.HasPrefix(clean, "android.permission.") {
			short = strings.TrimPrefix(clean, "android.permission.")
		}
		if short == "INTERNET" {
			hasInternet = true
		}
		if seen[short] {
			continue
		}
		seen[short] = true
		shortAll = append(shortAll, short)
		if sensitivePermSet[short] {
			sens = append(sens, short)
		}
	}
	sort.Strings(shortAll)
	sort.Strings(sens)
	if len(shortAll) > 25 {
		shortAll = shortAll[:25]
	}
	return shortAll, sens, hasInternet
}

// Pure Go X.509 Certificate Fingerprint Extractor from PKCS#7 (META-INF/*.RSA/.DSA/.EC)

func extractCertFingerprintFromPKCS7(der []byte) (string, string, error) {
	if cert, err := x509.ParseCertificate(der); err == nil {
		return formatCertInfo(cert), certSubjectLabel(cert), nil
	}
	var cert *x509.Certificate
	var walk func(b []byte, depth int)
	walk = func(b []byte, depth int) {
		if cert != nil || depth > 8 || len(b) < 2 {
			return
		}
		rest := b
		for len(rest) > 0 && cert == nil {
			var rv asn1.RawValue
			next, err := asn1.Unmarshal(rest, &rv)
			if err != nil {
				return
			}
			if rv.Class == asn1.ClassUniversal && rv.Tag == asn1.TagSequence && len(rv.FullBytes) > 120 {
				if parsed, pErr := x509.ParseCertificate(rv.FullBytes); pErr == nil {
					cert = parsed
					return
				}
			}
			if rv.IsCompound && len(rv.Bytes) > 0 {
				walk(rv.Bytes, depth+1)
			}
			rest = next
		}
	}
	walk(der, 0)
	if cert == nil {
		return "", "", errors.New("no x509 certificate found in signature block")
	}
	return formatCertInfo(cert), certSubjectLabel(cert), nil
}

func formatCertInfo(cert *x509.Certificate) string {
	sum := sha256.Sum256(cert.Raw)
	return hex.EncodeToString(sum[:])
}

func certSubjectLabel(cert *x509.Certificate) string {
	if cert.Subject.CommonName != "" {
		return cert.Subject.CommonName
	}
	if len(cert.Subject.Organization) > 0 && cert.Subject.Organization[0] != "" {
		return cert.Subject.Organization[0]
	}
	return ""
}
