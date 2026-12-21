#!/usr/bin/env python3
"""Checks sampled primary APK/release URLs in apps.json using HEAD requests and reports broken links."""
import argparse, json, urllib.request
from concurrent.futures import ThreadPoolExecutor, as_completed

def check_one(item):
    url = item.get("primary_url") or item.get("html_url")
    if not url or not url.startswith("https://"):
        return item.get("full_name", "?"), url, 0
    req = urllib.request.Request(url, method="HEAD", headers={"User-Agent": "open-android-radar-linkcheck/9.0"})
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return item.get("full_name", "?"), url, r.status
    except urllib.error.HTTPError as e:
        return item.get("full_name", "?"), url, e.code
    except Exception:
        return item.get("full_name", "?"), url, -1

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--catalog", default="apps.json")
    ap.add_argument("--limit", type=int, default=45)
    ap.add_argument("--summary", default="")
    args = ap.parse_args()
    apps = json.load(open(args.catalog, encoding="utf-8")).get("apps", [])
    sample = [a for a in apps if a.get("has_apk")][:args.limit]
    broken = []
    with ThreadPoolExecutor(max_workers=8) as ex:
        for f in as_completed([ex.submit(check_one, a) for a in sample]):
            name, url, code = f.result()
            if code in (404, 410) or code < 0:
                broken.append((name, url, code))
    print(f"Link check: {len(sample) - len(broken)}/{len(sample)} OK, {len(broken)} broken")
    if args.summary and broken:
        with open(args.summary, "a", encoding="utf-8") as sf:
            sf.write(f"\n### Broken Link Alerts ({len(broken)} sampled)\n")
            for name, url, code in broken[:15]:
                sf.write(f"- `{name}` ({code}): {url}\n")

if __name__ == "__main__":
    main()
