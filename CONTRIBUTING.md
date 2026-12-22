# Contributing to Open Android Radar

1. **Submit an App:** Open an issue using the **Submit App** template (`submit-app` label). Automated validation verifies forge reachability, schema, and duplicates, and opens a PR against `categories.json`.
2. **Fix Category / Name / Asset Selection:** Add an entry to `data/overrides.json` with a concise `reason`.
3. **Stack Constraints:** Go standard library only (zero external modules) and Vanilla HTML/CSS/JS (no build step, no CDN).

## Required Verification Gates
```bash
gofmt -l .
go vet ./...
go test -race ./...
node --test tests/
python3 tests/search_benchmark.py --unit
```
