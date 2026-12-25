# Run on a trusted build machine with Go, Node, pnpm, Git and tar.
[CmdletBinding()]
param(
    [string]$PnpmScript,
    [switch]$Offline
)
$ErrorActionPreference = 'Stop'
function Invoke-BuildStep {
    param([string]$Executable, [string[]]$Arguments)
    & $Executable @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Executable failed with exit code $LASTEXITCODE" }
}
$root = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$work = Join-Path $root ('tmp/build-' + [guid]::NewGuid().ToString('N'))
$source = Join-Path $work 'source.zip'
$oldOS, $oldArch, $oldCgo = $env:GOOS, $env:GOARCH, $env:CGO_ENABLED
New-Item -ItemType Directory -Path $work -Force | Out-Null
Push-Location $root
try {
    $revision = git rev-parse --verify HEAD
    if ($LASTEXITCODE -or $revision -notmatch '^[a-f0-9]{40}$') { throw 'No Git revision' }
    $output = Join-Path $root ('tmp/ravshan-site-' + $revision.Substring(0,7) + '.tar.gz')
    Invoke-BuildStep git @('archive','-o',$source,$revision,'backend','src','assets','index.html','package.json','pnpm-lock.yaml')
    Expand-Archive -LiteralPath $source -DestinationPath $work
    Set-Location $work
    Set-Content -LiteralPath revision -Value $revision -NoNewline -Encoding ascii
    $install = @('install','--frozen-lockfile')
    if ($Offline) { $install += '--offline' }
    if ($PnpmScript) {
        Invoke-BuildStep node (@($PnpmScript) + $install)
    } else {
        Invoke-BuildStep pnpm $install
    }
    Invoke-BuildStep node @('node_modules/vite/bin/vite.js','build')
    Set-Location backend
    $env:GOOS='linux'
    $env:CGO_ENABLED='0'
    foreach ($arch in @('amd64','arm64')) {
        $env:GOARCH=$arch
        Invoke-BuildStep go @('build','-trimpath','-ldflags=-s -w','-o',"../api-$arch",'./cmd/api')
    }
    Set-Location $work
    Invoke-BuildStep tar @('-czf',$output,'revision','api-amd64','api-arm64','dist')
    Write-Output $output
    Write-Output (Get-FileHash -LiteralPath $output -Algorithm SHA256).Hash.ToLowerInvariant()
} finally {
    $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = $oldOS, $oldArch, $oldCgo
    Pop-Location
}
