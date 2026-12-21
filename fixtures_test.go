package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPClientFixturesETagAndRetry(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			if r.Header.Get("If-None-Match") == `"etag-v1"` {
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("ETag", `"etag-v1"`)
			_, _ = w.Write([]byte(`{"name":"Sample","full_name":"dev/sample"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := &radarClient{
		http: srv.Client(), storeHTTP: srv.Client(), limiter: newSearchLimiter(true),
		cache: CacheStore{Version: cacheVersion, Entries: make(map[string]cacheEntry)},
	}
	code, _, etag, err := client.doGET(srv.URL+"/ok", "")
	if err != nil || code != http.StatusOK || etag != `"etag-v1"` {
		t.Fatalf("got code=%d etag=%q err=%v", code, etag, err)
	}
	if c304, _, _, e := client.doGET(srv.URL+"/ok", etag); e != nil || c304 != http.StatusNotModified || client.etagHits.Load() != 1 {
		t.Fatalf("304 failed: %d %v", c304, e)
	}
}

func TestExodusFixtureParsing(t *testing.T) {
	raw := `{"reports":[{"handle":"org.clean","version_name":"1.0","creation_date":"2026-10-01","trackers":[],"trackers_found":[]}]}`
	var resp exodusAppResp
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatal(err)
	}
	ec := parseExodusReports(ExodusCache{PackageName: "org.clean", CheckedAt: time.Now().UTC().Format(time.RFC3339)}, resp)
	if ec.Status != "checked_clean" || ec.Count != 0 {
		t.Fatalf("unexpected exodus: %+v", ec)
	}
}

func TestExternalForgeRetryFixture(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	client := &radarClient{http: srv.Client()}
	if code, _, _, err := client.doExternalGET(srv.URL, ""); err != nil || code != http.StatusOK || hits != 2 {
		t.Fatalf("retry failed: code=%d hits=%d err=%v", code, hits, err)
	}
}
