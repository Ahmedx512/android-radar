## Summary
- What changed and why?

## Checks
- [ ] `gofmt -l .` clean
- [ ] `go vet ./...` & `go test -race ./...` pass
- [ ] `node --test tests/` & `python3 tests/search_benchmark.py --unit` pass
- [ ] Feature gated behind `config/features.json`
- [ ] No external Go modules, no JS frameworks, no committed secrets
