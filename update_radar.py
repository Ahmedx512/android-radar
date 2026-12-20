import json
import os
import time
import urllib.error
import urllib.parse
import urllib.request
from datetime import datetime, timedelta, timezone

GITHUB_TOKEN = os.environ.get("GITHUB_TOKEN", "").strip()
CONFIG_FILE = "categories.json"
OUTPUT_FILE = "apps.json"
IGNORED_EXT = (".sha256", ".sha512", ".sig", ".asc", ".md5", ".txt")


def gh_get(url):
    headers = {
        "Accept": "application/vnd.github+json",
        "User-Agent": "open-android-radar/2.0",
        "X-GitHub-Api-Version": "2022-11-28",
    }
    if GITHUB_TOKEN:
        headers["Authorization"] = f"Bearer {GITHUB_TOKEN}"
    req = urllib.request.Request(url, headers=headers)
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            return resp.status, json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as e:
        print(f"HTTP {e.code} for {url}")
        return e.code, None
    except Exception as e:
        print(f"Error for {url}: {e}")
        return 0, None


def pick_best_apk(apks):
    lower = [(a["name"].lower(), a) for a in apks]
    for kw in ("universal", "arm64-v8a", "arm64", "foss", "release"):
        for name, asset in lower:
            if kw in name:
                return asset
    return apks[0]


def get_release_info(full_name):
    safe_name = urllib.parse.quote(full_name, safe="/")
    url = f"https://api.github.com/repos/{safe_name}/releases?per_page=3"
    status, releases = gh_get(url)
    if status in (403, 429):
        return "RATE_LIMIT", None
    if status != 200 or not isinstance(releases, list):
        return "NONE", None

    valid_releases = [r for r in releases if not r.get("draft")]
    for rel in valid_releases:
        apks = []
        for a in rel.get("assets") or []:
            name = a.get("name") or ""
            dl = a.get("browser_download_url") or ""
            if name.lower().endswith(".apk") and dl.startswith("https://"):
                apks.append({
                    "name": name,
                    "url": dl,
                    "size_mb": round((a.get("size") or 0) / (1024 * 1024), 1),
                })
        if apks:
            best = pick_best_apk(apks)
            return "OK", {
                "has_release": True,
                "has_apk": True,
                "tag": rel.get("tag_name") or "latest",
                "release_date": rel.get("published_at") or rel.get("created_at") or "",
                "prerelease": bool(rel.get("prerelease")),
                "primary_url": best["url"],
                "apk_name": best["name"],
                "apk_size_mb": best["size_mb"],
                "assets": apks[:6],
            }

    if valid_releases:
        rel = valid_releases[0]
        others = []
        for a in rel.get("assets") or []:
            name = a.get("name") or ""
            dl = a.get("browser_download_url") or ""
            if dl.startswith("https://") and not name.lower().endswith(IGNORED_EXT):
                others.append({
                    "name": name,
                    "url": dl,
                    "size_mb": round((a.get("size") or 0) / (1024 * 1024), 1),
                })
        return "OK", {
            "has_release": True,
            "has_apk": False,
            "tag": rel.get("tag_name") or "latest",
            "release_date": rel.get("published_at") or rel.get("created_at") or "",
            "prerelease": bool(rel.get("prerelease")),
            "primary_url": others[0]["url"] if others else "",
            "apk_name": "",
            "apk_size_mb": 0,
            "assets": others[:6],
        }

    return "NONE", None


def calc_activity(iso_date):
    if not iso_date:
        return "steady"
    try:
        dt = datetime.fromisoformat(iso_date.replace("Z", "+00:00"))
        days = (datetime.now(timezone.utc) - dt).days
        if days <= 30:
            return "hot"
        if days <= 120:
            return "active"
    except ValueError:
        pass
    return "steady"


def build_entry(repo, rel_info, cat_id, cat_type, pinned=False):
    full_name = repo["full_name"]
    html_url = repo.get("html_url") or f"https://github.com/{full_name}"
    pushed_at = repo.get("pushed_at") or ""
    lic_obj = repo.get("license") or {}
    license_id = lic_obj.get("spdx_id") or ""
    if license_id == "NOASSERTION":
        license_id = ""

    if rel_info:
        release_date = rel_info["release_date"] or pushed_at
        primary_url = rel_info["primary_url"] or (f"{html_url}/releases" if rel_info["has_release"] else html_url)
        has_apk = rel_info["has_apk"]
        has_release = rel_info["has_release"]
        tag = rel_info["tag"]
        prerelease = rel_info["prerelease"]
        apk_name = rel_info["apk_name"]
        apk_size_mb = rel_info["apk_size_mb"]
        assets = rel_info["assets"]
    else:
        release_date = pushed_at
        primary_url = html_url
        has_apk = False
        has_release = False
        tag = "source"
        prerelease = False
        apk_name = ""
        apk_size_mb = 0
        assets = []

    entry_type = "app" if (cat_type == "app" and has_apk) else "engine"

    return {
        "id": full_name.lower(),
        "name": repo.get("name") or full_name.split("/")[-1],
        "full_name": full_name,
        "owner": full_name.split("/")[0],
        "description": (repo.get("description") or "").strip(),
        "html_url": html_url,
        "primary_url": primary_url,
        "type": entry_type,
        "has_release": has_release,
        "has_apk": has_apk,
        "pinned": pinned,
        "stars": repo.get("stargazers_count") or 0,
        "forks": repo.get("forks_count") or 0,
        "open_issues": repo.get("open_issues_count") or 0,
        "language": repo.get("language") or "",
        "license": license_id,
        "topics": (repo.get("topics") or [])[:8],
        "categories": [cat_id],
        "tag": tag,
        "release_date": release_date,
        "pushed_at": pushed_at,
        "activity_status": calc_activity(release_date),
        "prerelease": prerelease,
        "apk_name": apk_name,
        "apk_size_mb": apk_size_mb,
        "assets": assets,
    }


def register_repo(repo, cfg, release_cache, items_by_repo, pinned=False):
    full_name = repo.get("full_name")
    if not full_name or repo.get("archived") or repo.get("disabled"):
        return "SKIP", False

    cat_id = cfg["id"]
    require_apk = bool(cfg.get("require_apk", True))
    cat_type = cfg.get("type", "app")

    if full_name in items_by_repo:
        existing = items_by_repo[full_name]
        if not require_apk or existing["has_apk"]:
            if cat_id not in existing["categories"]:
                existing["categories"].append(cat_id)
            if cat_type == "app" and existing["has_apk"]:
                existing["type"] = "app"
        if pinned:
            existing["pinned"] = True
        return "CACHED", False

    if full_name in release_cache:
        rel_status, rel_info = release_cache[full_name]
        used_api = False
    else:
        rel_status, rel_info = get_release_info(full_name)
        if rel_status == "RATE_LIMIT":
            return "RATE_LIMIT", True
        release_cache[full_name] = (rel_status, rel_info)
        used_api = True

    has_apk = bool(rel_info and rel_info.get("has_apk"))
    if require_apk and not has_apk:
        return "SKIP", used_api

    items_by_repo[full_name] = build_entry(repo, rel_info, cat_id, cat_type, pinned=pinned)
    return "ADDED", used_api


def main():
    with open(CONFIG_FILE, "r", encoding="utf-8") as f:
        config = json.load(f)

    categories = config.get("categories") or []
    items_by_repo = {}
    release_cache = {}
    rate_limited = False

    for cfg in categories:
        if rate_limited:
            break
        cat_id = cfg["id"]
        days_active = int(cfg.get("days_active", 240))
        min_stars = int(cfg.get("min_stars", 3))
        max_check = int(cfg.get("max_check", 15))
        cutoff = (datetime.now(timezone.utc) - timedelta(days=days_active)).strftime("%Y-%m-%d")

        print(f"=== Category: {cat_id} ===")

        for pinned_name in cfg.get("pinned") or []:
            if rate_limited:
                break
            pinned_name = str(pinned_name).strip()
            if not pinned_name or "/" not in pinned_name:
                continue
            if pinned_name in items_by_repo:
                register_repo(
                    {"full_name": pinned_name}, cfg, release_cache, items_by_repo, pinned=True
                )
                continue
            safe_name = urllib.parse.quote(pinned_name, safe="/")
            status, repo = gh_get(f"https://api.github.com/repos/{safe_name}")
            if status in (403, 429):
                rate_limited = True
                break
            if status == 200 and isinstance(repo, dict):
                res, used_api = register_repo(
                    repo, cfg, release_cache, items_by_repo, pinned=True
                )
                if res == "RATE_LIMIT":
                    rate_limited = True
                    break
                if used_api:
                    time.sleep(0.25)

        candidates = []
        seen_in_cat = set()

        for q in cfg.get("queries") or []:
            if rate_limited:
                break
            full_q = f"{q} archived:false fork:false stars:>={min_stars} pushed:>{cutoff}"
            params = urllib.parse.urlencode({
                "q": full_q,
                "sort": "stars",
                "order": "desc",
                "per_page": 20,
            })
            status, data = gh_get(f"https://api.github.com/search/repositories?{params}")
            if status in (403, 429):
                print("Rate limit reached during search.")
                rate_limited = True
                break
            if status == 200 and isinstance(data, dict):
                for repo in data.get("items") or []:
                    full_name = repo.get("full_name")
                    if not full_name or full_name in seen_in_cat:
                        continue
                    if (repo.get("stargazers_count") or 0) < min_stars:
                        continue
                    seen_in_cat.add(full_name)
                    candidates.append(repo)
            time.sleep(2.5)

        candidates.sort(key=lambda r: r.get("stargazers_count") or 0, reverse=True)
        checked = 0

        for repo in candidates:
            if checked >= max_check or rate_limited:
                break
            res, used_api = register_repo(repo, cfg, release_cache, items_by_repo)
            if res == "RATE_LIMIT":
                print("Rate limit reached during release check.")
                rate_limited = True
                break
            if used_api:
                checked += 1
                time.sleep(0.25)

    items = sorted(
        items_by_repo.values(),
        key=lambda x: (1 if x.get("pinned") else 0, x.get("release_date") or ""),
        reverse=True,
    )

    if not items and os.path.exists(OUTPUT_FILE):
        print("No items fetched; keeping existing apps.json.")
        return

    apps_count = sum(1 for i in items if i["type"] == "app")
    engines_count = sum(1 for i in items if i["type"] == "engine")
    with_apk_count = sum(1 for i in items if i["has_apk"])

    payload = {
        "schema_version": 2,
        "generated_at": datetime.now(timezone.utc).isoformat(),
        "stats": {
            "total": len(items),
            "apps_count": apps_count,
            "engines_count": engines_count,
            "with_apk_count": with_apk_count,
            "categories_count": len(categories),
        },
        "categories": [
            {
                "id": c["id"],
                "label": c["label"],
                "description": c.get("description", ""),
                "type": c.get("type", "app"),
            }
            for c in categories
        ],
        "apps": items,
    }

    with open(OUTPUT_FILE, "w", encoding="utf-8") as f:
        json.dump(payload, f, ensure_ascii=False, indent=2)
    print(f"Saved {len(items)} items ({apps_count} apps, {engines_count} engines) to {OUTPUT_FILE}")


if __name__ == "__main__":
    main()
