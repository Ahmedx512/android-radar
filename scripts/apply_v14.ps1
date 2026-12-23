# Zero-dependency Windows PowerShell v14.0 Upgrader for Open Android Radar
$ErrorActionPreference = "Stop"
$utf8NoBom = New-Object System.Text.UTF8Encoding($false)

function Read-Utf8($path) {
    return [System.IO.File]::ReadAllText($path, [System.Text.Encoding]::UTF8)
}

function Write-Utf8LF($path, $content) {
    $lf = $content -replace "`r`n", "`n"
    [System.IO.File]::WriteAllText($path, $lf, $utf8NoBom)
}

function Replace-Once($text, $old, $new, $marker) {
    if ($marker -and $text.Contains($marker)) { return $text }
    $idx = $text.IndexOf($old)
    if ($idx -ge 0) {
        return $text.Substring(0, $idx) + $new + $text.Substring($idx + $old.Length)
    }
    return $text
}

Write-Host "=== Applying Open Android Radar v14.0 (PowerShell Engine) ===" -ForegroundColor Cyan

# 1. config/features.json
if (Test-Path "config/features.json") {
    $ff = Get-Content "config/features.json" -Raw -Encoding UTF8 | ConvertFrom-Json
    $ff.version = "14.0.0"
    $ff.flags | Add-Member -NotePropertyName "observatory" -NotePropertyValue $true -Force
    $ff.flags | Add-Member -NotePropertyName "local_apk_inspector" -NotePropertyValue $true -Force
    Write-Utf8LF "config/features.json" (($ff | ConvertTo-Json -Depth 10) + "`n")
    Write-Host "  [OK] config/features.json"
}

# 2. schemas/apps.schema.json
if (Test-Path "schemas/apps.schema.json") {
    $sc = Get-Content "schemas/apps.schema.json" -Raw -Encoding UTF8 | ConvertFrom-Json
    $sc.description = "Formal JSON Schema for Open Android Radar catalog (go-radar/14.0, schema_version 9)."
    $sc.properties | Add-Member -NotePropertyName "observatory_url" -NotePropertyValue ([PSCustomObject]@{ type = "string" }) -Force
    $sc.properties | Add-Member -NotePropertyName "inspect_url" -NotePropertyValue ([PSCustomObject]@{ type = "string" }) -Force
    Write-Utf8LF "schemas/apps.schema.json" (($sc | ConvertTo-Json -Depth 10) + "`n")
    Write-Host "  [OK] schemas/apps.schema.json"
}

# 3. main.go
if (Test-Path "main.go") {
    $mg = Read-Utf8 "main.go"
    $mg = $mg.Replace('engineVersion      = "go-radar/13.0"', 'engineVersion      = "go-radar/14.0"')
    $mg = Replace-Once $mg "`tDigestURL        string             ``json:`"digest_url,omitempty`"``" "`tDigestURL        string             ``json:`"digest_url,omitempty`"```n`tObservatoryURL   string             ``json:`"observatory_url,omitempty`"```n`tInspectURL       string             ``json:`"inspect_url,omitempty`"``" "ObservatoryURL"
    $mg = Replace-Once $mg "`tstaticPages, alternativePages, obtainiumPacks, genErr := generateStaticSiteAndPacks(items, outCats, altsCfg, preStats, aotw, digestURL, now)" "`tobservatoryURL := generateObservatory(items, outCats, preStats, now, flags.Enabled(`"observatory`"))`n`tinspectURL := generateInspectPages(flags.Enabled(`"local_apk_inspector`"))`n`tstaticPages, alternativePages, obtainiumPacks, genErr := generateStaticSiteAndPacks(items, outCats, altsCfg, preStats, aotw, digestURL, now)" "generateObservatory("
    $mg = Replace-Once $mg "`t`tDigestURL:        digestURL," "`t`tDigestURL:        digestURL,`n`t`tObservatoryURL:   observatoryURL,`n`t`tInspectURL:       inspectURL," "ObservatoryURL:"
    Write-Utf8LF "main.go" $mg
    Write-Host "  [OK] main.go"
}

# 4. static_gen.go
if (Test-Path "static_gen.go") {
    $sg = Read-Utf8 "static_gen.go"
    $oldSm = '{Loc: siteURL + staticAltDir + "/", LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.85", Links: pair(siteURL+staticAltDir+"/", siteURL+staticENDir+"/"+staticAltDir+"/")},'
    $newSm = $oldSm + "`n`t`t" + '{Loc: siteURL + observatoryDir + "/", LastMod: todayStr, ChangeFreq: "daily", Priority: "0.9", Links: pair(siteURL+observatoryDir+"/", siteURL+staticENDir+"/"+observatoryDir+"/")},' + "`n`t`t" + '{Loc: siteURL + staticENDir + "/" + observatoryDir + "/", LastMod: todayStr, ChangeFreq: "daily", Priority: "0.9", Links: pair(siteURL+observatoryDir+"/", siteURL+staticENDir+"/"+observatoryDir+"/")},' + "`n`t`t" + '{Loc: siteURL + inspectDir + "/", LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.85", Links: pair(siteURL+inspectDir+"/", siteURL+staticENDir+"/"+inspectDir+"/")},' + "`n`t`t" + '{Loc: siteURL + staticENDir + "/" + inspectDir + "/", LastMod: todayStr, ChangeFreq: "weekly", Priority: "0.85", Links: pair(siteURL+inspectDir+"/", siteURL+staticENDir+"/"+inspectDir+"/")},'
    $sg = Replace-Once $sg $oldSm $newSm "observatoryDir"
    $sg = Replace-Once $sg '<a href="../digest/">Digest</a> • <a href="../status.json">Status</a>' '<a href="./observatory/">Observatory</a> • <a href="./inspect/">APK Lab</a> • <a href="../digest/">Digest</a> • <a href="../status.json">Status</a>' './observatory/'
    Write-Utf8LF "static_gen.go" $sg
    Write-Host "  [OK] static_gen.go"
}

# 5. index.html
if (Test-Path "index.html") {
    $idx = Read-Utf8 "index.html"
    $idx = $idx.Replace("?v=13", "?v=14").Replace("go-radar/13.0", "go-radar/14.0").Replace("Go 13.0 + Score 4.0 + Static API v1", "Go 14.0 + Observatory 2.0 + Local APK Lab")
    $idx = Replace-Once $idx '<button type="button" data-proxy-click="info-open-btn">صحة المحرك</button>' "<a href=`"./observatory/`">المرصد الإحصائي</a>`n          <a href=`"./inspect/`">فاحص APK</a>`n          <button type=`"button`" data-proxy-click=`"info-open-btn`">صحة المحرك</button>" '<a href="./observatory/">المرصد الإحصائي</a>'
    $idx = Replace-Once $idx '<a href="./digest/">النشرة الأسبوعية</a> •' "<a href=`"./observatory/`">مرصد المصادر المفتوحة</a> •`n        <a href=`"./inspect/`">فاحص APK المحلي</a> •`n        <a href=`"./digest/`">النشرة الأسبوعية</a> •" "مرصد المصادر المفتوحة"
    $idx = Replace-Once $idx '<a class="chip-action" href="./digest/" id="digest-home-link">النشرة الأسبوعية</a>' '<div style="display:flex;gap:8px;flex-wrap:wrap"><a class="chip-action" href="./observatory/">المرصد الإحصائي 2.0</a><a class="chip-action" href="./inspect/">فاحص APK المحلي</a><a class="chip-action" href="./digest/" id="digest-home-link">النشرة الأسبوعية</a></div>' "المرصد الإحصائي 2.0"
    Write-Utf8LF "index.html" $idx
    Write-Host "  [OK] index.html"
}

# 6. sw.js
if (Test-Path "sw.js") {
    $sw = Read-Utf8 "sw.js"
    $sw = $sw.Replace('const SW_VERSION = "v14";', 'const SW_VERSION = "v15";').Replace("?v=13", "?v=14")
    $sw = Replace-Once $sw 'url.pathname.includes("/digest/") || url.pathname.includes("/badge/") ||' "url.pathname.includes(`"/observatory/`") || url.pathname.endsWith(`"/observatory`") ||`n    url.pathname.includes(`"/inspect/`") || url.pathname.endsWith(`"/inspect`") ||`n    url.pathname.includes(`"/digest/`") || url.pathname.includes(`"/badge/`") ||" '"/observatory/"'
    Write-Utf8LF "sw.js" $sw
    Write-Host "  [OK] sw.js"
}

# 7. .github/workflows/go.yml & ci.yml
if (Test-Path ".github/workflows/go.yml") {
    $gy = Read-Utf8 ".github/workflows/go.yml"
    $gy = $gy.Replace("radar-cache-v13-", "radar-cache-v14-").Replace("go-radar/13.0", "go-radar/14.0")
    $gy = Replace-Once $gy "for f in index.html style.css app.js sw.js" "for f in index.html style.css observatory.css app.js sw.js" "observatory.css"
    $gy = Replace-Once $gy "for d in js data config docs schemas fonts icons app alternatives en obtainium badge feed digest api og sitemaps;" "for d in js data config docs schemas fonts icons app alternatives en obtainium badge feed digest api og sitemaps observatory inspect;" "observatory inspect;"
    $gy = Replace-Once $gy 'test -z "$(gofmt -l .)"' 'gofmt -d . && test -z "$(gofmt -l .)"' "gofmt -d ."
    Write-Utf8LF ".github/workflows/go.yml" $gy
    Write-Host "  [OK] .github/workflows/go.yml"
}
if (Test-Path ".github/workflows/ci.yml") {
    $cy = Read-Utf8 ".github/workflows/ci.yml"
    $cy = Replace-Once $cy 'test -z "$(gofmt -l .)"' 'gofmt -d . && test -z "$(gofmt -l .)"' "gofmt -d ."
    Write-Utf8LF ".github/workflows/ci.yml" $cy
    Write-Host "  [OK] .github/workflows/ci.yml"
}

# 8. Fix intelligence.go single-line ifs & static_gen.go double blank
if (Test-Path "intelligence.go") {
    $ig = Read-Utf8 "intelligence.go"
    $ig = $ig.Replace("`t`tif risers[i].Stars7d != nil { ai = *risers[i].Stars7d }`n`t`tif risers[j].Stars7d != nil { aj = *risers[j].Stars7d }", "`t`tif risers[i].Stars7d != nil {`n`t`t`tai = *risers[i].Stars7d`n`t`t}`n`t`tif risers[j].Stars7d != nil {`n`t`t`taj = *risers[j].Stars7d`n`t`t}")
    $ig = $ig.Replace("`t`t`tif r.Stars7d != nil { s7 = *r.Stars7d }", "`t`t`tif r.Stars7d != nil {`n`t`t`t`ts7 = *r.Stars7d`n`t`t`t}")
    Write-Utf8LF "intelligence.go" $ig
    Write-Host "  [OK] intelligence.go gofmt fixes"
}

Write-Host "=== v14.0 PowerShell Upgrade Completed! ===" -ForegroundColor Green
