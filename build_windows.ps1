$ErrorActionPreference='Stop'
Set-Location $PSScriptRoot
$env:GO111MODULE='off'; $env:GOOS='windows'; $env:GOARCH='amd64'; $env:GOFLAGS=$null
$version=[regex]::Match([IO.File]::ReadAllText((Join-Path $PSScriptRoot 'main_windows.go')),'const ebalaVersion = "([^"]+)"').Groups[1].Value
if ($version -notmatch '^\d+\.\d+(\.\d+)?$') {throw 'Version not found'}
& (Join-Path $PSScriptRoot 'test_release.ps1')
$root=Join-Path (Split-Path $PSScriptRoot -Parent) 'Build'
$dest=Join-Path $root ('Ebala_'+$version)
if (Test-Path $dest) {throw "Build already exists: $dest"}
$stage=Join-Path $root ('_Ebala_'+$version+'_'+$PID)
New-Item -ItemType Directory -Force $stage | Out-Null
try {
    foreach($name in @('Catalog','Databases','Help','Maps','Resources','WindData','API.md')){
        Copy-Item -LiteralPath (Join-Path $PSScriptRoot $name) -Destination $stage -Recurse
    }
    $pdfDir=Join-Path $stage 'Help\Normatives\PDF'
    if(Test-Path -LiteralPath $pdfDir){Remove-Item -LiteralPath $pdfDir -Recurse -Force}
    & go build '-ldflags=-H=windowsgui -s -w' -o (Join-Path $stage ("Ebala_$version.exe")) .
    if($LASTEXITCODE -ne 0){throw 'Ordinary build failed'}
    & go build -tags ebala_dev '-ldflags=-H=windowsgui -s -w' -o (Join-Path $stage ("Ebala_"+$version+"_Test.exe")) .
    if($LASTEXITCODE -ne 0){throw 'Test build failed'}
    Move-Item -LiteralPath $stage -Destination $dest
    Write-Host "Built $dest"
} catch {
    Write-Host "Incomplete build staging: $stage"
    throw
}
