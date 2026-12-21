/* ==========================================================================
   Android Radar 2.0 — Modular Search Intelligence Engine (js/search-engine.js)
   Zero-dependency, browser-native (RTL/LTR) hybrid retrieval engine:
   - Arabic Normalization (diacritics, tatweel, alef/ya/ta-marbuta/hamza)
   - External Bilingual Synonym & Concept Expansion (data/synonyms.json)
   - Intent Detection (offline, ad-free, no-GMS, FOSS, lightweight)
   - Hybrid BM25 + Multi-Field Relevance Ranking (decoupled from Popularity)
   - Bounded Typo Tolerance (Damerau-Levenshtein <= 1)
   - Explainable Match Reasons + XSS-Safe Highlighting + Autocomplete
   ========================================================================== */

(function (global) {
  "use strict";

  const ARABIC_DIACRITICS_RE = /[\u0610-\u061A\u064B-\u065F\u0670\u06D6-\u06ED]/g;
  const TATWEEL_RE = /\u0640+/g;
  const NON_WORD_RE = /[^\p{L}\p{N}._+-]+/gu;
  const AR_DIGITS = "٠١٢٣٤٥٦٧٨٩";
  const FA_DIGITS = "۰۱۲۳۴۵۶۷۸۹";

  function escapeHtml(s) {
    return String(s ?? "").replace(/[&<>"']/g, (c) => ({
      "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;"
    }[c]));
  }

  function normalizeDigits(str) {
    return str.replace(/[٠-٩۰-۹]/g, (d) => {
      const i1 = AR_DIGITS.indexOf(d);
      if (i1 >= 0) return String(i1);
      const i2 = FA_DIGITS.indexOf(d);
      return i2 >= 0 ? String(i2) : d;
    });
  }

  /**
   * Normalizes Arabic and English text for search matching while never mutating
   * original display fields on repository objects.
   */
  function normalizeText(raw) {
    if (!raw) return "";
    let s = String(raw).toLowerCase();
    s = normalizeDigits(s);
    s = s.replace(ARABIC_DIACRITICS_RE, "");
    s = s.replace(TATWEEL_RE, "");
    s = s
      .replace(/[أإآٱ]/g, "ا")
      .replace(/ى/g, "ي")
      .replace(/ة/g, "ه")
      .replace(/ؤ/g, "و")
      .replace(/ئ/g, "ي");
    s = s.replace(NON_WORD_RE, " ").replace(/\s+/g, " ").trim();
    return s;
  }
  function expandArabiziToken(tok, map) {
    if (!tok || !map) return tok;
    const low = tok.toLowerCase();
    return map[low] || low;
  }

  function stripArabicDefiniteArticle(token) {
    if (!token || token.length < 4) return token;
    if (/^[\u0600-\u06FF]+$/.test(token) && token.startsWith("ال")) {
      return token.slice(2);
    }
    return token;
  }

  function tokenize(raw) {
    const norm = normalizeText(raw);
    if (!norm) return [];
    return norm.split(" ").filter(Boolean);
  }

  /**
   * Bounded Damerau-Levenshtein distance <= 1 for careful typo recovery.
   */
  function isEditDistanceOne(a, b) {
    const la = a.length;
    const lb = b.length;
    if (la < 5 || lb < 5 || Math.abs(la - lb) > 1) return false;
    if (a === b) return true;
    let i = 0;
    let j = 0;
    let edits = 0;
    while (i < la && j < lb) {
      if (a[i] === b[j]) {
        i++; j++;
      } else {
        edits++;
        if (edits > 1) return false;
        // Adjacent transposition (Damerau)
        if (i + 1 < la && j + 1 < lb && a[i] === b[j + 1] && a[i + 1] === b[j]) {
          i += 2; j += 2;
        } else if (la > lb) {
          i++;
        } else if (lb > la) {
          j++;
        } else {
          i++; j++;
        }
      }
    }
    if (i < la || j < lb) edits++;
    return edits <= 1;
  }

  class RadarSearchEngine {
    constructor(synonymConfig) {
      this.config = null;
      this.stopwords = new Set();
      this.concepts = [];
      this.intents = [];
      this.docs = [];
      this.df = new Map();
      this.avgDescLen = 18;
      this.vocab = new Set();
      this.version = "3.0.0-hybrid-bm25-arabizi";
      this.arabiziMap = {};
      this.loadSynonyms(synonymConfig || { concepts: [], intent_phrases: [], stopwords_ar: [], stopwords_en: [] });
    }

    loadSynonyms(cfg) {
      this.config = cfg || {};
      this.arabiziMap = (this.config && typeof this.config.arabizi_terms === "object") ? this.config.arabizi_terms : {};
      this.stopwords = new Set([
        ...(this.config.stopwords_ar || []).map(normalizeText),
        ...(this.config.stopwords_en || []).map(normalizeText)
      ].filter(Boolean));

      this.intents = (this.config.intent_phrases || []).map((intent) => ({
        id: intent.id,
        label_ar: intent.label_ar || intent.id,
        phrases: (intent.phrases || []).map(normalizeText).filter(Boolean),
        boostTerms: (intent.boost_terms || []).map(normalizeText).filter(Boolean),
        filterHint: intent.filter_hint || null
      }));

      this.concepts = (this.config.concepts || []).map((c) => {
        const arNorm = (c.ar || []).map(normalizeText).filter(Boolean);
        const enNorm = (c.en || []).map(normalizeText).filter(Boolean);
        const allTriggers = Array.from(new Set([
          ...arNorm,
          ...arNorm.map(stripArabicDefiniteArticle),
          ...enNorm
        ]));
        return {
          id: c.id,
          label_ar: c.label_ar || c.id,
          ar: arNorm,
          en: enNorm,
          triggers: allTriggers
        };
      });
    }

    indexItems(items, catMap) {
      const list = Array.isArray(items) ? items : [];
      this.docs = [];
      this.df = new Map();
      this.vocab = new Set();
      let totalDescTokens = 0;

      for (const item of list) {
        const catLabels = (item.categories || [])
          .map((cid) => (catMap && catMap.get(cid) ? catMap.get(cid).label : cid))
          .join(" ");
        const nameNorm = normalizeText(item.name || "");
        const fullNorm = normalizeText(item.full_name || "");
        const pkgNorm = normalizeText(item.package_name || "");
        const descNorm = normalizeText(item.description || "");
        const topicsNorm = normalizeText((item.topics || []).join(" "));
        const catsNorm = normalizeText(catLabels);
        const metaNorm = normalizeText([
          item.language || "",
          item.license || "",
          item.store_source || "",
          item.source_forge || "",
          item.scoring_profile || "",
          ...(item.alternative_to || []),
          ...(item.apk_abis || []),
          ...(item.apk_variants || [])
        ].join(" "));

        const descTokens = tokenize(descNorm);
        const descFreq = new Map();
        for (const t of descTokens) {
          descFreq.set(t, (descFreq.get(t) || 0) + 1);
        }

        const allUniqueTokens = new Set([
          ...tokenize(nameNorm),
          ...tokenize(fullNorm),
          ...tokenize(pkgNorm),
          ...tokenize(topicsNorm),
          ...tokenize(catsNorm),
          ...tokenize(metaNorm),
          ...descTokens
        ]);

        for (const t of allUniqueTokens) {
          this.df.set(t, (this.df.get(t) || 0) + 1);
          if (t.length >= 3) this.vocab.add(t);
        }
        totalDescTokens += descTokens.length;

        this.docs.push({
          item,
          nameNorm,
          fullNorm,
          pkgNorm,
          descNorm,
          topicsNorm,
          catsNorm,
          altNorm: normalizeText((item.alternative_to || []).join(" ")),
          metaNorm,
          nameTokens: tokenize(nameNorm),
          topicTokens: tokenize(topicsNorm),
          catTokens: tokenize(catsNorm),
          descFreq,
          descLen: descTokens.length || 1,
          allTokens: allUniqueTokens
        });
      }

      this.avgDescLen = this.docs.length ? Math.max(8, totalDescTokens / this.docs.length) : 18;
    }

    analyzeQuery(rawQuery) {
      const normalized = normalizeText(rawQuery);
      const rawTokens = normalized ? normalized.split(" ").filter(Boolean) : [];
      const detectedIntents = [];
      let residual = normalized;

      for (const intent of this.intents) {
        const hit = intent.phrases.find((p) => normalized.includes(p));
        if (hit) {
          detectedIntents.push(intent);
          residual = residual.replaceAll(hit, " ");
        }
      }
      residual = residual.replace(/\s+/g, " ").trim();

      const meaningfulTokens = [];
      for (const t of (residual ? residual.split(" ") : [])) {
        const mapped = expandArabiziToken(t, this.arabiziMap);
        const normT = mapped !== t ? normalizeText(mapped) : t;
        for (const p of normT.split(" ").filter(Boolean)) {
          const stem = stripArabicDefiniteArticle(p);
          if (this.stopwords.has(p) || this.stopwords.has(stem)) continue;
          if (p.length < 2) continue;
          meaningfulTokens.push({ raw: p, stem });
        }
      }

      // Fallback if user typed only stopwords
      if (!meaningfulTokens.length && rawTokens.length && !detectedIntents.length) {
        for (const t of rawTokens) {
          meaningfulTokens.push({ raw: t, stem: stripArabicDefiniteArticle(t) });
        }
      }

      // Concept & Synonym expansion
      const matchedConcepts = [];
      const expandedTerms = new Set();
      const searchTextForConcepts = ` ${residual} `;
      for (const concept of this.concepts) {
        let hit = false;
        for (const trig of concept.triggers) {
          if (trig.includes(" ")) {
            if (searchTextForConcepts.includes(` ${trig} `) || normalized.includes(trig)) {
              hit = true;
              break;
            }
          } else {
            if (meaningfulTokens.some((tok) => tok.raw === trig || tok.stem === trig)) {
              hit = true;
              break;
            }
          }
        }
        if (hit) {
          matchedConcepts.push(concept);
          for (const en of concept.en) expandedTerms.add(en);
          for (const ar of concept.ar) expandedTerms.add(ar);
        }
      }

      for (const intent of detectedIntents) {
        for (const bt of intent.boostTerms) expandedTerms.add(bt);
      }

      return {
        raw: rawQuery,
        normalized,
        tokens: meaningfulTokens,
        concepts: matchedConcepts,
        intents: detectedIntents,
        expandedTerms: Array.from(expandedTerms)
      };
    }

    idf(term) {
      const N = Math.max(1, this.docs.length);
      const df = this.df.get(term) || 0;
      return Math.log(1 + (N - df + 0.5) / (df + 0.5));
    }

    bm25TermScore(doc, term) {
      const tf = doc.descFreq.get(term) || 0;
      if (tf === 0) return 0;
      const k1 = 1.4;
      const b = 0.65;
      const num = tf * (k1 + 1);
      const den = tf + k1 * (1 - b + b * (doc.descLen / this.avgDescLen));
      return this.idf(term) * (num / den);
    }

    /**
     * Scores a single indexed document strictly on query relevance,
     * keeping popularity & project health separate as secondary tie-breakers.
     */
    scoreDoc(doc, analysis) {
      const { normalized, tokens, concepts, intents, expandedTerms } = analysis;
      if (!normalized) return { relevance: 0, matched: true, reasons: [] };

      let score = 0;
      const reasons = [];
      const addReason = (r) => { if (r && !reasons.includes(r)) reasons.push(r); };

      // 1. Exact & Prefix App / Repo / Package Name signals (highest authority)
      if (doc.nameNorm === normalized) {
        score += 120;
        addReason("تطابق تام مع اسم التطبيق");
      } else if (doc.nameNorm.startsWith(normalized) && normalized.length >= 2) {
        score += 78;
        addReason("تطابق مع بداية اسم التطبيق");
      } else if (doc.fullNorm === normalized) {
        score += 110;
        addReason("تطابق تام مع اسم المستودع");
      } else if (doc.pkgNorm && doc.pkgNorm === normalized) {
        score += 105;
        addReason("تطابق مع اسم الحزمة");
      }

      // 2. Direct token matching across weighted fields + BM25 on description
      let directTokenHits = 0;
      for (const tok of tokens) {
        const candidates = tok.stem !== tok.raw ? [tok.raw, tok.stem] : [tok.raw];
        let tokenMatched = false;

        for (const c of candidates) {
          if (doc.nameTokens.includes(c)) {
            score += 44;
            addReason("تطابق في اسم التطبيق");
            tokenMatched = true;
            break;
          }
          if (doc.nameNorm.includes(c) && c.length >= 3) {
            score += 26;
            addReason("جزء من اسم التطبيق");
            tokenMatched = true;
            break;
          }
          if (doc.fullNorm.includes(c) && c.length >= 3) {
            score += 22;
            addReason("تطابق في اسم المستودع");
            tokenMatched = true;
            break;
          }
          if (doc.pkgNorm && doc.pkgNorm.includes(c) && c.length >= 3) {
            score += 24;
            addReason("تطابق في اسم الحزمة");
            tokenMatched = true;
            break;
          }
          if (doc.topicTokens.includes(c) || doc.catTokens.includes(c)) {
            score += 25;
            addReason("تطابق في الوسوم والتصنيف");
            tokenMatched = true;
            break;
          }
          const bm25 = this.bm25TermScore(doc, c);
          if (bm25 > 0) {
            score += 12 + bm25 * 7;
            addReason("تطابق في الوصف");
            tokenMatched = true;
            break;
          }
          if (doc.altNorm && doc.altNorm.includes(c) && c.length >= 3) {
            score += 42;
            addReason("بديل مباشر مطابق");
            tokenMatched = true;
            break;
          }
          if (doc.metaNorm.includes(c)) {
            score += 12;
            addReason("تطابق في خصائص الـ APK");
            tokenMatched = true;
            break;
          }
        }

        // Careful bounded typo tolerance (distance <= 1, tokens >= 5 chars)
        if (!tokenMatched && tok.raw.length >= 5) {
          for (const dt of doc.nameTokens) {
            if (isEditDistanceOne(tok.raw, dt)) {
              score += 22;
              addReason(`تطابق قريب مع الاسم (${dt})`);
              tokenMatched = true;
              break;
            }
          }
          if (!tokenMatched) {
            for (const dt of doc.topicTokens) {
              if (isEditDistanceOne(tok.raw, dt)) {
                score += 14;
                addReason(`تطابق قريب في الوسوم (${dt})`);
                tokenMatched = true;
                break;
              }
            }
          }
        }

        if (tokenMatched) directTokenHits++;
      }

      if (tokens.length >= 2 && (doc.nameNorm.includes(normalized) || doc.descNorm.includes(normalized))) {
        score += 22;
        addReason("تطابق عبارة كاملة");
      }
      // Bonus if ALL meaningful tokens matched directly
      if (tokens.length >= 2 && directTokenHits === tokens.length) {
        score += 28;
      }

      // 3. Synonym & Concept expansion matching
      let conceptHits = 0;
      for (const concept of concepts) {
        let hitThisConcept = false;
        for (const term of concept.en) {
          if (doc.nameNorm.includes(term)) {
            score += 30;
            hitThisConcept = true;
            break;
          }
          if (doc.topicsNorm.includes(term) || doc.catsNorm.includes(term)) {
            score += 24;
            hitThisConcept = true;
            break;
          }
          if (doc.descNorm.includes(term)) {
            score += 14 + this.bm25TermScore(doc, term) * 4;
            hitThisConcept = true;
            break;
          }
        }
        if (!hitThisConcept) {
          for (const term of concept.ar) {
            if (doc.catsNorm.includes(term) || doc.descNorm.includes(term)) {
              score += 20;
              hitThisConcept = true;
              break;
            }
          }
        }
        if (hitThisConcept) {
          conceptHits++;
          addReason(`مفهوم: ${concept.label_ar}`);
        }
      }

      // 4. Intent signal boosts (e.g., offline, ad-free, no-GMS)
      let intentHits = 0;
      for (const intent of intents) {
        let hitIntent = false;
        for (const bt of intent.boostTerms) {
          if (doc.descNorm.includes(bt) || doc.topicsNorm.includes(bt) || doc.metaNorm.includes(bt)) {
            hitIntent = true;
            break;
          }
        }
        if (!hitIntent && intent.filterHint === "foss") {
          const item = doc.item;
          const isFoss = Boolean(item.store_source) || (item.apk_variants || []).some((v) => ["FOSS", "F-Droid", "NoGMS", "Izzy"].includes(v));
          const noAnti = !Array.isArray(item.anti_features) || item.anti_features.length === 0;
          if (isFoss && noAnti) hitIntent = true;
        }
        if (hitIntent) {
          intentHits++;
          score += 14;
          addReason(intent.label_ar);
        }
      }

      // Avoid matching ONLY on a generic intent when the user specified concrete domain terms
      const hasDomainRequirement = tokens.length > 0 || concepts.length > 0;
      const matchedDomain = directTokenHits > 0 || conceptHits > 0 || doc.nameNorm.includes(normalized);
      if (hasDomainRequirement && !matchedDomain) {
        return { relevance: 0, matched: false, reasons: [] };
      }

      if (score <= 0) {
        return { relevance: 0, matched: false, reasons: [] };
      }

      // 5. Mild tie-breakers for freshness & APK readiness (never overrides strong relevance)
      let tieBreaker = 0;
      if (doc.item.has_apk) tieBreaker += 3.5;
      if (doc.item.activity_status === "hot") tieBreaker += 2.5;
      else if (doc.item.activity_status === "active") tieBreaker += 1.2;

      return {
        relevance: Math.round((score + tieBreaker) * 10) / 10,
        matched: true,
        reasons: reasons.slice(0, 3),
        expandedTerms
      };
    }

    search(rawQuery, subsetItems) {
      const analysis = this.analyzeQuery(rawQuery);
      const targetSet = subsetItems ? new Set(subsetItems) : null;
      const results = [];

      for (const doc of this.docs) {
        if (targetSet && !targetSet.has(doc.item)) continue;
        const res = this.scoreDoc(doc, analysis);
        if (res.matched) {
          results.push({
            item: doc.item,
            relevance: res.relevance,
            reasons: res.reasons
          });
        }
      }

      results.sort((a, b) =>
        (b.relevance - a.relevance) ||
        (Number(b.item.radar_score || 0) - Number(a.item.radar_score || 0)) ||
        ((b.item.stars || 0) - (a.item.stars || 0))
      );

      return {
        analysis,
        results,
        suggestions: results.length === 0 ? this.suggestAlternatives(analysis) : []
      };
    }

    suggestAlternatives(analysis) {
      const out = [];
      for (const c of analysis.concepts) {
        if (c.en[0]) out.push(c.en[0]);
      }
      for (const tok of analysis.tokens) {
        if (tok.raw.length >= 5) {
          for (const v of this.vocab) {
            if (isEditDistanceOne(tok.raw, v)) {
              out.push(v);
              if (out.length >= 5) break;
            }
          }
        }
      }
      return Array.from(new Set(out)).slice(0, 5);
    }

    autocomplete(rawPrefix, limit = 6) {
      const norm = normalizeText(rawPrefix);
      if (!norm || norm.length < 2) return [];
      const hits = [];
      for (const doc of this.docs) {
        if (doc.nameNorm.startsWith(norm)) {
          hits.push({ label: doc.item.name, sub: doc.item.full_name, kind: "app", score: 100 });
        } else if (doc.nameNorm.includes(norm)) {
          hits.push({ label: doc.item.name, sub: doc.item.full_name, kind: "app", score: 60 });
        }
      }
      for (const c of this.concepts) {
        if (c.triggers.some((t) => t.startsWith(norm))) {
          hits.push({ label: c.label_ar, sub: c.en.slice(0, 3).join(", "), kind: "concept", score: 85 });
        }
      }
      hits.sort((a, b) => b.score - a.score);
      const seen = new Set();
      return hits.filter((h) => {
        const k = h.label.toLowerCase();
        if (seen.has(k)) return false;
        seen.add(k);
        return true;
      }).slice(0, limit);
    }

    /**
     * XSS-safe match highlighter: escapes HTML first, then wraps safe matched terms.
     */
    highlightSafe(text, rawQuery) {
      const safe = escapeHtml(text || "");
      const analysis = this.analyzeQuery(rawQuery);
      const terms = Array.from(new Set([
        ...analysis.tokens.map((t) => t.raw),
        ...analysis.expandedTerms.filter((t) => t.length >= 3 && !t.includes(" "))
      ])).filter((t) => t.length >= 2).slice(0, 8);
      if (!terms.length) return safe;
      const escapedTerms = terms.map((t) => t.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"));
      const re = new RegExp(`(${escapedTerms.join("|")})`, "gi");
      return safe.replace(re, "<mark class=\"search-hl\">$1</mark>");
    }
  }

  global.RadarSearch = {
    RadarSearchEngine,
    normalizeText,
    stripArabicDefiniteArticle,
    isEditDistanceOne,
    escapeHtml,
    expandArabiziToken
  };
})(typeof window !== "undefined" ? window : globalThis);
