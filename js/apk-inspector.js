(function () {
  "use strict";

  const THEMES = ["obsidian", "emerald", "violet", "amber", "light"];
  const BODY = document.body;
  const IS_EN = BODY?.dataset.inspLang === "en";
  const ROOT = BODY?.dataset.inspRoot || "../";
  const RES = document.getElementById("insp-results");
  const T = (ar, en) => (IS_EN ? en : ar);
  const esc = (s) => String(s ?? "").replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;").replace(/"/g, "&quot;");

  function toHex(buf) { return Array.from(new Uint8Array(buf), (b) => b.toString(16).padStart(2, "0")).join(""); }

  async function sha256Hex(arrayBuffer) {
    if (!crypto?.subtle) return "";
    return toHex(await crypto.subtle.digest("SHA-256", arrayBuffer));
  }

  // ---- Shannon Byte-Entropy H(B) in [0, 8] bits/byte + 48-Window Sliding Strip ----
  function computeShannonEntropy(bytes) {
    if (!bytes || !bytes.byteLength) return { global: 0, maxWin: 0, windows: [] };
    const hist = new Uint32Array(256);
    const n = bytes.byteLength;
    for (let i = 0; i < n; i++) hist[bytes[i]]++;
    let h = 0;
    for (let b = 0; b < 256; b++) if (hist[b]) { const p = hist[b] / n; h -= p * Math.log2(p); }
    const winCount = Math.min(48, Math.max(4, Math.floor(n / 4096)));
    const step = Math.max(1, Math.floor(n / winCount));
    const windows = [];
    let maxWin = 0;
    for (let w = 0; w < winCount; w++) {
      const start = w * step, end = Math.min(n, start + step), wLen = end - start;
      if (wLen <= 0) continue;
      hist.fill(0);
      for (let i = start; i < end; i++) hist[bytes[i]]++;
      let wh = 0;
      for (let b = 0; b < 256; b++) if (hist[b]) { const p = hist[b] / wLen; wh -= p * Math.log2(p); }
      windows.push(Number(wh.toFixed(2)));
      if (wh > maxWin) maxWin = wh;
    }
    return { global: Number(h.toFixed(3)), maxWin: Number(maxWin.toFixed(3)), windows };
  }

  // ---- Pure JS DEX Binary Header Parser (dex\n035..041 + 64K Method Budget) ----
  function parseDexHeader(bytes) {
    if (!bytes || bytes.byteLength < 112) return null;
    if (bytes[0] !== 0x64 || bytes[1] !== 0x65 || bytes[2] !== 0x78 || bytes[3] !== 0x0a) return null;
    const dv = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
    const version = String.fromCharCode(bytes[4], bytes[5], bytes[6]);
    return {
      version,
      adler32: dv.getUint32(8, true).toString(16).padStart(8, "0"),
      fileSize: dv.getUint32(32, true),
      strings: dv.getUint32(56, true),
      types: dv.getUint32(64, true),
      protos: dv.getUint32(72, true),
      fields: dv.getUint32(80, true),
      methods: dv.getUint32(88, true),
      classes: dv.getUint32(96, true)
    };
  }

  function parseZipCentralDirectory(buf) {
    const dv = new DataView(buf), len = buf.byteLength, minOff = Math.max(0, len - 65557);
    let eocd = -1;
    for (let i = len - 22; i >= minOff; i--) if (dv.getUint32(i, true) === 0x06054b50) { eocd = i; break; }
    if (eocd < 0) throw new Error("Not a valid ZIP/APK archive (EOCD missing).");
    const cdCount = dv.getUint16(eocd + 10, true), cdOffset = dv.getUint32(eocd + 16, true);
    const entries = [], td = new TextDecoder("utf-8");
    let pos = cdOffset;
    for (let i = 0; i < cdCount && pos + 46 <= len; i++) {
      if (dv.getUint32(pos, true) !== 0x02014b50) break;
      const method = dv.getUint16(pos + 10, true), compSize = dv.getUint32(pos + 20, true), uncompSize = dv.getUint32(pos + 24, true);
      const nameLen = dv.getUint16(pos + 28, true), extraLen = dv.getUint16(pos + 30, true), commLen = dv.getUint16(pos + 32, true);
      const lfhOff = dv.getUint32(pos + 42, true);
      const name = td.decode(new Uint8Array(buf, pos + 46, nameLen));
      entries.push({ name, method, compSize, uncompSize, lfhOff });
      pos += 46 + nameLen + extraLen + commLen;
    }
    return { entries, cdOffset };
  }

  async function readZipEntry(buf, entry) {
    const dv = new DataView(buf), off = entry.lfhOff;
    if (off + 30 > buf.byteLength || dv.getUint32(off, true) !== 0x04034b50) return null;
    const dataOff = off + 30 + dv.getUint16(off + 26, true) + dv.getUint16(off + 28, true);
    if (dataOff + entry.compSize > buf.byteLength) return null;
    const slice = new Uint8Array(buf, dataOff, entry.compSize);
    if (entry.method === 0) return slice;
    if (entry.method === 8 && typeof DecompressionStream !== "undefined") {
      const stream = new Blob([slice]).stream().pipeThrough(new DecompressionStream("deflate-raw"));
      return new Uint8Array(await new Response(stream).arrayBuffer());
    }
    return null;
  }

  function inspectSigningBlock(buf, cdOffset, entries) {
    const schemes = [];
    if (entries.some((e) => /^META-INF\/.+\.(RSA|DSA|EC)$/i.test(e.name))) schemes.push("v1");
    if (cdOffset >= 32 && new TextDecoder("ascii").decode(new Uint8Array(buf, cdOffset - 16, 16)) === "APK Sig Block 42") {
      const dv = new DataView(buf), blockSize = Number(dv.getBigUint64(cdOffset - 24, true));
      const start = cdOffset - blockSize - 8;
      if (start >= 0 && blockSize > 24 && blockSize < 16 * 1024 * 1024) {
        let p = start + 8;
        const end = cdOffset - 24;
        while (p + 12 <= end) {
          const pairLen = Number(dv.getBigUint64(p, true));
          if (pairLen < 4 || p + 8 + pairLen > end) break;
          const id = dv.getUint32(p + 8, true);
          if (id === 0x7109871a && !schemes.includes("v2")) schemes.push("v2");
          if (id === 0xf05368c0 && !schemes.includes("v3")) schemes.push("v3");
          if (id === 0x1b93ad61 && !schemes.includes("v3.1")) schemes.push("v3.1");
          p += 8 + pairLen;
        }
      }
    }
    return schemes.length ? schemes.join("+") : "unknown";
  }

  // ---- Binary AndroidManifest.xml (AXML) Decoder + Exported Component Surface Counter ----
  function decodeAXML(bytes) {
    const out = { packageName: "", versionName: "", versionCode: 0, minSdk: 0, targetSdk: 0, permissions: [], debuggable: false, allowBackup: true, cleartext: false, exportedCount: 0, components: { activity: 0, service: 0, receiver: 0, provider: 0 } };
    if (!bytes || bytes.byteLength < 16) return out;
    const dv = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
    if (dv.getUint16(0, true) !== 0x0003) return out;
    const strings = [], resIds = [], u8 = new TextDecoder("utf-8"), u16 = new TextDecoder("utf-16le");
    let pos = dv.getUint16(2, true);
    const total = Math.min(bytes.byteLength, dv.getUint32(4, true));
    while (pos + 8 <= total) {
      const type = dv.getUint16(pos, true), hdrSize = dv.getUint16(pos + 2, true), chunkSize = dv.getUint32(pos + 4, true);
      if (chunkSize < 8 || pos + chunkSize > total) break;
      if (type === 0x0001) {
        const strCount = dv.getUint32(pos + 8, true), flags = dv.getUint32(pos + 16, true), strStart = dv.getUint32(pos + 20, true);
        const isUTF8 = (flags & 0x100) !== 0;
        for (let i = 0; i < strCount; i++) {
          const off = pos + strStart + dv.getUint32(pos + hdrSize + i * 4, true);
          if (off >= pos + chunkSize) { strings.push(""); continue; }
          if (isUTF8) {
            let p = off;
            if (bytes[p++] & 0x80) p++;
            let n2 = bytes[p++]; if (n2 & 0x80) n2 = ((n2 & 0x7f) << 8) | bytes[p++];
            strings.push(u8.decode(bytes.subarray(p, Math.min(bytes.byteLength, p + n2))));
          } else {
            let p = off, len = dv.getUint16(p, true); p += 2;
            if (len & 0x8000) { len = ((len & 0x7fff) << 16) | dv.getUint16(p, true); p += 2; }
            strings.push(u16.decode(bytes.subarray(p, Math.min(bytes.byteLength, p + len * 2))));
          }
        }
      } else if (type === 0x0180) {
        for (let p = pos + hdrSize; p + 4 <= pos + chunkSize; p += 4) resIds.push(dv.getUint32(p, true));
      } else if (type === 0x0102) {
        const tagName = strings[dv.getUint32(pos + 20, true)] || "", attrCount = dv.getUint16(pos + 28, true);
        if (out.components[tagName] !== undefined) out.components[tagName]++;
        let ap = pos + 36;
        for (let a = 0; a < attrCount && ap + 20 <= pos + chunkSize; a++, ap += 20) {
          const aNameIdx = dv.getUint32(ap + 4, true), rawValIdx = dv.getUint32(ap + 8, true);
          const vType = bytes[ap + 15], vData = dv.getUint32(ap + 16, true);
          const aName = strings[aNameIdx] || "", rid = resIds[aNameIdx] || 0;
          const strVal = vType === 0x03 ? (strings[vData] || "") : (rawValIdx !== 0xffffffff ? (strings[rawValIdx] || "") : "");
          if (tagName === "manifest") {
            if (aName === "package" && strVal) out.packageName = strVal;
            if ((aName === "versionName" || rid === 0x0101021c) && strVal) out.versionName = strVal;
            if (aName === "versionCode" || rid === 0x0101021b) out.versionCode = vData;
          } else if (tagName === "uses-sdk") {
            if (aName === "minSdkVersion" || rid === 0x0101020c) out.minSdk = vData;
            if (aName === "targetSdkVersion" || rid === 0x01010270) out.targetSdk = vData;
          } else if (tagName === "uses-permission" || tagName === "uses-permission-sdk-23") {
            if ((aName === "name" || rid === 0x01010003) && strVal && !out.permissions.includes(strVal)) out.permissions.push(strVal);
          } else if (tagName === "application") {
            if (aName === "debuggable" || rid === 0x0101000f) out.debuggable = vData !== 0;
            if (aName === "allowBackup" || rid === 0x01010280) out.allowBackup = vData !== 0;
            if (aName === "usesCleartextTraffic" || rid === 0x010104ec) out.cleartext = vData !== 0;
          } else if (out.components[tagName] !== undefined) {
            if ((aName === "exported" || rid === 0x01010010) && vData !== 0) out.exportedCount++;
          }
        }
      }
      pos += chunkSize;
    }
    return out;
  }

  // ---- ELF64/ELF32 Binary Hardening Inspector: 16KB PT_LOAD + NX Stack + RELRO + PIE ----
  function inspectELFHardening(bytes) {
    if (!bytes || bytes.byteLength < 64) return { valid: false };
    if (bytes[0] !== 0x7f || bytes[1] !== 0x45 || bytes[2] !== 0x4c || bytes[3] !== 0x46) return { valid: false };
    const is64 = bytes[4] === 2, isLE = bytes[5] === 1;
    const dv = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
    const eType = dv.getUint16(16, isLE);
    const mach = dv.getUint16(18, isLE);
    const archMap = { 183: "AArch64", 40: "ARM32", 62: "x86_64", 3: "x86", 243: "RISC-V" };
    const phoff = is64 ? Number(dv.getBigUint64(32, isLE)) : dv.getUint32(28, isLE);
    const phentsize = dv.getUint16(is64 ? 54 : 42, isLE), phnum = dv.getUint16(is64 ? 56 : 44, isLE);

    let minLoadAlign = Infinity, loadSegs = 0, hasRelro = false, nxStack = true;
    for (let i = 0; i < phnum; i++) {
      const off = phoff + i * phentsize;
      if (off + phentsize > bytes.byteLength) break;
      const pType = dv.getUint32(off, isLE);
      const pFlags = is64 ? dv.getUint32(off + 4, isLE) : dv.getUint32(off + 24, isLE);
      if (pType === 1) {
        loadSegs++;
        const align = is64 ? Number(dv.getBigUint64(off + 48, isLE)) : dv.getUint32(off + 28, isLE);
        if (align > 0 && align < minLoadAlign) minLoadAlign = align;
      } else if (pType === 0x6474e551) nxStack = (pFlags & 1) === 0;
      else if (pType === 0x6474e552) hasRelro = true;
    }
    return {
      valid: true, is64, pie: eType === 3, arch: archMap[mach] || `0x${mach.toString(16)}`,
      align: loadSegs && minLoadAlign !== Infinity ? minLoadAlign : 0,
      ok16k: loadSegs > 0 && minLoadAlign >= 16384,
      nxStack, hasRelro, entropy: computeShannonEntropy(bytes)
    };
  }

  function detectStackFromEntries(entries) {
    const names = entries.map((e) => e.name), has = (rx) => names.some((n) => rx.test(n));
    const badges = [];
    if (has(/libflutter\.so$/i)) badges.push("Flutter");
    if (has(/libreactnative|assets\/index\.android\.bundle/i)) badges.push("React Native");
    if (has(/libgodot_android\.so$/i)) badges.push("Godot");
    if (has(/libunity\.so$/i)) badges.push("Unity");
    if (has(/libmonodroid|libxamarin/i)) badges.push(".NET / MAUI");
    if (has(/androidx\/compose\//i) || has(/META-INF\/androidx\.compose/i)) badges.push("Jetpack Compose");
    return badges.length ? badges : ["Native Kotlin/Java"];
  }

  function renderEntropyStripSVG(windows) {
    if (!windows?.length) return "—";
    const W = 144, H = 20, bw = W / windows.length;
    const rects = windows.map((v, i) => {
      const col = v >= 7.3 ? "#ff7b82" : v >= 6.4 ? "#ffbc43" : "#34e4a4";
      return `<rect x="${(i * bw).toFixed(1)}" y="${(H - (v / 8) * H).toFixed(1)}" width="${Math.max(1.5, bw - 0.5).toFixed(1)}" height="${((v / 8) * H).toFixed(1)}" fill="${col}"/>`;
    }).join("");
    return `<svg viewBox="0 0 ${W} ${H}" width="${W}" height="${H}" style="vertical-align:middle">${rects}</svg>`;
  }

  async function lookupRadarMatch(pkgName) {
    if (!pkgName) return null;
    try {
      const res = await fetch(`${ROOT}index.min.json`, { cache: "default" });
      if (!res.ok) return null;
      const match = ((await res.json()).apps || []).find((a) => String(a.package_name || "").toLowerCase() === pkgName.toLowerCase());
      if (!match) return null;
      if (match.slug) {
        const fRes = await fetch(`${ROOT}api/v1/apps/${encodeURIComponent(match.slug)}.json`).catch(() => null);
        if (fRes && fRes.ok) return await fRes.json();
      }
      return match;
    } catch { return null; }
  }

  async function parseAPKFull(file) {
    const t0 = performance.now();
    const buf = await file.arrayBuffer();
    const [fileSha, zip] = await Promise.all([sha256Hex(buf), Promise.resolve(parseZipCentralDirectory(buf))]);
    const sigScheme = inspectSigningBlock(buf, zip.cdOffset, zip.entries);
    const abis = [...new Set(zip.entries.map((e) => e.name.match(/^lib\/([^/]+)\//)?.[1]).filter(Boolean))];
    const dexEntries = zip.entries.filter((e) => /^classes\d*\.dex$/i.test(e.name));
    const stackBadges = detectStackFromEntries(zip.entries);

    const manifestEntry = zip.entries.find((e) => e.name === "AndroidManifest.xml");
    const manifest = decodeAXML(manifestEntry ? await readZipEntry(buf, manifestEntry) : null);

    const dexInfo = [];
    let totalMethods = 0, totalClasses = 0;
    for (const de of dexEntries.slice(0, 12)) {
      const bytes = await readZipEntry(buf, de);
      if (bytes) {
        const hdr = parseDexHeader(bytes);
        if (hdr) { totalMethods += hdr.methods; totalClasses += hdr.classes; }
        dexInfo.push({ name: de.name, sizeKB: (bytes.byteLength / 1024).toFixed(0), hdr, ent: computeShannonEntropy(bytes) });
      }
    }

    const arm64Libs = zip.entries.filter((e) => /^lib\/arm64-v8a\/.+\.so$/i.test(e.name)).slice(0, 24);
    const elfChecks = [];
    for (const lib of arm64Libs) {
      const bytes = await readZipEntry(buf, lib);
      const info = inspectELFHardening(bytes);
      if (info.valid) elfChecks.push({ name: lib.name.split("/").pop(), ...info });
    }
    const all16k = elfChecks.length === 0 ? null : elfChecks.every((x) => x.ok16k);
    return {
      fileName: file.name, sizeBytes: file.size, fileSha, zipCount: zip.entries.length,
      sigScheme, abis, dexEntriesCount: dexEntries.length, stackBadges, manifest,
      dexInfo, totalMethods, totalClasses, elfChecks, all16k, ms: Math.round(performance.now() - t0)
    };
  }

  async function analyzeFile(file) {
    if (!RES) return;
    RES.innerHTML = `<div class="obs-loading">${T("جاري الفحص الجنائي: ZIP + AXML + DEX Headers + ELF64 (16KB/NX/RELRO/PIE) + إنتروبيا Shannon + SHA-256...", "Running binary forensics: ZIP + AXML + DEX Headers + ELF64 (16KB/NX/RELRO/PIE) + Shannon Entropy + SHA-256...")}</div>`;
    try {
      const a = await parseAPKFull(file);
      const radarMatch = await lookupRadarMatch(a.manifest.packageName);

      let matchHtml = `<div class="obs-callout">${T("الحزمة غير موجودة حاليًا في فهرس Open Android Radar.", "Package not currently indexed in Open Android Radar.")}</div>`;
      if (radarMatch) {
        const hashMatches = radarMatch.primary_sha256 && a.fileSha && radarMatch.primary_sha256.toLowerCase() === a.fileSha.toLowerCase();
        const offPerms = new Set((radarMatch.permissions || []).map((p) => p.replace(/^android\.permission\./, "")));
        const extraPerms = a.manifest.permissions.map((p) => p.replace(/^android\.permission\./, "")).filter((p) => offPerms.size > 0 && !offPerms.has(p));
        matchHtml = `<section class="obs-sec" style="border-color:${hashMatches ? "var(--ok)" : "var(--warn)"}"><div class="obs-sec-head"><h2>${T("نتيجة المطابقة مع سجل Open Android Radar الرسمي", "Cross-Verification vs Official Radar Record")}</h2><a class="chip-action" href="${esc(`${ROOT}${IS_EN ? "en/" : ""}app/${encodeURIComponent(radarMatch.slug || "")}/`)}">${esc(radarMatch.display_name || radarMatch.name)}</a></div><div class="obs-grid-3"><div class="obs-kpi"><span class="obs-kpi-val" style="color:${hashMatches ? "var(--ok)" : "var(--warn)"}">${hashMatches ? T("مطابق 100%", "EXACT MATCH") : T("مختلف / إصدار آخر", "DIFF / OTHER VER")}</span><span class="obs-kpi-lbl">SHA-256 vs Radar</span></div><div class="obs-kpi"><span class="obs-kpi-val">${esc(radarMatch.tag || "—")}</span><span class="obs-kpi-lbl">${T("أحدث إصدار بالرادار", "Latest in Radar")}</span></div><div class="obs-kpi"><span class="obs-kpi-val">${radarMatch.radar_score || 0}/100</span><span class="obs-kpi-lbl">Radar Score 4.0</span></div></div>${extraPerms.length ? `<div class="obs-callout" style="margin-block-start:12px;border-color:var(--warn)"><strong>${T("صلاحيات إضافية غير مسجلة في الرادار:", "Extra permissions not in Radar:")}</strong> <span class="insp-mono">${esc(extraPerms.join(", "))}</span></div>` : ""}</section>`;
      }

      const noNet = !a.manifest.permissions.some((p) => p.endsWith("INTERNET"));
      const comp = a.manifest.components;
      RES.innerHTML = `${matchHtml}
        <section class="obs-sec" style="margin-block-start:16px">
          <div class="obs-sec-head"><div><h2 class="ltr">${esc(a.fileName)}</h2><p class="obs-sec-sub">${(a.sizeBytes / 1048576).toFixed(2)} MB • ${a.zipCount} entries • ${a.dexEntriesCount} DEX (${a.totalMethods.toLocaleString()} methods, ${a.totalClasses.toLocaleString()} classes) • ${a.ms} ms</p></div><span class="obs-grade">${esc(a.stackBadges.join(" + "))}</span></div>
          <div class="obs-grid-4">
            <div class="obs-kpi"><span class="obs-kpi-val" style="font-size:1rem">${esc(a.manifest.packageName || "—")}</span><span class="obs-kpi-lbl">Package Name</span></div>
            <div class="obs-kpi"><span class="obs-kpi-val" style="font-size:1.1rem">${esc(a.manifest.versionName || "—")} (${a.manifest.versionCode || 0})</span><span class="obs-kpi-lbl">Version</span></div>
            <div class="obs-kpi"><span class="obs-kpi-val">${a.manifest.minSdk || "—"} / ${a.manifest.targetSdk || "—"}</span><span class="obs-kpi-lbl">minSdk / targetSdk</span></div>
            <div class="obs-kpi"><span class="obs-kpi-val">${esc(a.sigScheme)}</span><span class="obs-kpi-lbl">APK Signature</span></div>
          </div>
          <div class="obs-q-strip" style="margin-block-start:14px">
            <span class="obs-q-pill"><strong>ABIs:</strong> ${esc(a.abis.length ? a.abis.join(", ") : "universal/no-native")}</span>
            <span class="obs-q-pill"><strong>Offline:</strong> ${noNet ? "YES" : "Requests INTERNET"}</span>
            <span class="obs-q-pill"><strong>Exported:</strong> ${a.manifest.exportedCount} (A:${comp.activity} S:${comp.service} R:${comp.receiver} P:${comp.provider})</span>
            <span class="obs-q-pill"><strong>debuggable:</strong> ${a.manifest.debuggable ? "TRUE ⚠" : "false"}</span>
            <span class="obs-q-pill"><strong>cleartext:</strong> ${a.manifest.cleartext ? "TRUE ⚠" : "false"}</span>
            <span class="obs-q-pill"><strong>16KB ELF:</strong> ${a.all16k === null ? "N/A (pure DEX)" : a.all16k ? "PASS ✓" : "4KB ONLY ⚠"}</span>
          </div>
          <div style="margin-block-start:14px"><strong style="font-size:12.5px">File SHA-256:</strong><div class="insp-mono" style="margin-block-start:4px;color:var(--ok)">${esc(a.fileSha)}</div></div>
        </section>

        <section class="obs-sec" style="margin-block-start:16px">
          <div class="obs-sec-head"><h2>${T("فحص تقوية ELF64 (16KB + NX + RELRO + PIE) وإنتروبيا Shannon", "ELF64 Hardening (16KB / NX / RELRO / PIE) & Shannon Byte-Entropy")}</h2></div>
          ${a.elfChecks.length ? `<div class="obs-table-wrap"><table class="obs-table"><thead><tr><th>Library (.so)</th><th>Arch</th><th>16KB</th><th>NX</th><th>RELRO</th><th>PIE</th><th>H(B)</th><th>Entropy Strip</th></tr></thead><tbody>${a.elfChecks.map((x) => `<tr><td class="ltr">${esc(x.name)}</td><td class="ltr">${esc(x.arch)}</td><td><span class="${x.ok16k ? "obs-grade" : "obs-grade g-d"}">${x.ok16k ? "16KB ✓" : `${(x.align / 1024).toFixed(0)}KB ⚠`}</span></td><td><span class="${x.nxStack ? "obs-grade" : "obs-grade g-d"}">${x.nxStack ? "NX ✓" : "EXEC ⚠"}</span></td><td><span class="${x.hasRelro ? "obs-grade" : "obs-grade g-c"}">${x.hasRelro ? "YES" : "NO"}</span></td><td><span class="${x.pie ? "obs-grade" : "obs-grade g-c"}">${x.pie ? "PIE ✓" : "NO"}</span></td><td class="ltr">${x.entropy.global}${x.entropy.global >= 7.2 ? " ⚠" : ""}</td><td>${renderEntropyStripSVG(x.entropy.windows)}</td></tr>`).join("")}</tbody></table></div>` : `<p class="obs-sec-sub">${T("لا توجد مكتبات arm64-v8a .so — التطبيق DEX صافي ومتوافق تلقائيًا مع 16 KB.", "No arm64-v8a native libraries — pure DEX apps are 16KB compatible automatically.")}</p>`}
          ${a.dexInfo.length ? `<h3 style="margin:16px 0 8px;font-size:1rem">${T("رؤوس ملفات DEX وحد الـ 64K دالة + إنتروبيا Shannon", "DEX Binary Headers, 64K Method Budget & Shannon Entropy")}</h3><div class="obs-table-wrap"><table class="obs-table"><thead><tr><th>DEX</th><th>Ver</th><th>Classes</th><th>Methods / 65536</th><th>Strings</th><th>H(B)</th><th>Entropy Strip</th></tr></thead><tbody>${a.dexInfo.map((d) => { const pct = d.hdr ? Math.min(100, (d.hdr.methods / 65536) * 100).toFixed(1) : "0"; return `<tr><td class="ltr">${esc(d.name)} (${d.sizeKB}KB)</td><td class="ltr">${esc(d.hdr?.version || "—")}</td><td class="ltr">${d.hdr ? d.hdr.classes.toLocaleString() : "—"}</td><td class="ltr">${d.hdr ? `${d.hdr.methods.toLocaleString()} (${pct}%)` : "—"}</td><td class="ltr">${d.hdr ? d.hdr.strings.toLocaleString() : "—"}</td><td class="ltr"><strong>${d.ent.global}</strong></td><td>${renderEntropyStripSVG(d.ent.windows)}</td></tr>`; }).join("")}</tbody></table></div>` : ""}
        </section>

        <section class="obs-sec" style="margin-block-start:16px">
          <div class="obs-sec-head"><h2>${T("الصلاحيات المستخرجة من AndroidManifest.xml", "Permissions from Binary AndroidManifest.xml")} (${a.manifest.permissions.length})</h2></div>
          <div class="obs-q-strip">${a.manifest.permissions.length ? a.manifest.permissions.map((p) => `<span class="obs-q-pill">${esc(p.replace(/^android\.permission\./, ""))}</span>`).join("") : `<span class="obs-sec-sub">${T("لا توجد صلاحيات مسجلة.", "Zero permissions declared.")}</span>`}</div>
        </section>`;
    } catch (err) {
      RES.innerHTML = `<div class="obs-callout" style="border-color:var(--bad)"><strong>Error:</strong> ${esc(err?.message || String(err))}</div>`;
    }
  }

  // ---- Side-by-Side Local APK Binary Diff Mode (A vs B) ----
  let diffFileA = null, diffFileB = null;
  async function runDiff() {
    if (!diffFileA || !diffFileB || !RES) return;
    RES.innerHTML = `<div class="obs-loading">${T("جاري مقارنة ملفي APK ثنائيًا محليًا...", "Computing binary diff between APK A and APK B locally...")}</div>`;
    try {
      const [a, b] = await Promise.all([parseAPKFull(diffFileA), parseAPKFull(diffFileB)]);
      const pA = new Set(a.manifest.permissions.map((p) => p.replace(/^android\.permission\./, "")));
      const pB = new Set(b.manifest.permissions.map((p) => p.replace(/^android\.permission\./, "")));
      const addedP = [...pB].filter((x) => !pA.has(x));
      const removedP = [...pA].filter((x) => !pB.has(x));

      const sA = new Set(a.elfChecks.map((x) => x.name)), sB = new Set(b.elfChecks.map((x) => x.name));
      const addedSO = [...sB].filter((x) => !sA.has(x));
      const removedSO = [...sA].filter((x) => !sB.has(x));

      const sizeDiffMB = (b.sizeBytes - a.sizeBytes) / 1048576;
      const sizePct = a.sizeBytes > 0 ? ((b.sizeBytes - a.sizeBytes) / a.sizeBytes) * 100 : 0;
      const methDiff = b.totalMethods - a.totalMethods;
      const sameHash = a.fileSha === b.fileSha;

      RES.innerHTML = `<section class="obs-sec">
        <div class="obs-sec-head"><h2>${T("تقرير المقارنة الثنائية المحلية (APK A vs APK B)", "Local Binary Diff Report (APK A vs APK B)")}</h2><span class="${sameHash ? "obs-grade" : "obs-grade g-b"}">${sameHash ? "IDENTICAL SHA-256" : "DIFFERENT BUILDS"}</span></div>
        <div class="obs-grid-4">
          <div class="obs-kpi"><span class="obs-kpi-val" style="color:${sizeDiffMB > 0 ? "var(--warn)" : "var(--ok)"}">${sizeDiffMB >= 0 ? "+" : ""}${sizeDiffMB.toFixed(2)} MB</span><span class="obs-kpi-lbl">${T("فرق الحجم", "Size Delta")} (${sizePct >= 0 ? "+" : ""}${sizePct.toFixed(1)}%)</span></div>
          <div class="obs-kpi"><span class="obs-kpi-val">${methDiff >= 0 ? "+" : ""}${methDiff.toLocaleString()}</span><span class="obs-kpi-lbl">${T("فرق دوال DEX", "DEX Methods Delta")}</span></div>
          <div class="obs-kpi"><span class="obs-kpi-val" style="color:${addedP.length ? "var(--bad)" : "var(--ok)"}">+${addedP.length} / -${removedP.length}</span><span class="obs-kpi-lbl">${T("تغيّر الصلاحيات", "Permissions Δ")}</span></div>
          <div class="obs-kpi"><span class="obs-kpi-val">+${addedSO.length} / -${removedSO.length}</span><span class="obs-kpi-lbl">${T("مكتبات .so", "Native .so Δ")}</span></div>
        </div>
        <div class="obs-table-wrap" style="margin-block-start:16px"><table class="obs-table">
          <thead><tr><th>Property</th><th>APK A (${esc(a.fileName)})</th><th>APK B (${esc(b.fileName)})</th></tr></thead>
          <tbody>
            <tr><td>Package</td><td class="ltr">${esc(a.manifest.packageName || "—")}</td><td class="ltr">${esc(b.manifest.packageName || "—")}</td></tr>
            <tr><td>Version</td><td class="ltr">${esc(a.manifest.versionName)} (${a.manifest.versionCode})</td><td class="ltr">${esc(b.manifest.versionName)} (${b.manifest.versionCode})</td></tr>
            <tr><td>minSdk / targetSdk</td><td class="ltr">${a.manifest.minSdk} / ${a.manifest.targetSdk}</td><td class="ltr">${b.manifest.minSdk} / ${b.manifest.targetSdk}</td></tr>
            <tr><td>Signature Scheme</td><td class="ltr">${esc(a.sigScheme)}</td><td class="ltr">${esc(b.sigScheme)}</td></tr>
            <tr><td>16KB ELF Compliance</td><td class="ltr">${a.all16k === null ? "N/A" : a.all16k ? "PASS ✓" : "4KB ⚠"}</td><td class="ltr">${b.all16k === null ? "N/A" : b.all16k ? "PASS ✓" : "4KB ⚠"}</td></tr>
            <tr><td>Exported Components</td><td class="ltr">${a.manifest.exportedCount}</td><td class="ltr">${b.manifest.exportedCount}</td></tr>
          </tbody>
        </table></div>
        <div class="obs-grid-2" style="margin-block-start:16px">
          <div class="obs-callout" style="border-color:${addedP.length ? "var(--bad)" : "var(--ok)"}"><strong>+ Added Permissions (${addedP.length}):</strong><div class="insp-mono" style="margin-block-start:6px">${esc(addedP.join(", ") || "None")}</div></div>
          <div class="obs-callout" style="border-color:var(--ok)"><strong>- Removed Permissions (${removedP.length}):</strong><div class="insp-mono" style="margin-block-start:6px">${esc(removedP.join(", ") || "None")}</div></div>
        </div>
      </section>`;
    } catch (err) {
      RES.innerHTML = `<div class="obs-callout" style="border-color:var(--bad)"><strong>Diff Error:</strong> ${esc(err?.message || String(err))}</div>`;
    }
  }

  function init() {
    if (!window.matchMedia?.("(prefers-reduced-motion: reduce)")?.matches) {
      document.addEventListener("pointermove", (ev) => {
        const card = ev.target.closest?.(".obs-sec, .obs-kpi");
        if (!card) return;
        const r = card.getBoundingClientRect();
        card.style.setProperty("--mx", `${(ev.clientX - r.left).toFixed(1)}px`);
        card.style.setProperty("--my", `${(ev.clientY - r.top).toFixed(1)}px`);
      }, { passive: true });
    }
    document.getElementById("insp-theme-btn")?.addEventListener("click", () => {
      const cur = document.documentElement.getAttribute("data-theme") || "obsidian";
      const next = THEMES[(THEMES.indexOf(cur) + 1) % THEMES.length];
      document.documentElement.setAttribute("data-theme", next);
      try { localStorage.setItem("open_radar_theme_v1", next); } catch {}
    });
    document.getElementById("insp-mode-tabs")?.querySelectorAll("[data-imode]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const mode = btn.dataset.imode;
        document.querySelectorAll("#insp-mode-tabs .obs-tab").forEach((x) => x.classList.toggle("active", x === btn));
        const sw = document.getElementById("insp-single-wrap"), dw = document.getElementById("insp-diff-wrap");
        if (sw) sw.hidden = mode !== "single";
        if (dw) dw.hidden = mode !== "diff";
        if (RES) RES.innerHTML = "";
      });
    });
    const dz = document.getElementById("insp-dropzone"), inp = document.getElementById("insp-file-input");
    inp?.addEventListener("change", () => { if (inp.files?.[0]) analyzeFile(inp.files[0]); });
    if (dz) {
      dz.addEventListener("dragover", (e) => { e.preventDefault(); dz.classList.add("drag"); });
      dz.addEventListener("dragleave", () => dz.classList.remove("drag"));
      dz.addEventListener("drop", (e) => { e.preventDefault(); dz.classList.remove("drag"); if (e.dataTransfer?.files?.[0]) analyzeFile(e.dataTransfer.files[0]); });
    }
    const bindDiffSlot = (dzId, inpId, lblId, slot) => {
      const el = document.getElementById(dzId), fi = document.getElementById(inpId), lb = document.getElementById(lblId);
      const setF = (f) => {
        if (!f) return;
        if (slot === "a") diffFileA = f; else diffFileB = f;
        if (lb) lb.textContent = `✓ ${f.name} (${(f.size / 1048576).toFixed(2)} MB)`;
        if (diffFileA && diffFileB) runDiff();
      };
      fi?.addEventListener("change", () => setF(fi.files?.[0]));
      if (el) {
        el.addEventListener("dragover", (e) => { e.preventDefault(); el.classList.add("drag"); });
        el.addEventListener("dragleave", () => el.classList.remove("drag"));
        el.addEventListener("drop", (e) => { e.preventDefault(); el.classList.remove("drag"); setF(e.dataTransfer?.files?.[0]); });
      }
    };
    bindDiffSlot("insp-dz-a", "insp-file-a", "insp-lbl-a", "a");
    bindDiffSlot("insp-dz-b", "insp-file-b", "insp-lbl-b", "b");
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init);
  else init();
})();
