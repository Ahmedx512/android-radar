# Static API v1 Documentation

All endpoints are static JSON/XML/SVG/PNG files served over HTTPS from GitHub Pages with no API key required.

| Endpoint | Description |
| :--- | :--- |
| `/index.min.json` | Lightweight homepage index (< 600 KB gzipped) |
| `/apps.json` | Full unified catalog (`schema_version: 9`) |
| `/status.json` | Adapter health, circuit breakers, freshness histogram, per-category completeness |
| `/api/v1/apps/<slug>.json` | Full intelligence record for one app (provenance, cert history, permissions) |
| `/api/v1/categories/<id>.json` | All projects in a category |
| `/api/v1/search-index.json` | Compact search index |
| `/data/quarantine.json` | Quarantined records `{id, reason, first_seen}` |
| `/badge/<slug>.svg` | Embeddable Radar Score SVG badge |
| `/app/<slug>/feed.xml` | Per-app Atom release feed |
| `/feed/<category>.xml` | Per-category Atom release feed |
| `/digest/<YYYY-Www>/` | Weekly Digest (AR & `/en/digest/<YYYY-Www>/` EN) |

### Examples
```bash
curl -s https://ahmedx512.github.io/android-radar/status.json | jq '.metrics'
curl -s https://ahmedx512.github.io/android-radar/api/v1/apps/mihonapp-mihon.json | jq '{name: .display_name, score: .radar_score, confidence: .data_confidence}'
```
