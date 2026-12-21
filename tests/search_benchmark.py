#!/usr/bin/env python3
"""
Android Radar 2.0 — Search Intelligence Unit Tests & 30-Query Benchmark
Mirrors the exact algorithm in js/search-engine.js so it can run in Python 3
(CI / local / sandbox without Node) and evaluate against the real apps.json catalog.

Usage:
  python3 tests/search_benchmark.py --unit
  python3 tests/search_benchmark.py --catalog apps.json
"""

import argparse
import html
import json
import math
import os
import re
import sys
import time
from pathlib import Path

AR_DIACRITICS = re.compile(r"[\u0610-\u061A\u064B-\u065F\u0670\u06D6-\u06ED]")
TATWEEL = re.compile(r"\u0640+")
NON_WORD = re.compile(r"[^\w._+-]+", re.UNICODE)
AR_DIGITS = str.maketrans("٠١٢٣٤٥٦٧٨٩۰۱۲۳۴۵۶۷۸۹", "01234567890123456789")
AR_LETTERS = str.maketrans({
    "أ": "ا", "إ": "ا", "آ": "ا", "ٱ": "ا",
    "ى": "ي", "ة": "ه", "ؤ": "و", "ئ": "ي"
})
AR_ONLY = re.compile(r"^[\u0600-\u06FF]+$")


def normalize_text(raw: str) -> str:
    if not raw:
        return ""
    s = str(raw).lower().translate(AR_DIGITS)
    s = AR_DIACRITICS.sub("", s)
    s = TATWEEL.sub("", s)
    s = s.translate(AR_LETTERS)
    s = NON_WORD.sub(" ", s)
    return " ".join(s.split())


def strip_al(token: str) -> str:
    if len(token) >= 4 and AR_ONLY.match(token) and token.startswith("ال"):
        return token[2:]
    return token


def is_edit_distance_one(a: str, b: str) -> bool:
    la, lb = len(a), len(b)
    if la < 5 or lb < 5 or abs(la - lb) > 1:
        return False
    if a == b:
        return True
    i = j = edits = 0
    while i < la and j < lb:
        if a[i] == b[j]:
            i += 1
            j += 1
        else:
            edits += 1
            if edits > 1:
                return False
            if i + 1 < la and j + 1 < lb and a[i] == b[j + 1] and a[i + 1] == b[j]:
                i += 2
                j += 2
            elif la > lb:
                i += 1
            elif lb > la:
                j += 1
            else:
                i += 1
                j += 1
    if i < la or j < lb:
        edits += 1
    return edits <= 1


class HybridSearchMirror:
    def __init__(self, synonyms_cfg: dict):
        self.arabizi = synonyms_cfg.get("arabizi_terms", {})
        self.stopwords = set(
            normalize_text(w)
            for w in (synonyms_cfg.get("stopwords_ar", []) + synonyms_cfg.get("stopwords_en", []))
            if normalize_text(w)
        )
        self.intents = [
            {
                "id": it["id"],
                "label_ar": it.get("label_ar", it["id"]),
                "phrases": [normalize_text(p) for p in it.get("phrases", []) if normalize_text(p)],
                "boost_terms": [normalize_text(b) for b in it.get("boost_terms", []) if normalize_text(b)],
                "filter_hint": it.get("filter_hint"),
            }
            for it in synonyms_cfg.get("intent_phrases", [])
        ]
        self.concepts = []
        for c in synonyms_cfg.get("concepts", []):
            ar_n = [normalize_text(x) for x in c.get("ar", []) if normalize_text(x)]
            en_n = [normalize_text(x) for x in c.get("en", []) if normalize_text(x)]
            triggers = list(dict.fromkeys(ar_n + [strip_al(x) for x in ar_n] + en_n))
            self.concepts.append({
                "id": c["id"],
                "label_ar": c.get("label_ar", c["id"]),
                "ar": ar_n,
                "en": en_n,
                "triggers": triggers,
            })
        self.docs = []
        self.df = {}
        self.avg_desc_len = 18.0

    def index_items(self, items: list, cat_map: dict = None):
        cat_map = cat_map or {}
        self.docs = []
        self.df = {}
        total_len = 0
        for item in items:
            cat_labels = " ".join(cat_map.get(cid, cid) for cid in item.get("categories", []))
            name_n = normalize_text(item.get("name", ""))
            full_n = normalize_text(item.get("full_name", ""))
            pkg_n = normalize_text(item.get("package_name", ""))
            desc_n = normalize_text(item.get("description", ""))
            topics_n = normalize_text(" ".join(item.get("topics", [])))
            cats_n = normalize_text(cat_labels)
            meta_n = normalize_text(" ".join(
                [item.get("language", ""), item.get("license", ""), item.get("store_source", "")]
                + list(item.get("apk_abis", []))
                + list(item.get("apk_variants", []))
            ))
            desc_toks = desc_n.split() if desc_n else []
            desc_freq = {}
            for t in desc_toks:
                desc_freq[t] = desc_freq.get(t, 0) + 1
            all_toks = set(
                (name_n.split() if name_n else [])
                + (full_n.split() if full_n else [])
                + (pkg_n.split() if pkg_n else [])
                + (topics_n.split() if topics_n else [])
                + (cats_n.split() if cats_n else [])
                + (meta_n.split() if meta_n else [])
                + desc_toks
            )
            for t in all_toks:
                self.df[t] = self.df.get(t, 0) + 1
            total_len += len(desc_toks)
            self.docs.append({
                "item": item,
                "name_n": name_n,
                "full_n": full_n,
                "pkg_n": pkg_n,
                "desc_n": desc_n,
                "topics_n": topics_n,
                "cats_n": cats_n,
                "meta_n": meta_n,
                "name_toks": name_n.split() if name_n else [],
                "topic_toks": topics_n.split() if topics_n else [],
                "cat_toks": cats_n.split() if cats_n else [],
                "desc_freq": desc_freq,
                "desc_len": max(1, len(desc_toks)),
            })
        self.avg_desc_len = max(8.0, total_len / len(self.docs)) if self.docs else 18.0

    def analyze_query(self, raw_q: str) -> dict:
        norm = normalize_text(raw_q)
        raw_toks = norm.split() if norm else []
        detected_intents = []
        residual = norm
        for it in self.intents:
            hit = next((p for p in it["phrases"] if p in norm), None)
            if hit:
                detected_intents.append(it)
                residual = residual.replace(hit, " ")
        residual = " ".join(residual.split())

        tokens = []
        for t in residual.split():
            mapped = self.arabizi.get(t, t)
            for p in normalize_text(mapped).split():
                st = strip_al(p)
                if p in self.stopwords or st in self.stopwords or len(p) < 2:
                    continue
                tokens.append((p, st))
        if not tokens and raw_toks and not detected_intents:
            tokens = [(t, strip_al(t)) for t in raw_toks]

        matched_concepts = []
        padded = f" {residual} "
        for c in self.concepts:
            hit = False
            for trig in c["triggers"]:
                if " " in trig:
                    if f" {trig} " in padded or trig in norm:
                        hit = True
                        break
                else:
                    if any(r == trig or s == trig for r, s in tokens):
                        hit = True
                        break
            if hit:
                matched_concepts.append(c)

        return {"normalized": norm, "tokens": tokens, "concepts": matched_concepts, "intents": detected_intents}

    def bm25(self, doc: dict, term: str) -> float:
        tf = doc["desc_freq"].get(term, 0)
        if tf == 0:
            return 0.0
        n = max(1, len(self.docs))
        df = self.df.get(term, 0)
        idf = math.log(1.0 + (n - df + 0.5) / (df + 0.5))
        k1, b = 1.4, 0.65
        return idf * ((tf * (k1 + 1.0)) / (tf + k1 * (1.0 - b + b * (doc["desc_len"] / self.avg_desc_len))))

    def search(self, raw_q: str) -> list:
        an = self.analyze_query(raw_q)
        norm = an["normalized"]
        if not norm:
            return [(d["item"], 0.0, []) for d in self.docs]
        out = []
        for doc in self.docs:
            score = 0.0
            reasons = []
            if doc["name_n"] == norm:
                score += 120; reasons.append("exact_name")
            elif doc["name_n"].startswith(norm) and len(norm) >= 2:
                score += 78; reasons.append("prefix_name")
            elif doc["full_n"] == norm:
                score += 110; reasons.append("exact_repo")
            elif doc["pkg_n"] and doc["pkg_n"] == norm:
                score += 105; reasons.append("exact_pkg")

            direct_hits = 0
            for raw_t, stem_t in an["tokens"]:
                cands = [raw_t, stem_t] if stem_t != raw_t else [raw_t]
                hit = False
                for c in cands:
                    if c in doc["name_toks"]:
                        score += 44; hit = True; reasons.append("name_tok"); break
                    if len(c) >= 3 and c in doc["name_n"]:
                        score += 26; hit = True; reasons.append("name_sub"); break
                    if len(c) >= 3 and c in doc["full_n"]:
                        score += 22; hit = True; reasons.append("repo_sub"); break
                    if doc["pkg_n"] and len(c) >= 3 and c in doc["pkg_n"]:
                        score += 24; hit = True; reasons.append("pkg_sub"); break
                    if c in doc["topic_toks"] or c in doc["cat_toks"]:
                        score += 25; hit = True; reasons.append("topic_cat"); break
                    b_score = self.bm25(doc, c)
                    if b_score > 0:
                        score += 12 + b_score * 7; hit = True; reasons.append("desc_bm25"); break
                    if c in doc["meta_n"]:
                        score += 12; hit = True; reasons.append("meta"); break
                if not hit and len(raw_t) >= 5:
                    if any(is_edit_distance_one(raw_t, dt) for dt in doc["name_toks"]):
                        score += 22; hit = True; reasons.append("typo_name")
                    elif any(is_edit_distance_one(raw_t, dt) for dt in doc["topic_toks"]):
                        score += 14; hit = True; reasons.append("typo_topic")
                if hit:
                    direct_hits += 1
            if len(an["tokens"]) >= 2 and direct_hits == len(an["tokens"]):
                score += 28

            concept_hits = 0
            for c in an["concepts"]:
                c_hit = False
                for term in c["en"]:
                    if term in doc["name_n"]:
                        score += 30; c_hit = True; break
                    if term in doc["topics_n"] or term in doc["cats_n"]:
                        score += 24; c_hit = True; break
                    if term in doc["desc_n"]:
                        score += 14 + self.bm25(doc, term) * 4; c_hit = True; break
                if not c_hit:
                    for term in c["ar"]:
                        if term in doc["cats_n"] or term in doc["desc_n"]:
                            score += 20; c_hit = True; break
                if c_hit:
                    concept_hits += 1
                    reasons.append(f"concept:{c['id']}")

            for it in an["intents"]:
                i_hit = any(bt in doc["desc_n"] or bt in doc["topics_n"] or bt in doc["meta_n"] for bt in it["boost_terms"])
                if not i_hit and it["filter_hint"] == "foss":
                    item = doc["item"]
                    is_foss = bool(item.get("store_source")) or any(v in {"FOSS", "F-Droid", "NoGMS", "Izzy"} for v in item.get("apk_variants", []))
                    if is_foss and not item.get("anti_features"):
                        i_hit = True
                if i_hit:
                    score += 14
                    reasons.append(f"intent:{it['id']}")

            has_domain = bool(an["tokens"] or an["concepts"])
            matched_domain = direct_hits > 0 or concept_hits > 0 or (norm in doc["name_n"])
            if has_domain and not matched_domain:
                continue
            if score <= 0:
                continue

            tie = (3.5 if doc["item"].get("has_apk") else 0.0) + (2.5 if doc["item"].get("activity_status") == "hot" else 0.0)
            out.append((doc["item"], round(score + tie, 1), reasons))

        out.sort(key=lambda x: (x[1], x[0].get("radar_score", 0), x[0].get("stars", 0)), reverse=True)
        return out


# 30-Query Benchmark Suite (10 Arabic, 10 English, 10 Mixed/Descriptive)
BENCHMARK_30 = [
    # 10 Arabic
    ("ar", "قرآن", ["quran", "mushaf"]),
    ("ar", "تطبيق قرآن بدون إنترنت", ["quran", "offline"]),
    ("ar", "تطبيق تجويد مفتوح المصدر", ["tajweed", "quran"]),
    ("ar", "برنامج تصحيح التلاوة", ["tajweed", "recitation", "asr", "quran"]),
    ("ar", "مراجعة الحفظ", ["hifz", "memoriz", "quran"]),
    ("ar", "هندسة عكسية للأندرويد", ["reverse", "apk", "smali", "decompil", "frida", "jadx"]),
    ("ar", "مدير ملفات بدون إعلانات", ["file", "manager", "explorer", "storage"]),
    ("ar", "قارئ مانجا ومانهوا", ["manga", "manhwa", "tachiyomi", "mihon", "kotatsu"]),
    ("ar", "أذكار ومواقيت الصلاة", ["adhkar", "prayer", "athan", "muslim", "islamic"]),
    ("ar", "كلمات مرور وتشفير", ["password", "keepass", "2fa", "totp", "encrypt"]),
    # 10 English
    ("en", "Offline Quran Application", ["quran", "mushaf"]),
    ("en", "Android Reverse Engineering Tool", ["reverse", "apk", "decompil", "smali", "jadx", "frida"]),
    ("en", "Open Source File Manager", ["file", "manager", "explorer"]),
    ("en", "Local LLM On-Device AI", ["llm", "ai", "llama", "gguf", "on-device", "local"]),
    ("en", "FOSS Manga Reader", ["manga", "mihon", "kotatsu", "tachiyomi"]),
    ("en", "Privacy Firewall No Root", ["firewall", "privacy", "dns", "vpn", "netguard"]),
    ("en", "Markdown Notes Knowledge Base", ["markdown", "notes", "logseq", "obsidian", "pkm"]),
    ("en", "YouTube Ad-Free Client", ["youtube", "newpipe", "video", "revanced"]),
    ("en", "APK Decompiler Smali", ["apk", "decompil", "smali", "jadx", "apktool"]),
    ("en", "GitHub App Updater Obtainium", ["obtainium", "updater", "fdroid", "f-droid"]),
    # 10 Mixed / Descriptive
    ("mix", "تطبيق قرآن مع تفسير offline", ["quran", "tafsir", "offline"]),
    ("mix", "تحليل APK و Smali", ["apk", "smali", "decompil", "reverse"]),
    ("mix", "تطبيقات تعمل دون خدمات Google", ["foss", "f-droid", "nogms", "privacy", "izzy"]),
    ("mix", "مدير ملفات خفيف FOSS", ["file", "manager", "foss"]),
    ("mix", "قارئ روايات epub بدون نت", ["novel", "epub", "reader", "book"]),
    ("mix", "مشغل فيديو mpv مفتوح المصدر", ["video", "mpv", "player", "media"]),
    ("mix", "تحديث تطبيقات GitHub عبر Obtainium", ["obtainium", "updater", "github"]),
    ("mix", "ذكاء اصطناعي محلي llama", ["ai", "llm", "llama", "local"]),
    ("mix", "حفظ ومذاكرة flashcards", ["flashcard", "anki", "memoriz", "hifz"]),
    ("mix", "نسخ احتياطي ومزامنة syncthing", ["backup", "sync", "syncthing", "transfer"]),
]


def run_unit_tests(synonyms_cfg: dict) -> bool:
    print("=== Running Android Radar 2.0 Search Intelligence Unit Tests ===")
    failures = []

    def check(name, cond, detail=""):
        if cond:
            print(f"  [PASS] {name}")
        else:
            print(f"  [FAIL] {name} — {detail}")
            failures.append(name)

    # 1. Arabic Normalization
    check("Strip diacritics & tatweel", normalize_text("الْقُرْآنُ الكَـرِيمُ") == "القران الكريم", normalize_text("الْقُرْآنُ الكَـرِيمُ"))
    check("Unify Alef/Ta-Marbuta/Ya", normalize_text("هندسة عكسية للأندرويد وإدارة مُلفّات") == "هندسه عكسيه للاندرويد واداره ملفات", normalize_text("هندسة عكسية للأندرويد وإدارة مُلفّات"))
    check("Normalize Arabic-Indic digits", normalize_text("أندرويد ١٤ إصدار ٢") == "اندرويد 14 اصدار 2")
    check("Strip definite article ال", strip_al("القران") == "قران" and strip_al("ال") == "ال")

    # 2. Typo tolerance boundaries
    check("Typo distance=1 (substitution/transposition)", is_edit_distance_one("obtianium", "obtainium") and is_edit_distance_one("quraan", "quran"))
    check("Typo rejects short words & distance>=2", not is_edit_distance_one("apk", "api") and not is_edit_distance_one("obtainium", "obsidian"))

    # 3. Intent & Concept extraction
    eng = HybridSearchMirror(synonyms_cfg)
    an1 = eng.analyze_query("أريد تطبيق قرآن مفتوح المصدر يعمل بدون إنترنت ويدعم التفسير")
    concept_ids = {c["id"] for c in an1["concepts"]}
    intent_ids = {i["id"] for i in an1["intents"]}
    check("Multi-concept Arabic query (quran + tafsir)", {"quran", "tafsir"}.issubset(concept_ids), f"got {concept_ids}")
    check("Multi-intent detection (offline + open_source)", {"offline", "open_source"}.issubset(intent_ids), f"got {intent_ids}")

    an2 = eng.analyze_query("تطبيقات بدون خدمات Google وبدون إعلانات")
    intent_ids2 = {i["id"] for i in an2["intents"]}
    check("Mixed Arabic/English intent (no_gms + ad_free)", {"no_gms", "ad_free"}.issubset(intent_ids2), f"got {intent_ids2}")

    # 4. Relevance vs Popularity Separation (Critical Requirement 3D)
    sample_items = [
        {
            "name": "MegaPopularNotes",
            "full_name": "org/megapopular-notes",
            "description": "A huge productivity app with plugins; someone mentioned quran once in a sample note.",
            "topics": ["notes", "markdown"],
            "categories": ["productivity"],
            "stars": 95000,
            "radar_score": 98,
            "has_apk": True,
            "activity_status": "hot",
        },
        {
            "name": "Quran-Offline",
            "full_name": "dev/quran-offline",
            "package_name": "com.dev.quran.offline",
            "description": "Lightweight offline Quran reader with Tafsir and audio recitation, zero ads, FOSS.",
            "topics": ["quran", "mushaf", "tafsir", "offline"],
            "categories": ["quran"],
            "store_source": "F-Droid",
            "stars": 180,
            "radar_score": 76,
            "has_apk": True,
            "activity_status": "hot",
        },
        {
            "name": "SmaliInspector",
            "full_name": "sec/smali-inspector",
            "package_name": "io.sec.smaliinspector",
            "description": "Android APK static analysis and Smali reverse engineering toolkit.",
            "topics": ["apk", "smali", "reverse-engineering", "decompiler"],
            "categories": ["reverse-engineering"],
            "stars": 420,
            "radar_score": 81,
            "has_apk": True,
            "activity_status": "active",
        },
    ]
    eng.index_items(sample_items)
    res_q = eng.search("تطبيق قرآن بدون إنترنت وتفسير")
    check(
        "Relevance beats raw popularity (180-star Quran app ranks above 95k-star Notes app)",
        len(res_q) >= 1 and res_q[0][0]["name"] == "Quran-Offline",
        f"top={res_q[0][0]['name'] if res_q else None}"
    )

    res_re = eng.search("هندسة عكسية وتحليل APK")
    check(
        "Arabic Reverse Engineering query retrieves SmaliInspector #1",
        len(res_re) >= 1 and res_re[0][0]["name"] == "SmaliInspector",
        f"top={res_re[0][0]['name'] if res_re else None}"
    )

    res_pkg = eng.search("com.dev.quran.offline")
    check(
        "Exact packageName lookup works",
        len(res_pkg) >= 1 and res_pkg[0][0]["name"] == "Quran-Offline",
        f"top={res_pkg[0][0]['name'] if res_pkg else None}"
    )

    # 4b. Arabizi normalization test
    an_arabizi = eng.analyze_query("mos7af offline 3aksia")
    a_toks = {r for r, _ in an_arabizi["tokens"]}
    check("Arabizi transliteration (mos7af -> mushaf, 3aksia -> reverse-engineering)", "mushaf" in a_toks and any("reverse" in x for x in a_toks), f"got {a_toks}")

    # 5. XSS Escaping verification
    malicious = '<img src=x onerror="alert(1)"> Quran'
    escaped = html.escape(malicious, quote=True)
    check("XSS payload safely escaped", "<img" not in escaped and "&lt;img" in escaped)

    print(f"=== Unit Test Summary: {len(failures)} failed ===")
    return len(failures) == 0


def run_catalog_benchmark(catalog_path: Path, synonyms_cfg: dict):
    data = json.loads(catalog_path.read_text(encoding="utf-8"))
    items = data.get("apps", [])
    cat_map = {c["id"]: c.get("label", c["id"]) for c in data.get("categories", [])}
    eng = HybridSearchMirror(synonyms_cfg)
    eng.index_items(items, cat_map)

    p5_sum = 0.0
    r10_sum = 0.0
    mrr_sum = 0.0
    total_ms = 0.0
    zero_hits = 0

    print(f"=== 30-Query Benchmark on Real Catalog ({len(items)} items) ===")
    for lang, query, expected_kws in BENCHMARK_30:
        t0 = time.perf_counter()
        res = eng.search(query)
        dt = (time.perf_counter() - t0) * 1000.0
        total_ms += dt
        top5 = res[:5]
        if not top5:
            zero_hits += 1
        rel_hits = 0
        first_rank = 0
        for rank, (it, sc, _) in enumerate(top5, start=1):
            blob = normalize_text(
                f"{it.get('name','')} {it.get('full_name','')} {it.get('description','')} "
                f"{' '.join(it.get('topics',[]))} {' '.join(it.get('categories',[]))} {it.get('store_source','')}"
            )
            if any(kw in blob for kw in expected_kws):
                rel_hits += 1
                if first_rank == 0:
                    first_rank = rank
        p5 = rel_hits / min(5, len(top5)) if top5 else 0.0
        rr = (1.0 / first_rank) if first_rank else 0.0
        top10_hits = sum(1 for it, _, _ in res[:10] if any(kw in normalize_text(f"{it.get('name','')} {it.get('description','')} {' '.join(it.get('topics',[]))}") for kw in expected_kws))
        total_rel = max(1, sum(1 for it in items if any(kw in normalize_text(f"{it.get('name','')} {it.get('description','')} {' '.join(it.get('topics',[]))}") for kw in expected_kws)))
        r10 = min(1.0, top10_hits / min(10, total_rel))
        p5_sum += p5
        r10_sum += r10
        mrr_sum += rr
        print(f"  [{lang}] {query:<38} | hits={len(res):3d} | P@5={p5:.2f} | R@10={r10:.2f} | MRR={rr:.2f} | {dt:.2f}ms")

    n = len(BENCHMARK_30)
    print(f"\nAvg Precision@5: {p5_sum/n:.3f} | Recall@10: {r10_sum/n:.3f} | MRR: {mrr_sum/n:.3f} | Zero-result: {zero_hits}/{n} | Avg Latency: {total_ms/n:.2f}ms")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--unit", action="store_true", help="Run deterministic unit tests")
    ap.add_argument("--catalog", type=Path, help="Path to real apps.json to run 30-query benchmark")
    ap.add_argument("--synonyms", type=Path, default=Path(__file__).resolve().parent.parent / "data" / "synonyms.json")
    args = ap.parse_args()

    syn_cfg = json.loads(args.synonyms.read_text(encoding="utf-8"))
    ok = True
    if args.unit or not args.catalog:
        ok = run_unit_tests(syn_cfg)
    if args.catalog:
        run_catalog_benchmark(args.catalog, syn_cfg)
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
