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
