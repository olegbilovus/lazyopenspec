#!/usr/bin/env pwsh
# Builds lazyopenspec, prepares demo repos (web-app + linked worktree
# web-app-auth + api-service) via Git Bash, launches simulated agents,
# records demo/demo.tape with VHS, and compresses docs/media/demo.gif.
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
    throw "Git Bash not found at $gitBash (needed to run scripts/demo-setup.sh and scripts/swarm-sim.sh)"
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
$live = $null
try {
    Write-Host "Building lazyopenspec into $work..."
    go build -trimpath -o (Join-Path $work "lazyopenspec.exe") .
    if ($LASTEXITCODE -ne 0) { throw "go build failed" }

    $setupScript = ($repo -replace '\\', '/') + "/scripts/demo-setup.sh"
    $simScript = ($repo -replace '\\', '/') + "/scripts/swarm-sim.sh"
    $workPosix = ($work -replace '\\', '/')
    $webDir = "$workPosix/web-app"
    $apiDir = "$workPosix/api-service"

    Write-Host "Preparing demo repos (web-app, linked worktree web-app-auth, api-service)..."
    & $gitBash $setupScript $workPosix
    if ($LASTEXITCODE -ne 0) { throw "demo-setup.sh failed" }

    Write-Host "Starting simulated agent swarms (web-app & api-service)..."
    $env:SKIP_INIT = "1"
    $env:NO_COMMIT = "1"
    $env:MIN_DELAY_DS = "10"
    $env:MAX_DELAY_DS = "20"
    $env:AGENTS = "2"
    $sim1 = Start-Process -FilePath $gitBash -ArgumentList "`"$simScript`" `"$webDir`"" -PassThru -WindowStyle Hidden

    $env:NO_COMMIT = "0"
    $env:MIN_DELAY_DS = "10"
    $env:MAX_DELAY_DS = "20"
    $env:AGENTS = "1"
    $sim2 = Start-Process -FilePath $gitBash -ArgumentList "`"$simScript`" `"$apiDir`"" -PassThru -WindowStyle Hidden
    Remove-Item Env:SKIP_INIT, Env:NO_COMMIT, Env:AGENTS, Env:MIN_DELAY_DS, Env:MAX_DELAY_DS -ErrorAction SilentlyContinue

    Start-Sleep -Seconds 1
    $live = Start-Process -FilePath $gitBash -ArgumentList "`"$setupScript`" --live-edits `"$workPosix`"" -PassThru -WindowStyle Hidden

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
    foreach ($p in @($live, $sim1, $sim2)) {
        if ($null -ne $p -and -not $p.HasExited) {
            try { taskkill /PID $p.Id /T /F 2>$null | Out-Null } catch {}
        }
    }
    Start-Sleep -Milliseconds 300
    Remove-Item -Recurse -Force $work -ErrorAction SilentlyContinue
}
