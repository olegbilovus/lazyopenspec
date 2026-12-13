#!/usr/bin/env pwsh
# Builds lazyopenspec, launches two simulated repos (web-app + api-service)
# via Git Bash, records demo/demo.tape with VHS, and compresses docs/media/demo.gif.
Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$repo = (Resolve-Path (Join-Path $PSScriptRoot "..")).Path
$work = Join-Path $repo "dist\demo-work"
$rawGif = Join-Path $repo "dist\demo-raw.gif"
$outGif = Join-Path $repo "docs\media\demo.gif"

# Refresh PATH so winget/scoop installs (vhs, ttyd, ffmpeg) are always visible.
$machinePath = [System.Environment]::GetEnvironmentVariable("Path", "Machine")
$userPath = [System.Environment]::GetEnvironmentVariable("Path", "User")
$env:Path = "$work;$machinePath;$userPath"

$gitBash = "C:\Program Files\Git\bin\bash.exe"
if (-not (Test-Path $gitBash)) {
    throw "Git Bash not found at $gitBash (needed to run scripts/swarm-sim.sh)"
}
foreach ($tool in @("go", "vhs", "ttyd", "ffmpeg")) {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) {
        throw "Required tool '$tool' not found in PATH"
    }
}

if (Test-Path $work) {
    Remove-Item -Recurse -Force $work
}
New-Item -ItemType Directory -Force -Path $work | Out-Null

Push-Location $repo
$sim1 = $null
$sim2 = $null
try {
    Write-Host "Building lazyopenspec into $work..."
    go build -trimpath -o (Join-Path $work "lazyopenspec.exe") .
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }

    $simScript = ($repo -replace '\\', '/') + "/scripts/swarm-sim.sh"
    $webDir = ($work -replace '\\', '/') + "/web-app"
    $apiDir = ($work -replace '\\', '/') + "/api-service"

    Write-Host "Starting simulated agent swarms (web-app & api-service)..."
    $env:MIN_DELAY_DS = "4"
    $env:MAX_DELAY_DS = "14"
    $env:AGENTS = "3"
    $sim1 = Start-Process -FilePath $gitBash -ArgumentList "`"$simScript`" `"$webDir`"" -PassThru -WindowStyle Hidden
    $env:MIN_DELAY_DS = "10"
    $env:MAX_DELAY_DS = "22"
    $env:AGENTS = "1"
    $sim2 = Start-Process -FilePath $gitBash -ArgumentList "`"$simScript`" `"$apiDir`"" -PassThru -WindowStyle Hidden
    Remove-Item Env:AGENTS, Env:MIN_DELAY_DS, Env:MAX_DELAY_DS -ErrorAction SilentlyContinue

    # Wait for both simulated repos to initialize their openspec/ dir and baseline commit.
    $ready = $false
    $deadline = (Get-Date).AddSeconds(20)
    while ((Get-Date) -lt $deadline) {
        if ((Test-Path (Join-Path $work "web-app\openspec\changes")) -and
            (Test-Path (Join-Path $work "web-app\.git\HEAD")) -and
            (Test-Path (Join-Path $work "api-service\openspec\changes")) -and
            (Test-Path (Join-Path $work "api-service\.git\HEAD"))) {
            $ready = $true
            break
        }
        Start-Sleep -Milliseconds 250
    }
    if (-not $ready) {
        throw "Simulated repos failed to initialize under $work"
    }
    Start-Sleep -Seconds 2

    Write-Host "Recording demo/demo.tape with VHS..."
    vhs demo/demo.tape
    if ($LASTEXITCODE -ne 0) { throw "vhs recording failed" }

    Write-Host "Compressing $rawGif -> $outGif..."
    ffmpeg -y -i $rawGif -filter_complex "fps=12,tpad=stop_mode=clone:stop_duration=2,split[a][b];[a]palettegen=max_colors=64:stats_mode=diff[p];[b][p]paletteuse=dither=none:diff_mode=rectangle" $outGif
    if ($LASTEXITCODE -ne 0) { throw "ffmpeg compression failed" }

    Write-Host "Done! Updated docs/media/demo.gif and docs/media/demo.png"
}
finally {
    Pop-Location
    foreach ($p in @($sim1, $sim2)) {
        if ($null -ne $p -and -not $p.HasExited) {
            try { taskkill /PID $p.Id /T /F 2>$null | Out-Null } catch {}
        }
    }
    Start-Sleep -Milliseconds 300
    Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
}
