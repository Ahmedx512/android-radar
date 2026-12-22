package main

import (
	"bytes"
	"testing"
)

func FuzzParseAXMLManifest(f *testing.F) {
	f.Add(buildTestAXML("com.radar.seed", 24, 35, "android.permission.INTERNET"))
	f.Add([]byte{})
	f.Add([]byte{0x03, 0x00, 0x08, 0x00, 0x10, 0x00, 0x00, 0x00})
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = parseAXMLManifestFull(data)
	})
}

func FuzzParseFDroidIndexV2(f *testing.F) {
	f.Add([]byte(`{"packages":{"org.test.app":{"metadata":{"name":{"en-US":"Test"}},"versions":{}}}}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`not-json`))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = parseFDroidIndexV2Full(bytes.NewReader(data), "F-Droid", "https://f-droid.org/repo", "https://f-droid.org/packages/", false, 10)
	})
}
