# Dev server with auto-restart on edit. Usage: .\dev.ps1
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

$air = Join-Path (go env GOPATH) 'bin\air.exe'
if (-not (Test-Path $air)) {
    Write-Host 'Installing air (one time)...'
    go install github.com/air-verse/air@latest
}

& $air
