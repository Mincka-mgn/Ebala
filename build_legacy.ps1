param(
    [string]$GoRoot = 'C:\Ebala\Toolchains\go1.20.14',
    [string]$GoCache = 'C:\Ebala\Toolchains\cache-go1.20.14'
)
$ErrorActionPreference='Stop'
Set-Location $PSScriptRoot
$names=@('GOROOT','GOCACHE','GOENV','GO111MODULE','GOOS','GOARCH','CGO_ENABLED','GOAMD64','GOFLAGS')
$saved=@{}
foreach($n in $names){$saved[$n]=[Environment]::GetEnvironmentVariable($n,'Process')}
try {
    $env:GOROOT=$GoRoot; $env:GOCACHE=$GoCache; $env:GOENV='off'
    $env:GO111MODULE='off'; $env:GOOS='windows'; $env:GOARCH='amd64'
    $env:CGO_ENABLED='0'; $env:GOAMD64='v1'; $env:GOFLAGS=''
    $go=Join-Path $GoRoot 'bin\go.exe'
    if(!(Test-Path -LiteralPath $go)){throw 'Go 1.20.14 not installed; specify -GoRoot'}
    $v=& $go version
    if($LASTEXITCODE -ne 0 -or $v -ne 'go version go1.20.14 windows/amd64'){throw "Unexpected compiler: $v"}
    $version=[regex]::Match([IO.File]::ReadAllText((Join-Path $PSScriptRoot 'main_windows.go')),'const ebalaVersion = "([^"]+)"').Groups[1].Value
    if($version -notmatch '^\d+\.\d+(\.\d+)?$'){throw 'Version not found'}
    $parent=Split-Path $PSScriptRoot -Parent
    $dest=Join-Path $parent ("Build\Ebala_"+$version+"_Legacy")
    if(Test-Path $dest){throw "Build already exists: $dest"}
    & (Join-Path $PSScriptRoot 'test_release.ps1') -GoExe $go -LogDirectory (Join-Path $parent ("Tests\release-"+$version+"-legacy"))
    $stage=$dest+'_staging_'+$PID
    New-Item -ItemType Directory -Force $stage | Out-Null
    foreach($name in @('Catalog','Databases','Help','Maps','Resources','WindData','API.md')){
        Copy-Item -LiteralPath (Join-Path $PSScriptRoot $name) -Destination $stage -Recurse
    }
    $pdfDir=Join-Path $stage 'Help\Normatives\PDF'
    if(Test-Path -LiteralPath $pdfDir){Remove-Item -LiteralPath $pdfDir -Recurse -Force}
    foreach($tag in @('','ebala_dev')){
        $name=if($tag){"Ebala_"+$version+"_Legacy_Test.exe"}else{"Ebala_"+$version+"_Legacy.exe"}
        & $go build "-tags=$tag" '-ldflags=-H=windowsgui -s -w' -o (Join-Path $stage $name) .
        if($LASTEXITCODE -ne 0){throw "Build failed: $name"}
    }
    Move-Item -LiteralPath $stage -Destination $dest
    Write-Host "Built $dest"
} finally {
    foreach($n in $names){[Environment]::SetEnvironmentVariable($n,$saved[$n],'Process')}
}