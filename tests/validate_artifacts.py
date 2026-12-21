#!/usr/bin/env python3
"""Strict artifact validator for Open Android Radar 9.0 (apps.json, feed.xml, sitemap.xml, history.json, obtainium/*.json)."""
import json, os, sys, xml.etree.ElementTree as ET
from datetime import datetime, timezone, timedelta
from pathlib import Path

def fail(msg):
    print(f"[FAIL] {msg}", file=sys.stderr)
    sys.exit(1)

def main():
    apps_path = Path("apps.json")
    if not apps_path.exists():
        fail("apps.json missing")
    data = json.loads(apps_path.read_text(encoding="utf-8"))
    for k in ("schema_version", "generated_at", "engine", "stats", "categories", "apps"):
        if k not in data:
            fail(f"apps.json missing required key: {k}")
    apps = data["apps"]
    if not isinstance(apps, list) or len(apps) < 10:
        fail(f"apps.json has too few items: {len(apps)}")

    seen_ids = set()
    now_plus = datetime.now(timezone.utc) + timedelta(days=2)
    valid_abis = {"arm64-v8a", "armeabi-v7a", "x86_64", "x86", "universal"}
    valid_integ = {"verified", "published_hash", "mismatch", "unknown", ""}
    valid_maint = {"active", "low_activity", "archived", "unknown", ""}
    for i, a in enumerate(apps):
        aid = a.get("id", "")
        if not aid or aid in seen_ids:
            fail(f"Duplicate or empty id at index {i}: {aid!r}")
        seen_ids.add(aid)
        if not str(a.get("html_url", "")).startswith("https://"):
            fail(f"Non-HTTPS html_url for {aid}")
        sc = a.get("radar_score", -1)
        if not isinstance(sc, int) or sc < 0 or sc > 100:
            fail(f"Out-of-range radar_score for {aid}: {sc}")
        dc = a.get("data_confidence", 0)
        if not isinstance(dc, int) or dc < 0 or dc > 100:
            fail(f"Out-of-range data_confidence for {aid}: {dc}")
        if a.get("integrity_status", "") not in valid_integ:
            fail(f"Invalid integrity_status for {aid}: {a.get('integrity_status')}")
        if a.get("maintenance_status", "") not in valid_maint:
            fail(f"Invalid maintenance_status for {aid}: {a.get('maintenance_status')}")
        for abi in a.get("apk_abis", []):
            if abi not in valid_abis:
                fail(f"Invalid ABI {abi!r} for {aid}")
        # Verify no future date received top maintenance score
        rel_d = a.get("release_date", "")
        if rel_d:
            try:
                dt = datetime.fromisoformat(rel_d.replace("Z", "+00:00"))
                if dt > now_plus and a.get("score_breakdown", {}).get("maintenance", 0) > 40:
                    fail(f"Future date got high maintenance score for {aid}")
            except ValueError:
                pass
    print(f"[PASS] apps.json schema & invariants ({len(apps)} items, schema v{data['schema_version']})")

    for xf in ("feed.xml", "sitemap.xml"):
        p = Path(xf)
        if not p.exists():
            fail(f"{xf} missing")
        ET.fromstring(p.read_text(encoding="utf-8"))
        print(f"[PASS] {xf} well-formed XML")

    hp = Path("history.json")
    if hp.exists():
        h = json.loads(hp.read_text(encoding="utf-8"))
        if not isinstance(h.get("snapshots"), dict):
            fail("history.json snapshots invalid")
        print(f"[PASS] history.json ({len(h['snapshots'])} days)")

    obt_idx = Path("obtainium/index.json")
    if obt_idx.exists():
        m = json.loads(obt_idx.read_text(encoding="utf-8"))
        if not isinstance(m.get("packs"), list):
            fail("obtainium/index.json packs invalid")
        print(f"[PASS] obtainium/index.json ({len(m['packs'])} packs)")


    sh_manifest = Path("data/shards/manifest.json")
    if sh_manifest.exists():
        sm = json.loads(sh_manifest.read_text(encoding="utf-8"))
        if not isinstance(sm.get("shards"), list) or len(sm["shards"]) == 0:
            fail("data/shards/manifest.json has no shards")
        for s in sm["shards"]:
            sp = Path(s["file"])
            if not sp.exists():
                fail(f"Missing shard file referenced in manifest: {sp}")
        print(f"[PASS] data/shards/manifest.json ({len(sm['shards'])} category shards verified)")
    for extra_json in ("data/shards/coverage.json", "data/shards/conflicts.json"):
        ep = Path(extra_json)
        if ep.exists():
            json.loads(ep.read_text(encoding="utf-8"))
            print(f"[PASS] {extra_json} valid JSON")

if __name__ == "__main__":
    main()
