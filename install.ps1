#Requires -Version 5.1
<#
.SYNOPSIS
Installs yk-touch-notifier-windows for the current user. No administrator
rights are needed.

.DESCRIPTION
1. Finds the two programs: next to this script (a downloaded release), in
   -From, or, in a source checkout without them, builds them with Go.
2. Runs the new Relay once to check Windows allows it (for example, that
   Smart App Control does not block it). If not, stops here, having changed
   nothing.
3. Stops the installed Notifier and copies both programs to
   %LOCALAPPDATA%\Programs\yk-touch-notifier-windows\. If that fails, the
   Notifier is started again.
4. Starts the Notifier at sign-in (an HKCU Run entry) and starts it now.
5. Shows the scdaemon-program line for gpg-agent.conf and, if you agree, adds
   it and restarts GnuPG's daemons (gpgconf --kill all). Running install again
   never adds a second line.

Undo with uninstall.ps1, or by hand: remove the scdaemon-program line from
gpg-agent.conf and run "gpgconf --kill all".

.PARAMETER From
Folder holding yktn-relay.exe and yktn-notifier.exe to install.

.PARAMETER Yes
Answer yes to every question.

.EXAMPLE
powershell -ExecutionPolicy Bypass -File .\install.ps1
#>
[CmdletBinding()]
param(
    [string]$From,
    [string]$InstallDir,
    [switch]$Yes,
    [string]$RunKey
)
Set-StrictMode -Version 2
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'install-common.ps1')
if (-not $InstallDir) { $InstallDir = $DefaultInstallDir }
if (-not $RunKey) { $RunKey = $DefaultRunKey }

function Test-Programs([string]$Dir) {
    return $Dir -and (Test-Path (Join-Path $Dir $RelayExe)) -and (Test-Path (Join-Path $Dir $NotifierExe))
}

# Builds both programs from this source checkout into a temporary folder.
function Build-Programs {
    $go = Get-Command go.exe -ErrorAction SilentlyContinue
    if ($go) { $go = $go.Source } elseif (Test-Path 'C:\Program Files\Go\bin\go.exe') { $go = 'C:\Program Files\Go\bin\go.exe' }
    else { throw "No $RelayExe and $NotifierExe next to this script, and Go is not installed to build them. Download the release zip from https://github.com/VibroAxe/$Product/releases instead." }

    $version = 'dev'
    $git = Get-Command git.exe -ErrorAction SilentlyContinue
    if ($git) {
        $described = & $git.Source -C $PSScriptRoot describe --tags --always --dirty 2>$null
        if ($LASTEXITCODE -eq 0 -and $described) { $version = "$described" }
    }
    $out = Join-Path $env:TEMP "$Product-build-$([guid]::NewGuid().ToString('N'))"
    New-Item -ItemType Directory -Path $out | Out-Null
    Write-Host "Building $version with Go (no prebuilt programs found)..."
    Push-Location $PSScriptRoot
    try {
        & $go build -trimpath -ldflags "-s -w -X main.version=$version" -o (Join-Path $out $RelayExe) ./cmd/yktn-relay
        if ($LASTEXITCODE -ne 0) { throw 'Building yktn-relay failed.' }
        & $go build -trimpath -ldflags "-s -w -H=windowsgui -X main.version=$version" -o (Join-Path $out $NotifierExe) ./cmd/yktn-notifier
        if ($LASTEXITCODE -ne 0) { throw 'Building yktn-notifier failed.' }
    } finally { Pop-Location }
    return $out
}

# --- 1. find the programs
if ($From) {
    if (-not (Test-Programs $From)) { throw "$From does not hold both $RelayExe and $NotifierExe." }
    $source = (Resolve-Path $From).Path
} elseif (Test-Programs $PSScriptRoot) {
    $source = $PSScriptRoot
} elseif (Test-Path (Join-Path $PSScriptRoot 'go.mod')) {
    $source = Build-Programs
} else {
    throw "No $RelayExe and $NotifierExe next to this script. Download the release zip from https://github.com/VibroAxe/$Product/releases."
}
Write-Host "Installing from $source to $InstallDir"

$gpgconf = Find-GpgConf
$relay = Join-Path $InstallDir $RelayExe
$notifier = Join-Path $InstallDir $NotifierExe

# Stops running Notifiers: only the installed one, or every other one.
function Stop-Notifiers([switch]$Installed) {
    Get-Process -Name ($NotifierExe -replace '\.exe$') -ErrorAction SilentlyContinue |
        Where-Object { $isInstalled = $_.Path -and (Test-SamePath $_.Path $notifier); if ($Installed) { $isInstalled } else { -not $isInstalled } } |
        ForEach-Object {
            Write-Host "Stopping the running Notifier ($($_.Path))"
            Stop-Process -Id $_.Id
            $_.WaitForExit(5000) | Out-Null
        }
}

# Runs a Relay once, saying what it said and whether Windows let it run.
function Test-Relay([string]$Path) {
    try {
        $said = & $Path --yktn-version 2>&1 | Out-String
        return @{ ran = ($LASTEXITCODE -eq 0 -and $said -match '^yktn-relay '); said = $said.Trim() }
    } catch {
        return @{ ran = $false; said = $_.Exception.Message }
    }
}

# --- 2. check Windows will run the new Relay, before anything is stopped or
# replaced: on an upgrade gpg-agent already uses the installed Relay, so a
# blocked one copied over it would stop GnuPG working
foreach ($exe in $RelayExe, $NotifierExe) { Unblock-File (Join-Path $source $exe) } # drop the internet mark of a download
$check = Test-Relay (Join-Path $source $RelayExe)
if (-not $check.ran) {
    Write-Warning "Windows would not run $(Join-Path $source $RelayExe): $($check.said)"
    Write-Warning 'If Smart App Control is on, it blocks unsigned programs such as this one.'
    throw 'Stopped before changing anything, so GnuPG keeps working as before.'
}
Write-Host "Relay check passed: $($check.said)"

# --- 3. copy. The installed Notifier is stopped so its file can be replaced;
# if anything fails from here on, it is started again so prompts carry on.
$stoppedInstalled = [bool](Get-Process -Name ($NotifierExe -replace '\.exe$') -ErrorAction SilentlyContinue |
        Where-Object { $_.Path -and (Test-SamePath $_.Path $notifier) })
Stop-Notifiers -Installed
try {
    if (-not (Test-Path $InstallDir)) { New-Item -ItemType Directory -Path $InstallDir | Out-Null }
    foreach ($exe in $RelayExe, $NotifierExe) {
        $target = Join-Path $InstallDir $exe
        try {
            Copy-Item (Join-Path $source $exe) $target -Force
        } catch [System.IO.IOException], [System.UnauthorizedAccessException] {
            # gpg-agent is running the installed Relay
            if (-not (Confirm-Step "$target is in use by GnuPG. Restart GnuPG's daemons (gpgconf --kill all) to replace it?" -Yes:$Yes)) {
                throw "Not replaced: $target is in use. Nothing in gpg-agent.conf was changed."
            }
            Restart-GnuPG $gpgconf
            Copy-Item (Join-Path $source $exe) $target -Force
        }
        Unblock-File $target
    }
    $check = Test-Relay $relay # the copy, to be sure
    if (-not $check.ran) {
        throw "Windows would not run $relay`: $($check.said). gpg-agent.conf was not changed."
    }
} catch {
    if ($stoppedInstalled -and (Test-Path $notifier)) {
        Write-Host 'Starting the Notifier again.'
        Start-Process -FilePath $notifier
    }
    throw
}
if ($source -like (Join-Path $env:TEMP "$Product-build-*")) { Remove-Item -Recurse -Force $source }

# --- 4. Notifier at sign-in, and now
if (-not (Test-Path $RunKey)) { New-Item -Path $RunKey -Force | Out-Null }
Set-ItemProperty -Path $RunKey -Name $Product -Value "`"$notifier`""
Stop-Notifiers # any other copy, such as one run from a source checkout, holds the Event Channel
Start-Process -FilePath $notifier
Write-Host 'Notifier started, and set to start when you sign in.'

# --- 5. gpg-agent.conf
$conf = Get-AgentConfPath $gpgconf
$line = Get-ScdaemonLine $InstallDir
$text = Read-Conf $conf
$ours = @(); $others = @()
foreach ($m in [regex]::Matches($text, $ScdaemonLinePattern)) {
    if (Test-SamePath $m.Groups['path'].Value $relay) { $ours += $m } else { $others += $m }
}

if ($ours.Count -gt 0 -and $others.Count -eq 0) {
    Write-Host "gpg-agent.conf already has the line: $line"
    if (Confirm-Step "Restart GnuPG's daemons (gpgconf --kill all) so the installed Relay is used from now on?" -Yes:$Yes) {
        Restart-GnuPG $gpgconf
    }
} else {
    Write-Host ''
    Write-Host "To use the Relay, gpg-agent.conf ($conf) needs this line:"
    Write-Host "    $line"
    foreach ($m in $others) {
        Write-Host "and this existing line will be turned into a comment (uninstall turns it back):"
        Write-Host "    $($m.Value.Trim())"
    }
    if (-not (Confirm-Step "Change gpg-agent.conf and restart GnuPG's daemons (gpgconf --kill all)?" -Yes:$Yes)) {
        Write-Host 'gpg-agent.conf left unchanged. The Notifier is installed but will not see any Touch Waits until the line is added.'
        return
    }
    # turn other scdaemon-program lines into comments, in place
    $text = [regex]::Replace($text, '(?m)^([ \t]*scdaemon-program[ \t]+([^\r\n]*?)[ \t]*)(?=\r?$)', {
        param($m)
        if (Test-SamePath $m.Groups[2].Value $relay) { return $m.Value }
        return $DisabledPrefix + $m.Groups[1].Value
    })
    if ($ours.Count -eq 0) {
        $nl = if ($text.Contains("`r`n")) { "`r`n" } elseif ($text.Contains("`n")) { "`n" } else { "`r`n" }
        if ($text.Length -gt 0 -and -not ($text.EndsWith("`n") -or $text.EndsWith("`r"))) {
            $text += $nl + $line   # last line, no ending: matches how the file was
        } else {
            $text += $line + $nl
        }
    }
    Write-Conf $conf $text
    Restart-GnuPG $gpgconf
    Write-Host "Added to gpg-agent.conf and restarted GnuPG's daemons."
}

Write-Host ''
Write-Host "Installed. Try: gpg --clearsign, or SSH with your YubiKey. Remove with uninstall.ps1."
