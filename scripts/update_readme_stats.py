#!/usr/bin/env python3
import json, re
from pathlib import Path
START, END = "<!-- RADAR:STATS:START -->", "<!-- RADAR:STATS:END -->"
def main():
    ap, rp = Path("apps.json"), Path("README.md")
    if not ap.exists() or not rp.exists(): return
    d = json.loads(ap.read_text(encoding="utf-8"))
    st = d.get("stats", {})
    ex = int(st.get("exodus_checked_count", 0))
    lines = [
        START,
        f"- **Engine:** `{d.get('engine', 'go-radar/13.0')}` | **Schema:** `v{d.get('schema_version', 9)}` | **Updated:** `{d.get('generated_at', '')}`",
        f"- **Catalog:** `{st.get('total', 0)}` total (`{st.get('apps_count', 0)}` APK apps, `{st.get('engines_count', 0)}` engines, `{st.get('categories_count', 0)}` categories)",
        f"- **Inspection:** `{st.get('apk_inspected_count', 0)}` APKs inspected | `{st.get('no_internet_count', 0)}` offline-verified | `{st.get('avg_score', 0)}` avg score",
    ]
    if ex > 0:
        lines.append(f"- **Exodus Privacy:** `{ex}` checked (`{st.get('tracker_free_count', 0)}` clean)")
    lines.append(END)
    txt = rp.read_text(encoding="utf-8")
    if START in txt and END in txt:
        rp.write_text(re.sub(re.escape(START) + r".*?" + re.escape(END), "\n".join(lines), txt, flags=re.S), encoding="utf-8")
if __name__ == "__main__": main()
