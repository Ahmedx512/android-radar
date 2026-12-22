#!/usr/bin/env python3
import argparse, html, json, os, urllib.request
from pathlib import Path

def send(token, chat_id, text):
    url = f"https://api.telegram.org/bot{token}/sendMessage"
    payload = json.dumps({"chat_id": chat_id, "text": text, "parse_mode": "HTML", "disable_web_page_preview": True}).encode("utf-8")
    req = urllib.request.Request(url, data=payload, headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=15) as r:
        return r.status

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--catalog", default="apps.json")
    ap.add_argument("--digest", default="digest/latest.json")
    args = ap.parse_args()
    token = os.environ.get("TELEGRAM_BOT_TOKEN", "").strip()
    chat_id = os.environ.get("TELEGRAM_CHAT_ID", "").strip()
    if not token or not chat_id:
        print("Telegram secrets not configured; skipping.")
        return
    data = json.load(open(args.catalog, encoding="utf-8"))
    fresh = [a for a in data.get("apps", []) if a.get("is_new_24h")][:10]
    lines = []
    if fresh:
        lines.append("<b>نزل النهاردة — رادار المصادر المفتوحة</b>")
        lines.append("")
        for a in fresh:
            name = html.escape(a.get("display_name") or a.get("name", ""))
            tag = html.escape(a.get("tag", ""))
            sc = a.get("radar_score", 0)
            url = a.get("static_url") or a.get("primary_url") or a.get("html_url")
            lines.append(f"• <a href='{html.escape(url, quote=True)}'>{name}</a> <code>{tag}</code> — {sc}/100")
    dp = Path(args.digest)
    if dp.exists():
        dg = json.loads(dp.read_text(encoding="utf-8"))
        if dg.get("url_ar"):
            lines.append("")
            lines.append(f"النشرة الأسبوعية ({html.escape(dg.get('week', ''))}): <a href='{html.escape(dg['url_ar'], quote=True)}'>عربي</a> | <a href='{html.escape(dg.get('url_en', dg['url_ar']), quote=True)}'>EN</a>")
    if lines:
        print("Telegram HTTP:", send(token, chat_id, "\n".join(lines)))

if __name__ == "__main__": main()
