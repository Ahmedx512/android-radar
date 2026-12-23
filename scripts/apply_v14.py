#!/usr/bin/env python3
"""
Idempotent Open Android Radar v13 -> v14.0 Upgrader + Canonical gofmt Fixer.
Run from the root of the android-radar repository after unzipping android-radar-14.0-upgrade-pack.zip.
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
    print("=== Applying Open Android Radar v14.0 Upgrade Pack ===")

    fp = ROOT / "config/features.json"
    if fp.exists():
        ff = json.loads(fp.read_text(encoding="utf-8"))
        ff["version"] = "14.0.0"
        ff.setdefault("flags", {})["observatory"] = True
        ff["flags"]["local_apk_inspector"] = True
        fp.write_text(json.dumps(ff, indent=2) + "\n", encoding="utf-8", newline="\n")
        print("  [OK] config/features.json")

    sp = ROOT / "schemas/apps.schema.json"
    if sp.exists():
        sc = json.loads(sp.read_text(encoding="utf-8"))
        sc["description"] = "Formal JSON Schema for Open Android Radar catalog (go-radar/14.0, schema_version 9)."
        sc.setdefault("properties", {})["observatory_url"] = {"type": "string"}
        sc["properties"]["inspect_url"] = {"type": "string"}
        sp.write_text(json.dumps(sc, ensure_ascii=False, indent=2) + "\n", encoding="utf-8", newline="\n")
        print("  [OK] schemas/apps.schema.json")

    mp = ROOT / "main.go"
    if mp.exists():
        mg = mp.read_text(encoding="utf-8")
        mg = mg.replace('engineVersion      = "go-radar/13.0"', 'engineVersion      = "go-radar/14.0"')
        mg = replace_once(
            mg,
            '\tDigestURL        string             `json:"digest_url,omitempty"`',
            '\tDigestURL        string             `json:"digest_url,omitempty"`\n\tObservatoryURL   string             `json:"observatory_url,omitempty"`\n\tInspectURL       string             `json:"inspect_url,omitempty"`',
            marker="ObservatoryURL",
        )
        mg = replace_once(
            mg,
            '\tstaticPages, alternativePages, obtainiumPacks, genErr := generateStaticSiteAndPacks(items, outCats, altsCfg, preStats, aotw, digestURL, now)',
            '\tobservatoryURL := generateObservatory(items, outCats, preStats, now, flags.Enabled("observatory"))\n\tinspectURL := generateInspectPages(flags.Enabled("local_apk_inspector"))\n\tstaticPages, alternativePages, obtainiumPacks, genErr := generateStaticSiteAndPacks(items, outCats, altsCfg, preStats, aotw, digestURL, now)',
            marker="generateObservatory(",
        )
        mg = replace_once(
            mg,
            "\t\tDigestURL:        digestURL,",
            "\t\tDigestURL:        digestURL,\n\t\tObservatoryURL:   observatoryURL,\n\t\tInspectURL:       inspectURL,",
            marker="ObservatoryURL:",
        )
        mp.write_text(mg, encoding="utf-8", newline="\n")
        print("  [OK] main.go")

    sgp = ROOT / "static_gen.go"
    if sgp.exists():
        sg = sgp.read_text(encoding="utf-8")
        sg = replace_once(
            sg,
            '{Loc: siteURL + staticAltDir + "/", LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.85", Links: pair(siteURL+staticAltDir+"/", siteURL+staticENDir+"/"+staticAltDir+"/")},',
            '{Loc: siteURL + staticAltDir + "/", LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.85", Links: pair(siteURL+staticAltDir+"/", siteURL+staticENDir+"/"+staticAltDir+"/")},\n\t\t{Loc: siteURL + observatoryDir + "/", LastMod: todayStr, ChangeFreq: "daily", Priority: "0.9", Links: pair(siteURL+observatoryDir+"/", siteURL+staticENDir+"/"+observatoryDir+"/")},\n\t\t{Loc: siteURL + staticENDir + "/" + observatoryDir + "/", LastMod: todayStr, ChangeFreq: "daily", Priority: "0.9", Links: pair(siteURL+observatoryDir+"/", siteURL+staticENDir+"/"+observatoryDir+"/")},\n\t\t{Loc: siteURL + inspectDir + "/", LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.85", Links: pair(siteURL+inspectDir+"/", siteURL+staticENDir+"/"+inspectDir+"/")},\n\t\t{Loc: siteURL + staticENDir + "/" + inspectDir + "/", LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.85", Links: pair(siteURL+inspectDir+"/", siteURL+staticENDir+"/"+inspectDir+"/")},',
            marker="observatoryDir",
        )
        sg = replace_once(
            sg,
            '<a href="../digest/">Digest</a> • <a href="../status.json">Status</a>',
            '<a href="./observatory/">Observatory</a> • <a href="./inspect/">APK Lab</a> • <a href="../digest/">Digest</a> • <a href="../status.json">Status</a>',
            marker="./observatory/",
        )
        sgp.write_text(sg, encoding="utf-8", newline="\n")
        print("  [OK] static_gen.go")

    ip = ROOT / "index.html"
    if ip.exists():
        idx = ip.read_text(encoding="utf-8")
        idx = idx.replace("?v=13", "?v=14").replace("go-radar/13.0", "go-radar/14.0")
        idx = idx.replace("Go 13.0 + Score 4.0 + Static API v1", "Go 14.0 + Observatory 2.0 + Local APK Lab")
        idx = replace_once(
            idx,
            '<button type="button" data-proxy-click="info-open-btn">صحة المحرك</button>',
            '<a href="./observatory/">المرصد الإحصائي</a>\n          <a href="./inspect/">فاحص APK</a>\n          <button type="button" data-proxy-click="info-open-btn">صحة المحرك</button>',
            marker='<a href="./observatory/">المرصد الإحصائي</a>',
        )
        idx = replace_once(
            idx,
            '<a href="./digest/">النشرة الأسبوعية</a> •',
            '<a href="./observatory/">مرصد المصادر المفتوحة</a> •\n        <a href="./inspect/">فاحص APK المحلي</a> •\n        <a href="./digest/">النشرة الأسبوعية</a> •',
            marker="مرصد المصادر المفتوحة",
        )
        idx = replace_once(
            idx,
            '<a class="chip-action" href="./digest/" id="digest-home-link">النشرة الأسبوعية</a>',
            '<div style="display:flex;gap:8px;flex-wrap:wrap"><a class="chip-action" href="./observatory/">المرصد الإحصائي 2.0</a><a class="chip-action" href="./inspect/">فاحص APK المحلي</a><a class="chip-action" href="./digest/" id="digest-home-link">النشرة الأسبوعية</a></div>',
            marker="المرصد الإحصائي 2.0",
        )
        ip.write_text(idx, encoding="utf-8", newline="\n")
        print("  [OK] index.html")

    swp = ROOT / "sw.js"
    if swp.exists():
        sw = swp.read_text(encoding="utf-8")
        sw = sw.replace('const SW_VERSION = "v14";', 'const SW_VERSION = "v15";').replace("?v=13", "?v=14")
        sw = replace_once(
            sw,
            'url.pathname.includes("/digest/") || url.pathname.includes("/badge/") ||',
            'url.pathname.includes("/observatory/") || url.pathname.endsWith("/observatory") ||\n    url.pathname.includes("/inspect/") || url.pathname.endsWith("/inspect") ||\n    url.pathname.includes("/digest/") || url.pathname.includes("/badge/") ||',
            marker='"/observatory/"',
        )
        swp.write_text(sw, encoding="utf-8", newline="\n")
        print("  [OK] sw.js")

    vap = ROOT / "tests/validate_artifacts.py"
    if vap.exists():
        va = vap.read_text(encoding="utf-8")
        new_check = (
            '    for png_rel in ("og/site.png", "observatory/og.png"):\n'
            '        pp = Path(png_rel)\n'
            '        if pp.exists():\n'
            '            if pp.read_bytes()[:8] != b"\\x89PNG\\r\\n\\x1a\\n":\n'
            '                fail(f"{png_rel} is not a valid PNG")\n'
            '            print(f"[PASS] {png_rel} valid PNG")\n'
            '\n'
            '    obs_j = Path("observatory/observatory.json")\n'
            '    if obs_j.exists():\n'
            '        od = json.loads(obs_j.read_text(encoding="utf-8"))\n'
            '        if int(od.get("total_projects", 0)) < 10:\n'
            '            fail("observatory.json total_projects too small")\n'
            '        if not od.get("spearman", {}).get("cells") or not od.get("clusters") or not od.get("channel_jsd"):\n'
            '            fail("observatory.json missing scientific analytics")\n'
            '        card_p = Path("observatory/card.svg")\n'
            '        if card_p.exists():\n'
            '            ET.fromstring(card_p.read_text(encoding="utf-8"))\n'
            '        for hp in ("observatory/index.html", "en/observatory/index.html", "inspect/index.html", "en/inspect/index.html"):\n'
            '            if not Path(hp).exists():\n'
            '                fail(f"missing static page: {hp}")\n'
            '        print("[PASS] observatory.json, card.svg, /observatory/ & /inspect/ verified")'
        )
        va = replace_once(
            va,
            '    if og_p.exists():\n        hdr = og_p.read_bytes()[:8]\n        if hdr != b"\\x89PNG\\r\\n\\x1a\\n":\n            fail("og/site.png is not a valid PNG")\n        print("[PASS] og/site.png valid PNG")',
            new_check,
            marker="observatory/observatory.json",
        )
        vap.write_text(va, encoding="utf-8", newline="\n")
        print("  [OK] tests/validate_artifacts.py")

    ftp = ROOT / "tests/frontend.test.mjs"
    if ftp.exists():
        ft = ftp.read_text(encoding="utf-8")
        if "v14 Observatory 2.0" not in ft:
            ft += (
                '\ntest("v14 Observatory 2.0 & Local APK Forensic Lab flags & assets present", () => {\n'
                '  const ff = JSON.parse(fs.readFileSync("config/features.json", "utf8"));\n'
                '  assert.equal(ff.flags.observatory, true);\n'
                '  assert.equal(ff.flags.local_apk_inspector, true);\n'
                '  assert.ok(fs.existsSync("js/observatory.js"));\n'
                '  assert.ok(fs.existsSync("js/apk-inspector.js"));\n'
                '  assert.ok(fs.existsSync("observatory.css"));\n'
                '});\n'
            )
            ftp.write_text(ft, encoding="utf-8", newline="\n")
            print("  [OK] tests/frontend.test.mjs")

    gyp = ROOT / ".github/workflows/go.yml"
    if gyp.exists():
        gy = gyp.read_text(encoding="utf-8")
        gy = gy.replace("radar-cache-v13-", "radar-cache-v14-").replace("go-radar/13.0", "go-radar/14.0")
        gy = replace_once(
            gy,
            '          if [ ! -f history.json ]; then\n            curl -fsSL --max-time 15 "https://ahmedx512.github.io/android-radar/history.json" -o history.json || true\n          fi',
            '          if [ ! -f history.json ]; then\n            curl -fsSL --max-time 15 "https://ahmedx512.github.io/android-radar/history.json" -o history.json || true\n          fi\n          mkdir -p observatory\n          if [ ! -f observatory/history.json ]; then\n            curl -fsSL --max-time 15 "https://ahmedx512.github.io/android-radar/observatory/history.json" -o observatory/history.json || true\n          fi',
            marker="observatory/history.json",
        )
        gy = replace_once(gy, "for f in index.html style.css app.js sw.js", "for f in index.html style.css observatory.css app.js sw.js", marker="observatory.css")
        gy = replace_once(
            gy,
            "for d in js data config docs schemas fonts icons app alternatives en obtainium badge feed digest api og sitemaps;",
            "for d in js data config docs schemas fonts icons app alternatives en obtainium badge feed digest api og sitemaps observatory inspect;",
            marker="observatory inspect;",
        )
        gy = replace_once(gy, 'test -z "$(gofmt -l .)"', 'gofmt -d . && test -z "$(gofmt -l .)"', marker="gofmt -d .")
        gyp.write_text(gy, encoding="utf-8", newline="\n")
        print("  [OK] .github/workflows/go.yml")

    cyp = ROOT / ".github/workflows/ci.yml"
    if cyp.exists():
        cy = cyp.read_text(encoding="utf-8")
        cy = replace_once(cy, 'test -z "$(gofmt -l .)"', 'gofmt -d . && test -z "$(gofmt -l .)"', marker="gofmt -d .")
        cyp.write_text(cy, encoding="utf-8", newline="\n")
        print("  [OK] .github/workflows/ci.yml")

    rmp = ROOT / "README.md"
    if rmp.exists():
        rm = rmp.read_text(encoding="utf-8")
        rm = rm.replace("go-radar/13.0", "go-radar/14.0").replace("go--radar%2F13.0", "go--radar%2F14.0")
        rm = replace_once(
            rm,
            '<a href="https://ahmedx512.github.io/android-radar/digest/">النشرة الأسبوعية</a> •',
            '<a href="https://ahmedx512.github.io/android-radar/observatory/"><strong>المرصد الإحصائي 2.0</strong></a> •\n  <a href="https://ahmedx512.github.io/android-radar/inspect/"><strong>فاحص APK المحلي</strong></a> •\n  <a href="https://ahmedx512.github.io/android-radar/digest/">النشرة الأسبوعية</a> •',
            marker="/observatory/",
        )
        rmp.write_text(rm, encoding="utf-8", newline="\n")
        print("  [OK] README.md")

    go_count = 0
    for gp in sorted(ROOT.glob("*.go")):
        fix_go_formatting(gp)
        go_count += 1
    print(f"  [OK] Formatted {go_count} Go files cleanly.")
    print("=== v14.0 Upgrade Pack Applied Successfully! ===")

if __name__ == "__main__":
    main()
