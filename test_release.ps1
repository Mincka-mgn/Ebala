param([switch]$InventoryOnly, [string]$LogDirectory = '', [string]$GoExe = 'go')
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
$env:GO111MODULE='off'; $env:GOOS='windows'; $env:GOARCH='amd64'; $env:GOFLAGS=$null
$manifest = Get-Content TEST_GROUPS.json -Raw -Encoding UTF8 | ConvertFrom-Json
$version = [regex]::Match([IO.File]::ReadAllText((Join-Path $PSScriptRoot 'main_windows.go')), 'const ebalaVersion = "([^"]+)"').Groups[1].Value
if ($manifest.reviewed_for -ne $version) { throw 'Review test groups for the current version first (TEST_GROUPS.md).' }
$actual = @(Get-ChildItem -File *_test.go | ForEach-Object {$_.Name} | Sort-Object)
$expected = @($manifest.files | ForEach-Object {$_.file} | Sort-Object)
if (Compare-Object $actual $expected) { throw 'Test files differ from the reviewed registry; review before build.' }
foreach ($f in $manifest.files) {
    $hash = (Get-FileHash -LiteralPath $f.file -Algorithm SHA256).Hash
    if ($hash -ne $f.sha256) { throw ('Unreviewed test source: ' + $f.file) }
}
if (!$LogDirectory) { $LogDirectory = Join-Path (Split-Path $PSScriptRoot -Parent) ('Tests\release-' + $version) }
New-Item -ItemType Directory -Force $LogDirectory | Out-Null
foreach ($dev in @($false,$true)) {
    $tag = if ($dev) {'ebala_dev'} else {''}
    $label = if ($dev) {'dev'} else {'ordinary'}
    $want = @($manifest.files | Where-Object { $_.group -eq 'active' -and ($dev -or $_.build_tag -ne 'ebala_dev') } | ForEach-Object {$_.tests | ForEach-Object {$_.name}} | Sort-Object)
    $listed = @(& $GoExe test "-tags=$tag" -list '^Test' .)
    if ($LASTEXITCODE -ne 0) { throw "Could not list $label tests" }
    $got = @($listed | Where-Object {$_ -match '^Test\w+$'} | Sort-Object)
    if (Compare-Object $want $got) { throw "Actual $label test set differs from registry" }
    Write-Host "$label reviewed test functions: $($got.Count)"
    if (!$InventoryOnly) {
        $log = Join-Path $LogDirectory ("regression-$label.log")
        $command = 'go test -tags="' + $tag + '" -count=1 -v . > "' + $log + '" 2>&1'
        if ($GoExe -eq 'go') {
            & cmd.exe /d /c $command
            $rc = $LASTEXITCODE
        } else {
            $savedPreference = $ErrorActionPreference
            try {
                $ErrorActionPreference = 'Continue'
                & $GoExe test "-tags=$tag" -count=1 -v . *> $log
                $rc = $LASTEXITCODE
            } finally { $ErrorActionPreference = $savedPreference }
        }
        $bad = @(Select-String -LiteralPath $log -Pattern '^\s*--- (FAIL|SKIP):')
        if ($rc -ne 0 -or $bad.Count -gt 0) { $bad | ForEach-Object {Write-Host $_.Line}; throw "Mandatory $label tests did not pass. $log" }
        $passed = @(Select-String -LiteralPath $log -Pattern '^\s*--- PASS:').Count
        Write-Host "$label PASS=$passed FAIL=0 SKIP=0"
    }
}
