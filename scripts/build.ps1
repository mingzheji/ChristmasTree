[CmdletBinding()]
param(
    [switch]$SkipTest,
    [switch]$WithInstaller,
    [switch]$Run,
    [switch]$Clean
)

$ErrorActionPreference = 'Stop'

$repoRoot = Split-Path -Parent $PSScriptRoot
Push-Location $repoRoot

try {
    # Ensure GOCACHE is available even in restricted/headless environments
    if ([string]::IsNullOrWhiteSpace($env:GOCACHE)) {
        $localCache = Join-Path $repoRoot '.cache\gobuild'
        New-Item -ItemType Directory -Force -Path $localCache | Out-Null
        $env:GOCACHE = $localCache
    }

    if ($Clean) {
        $buildDir = Join-Path $repoRoot 'build'
        if (Test-Path $buildDir) {
            Write-Host '==> Cleaning build/ ...' -ForegroundColor Yellow
            Remove-Item -Recurse -Force $buildDir
        }
    }

    if (-not $SkipTest) {
        Write-Host '==> Running go test ./... ...' -ForegroundColor Cyan
        & go test ./...
        if ($LASTEXITCODE -ne 0) {
            throw "go test failed with exit code $LASTEXITCODE"
        }
    }

    # Stop running ChristmasTree.exe so the output binary is not locked on Windows
    $running = Get-Process -Name 'ChristmasTree' -ErrorAction SilentlyContinue
    if ($running) {
        Write-Host '==> Stopping running ChristmasTree.exe ...' -ForegroundColor Yellow
        $running | Stop-Process -Force
        Start-Sleep -Milliseconds 300
    }

    $buildArgs = @('tool', 'mygo', 'build')
    if (-not $WithInstaller) {
        $buildArgs += '-skip-installer'
    }

    Write-Host ("==> Running go {0} ..." -f ($buildArgs -join ' ')) -ForegroundColor Cyan
    & go @buildArgs
    if ($LASTEXITCODE -ne 0) {
        throw "mygo build failed with exit code $LASTEXITCODE"
    }

    $exePath = Join-Path $repoRoot 'build\windows-amd64\ChristmasTree.exe'
    if (Test-Path $exePath) {
        $sizeMB = [Math]::Round((Get-Item $exePath).Length / 1MB, 2)
        Write-Host ("==> Build succeeded: {0} ({1} MB)" -f $exePath, $sizeMB) -ForegroundColor Green
    }

    if ($Run) {
        if (-not (Test-Path $exePath)) {
            throw "Executable not found: $exePath"
        }
        Write-Host '==> Launching ChristmasTree.exe ...' -ForegroundColor Cyan
        Start-Process -FilePath $exePath
    }
}
finally {
    Pop-Location
}
