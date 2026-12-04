# Shared by install.ps1 and uninstall.ps1. Dot-source it; it does nothing by
# itself.

$Product = 'yk-touch-notifier-windows'
$RelayExe = 'yktn-relay.exe'
$NotifierExe = 'yktn-notifier.exe'
$DefaultInstallDir = Join-Path $env:LOCALAPPDATA "Programs\$Product"
$DefaultRunKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'

# Prefix put in front of another scdaemon-program line that install turns
# off; uninstall removes the prefix again.
$DisabledPrefix = "# disabled by $Product`: "

function Confirm-Step([string]$Question, [switch]$Yes) {
    if ($Yes) { return $true }
    $answer = Read-Host "$Question [y/N]"
    return $answer -match '^(y|yes)$'
}

function Find-GpgConf {
    $dirs = @()
    foreach ($key in 'HKLM:\SOFTWARE\GnuPG', 'HKLM:\SOFTWARE\WOW6432Node\GnuPG') {
        $item = Get-ItemProperty $key -ErrorAction SilentlyContinue
        if ($item -and $item.'Install Directory') { $dirs += Join-Path $item.'Install Directory' 'bin' }
    }
    $dirs += 'C:\Program Files\GnuPG\bin', 'C:\Program Files (x86)\GnuPG\bin'
    foreach ($dir in $dirs) {
        $path = Join-Path $dir 'gpgconf.exe'
        if (Test-Path $path) { return $path }
    }
    $cmd = Get-Command gpgconf.exe -ErrorAction SilentlyContinue
    if ($cmd) { return $cmd.Source }
    throw 'GnuPG was not found (no gpgconf.exe). Install Gpg4win or GnuPG first.'
}

# The gpg-agent.conf that gpg-agent reads (honours GNUPGHOME).
function Get-AgentConfPath([string]$GpgConf) {
    $homedir = & $GpgConf --list-dirs homedir | Select-Object -First 1
    if (-not $homedir) { throw 'gpgconf did not report the GnuPG home directory.' }
    return Join-Path ([Uri]::UnescapeDataString($homedir)) 'gpg-agent.conf'
}

function Restart-GnuPG([string]$GpgConf) {
    & $GpgConf --kill all
    Start-Sleep -Milliseconds 500
}

# The line gpg-agent.conf needs, with forward slashes as GnuPG prefers.
function Get-ScdaemonLine([string]$InstallDir) {
    return 'scdaemon-program ' + (Join-Path $InstallDir $RelayExe).Replace('\', '/')
}

function Test-SamePath([string]$A, [string]$B) {
    $norm = { param($p) $p.Trim().Trim('"').Replace('/', '\').TrimEnd('\') }
    return [string]::Equals((& $norm $A), (& $norm $B), [StringComparison]::OrdinalIgnoreCase)
}

# Reads gpg-agent.conf as text without changing a byte: a byte-order mark
# stays in the text, and anything that is not UTF-8 is refused rather than
# rewritten.
$Utf8 = New-Object Text.UTF8Encoding($false, $true)
function Read-Conf([string]$Path) {
    if (-not (Test-Path $Path)) { return '' }
    $bytes = [IO.File]::ReadAllBytes($Path)
    try { $text = $Utf8.GetString($bytes) } catch {
        throw "$Path is not UTF-8 text; edit it by hand instead."
    }
    return $text
}
function Write-Conf([string]$Path, [string]$Text) {
    $dir = Split-Path $Path
    if (-not (Test-Path $dir)) { New-Item -ItemType Directory -Path $dir | Out-Null }
    [IO.File]::WriteAllBytes($Path, $Utf8.GetBytes($Text))
}

# Matches one scdaemon-program line: with its line ending, or as the last line
# without one (then with the line ending before it, so removing it restores
# the file exactly).
$ScdaemonLinePattern = '(?m)(?:^[ \t]*scdaemon-program[ \t]+(?<path>[^\r\n]*?)[ \t]*(?:\r\n|\n|\r))|(?:(?:\r\n|\n|\r)?^[ \t]*scdaemon-program[ \t]+(?<path>[^\r\n]*?)[ \t]*\z)'
