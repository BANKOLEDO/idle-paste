# One-time setup. Run in PowerShell as Administrator:
#   .\dev-firewall.ps1
# Allows THIS project's idle-paste.exe through Windows Firewall.
# Air always rebuilds the same exe path, so the prompt never repeats.
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

go build -o idle-paste.exe .
$exe = Join-Path $PSScriptRoot 'idle-paste.exe'

Get-NetFirewallRule -DisplayName 'Idle Paste Dev' -ErrorAction SilentlyContinue |
    Remove-NetFirewallRule
New-NetFirewallRule -DisplayName 'Idle Paste Dev' -Direction Inbound -Action Allow -Program $exe -Profile Any

Write-Host "Allowed: $exe"
