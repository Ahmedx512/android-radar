#!/usr/bin/env python3
"""
Universal Open Android Radar v14.2 Installer (works on BOTH v12 main & v13 branches).
Wires /observatory/ and /inspect/ into main.go, static_gen.go, index.html, sw.js, go.yml,
and enforces clean gofmt formatting across all Go files.
"""
import json
import re
from pathlib import Path

ROOT = Path(".")


def replace_once(text: str, old: str, new: str, marker: str = "") -> str:
    if marker and marker in text:
        return text
    if old in text:
        return text.replace(old, new, 1)
    return text


def fix_go_formatting(path: Path) -> None:
    if not path.exists():
        return
    txt = path.read_text(encoding="utf-8")
    txt = txt.replace(
        "\t\tif risers[i].Stars7d != nil { ai = *risers[i].Stars7d }\n\t\tif risers[j].Stars7d != nil { aj = *risers[j].Stars7d }",
        "\t\tif risers[i].Stars7d != nil {\n\t\t\tai = *risers[i].Stars7d\n\t\t}\n\t\tif risers[j].Stars7d != nil {\n\t\t\taj = *risers[j].Stars7d\n\t\t}",
    )
    txt = txt.replace(
        "\t\t\tif r.Stars7d != nil { s7 = *r.Stars7d }",
        "\t\t\tif r.Stars7d != nil {\n\t\t\t\ts7 = *r.Stars7d\n\t\t\t}",
    )
    lines = txt.splitlines()
    out = []
    in_raw = False
    for line in lines:
        if not in_raw:
            line = line.rstrip(" \t")
            if line == "" and out and out[-1] == "":
                continue
        out.append(line)
        if line.count("`") % 2 == 1:
            in_raw = not in_raw

    final = []
    i = 0
    n = len(out)
    while i < n:
        l = out[i]
        m_st = re.match(r"^(\t*)type\s+\w+\s+struct\s*\{$", l)
        if m_st:
            indent = m_st.group(1) + "\t"
            final.append(l)
            i += 1
            block = []

            def flush_block(blk):
                if not blk:
                    return
                parsed = []
                max_name, max_type = 0, 0
                for bl in blk:
                    m = re.match(
                        r"^" + re.escape(indent) + r"([A-Za-z_]\w*(?:,\s*[A-Za-z_]\w*)*)\s+([^`]+?)(?:\s+(`[^`]*`))?$",
                        bl,
                    )
                    if m and not bl.strip().startswith("//") and "struct {" not in bl:
                        nm, tp, tg = m.group(1), m.group(2).strip(), m.group(3) or ""
                        max_name = max(max_name, len(nm))
                        max_type = max(max_type, len(tp))
                        parsed.append((nm, tp, tg, bl))
                    else:
                        parsed.append((None, None, None, bl))
                if all(p[0] is not None for p in parsed):
                    for nm, tp, tg, _ in parsed:
                        if tg:
                            final.append(f"{indent}{nm.ljust(max_name)} {tp.ljust(max_type)} {tg}")
                        else:
                            final.append(f"{indent}{nm.ljust(max_name)} {tp}")
                else:
                    for _, _, _, raw in parsed:
                        final.append(raw)

            while i < n:
                cur = out[i]
                if cur == m_st.group(1) + "}":
                    flush_block(block)
                    block = []
                    final.append(cur)
                    i += 1
                    break
                if (
                    "struct {" in cur
                    or cur.strip() == ""
                    or cur.strip().startswith("//")
                    or cur.startswith(indent + "\t")
                    or cur.strip().startswith("}")
                ):
                    flush_block(block)
                    block = []
                    final.append(cur)
                else:
                    block.append(cur)
                i += 1
        else:
            final.append(l)
            i += 1

    res = "\n".join(final) + "\n"
    if path.name == "main.go":
        m_lit = re.search(r"(\tout := RadarOutput\{\n)(.*?)(\n\t\})", res, re.S)
        if m_lit:
            body_lines = m_lit.group(2).splitlines()
            kv = []
            max_k = 0
            all_kv = True
            for bl in body_lines:
                mk = re.match(r"^\t\t([A-Za-z_]\w*):\s*(.+)$", bl)
                if mk:
                    max_k = max(max_k, len(mk.group(1)))
                    kv.append((mk.group(1), mk.group(2)))
                else:
                    all_kv = False
                    break
            if all_kv and kv:
                aligned = "\n".join(f"\t\t{(k + ':').ljust(max_k + 1)} {v}" for k, v in kv)
                res = res[: m_lit.start(2)] + aligned + res[m_lit.end(2) :]
    path.write_text(res, encoding="utf-8", newline="\n")


def main() -> None:
    print("=== Open Android Radar v14.2 Universal Setup ===")

    # 1. config/features.json (optional)
    fp = ROOT / "config/features.json"
    if fp.exists():
        ff = json.loads(fp.read_text(encoding="utf-8"))
        ff["version"] = "14.2.0"
        ff.setdefault("flags", {})["observatory"] = True
        ff["flags"]["local_apk_inspector"] = True
        fp.write_text(json.dumps(ff, indent=2) + "\n", encoding="utf-8", newline="\n")
        print("  [OK] config/features.json")

    # 2. schemas/apps.schema.json (optional)
    sp = ROOT / "schemas/apps.schema.json"
    if sp.exists():
        sc = json.loads(sp.read_text(encoding="utf-8"))
        sc.setdefault("properties", {})["observatory_url"] = {"type": "string"}
        sc["properties"]["inspect_url"] = {"type": "string"}
        sp.write_text(json.dumps(sc, ensure_ascii=False, indent=2) + "\n", encoding="utf-8", newline="\n")
        print("  [OK] schemas/apps.schema.json")

    # 3. main.go (supports BOTH v12 and v13!)
    mp = ROOT / "main.go"
    if mp.exists():
        mg = mp.read_text(encoding="utf-8")
        mg = re.sub(r'engineVersion\s*=\s*"go-radar/1[23]\.\d+"', 'engineVersion      = "go-radar/14.2"', mg)

        # Add ObservatoryURL & InspectURL to RadarOutput struct (anchor on FeedURL which exists in v12 & v13)
        if "ObservatoryURL" not in mg:
            mg = re.sub(
                r'(\tFeedURL\s+string\s+`json:"feed_url"`)',
                r'\1\n\tObservatoryURL   string             `json:"observatory_url,omitempty"`\n\tInspectURL       string             `json:"inspect_url,omitempty"`',
                mg,
                count=1,
            )

        # Call generateObservatory & generateInspectPages right before `out := RadarOutput{`
        if "generateObservatory(" not in mg:
            mg = replace_once(
                mg,
                "\tout := RadarOutput{",
                "\tobservatoryURL := generateObservatory(items, outCats, stats, now, true)\n\tinspectURL := generateInspectPages(true)\n\tout := RadarOutput{",
                marker="generateObservatory(",
            )

        # Populate ObservatoryURL & InspectURL in RadarOutput literal
        if "ObservatoryURL:" not in mg:
            mg = re.sub(
                r'(\t\tFeedURL:\s*siteURL \+ feedFile,)',
                r'\1\n\t\tObservatoryURL:   observatoryURL,\n\t\tInspectURL:       inspectURL,',
                mg,
                count=1,
            )
        mp.write_text(mg, encoding="utf-8", newline="\n")
        print("  [OK] main.go")

    # 4. static_gen.go (sitemap + EN footer)
    sgp = ROOT / "static_gen.go"
    if sgp.exists():
        sg = sgp.read_text(encoding="utf-8")
        sg = replace_once(
            sg,
            '{Loc: siteURL + staticAltDir + "/", LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.85", Links: pair(siteURL+staticAltDir+"/", siteURL+staticENDir+"/"+staticAltDir+"/")},',
            '{Loc: siteURL + staticAltDir + "/", LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.85", Links: pair(siteURL+staticAltDir+"/", siteURL+staticENDir+"/"+staticAltDir+"/")},\n\t\t{Loc: siteURL + observatoryDir + "/", LastMod: todayStr, ChangeFreq: "daily", Priority: "0.9", Links: pair(siteURL+observatoryDir+"/", siteURL+staticENDir+"/"+observatoryDir+"/")},\n\t\t{Loc: siteURL + staticENDir + "/" + observatoryDir + "/", LastMod: todayStr, ChangeFreq: "daily", Priority: "0.9", Links: pair(siteURL+observatoryDir+"/", siteURL+staticENDir+"/"+observatoryDir+"/")},\n\t\t{Loc: siteURL + inspectDir + "/", LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.85", Links: pair(siteURL+inspectDir+"/", siteURL+staticENDir+"/"+inspectDir+"/")},\n\t\t{Loc: siteURL + staticENDir + "/" + inspectDir + "/", LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.85", Links: pair(siteURL+inspectDir+"/", siteURL+staticENDir+"/"+inspectDir+"/")},',
            marker="observatoryDir",
        )
        sgp.write_text(sg, encoding="utf-8", newline="\n")
        print("  [OK] static_gen.go")

    # 5. index.html (links to /observatory/ and /inspect/)
    ip = ROOT / "index.html"
    if ip.exists():
        idx = ip.read_text(encoding="utf-8")
        idx = replace_once(
            idx,
            '<button type="button" data-proxy-click="info-open-btn">صحة المحرك</button>',
            '<a href="./observatory/">المرصد الإحصائي</a>\n          <a href="./inspect/">فاحص APK</a>\n          <button type="button" data-proxy-click="info-open-btn">صحة المحرك</button>',
            marker='<a href="./observatory/">المرصد الإحصائي</a>',
        )
        if "./observatory/" not in idx and '<footer class="site-footer">' in idx:
            idx = idx.replace(
                '<footer class="site-footer">',
                '<footer class="site-footer">\n        <a href="./observatory/">مرصد المصادر المفتوحة 2.0</a> •\n        <a href="./inspect/">فاحص APK المحلي</a> •',
                1,
            )
        ip.write_text(idx, encoding="utf-8", newline="\n")
        print("  [OK] index.html")

    # 6. sw.js (bypass /observatory/ and /inspect/)
    swp = ROOT / "sw.js"
    if swp.exists():
        sw = swp.read_text(encoding="utf-8")
        sw = re.sub(r'const SW_VERSION = "v\d+";', 'const SW_VERSION = "v16";', sw, count=1)
        if '"/observatory/"' not in sw:
            sw = replace_once(
                sw,
                'url.pathname.includes("/alternatives/")',
                'url.pathname.includes("/observatory/") || url.pathname.endsWith("/observatory") ||\n    url.pathname.includes("/inspect/") || url.pathname.endsWith("/inspect") ||\n    url.pathname.includes("/alternatives/")',
                marker='"/observatory/"',
            )
        swp.write_text(sw, encoding="utf-8", newline="\n")
        print("  [OK] sw.js")

    # 7. .github/workflows/go.yml (deploy observatory.css, observatory/, inspect/ on BOTH v12 & v13!)
    gyp = ROOT / ".github/workflows/go.yml"
    if gyp.exists():
        gy = gyp.read_text(encoding="utf-8")
        if "observatory.css" not in gy:
            gy = gy.replace("style.css ", "style.css observatory.css ")
        if "observatory inspect" not in gy:
            gy = re.sub(
                r"(for d in [^;]+?)(;)",
                r"\1 observatory inspect\2",
                gy,
                count=1,
            )
        gyp.write_text(gy, encoding="utf-8", newline="\n")
        print("  [OK] .github/workflows/go.yml")

    # 8. Format all Go files cleanly
    go_count = 0
    for gp in sorted(ROOT.glob("*.go")):
        fix_go_formatting(gp)
        go_count += 1
    print(f"  [OK] Formatted {go_count} Go files cleanly.")
    print("=== DONE! Now open GitHub Desktop -> Commit -> Push origin! ===")


if __name__ == "__main__":
    main()
