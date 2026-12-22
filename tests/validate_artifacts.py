#!/usr/bin/env python3
"""Strict pre-deploy artifact validator for Open Android Radar 13.0 (schema v9)."""
import gzip, json, sys, xml.etree.ElementTree as ET
from datetime import datetime, timezone, timedelta
from pathlib import Path

def fail(msg):
    print(f"[FAIL] {msg}", file=sys.stderr)
    sys.exit(1)

def main():
    apps_p = Path("apps.json")
    if not apps_p.exists():
        fail("apps.json missing")
    data = json.loads(apps_p.read_text(encoding="utf-8"))
    if int(data.get("schema_version", 0)) < 9:
        fail(f"expected schema_version >= 9, got {data.get('schema_version')}")
    apps = data.get("apps", [])
    if not isinstance(apps, list) or len(apps) < 10:
        fail(f"apps.json has too few items: {len(apps)}")

    seen_ids = set()
    now_plus = datetime.now(timezone.utc) + timedelta(days=2)
    valid_abis = {"arm64-v8a", "armeabi-v7a", "x86_64", "x86", "universal"}
    valid_maint = {"active", "low_activity", "archived", "unknown", ""}
    valid_integ = {"cert_matches_previous", "published_hash_matches", "published_hash", "hash_mismatch", "mismatch", "verified", "unknown", ""}
    hist_days = int(data.get("stats", {}).get("history_days", 0))

    for i, a in enumerate(apps):
        aid = a.get("id", "")
        if not aid or aid in seen_ids:
            fail(f"Duplicate or empty id at {i}: {aid!r}")
        seen_ids.add(aid)
        if not str(a.get("html_url", "")).startswith("https://"):
            fail(f"Non-HTTPS html_url for {aid}")
        sc = a.get("radar_score", -1)
        if not isinstance(sc, int) or sc < 0 or sc > 100:
            fail(f"Invalid radar_score for {aid}: {sc}")
        if a.get("maintenance_status", "") not in valid_maint:
            fail(f"Invalid maintenance_status for {aid}")
        if a.get("integrity_status", "") not in valid_integ:
            fail(f"Invalid integrity_status for {aid}: {a.get('integrity_status')}")
        for abi in a.get("apk_abis", []):
            if abi not in valid_abis:
                fail(f"Invalid ABI {abi!r} for {aid}")
        if hist_days < 7 and a.get("stars_7d") is not None:
            fail(f"stars_7d must be null when history_days ({hist_days}) < 7 for {aid}")
        rel_d = a.get("release_date", "")
        if rel_d:
            try:
                dt = datetime.fromisoformat(rel_d.replace("Z", "+00:00"))
                if dt > now_plus and a.get("score_breakdown", {}).get("maintenance", 0) > 40:
                    fail(f"Future date got high maintenance score for {aid}")
            except ValueError:
                pass
    print(f"[PASS] apps.json v{data['schema_version']} ({len(apps)} items)")

    # Validate index.min.json gzipped budget (< 600 KB!)
    min_p = Path("index.min.json")
    if min_p.exists():
        raw = min_p.read_bytes()
        json.loads(raw.decode("utf-8"))
        gz_kb = len(gzip.compress(raw, 9)) / 1024.0
        if gz_kb >= 600.0:
            fail(f"index.min.json gzipped size {gz_kb:.1f} KB exceeds 600 KB budget!")
        print(f"[PASS] index.min.json ({gz_kb:.1f} KB gzipped < 600 KB)")

    # Validate XML files & sitemap index
    for xf in ("feed.xml", "sitemap.xml"):
        p = Path(xf)
        if not p.exists():
            fail(f"{xf} missing")
        ET.fromstring(p.read_text(encoding="utf-8"))
    for sm in Path("sitemaps").glob("*.xml") if Path("sitemaps").exists() else []:
        ET.fromstring(sm.read_text(encoding="utf-8"))
    print("[PASS] feed.xml, sitemap.xml & sitemaps/*.xml valid XML")

    # Validate shards, status.json, quarantine.json, og/site.png, api/v1
    for jp in ("status.json", "data/quarantine.json", "data/shards/manifest.json", "data/shards/coverage.json", "api/v1/search-index.json"):
        p = Path(jp)
        if p.exists():
            parsed = json.loads(p.read_text(encoding="utf-8"))
            if jp == "data/shards/manifest.json":
                for s in parsed.get("shards", []):
                    sp = Path(s["file"])
                    if not sp.exists() or sp.stat().st_size < 20:
                        fail(f"Empty or missing shard: {sp}")
            print(f"[PASS] {jp}")

    og_p = Path("og/site.png")
    if og_p.exists():
        hdr = og_p.read_bytes()[:8]
        if hdr != b"\x89PNG\r\n\x1a\n":
            fail("og/site.png is not a valid PNG")
        print("[PASS] og/site.png valid PNG")

if __name__ == "__main__":
    main()
