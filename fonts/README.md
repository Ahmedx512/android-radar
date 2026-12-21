# Self-Hosted Variable Fonts (Zero CDN)

Run `bash scripts/fetch_fonts.sh` once to download official SIL OFL `.woff2` variable fonts locally:
- `fonts/ibm-plex-sans-arabic-var.woff2`
- `fonts/space-grotesk-var.woff2`

Then link `fonts/fonts.css` in `index.html`. Without `.woff2` files present, the CSS intentionally uses calibrated system Arabic/Latin fallback stacks with zero external CDN requests and zero 404 console errors.
