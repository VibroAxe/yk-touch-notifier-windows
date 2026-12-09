#Requires -Version 5.1
<#
.SYNOPSIS
Installs yk-touch-notifier-windows by running the MSI next to this script.

.DESCRIPTION
yk-touch-notifier-windows is installed with its MSI
(yk-touch-notifier-windows-<version>.msi): double-click it, or run it from
Settings > Apps to remove it. This script stays in the release zip only
because the tray updaters in v0.4.0 to v1.0.0 download the zip and run
"install.ps1 -Yes"; it hands over to the MSI, which takes over the earlier
install (same folder, same sign-in entry) and is used for updates from then
on.

With -Yes it installs silently and enables the Relay in GnuPG
(msiexec /qn CONNECTNOW=1); without it, it opens the MSI's usual wizard.
Windows Installer's log goes to
%LOCALAPPDATA%\yk-touch-notifier-windows\update-msiexec.log.

.PARAMETER Yes
Install silently and enable the Relay in GnuPG, as the old tray updater asks.

.EXAMPLE
powershell -ExecutionPolicy Bypass -File .\install.ps1
#>
[CmdletBinding()]
param([switch]$Yes)
Set-StrictMode -Version 2
$ErrorActionPreference = 'Stop'

$msi = @(Get-ChildItem -Path $PSScriptRoot -Filter 'yk-touch-notifier-windows-*.msi')
if ($msi.Count -ne 1) {
    throw "Expected one yk-touch-notifier-windows-*.msi next to this script, found $($msi.Count). Download the release from https://github.com/VibroAxe/yk-touch-notifier-windows/releases."
}
$logDir = Join-Path $env:LOCALAPPDATA 'yk-touch-notifier-windows'
New-Item -ItemType Directory -Force -Path $logDir | Out-Null
$log = Join-Path $logDir 'update-msiexec.log'

$arguments = "/i `"$($msi[0].FullName)`" /l*v `"$log`""
if ($Yes) { $arguments += ' /qn CONNECTNOW=1' }
Write-Host "Running msiexec $arguments"
$p = Start-Process -FilePath (Join-Path $env:SystemRoot 'System32\msiexec.exe') -ArgumentList $arguments -Wait -PassThru
# 0 = installed, 3010 = installed, restart needed; 1602 = cancelled in the wizard.
switch ($p.ExitCode) {
    0 { Write-Host 'Installed.' }
    3010 { Write-Host 'Installed; Windows asks for a restart.' }
    1602 { Write-Host 'Cancelled.'; exit 1602 }
    default { Write-Host "msiexec failed with exit code $($p.ExitCode); see $log"; exit $p.ExitCode }
}
