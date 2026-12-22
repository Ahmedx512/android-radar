# Security Policy

- **No Malware Scanning:** Open Android Radar inspects release metadata, `AndroidManifest.xml`, and APK signing certificates only. It does **not** scan binaries for malware or audit source code.
- **Strict Outbound & Rendering Controls:** Only `https://` links are permitted; external links include `rel="noopener noreferrer"`; all external text is escaped; strict Content-Security-Policy disallows inline scripts.
- **Secrets:** Never commit API keys or tokens. Use GitHub Repository Secrets only (`EXODUS_API_KEY`, `TELEGRAM_BOT_TOKEN`, `TELEGRAM_CHAT_ID`).
- **Reporting:** Use GitHub Security Advisories or open a private report for XSS, workflow injection, or unsafe URL bugs.
