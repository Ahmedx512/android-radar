# Changelog — Open Android Radar

## [9.0.0] — Obsidian Radar + Master Engineering Upgrade
### Added
- **Obsidian Radar UI (`style.css`, `index.html`, `js/fx/*`, `js/icons.js`, `js/i18n.js`)**:
  - 5 themes (`obsidian`, `emerald`, `violet`, `amber`, and new `light`) driven by CSS custom properties and View Transitions circular reveal.
  - 10 modular micro-effect engines in `js/fx/`: Hero 2D Radar Canvas with real `apps.json` blips, pointer spotlight, 3D card tilt + animated `@property --angle` conic borders + SVG score rings, scroll choreography + morphing sticky header, animated counters, magnetic CTAs, `<dialog>` Command Palette (`/` or `Ctrl/Cmd+K`), bottom-sheet drag-to-dismiss with 3 detail tabs, and automatic `lite-mode` on low-end/Save-Data devices.
  - Full Arabic RTL + English LTR live UI toggle and inline SVG icons (`1.75px` stroke, zero emoji UI chrome).
- **Radar Score 3.0 (`scoring.go`)**:
  - Added `healthScore(daysSinceCommit, closed90, opened90)` with future-date anomaly rejection and missing-date handling.
  - 6 project-type profiles (`android_app`, `quran_islamic`, `dev_tool`, `ai_engine`, `library_framework`, `other_tech`) so libraries/engines are never penalized for lacking APKs.
  - Separated `data_confidence` from quality score, removed Fork double-counting and blind `open_issues` credit, added transparent `score_explanation`.
- **APK Trust Center & Intelligence (`intelligence.go`, `apk_inspector.go`)**:
  - Extracts `versionName` and `versionCode` from binary `AndroidManifest.xml`.
  - Exodus Privacy tracker integration (`checked_clean` / `checked_trackers` / `not_found` / `unchecked`), permission intelligence dictionary, per-release permission diffs (`added_perms` / `removed_perms`), package/cert/size/channel regression alerts, release history timeline, and strict `integrity_status` (`verified` / `published_hash` / `mismatch` / `unknown`).
- **SEO & Growth (`static_gen.go`, `data/alternatives.json`)**:
  - Bilingual AR + EN static pages (`/app/<slug>/` + `/en/app/<slug>/`) with `hreflang`, JSON-LD `SoftwareApplication`, and bilingual "Best Alternatives to X" pages (`/alternatives/<slug>/` + `/en/alternatives/<slug>/`).
  - Per-category Obtainium bulk import packs (`/obtainium/<cat>.json` safe 15-app default + `-full.json`).
  - Automated `diff_report.md` written to `$GITHUB_STEP_SUMMARY` and optional `scripts/telegram_notify.py`.
- **QA & CI/CD**:
  - `schemas/apps.schema.json`, `fixtures_test.go` (`httptest.NewServer`), `tests/frontend.test.mjs`, `tests/validate_artifacts.py`, `tests/check_links.py`, `.lighthouserc.json`, and PR-only `.github/workflows/ci.yml`.
