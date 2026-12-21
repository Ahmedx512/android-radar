(function (global) {
  "use strict";
  const DEVICE_KEY = "open_radar_device_v1";
  const FOSS_SET = new Set(["FOSS", "F-Droid", "NoGMS", "Izzy"]);
  const DEFAULT_PROFILE = { abi: "auto", preferFoss: true, preferNoGms: false, preferUniversal: false, androidSdk: 0 };

  class RadarDeviceProfile {
    constructor() { this.profile = { ...DEFAULT_PROFILE }; this.load(); }
    load() {
      try {
        const p = JSON.parse(localStorage.getItem(DEVICE_KEY) || "null");
        if (p && typeof p === "object") {
          this.profile = {
            abi: ["auto", "arm64-v8a", "armeabi-v7a", "x86_64", "universal"].includes(p.abi) ? p.abi : "auto",
            preferFoss: typeof p.preferFoss === "boolean" ? p.preferFoss : true,
            preferNoGms: Boolean(p.preferNoGms),
            preferUniversal: Boolean(p.preferUniversal),
            androidSdk: Number(p.androidSdk || 0)
          };
        }
      } catch {}
      return this.profile;
    }
    save(next) {
      if (next && typeof next === "object") this.profile = { ...this.profile, ...next };
      try { localStorage.setItem(DEVICE_KEY, JSON.stringify(this.profile)); } catch {}
      return this.profile;
    }
    isActive() { return this.profile.abi !== "auto" || this.profile.androidSdk > 0 || this.profile.preferNoGms || this.profile.preferUniversal; }
    summaryLabel() {
      const parts = [];
      if (this.profile.abi !== "auto") parts.push(this.profile.abi);
      if (this.profile.preferUniversal) parts.push("Universal");
      if (this.profile.preferFoss) parts.push("FOSS");
      if (this.profile.preferNoGms) parts.push("NoGMS");
      if (this.profile.androidSdk > 0) parts.push(`API ${this.profile.androidSdk}`);
      return parts.length ? parts.join(" • ") : "auto";
    }
    pickBestAsset(item) {
      const assets = Array.isArray(item?.assets) ? item.assets.filter((a) => (a.name || "").toLowerCase().endsWith(".apk") && (a.url || "").startsWith("https://")) : [];
      if (!assets.length) return { url: item?.primary_url || item?.html_url || "#", sizeMb: Number(item?.apk_size_mb || 0), abi: "", variant: "", matchedDevice: false };
      const targetAbi = this.profile.abi, wantFoss = this.profile.preferFoss, wantNoGms = this.profile.preferNoGms, wantUniv = this.profile.preferUniversal;
      let best = assets[0], bestScore = -999;
      for (const a of assets) {
        const low = (a.name || "").toLowerCase();
        let sc = 0;
        if (wantUniv && a.abi === "universal") sc += 65;
        if (targetAbi !== "auto") {
          if (a.abi === targetAbi) sc += 60;
          else if (a.abi === "universal") sc += 26;
          else if (!a.abi) sc += 8;
          else sc -= 40;
        } else {
          if (a.abi === "arm64-v8a") sc += 25;
          else if (a.abi === "universal") sc += 24;
          else if (a.abi === "armeabi-v7a") sc += 10;
        }
        const isFoss = FOSS_SET.has(a.variant) || /foss|fdroid|f-droid|nogms|no-google|libre/.test(low);
        const isNoGms = a.variant === "NoGMS" || /nogms|no-gms|no-google|degoogled|vanilla/.test(low);
        if (wantFoss && isFoss) sc += 22;
        if (wantNoGms && isNoGms) sc += 28;
        if (a.variant === "Beta" || /debug|unsigned|nightly|alpha/.test(low)) sc -= 35;
        if (/wear|-tv-|androidtv/.test(low)) sc -= 20;
        if (sc > bestScore) { bestScore = sc; best = a; }
      }
      const matchedDevice = (targetAbi !== "auto" && (best.abi === targetAbi || best.abi === "universal")) || (wantUniv && best.abi === "universal");
      return { url: best.url, name: best.name, sizeMb: Number(best.size_mb || item.apk_size_mb || 0), abi: best.abi || "", variant: best.variant || "", matchedDevice };
    }
    checkCompatibility(item, lang = "ar") {
      const userSdk = Number(this.profile.androidSdk || 0), userAbi = this.profile.abi, minSdk = Number(item?.min_sdk || 0);
      const abis = Array.isArray(item?.apk_abis) ? item.apk_abis : [], isEN = lang === "en";
      if (!item || !item.has_apk) return { status: "unknown", text: isEN ? "Not an APK" : "ليس APK", reasons: [] };
      const reasons = [];
      let incompatible = false, missingData = false;
      if (userSdk > 0) {
        if (minSdk <= 0) { missingData = true; reasons.push(isEN ? "Min SDK unavailable" : "أقل إصدار أندرويد غير معروف"); }
        else if (userSdk < minSdk) { incompatible = true; reasons.push(isEN ? `Requires API ${minSdk}+` : `يتطلب API ${minSdk}+`); }
        else reasons.push(isEN ? `SDK OK (API ${minSdk}+)` : `إصدار أندرويد متوافق`);
      }
      if (userAbi !== "auto" && userAbi !== "universal") {
        if (!abis.length) { missingData = true; reasons.push(isEN ? "ABI tags missing" : "بيانات المعمارية غير متوفرة"); }
        else if (abis.includes(userAbi) || abis.includes("universal")) reasons.push(isEN ? "ABI supported" : "المعمارية مدعومة");
        else { incompatible = true; reasons.push(isEN ? `Only ${abis.join("/")}` : `متاح فقط لـ ${abis.join("/")}`); }
      }
      if (this.profile.preferNoGms && !((item.apk_variants || []).includes("NoGMS") || Boolean(item.store_source))) {
        missingData = true; reasons.push(isEN ? "NoGMS undocumented" : "حالة NoGMS غير موثقة");
      }
      if (incompatible) return { status: "incompatible", text: isEN ? "Incompatible" : "غير متوافق", reasons };
      if (userSdk === 0 && userAbi === "auto") return { status: "unknown", text: isEN ? "Set profile" : "حدّد ملف جهازك", reasons };
      if (missingData) return { status: "unknown", text: isEN ? "Insufficient data" : "بيانات غير كافية", reasons };
      return { status: "compatible", text: isEN ? "Compatible" : "متوافق مع جهازك", reasons };
    }
    buildApkFilterRegex() {
      const parts = [];
      if (this.profile.preferUniversal) parts.push("universal");
      else if (this.profile.abi === "arm64-v8a") parts.push("(arm64|aarch64|universal)");
      else if (this.profile.abi === "armeabi-v7a") parts.push("(armeabi|armv7|universal)");
      else if (this.profile.abi === "x86_64") parts.push("(x86_64|x64|amd64|universal)");
      if (this.profile.preferNoGms || this.profile.preferFoss) parts.push("(?!.*(gms|googleplay|debug))");
      return parts.join(".*");
    }
  }

  function findSimilarApps(target, allItems, limit = 4) {
    if (!target || !Array.isArray(allItems) || allItems.length < 2) return [];
    const targetId = String(target.id || target.full_name || "").toLowerCase();
    const tCats = new Set(target.categories || []), tSubs = new Set(target.subcategories || []);
    const skip = new Set(["android", "android-app", "kotlin", "java", "open-source", "foss"]);
    const tTopics = new Set((target.topics || []).map((x) => x.toLowerCase()).filter((x) => !skip.has(x)));
    const scored = [];
    for (const cand of allItems) {
      const cid = String(cand.id || cand.full_name || "").toLowerCase();
      if (!cid || cid === targetId) continue;
      let sc = 0, sharedSubs = 0, sharedTopics = 0;
      for (const s of cand.subcategories || []) if (tSubs.has(s)) { sc += 35; sharedSubs++; }
      for (const c of cand.categories || []) if (tCats.has(c)) sc += 18;
      for (const tp of cand.topics || []) if (tTopics.has(tp.toLowerCase())) { sc += 12; sharedTopics++; }
      if (sc === 0) continue;
      if (cand.type === target.type) sc += 8;
      if (cand.language && cand.language === target.language) sc += 3;
      sc += Math.min(8, Number(cand.radar_score || 0) / 15);
      scored.push({ item: cand, score: sc, reason: sharedSubs > 0 ? "نفس التخصص" : sharedTopics >= 2 ? "ميزات متقاربة" : "نفس التصنيف" });
    }
    scored.sort((a, b) => b.score - a.score || (b.item.radar_score || 0) - (a.item.radar_score || 0));
    return scored.slice(0, limit);
  }

  function buildObtainiumExport(items, deviceProfile, packCategory) {
    const filterRegex = deviceProfile ? deviceProfile.buildApkFilterRegex() : "";
    const apkItems = (Array.isArray(items) ? items : []).filter((it) => it && it.html_url && it.html_url.startsWith("https://") && (it.has_apk || it.type === "app"));
    const apps = apkItems.map((it) => {
      const slug = String(it.full_name || it.name || "app").replace(/[^a-zA-Z0-9._-]/g, "_");
      const extra = {
        includePrereleases: Boolean(it.prerelease), fallbackToOlderReleases: true,
        filterReleaseTitlesByRegEx: "", filterReleaseNotesByRegEx: "", verifyLatestTag: false,
        dontSortReleasesList: false, useLatestAssetDateAsReleaseDate: false, releaseTitleAsVersion: false,
        trackOnly: false, versionExtractionRegEx: "", matchGroupToUse: "", versionDetection: true,
        releaseDateAsVersion: false, useVersionCodeAsOSVersion: false, apkFilterRegEx: filterRegex,
        invertAPKFilter: false, autoApkFilterByArch: !filterRegex, appName: it.name || slug,
        shizukuPretendToBeGooglePlay: false, allowInsecure: false, exemptFromBackgroundUpdates: false,
        skipUpdateNotifications: false, about: (it.description || "").slice(0, 180)
      };
      return {
        id: it.package_name || `radar.${slug.toLowerCase()}`, url: it.html_url,
        author: it.owner || (it.full_name || "").split("/")[0] || "developer", name: it.name || slug,
        preferredApkIndex: 0, additionalSettings: JSON.stringify(extra), overrideSource: null,
        categories: packCategory ? [packCategory] : (it.categories || []).slice(0, 2)
      };
    });
    return { apps, categories: packCategory ? [{ name: packCategory, color: 4279994329 }] : [] };
  }

  const CURATED_PACKS = [
    { id: "pack-re", title: "باقة الهندسة العكسية APK", desc: "أدوات فحص وتحليل ودمج التطبيقات وصلاحيات النظام.", repos: ["revanced/revanced-manager", "muntashirakon/appmanager", "libchecker/libchecker", "abdurazaaqmohammed/antisplit-m", "rikkaapps/shizuku"], fallbackCat: "reverse-engineering" },
    { id: "pack-quran", title: "باقة القرآن والأذكار بدون إعلانات", desc: "مصاحف وتطبيقات صلاة وأذكار مفتوحة المصدر أوفلاين.", repos: ["quran/quran_android", "rn0x/altaqwaa-android", "metinkale38/prayer-times-android"], fallbackCat: "quran-apps" },
    { id: "pack-privacy", title: "باقة الخصوصية والأمان", desc: "كلمات مرور و2FA وجدار ناري ومراسلة مشفّرة.", repos: ["bitwarden/android", "kunzisoft/keepassdx", "beemdevelopment/aegis", "celzero/rethink-app", "m66b/netguard", "codeberg:mollyim/mollyim-android"], fallbackCat: "privacy-security" },
    { id: "pack-manga", title: "باقة المانجا والمانهوا والروايات", desc: "قارئات المانجا والروايات الخفيفة مفتوحة المصدر.", repos: ["mihonapp/mihon", "komikku-app/komikku", "nekomangaorg/neko", "lnreader/lnreader", "lagradost/quicknovel"], fallbackCat: "manga-novels" },
    { id: "pack-local-ai", title: "باقة الذكاء الاصطناعي المحلي", desc: "تشغيل نماذج LLM والإملاء الصوتي أوفلاين بدون سحابة.", repos: ["a-ghorbani/pocketpal-ai", "vali-98/chatterui", "woheller69/whisperime"], fallbackCat: "local-ai" },
    { id: "pack-essentials", title: "باقة أساسيات أندرويد الحر (FOSS)", desc: "Obtainium, MaterialFiles, NextPlayer, NewPipe, Auxio, Aurora Store.", repos: ["imranr98/obtainium", "zhanghai/materialfiles", "anilbeesetti/nextplayer", "teamnewpipe/newpipe", "oxygencobalt/auxio", "gitlab:auroraoss/aurorastore"], fallbackCat: "dev-android-tools" }
  ];

  function resolvePackItems(pack, allItems) {
    if (!pack || !Array.isArray(allItems)) return [];
    const byId = new Map(), byFull = new Map();
    for (const it of allItems) {
      if (it.id) byId.set(it.id.toLowerCase(), it);
      if (it.full_name) byFull.set(it.full_name.toLowerCase(), it);
    }
    const found = [], seen = new Set();
    for (const k of pack.repos || []) {
      const hit = byId.get(k.toLowerCase()) || byFull.get(k.toLowerCase());
      if (hit && !seen.has(hit.id)) { seen.add(hit.id); found.push(hit); }
    }
    if (found.length < 3 && pack.fallbackCat) {
      for (const e of allItems) {
        if (found.length >= 5) break;
        if (e.has_apk && (e.categories || []).includes(pack.fallbackCat) && !seen.has(e.id)) { seen.add(e.id); found.push(e); }
      }
    }
    return found;
  }

  global.RadarExtras = { RadarDeviceProfile, findSimilarApps, buildObtainiumExport, CURATED_PACKS, resolvePackItems };
})(typeof window !== "undefined" ? window : globalThis);
