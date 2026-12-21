# Changelog — Open Android & Windows Radar

## [10.0.0] — Unified Prototype Design + Master Engineering Upgrade
### Added & Merged
- Adopted the crisp `#070b14` / `#499bff` dark glass + `#f6f9ff` Light Radar aesthetic from the design prototype.
- Ported the **Precision Hero Radar Scope** (halo glow, 30x30 mesh, 6 concentric rings, 120 radial tick marks, 85 ambient stars, glowing conic-gradient sweep, pulsing blips, and **5 clickable frosted-glass floating app icons**: Firefox, Telegram, VS Code, VLC, OBS Studio).
- Bundled all **44 crisp local PNG app icons** (`icons/*.png`, incl. `#adf6ec` backdrop for `localsend.png`) with offline caching via `sw.js v11` and static SEO page support in `static_gen.go`.
- Added **Windows Open-Source Apps** (`data/windows.json` — 11 curated apps: PowerToys, ShareX, OBS Studio, VS Code, Telegram, Signal, Brave, Blender, Audacity, GIMP, VLC) + Arabic curated descriptions (`data/curated_meta.json`) + `Android` / `Windows` platform tabs.
- Kept **100% of Go 9.0/10.0 backend intelligence**: multi-forge discovery (`GitHub`, `Codeberg`, `GitLab`, `F-Droid`, `IzzyOnDroid`), HTTP Range APK inspector, Exodus Privacy trackers, Radar Score 3.0 (`healthScore` + 6 profiles + explainability + `data_confidence`), Permission/Cert/Package/Size diffs, Search 3.0 (Arabic + Arabizi + `alternative_to`), Device Compatibility 2.0, Compare 2.0, Command Palette (`Ctrl+K` / `/`), Bento Trending, Released Today Marquee, bilingual AR/EN SEO static pages (`hreflang`), Obtainium bulk `.json` packs, `diff_report.md`, Telegram bot, `httptest` fixtures, and PR CI workflow.
