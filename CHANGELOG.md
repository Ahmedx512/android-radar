# Changelog — Open Android & Windows Radar

## [13.0.0] — Trust, Engine Hardening, Static API v1, Performance & SEO Overhaul
### Phase 1 — Trust & Honesty
- **Exodus Privacy (`intelligence.go`):** Logs HTTP status + truncated body via `log/slog`, supports optional `EXODUS_API_KEY`, retries with jittered backoff, separates `api_error` from `not_found`, and dynamically hides every Exodus/"0 trackers" claim in UI/static pages/README whenever `exodus_checked_count == 0`.
- **Offline Anti-Features Signal (`adapters.go`, `scoring.go`, `app.js`):** Surfaces F-Droid/IzzyOnDroid `anti_features[]` badges, adds `"بدون Anti-Features"` filter, and weights severe anti-features in the privacy axis.
- **Privacy Axis Re-Weighting (`scoring.go`):** Drops privacy axis and re-weights remaining axes when no privacy evidence exists (no constant 50 padding), displays `data_confidence` alongside score.
- **Honest Integrity Wording (`engine_v13.go`, `intelligence.go`, `app.js`):** Replaces bare `"verified"` with `cert_matches_previous`, `published_hash_matches`, `published_hash`, `hash_mismatch`, `unknown` + `integrity_label_ar/en` + visible malware non-scanning disclaimer.

### Phase 2 — Engine Strength (`go-radar/13.0`, `schema_version: 9`)
- **Feature Flags (`config/features.json`)** gating all 20 v13 capabilities + **Manual Overrides (`data/overrides.json`)**.
- **Unified `SourceAdapter` + `CircuitBreaker` + Adaptive Rate Limiter (`engine_v13.go`)** with jittered backoff, `Retry-After`/`X-RateLimit-Reset` handling, and `log/slog` structured logs.
- **Tiered Refresh (`engine_v13.go`, `main.go`):** Pinned & hot projects every 3h; steady projects rotate across 18–24h via `next_check_at`.
- **Entity Resolution & Conflict Reduction (`dedup_merge.go`):** Matches via normalized package suffix + repo URL + signing cert fingerprint, normalizes SPDX (`-only`, `+`), ignores F-Droid Archive for version conflicts, drops same-store conflicts, adds `provenance` map, and publishes `/data/quarantine.json` + `stats.quarantine_reasons`.
- **APK Pipeline (`apk_inspector.go`, `engine_v13.go`):** v1/v2/v3/v4 (`.idsig`) detection, `cert_history[]`, companion `.sha256`/`.sha256sum` verification, tokenized primary asset selector (ConnectBot `-oss`, Godot excludes `perfetto`/`debug`), and `version_reliable` check.
- **Radar Score 4.0 (`scoring.go`):** Confidence-aware caps (`<10` stars & conf `<80` capped at 70; `ممتاز` requires `maintenance>=80` & `confidence>=80`), OSI license, bus-factor (`contributors_count`), calibrated over 30 fixtures (`median ~59.5`, `p90 >= 85`).
- **Trend Nullability (`main.go`):** `stars_7d` and `trend_label` are strictly `null` when `history_days < 7`.
- **Quality Tooling:** `v13_test.go`, `fuzz_test.go`, `BenchmarkParseAXMLManifest`, `stats.metrics`, `/status.json`, and low-confidence (`<0.9`) logging in `diff_report.md`.

### Phase 3 — New Static Features
- Go-generated **SVG Score Badges** (`/badge/<slug>.svg`) + `docs/BADGES.md`.
- **Per-app & Per-category Atom Feeds** (`/app/<slug>/feed.xml`, `/feed/<category>.xml`).
- **Weekly Digest** (`/digest/<YYYY-Www>/` & `/en/digest/<YYYY-Www>/` + `digest/latest.json` + Telegram integration).
- **Versioned Static API v1** (`/api/v1/apps/<slug>.json`, `/api/v1/categories/<id>.json`, `/api/v1/search-index.json`) + `docs/API_V1.md`.
- **"My Stack"** (`js/stack.js`) local installed-app tracker with update highlighting, `alternative_to` recommendations, and one-tap `obtainium://add/` links.
- **Submission Automation** (`.github/workflows/submit-app.yml`) + deterministic **App of the Week**.

### Phase 4 & 5 — Performance, UX & SEO
- **`index.min.json`** compact homepage feed + lazy detail fetch from `/api/v1/apps/<slug>.json` + `sw.js v14` stale-while-revalidate.
- **Build-time Homepage SSR Injector** (real hero stats on first paint, Top 50 projects + category links, WebSite + ItemList JSON-LD).
- **Display Names** fixing generic `android`/`client` repo titles; complete Arabic permission dictionary with `FOREGROUND_SERVICE_*` grouping and `"أخرى / Other"` toggle.
- **Go-generated 1200×630 PNG `og:image`** (`og/site.png` & `og/<slug>.png`) with `summary_large_image`.
- **Real `/en/index.html`**, **Paginated `/app/category/<id>/page-N.html`**, **Sitemap Index** (`sitemap.xml` -> `sitemaps/*.xml`), **Quran/Islamic Spotlight** with authorized mushaf note, engine/library usage note, and Windows SmartScreen warning.

### Phase 6 — Reliability, Security & Repo Governance
- Strict **CSP** (zero inline scripts via `js/boot.js`), `rel="noopener noreferrer"` everywhere, `go.yml` strict pre-deploy gates (`jq`, `xmllint`, schema, keep last good artifact, auto-open failure Issue), `CONTRIBUTING.md`, `SECURITY.md`, `PULL_REQUEST_TEMPLATE.md`, `dependabot.yml`, `CODEOWNERS`, `scripts/cleanup_repo.sh`, `scripts/update_readme_stats.py`.

# Changelog — Open Android & Windows Radar

## [12.0.0] — Massive Expansion & Intelligence Platform (`go-radar/12.0`)
### Source Adapters & Massive Discovery (`adapters.go`)
- Added **7 independent, fault-isolated source adapters**:
  1. Official F-Droid full catalog ingestion (`index-v2.json` — thousands of real FOSS Android apps).
  2. F-Droid Archive adapter (`archive/index-v2.json`, capped safely at 1,200 newest archived records with explicit `maintenance_status: "archived"`).
  3. IzzyOnDroid full catalog ingestion (`index-v2.json`).
  4. GitHub discovery adapter (underrepresented-category prioritizing round-robin scheduler + `per_page=100` + GraphQL batch issue health).
  5. GitLab REST v4 adapter with ETag caching.
  6. Codeberg (Forgejo/Gitea v1) adapter with ETag caching.
  7. Curated Community FOSS Catalog (`data/community_catalog.json`).
- Partial failures in any source adapter never stop the pipeline and are reported in `stats.adapters` and `diff_report.md`.

### 43-Category Hierarchical Taxonomy & Automatic Classification (`categories.json` v5, `classifier.go`)
- Expanded taxonomy across **8 domain groups** and **43 categories** (all 40 requested categories + 3 preserved legacy specialty categories: `reverse-engineering`, `manga-novels`, `quran-tech-engines`).
- Multi-signal automatic classifier combining F-Droid native categories, repo topics, descriptions, package name hints, and manifest/runtime badges with confidence thresholds (`primary_category`, `secondary_categories`, `classification_confidence`).
- Low-confidence classifications are queued to `pending_review.json` instead of being forced into unrelated categories.
- Added **Category Coverage Analytics** (`data/shards/coverage.json`) and automatic **Underrepresented Category Prioritization**.

### Unified Identity, Deduplication, Conflicts & Sharding (`dedup_merge.go`)
- Multi-signal deduplication (`PackageName`, canonical Repo URL, GitHub numeric ID, non-generic Official Website) — never merges by application name alone.
- Multi-source metadata merging preserves full `distribution_sources`, `source_repositories`, and explicit **`source_conflicts`** when sources disagree (license, minSDK, version, package name).
- Added explicit 4-state `maintenance_status`: `active` | `low_activity` | `archived` | `unknown`.
- Added strict Quality Control Gates (`validateQualityGate`) rejecting invalid URLs, malformed package names, unsupported categories, and invalid timestamps.
- Added **Static Category Shards** (`data/shards/manifest.json`, `data/shards/cat-<id>.json`, `coverage.json`, `conflicts.json`) and capped per-app static SEO HTML generation to the top 600 apps (+ full directory & 26 alternative pages) to keep GitHub Pages builds fast at multi-thousand scale.

### Frontend & QA (`index.html`, `app.js`, `style.css`, `sw.js` v13, `expansion_test.go`)
- Added Homepage **Category Coverage Analytics Dashboard** + `pending_review.json` queue counter.
- Added 4-state **Maintenance Status** filter and **Distribution Source** filter.
- Added **Lazy Category Shard Loader** (`ensureCategoryShardLoaded`) with seamless offline & fallback compatibility.
- Surfaced **App DNA**, **Source Conflicts**, and concrete **Alternatives** comparisons inside the Detail Sheet.
- Added `expansion_test.go` with `httptest` adapter tests, dedup/conflict tests, and a labeled category classification precision/recall benchmark.
