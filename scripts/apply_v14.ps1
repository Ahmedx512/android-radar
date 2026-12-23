$ErrorActionPreference = "Stop"
$utf8NoBom = New-Object System.Text.UTF8Encoding($false)
function Read-U($p) { [System.IO.File]::ReadAllText($p, [System.Text.Encoding]::UTF8) }
function Write-U($p, $c) { [System.IO.File]::WriteAllText($p, ($c -replace "`r`n", "`n"), $utf8NoBom) }

Write-Host "=== Open Android Radar v14.2 Setup (PowerShell) ===" -ForegroundColor Cyan

if (Test-Path "main.go") {
    $mg = Read-U "main.go"
    if (-not $mg.Contains("ObservatoryURL")) {
        $mg = $mg -replace '(\tFeedURL\s+string\s+`json:"feed_url"`)', "`$1`n`tObservatoryURL   string             ``json:`"observatory_url,omitempty`"```n`tInspectURL       string             ``json:`"inspect_url,omitempty`"``"
    }
    if (-not $mg.Contains("generateObservatory(")) {
        $mg = $mg.Replace("`tout := RadarOutput{", "`tobservatoryURL := generateObservatory(items, outCats, stats, now, true)`n`tinspectURL := generateInspectPages(true)`n`tout := RadarOutput{")
    }
    if (-not $mg.Contains("ObservatoryURL:")) {
        $mg = $mg -replace '(\t\tFeedURL:\s*siteURL \+ feedFile,)', "`$1`n`t`tObservatoryURL:   observatoryURL,`n`t`tInspectURL:       inspectURL,"
    }
    Write-U "main.go" $mg
    Write-Host "  [OK] main.go"
}

if (Test-Path "index.html") {
    $idx = Read-U "index.html"
    if (-not $idx.Contains("./observatory/")) {
        $idx = $idx.Replace('<footer class="site-footer">', "<footer class=`"site-footer`">`n        <a href=`"./observatory/`">مرصد المصادر المفتوحة 2.0</a> •`n        <a href=`"./inspect/`">فاحص APK المحلي</a> •")
    }
    Write-U "index.html" $idx
    Write-Host "  [OK] index.html"
}

if (Test-Path ".github/workflows/go.yml") {
    $gy = Read-U ".github/workflows/go.yml"
    if (-not $gy.Contains("observatory.css")) {
        $gy = $gy.Replace("style.css ", "style.css observatory.css ")
    }
    if (-not $gy.Contains("observatory inspect")) {
        $gy = $gy -replace '(for d in [^;]+?)(;)', '$1 observatory inspect$2'
    }
    Write-U ".github/workflows/go.yml" $gy
    Write-Host "  [OK] .github/workflows/go.yml"
}

Write-Host "=== DONE! Open GitHub Desktop -> Commit -> Push origin! ===" -ForegroundColor Green
