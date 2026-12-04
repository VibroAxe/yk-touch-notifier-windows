#Requires -Version 5.1
<#
.SYNOPSIS
Removes yk-touch-notifier-windows, reversing install.ps1.

.DESCRIPTION
1. Removes the scdaemon-program line that points at the installed Relay from
   gpg-agent.conf (and turns back any line install turned into a comment),
   leaving every other byte as it was, then restarts GnuPG's daemons
   (gpgconf --kill all) so gpg-agent uses the real scdaemon again.
2. Stops the Notifier and removes its sign-in entry.
3. Deletes the installed programs.
Settings and logs are kept unless -RemoveSettings is given.

.PARAMETER Yes
Answer yes to every question.

.PARAMETER RemoveSettings
Also delete the settings file and the log folder.

.EXAMPLE
powershell -ExecutionPolicy Bypass -File .\uninstall.ps1
#>
[CmdletBinding()]
param(
    [string]$InstallDir,
    [switch]$Yes,
    [switch]$RemoveSettings,
    [string]$RunKey
)
Set-StrictMode -Version 2
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'install-common.ps1')
if (-not $InstallDir) { $InstallDir = $DefaultInstallDir }
if (-not $RunKey) { $RunKey = $DefaultRunKey }

$relay = Join-Path $InstallDir $RelayExe
$gpgconf = Find-GpgConf
$conf = Get-AgentConfPath $gpgconf

Write-Host "This removes $Product from $InstallDir, takes its line out of"
Write-Host "$conf and restarts GnuPG's daemons (gpgconf --kill all)."
if (-not (Confirm-Step 'Continue?' -Yes:$Yes)) { Write-Host 'Nothing changed.'; return }

# --- 1. gpg-agent.conf
$text = Read-Conf $conf
$before = $text
$text = [regex]::Replace($text, $ScdaemonLinePattern, {
    param($m)
    if (Test-SamePath $m.Groups['path'].Value $relay) { return '' }
    return $m.Value
})
$text = [regex]::Replace($text, '(?m)^' + [regex]::Escape($DisabledPrefix), '')
if ($text -ne $before) {
    Write-Conf $conf $text
    Write-Host 'Removed the scdaemon-program line from gpg-agent.conf.'
} else {
    Write-Host 'gpg-agent.conf had no line for this install.'
}
Restart-GnuPG $gpgconf # gpg-agent lets go of the Relay and uses scdaemon again

# --- 2. Notifier
Get-Process -Name ($NotifierExe -replace '\.exe$') -ErrorAction SilentlyContinue |
    Where-Object { $_.Path -and (Test-SamePath (Split-Path $_.Path) $InstallDir) } |
    ForEach-Object { Stop-Process -Id $_.Id; $_.WaitForExit(5000) | Out-Null }
if (Get-ItemProperty -Path $RunKey -Name $Product -ErrorAction SilentlyContinue) {
    Remove-ItemProperty -Path $RunKey -Name $Product
}
Write-Host 'Notifier stopped and removed from sign-in.'

# --- 3. files
if (Test-Path $InstallDir) {
    Remove-Item -Recurse -Force $InstallDir
    Write-Host "Deleted $InstallDir"
}
if ($RemoveSettings) {
    foreach ($dir in (Join-Path $env:APPDATA $Product), (Join-Path $env:LOCALAPPDATA $Product)) {
        if (Test-Path $dir) { Remove-Item -Recurse -Force $dir; Write-Host "Deleted $dir" }
    }
}
Write-Host ''
Write-Host 'Uninstalled. GnuPG now uses scdaemon directly, as before.'
