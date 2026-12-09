# Spec: install and update with an MSI

Status: ready-for-agent (decisions at the end, 2026-12-09)

## Why

SentinelOne blocks `install.ps1` on work machines. On 2026-12-09 every step
of the install was done by hand on such a machine (unzip, run the Relay,
copy to `%LOCALAPPDATA%\Programs\…`, start the Notifier, add the HKCU Run
entry, add the `scdaemon-program` line, `gpgconf --kill all`, sign with the
YubiKey) and none of them triggered it. So it objects to PowerShell doing
the install (`-ExecutionPolicy Bypass`, `Unblock-File`, editing config,
setting itself to run at sign-in), not to the programs or what they do.

An MSI does the same changes through Windows Installer, which endpoint
protection treats as ordinary software installation. It also gives an entry
in Settings > Apps for uninstalling, and it can be signed through SignPath
along with the exes.

## What the user gets

- `yk-touch-notifier-windows-<version>.msi` on each release. Double-click,
  no administrator rights, installs for the current user only.
- The installer's last page offers "Enable in GnuPG now (adds the
  scdaemon-program line to gpg-agent.conf and restarts GnuPG)", ticked by
  default.
- Uninstall from Settings > Apps: removes the line (turning any line that
  install commented out back on), restarts GnuPG, stops the Notifier,
  removes the programs and the sign-in entry. Settings and logs stay.
- Updates from the tray download the new MSI and install it silently, as
  now.

## Design

### Package

- WiX Toolset, built in CI on the Windows runner (`dotnet tool install
  wix`), from a `installer/` folder in the repo.
- `Scope="perUser"`: no UAC prompt. Windows Installer redirects
  `ProgramFiles6432Folder` to `%LOCALAPPDATA%\Programs` for a per-user
  install, so the programs land in
  `%LOCALAPPDATA%\Programs\yk-touch-notifier-windows\`, where `install.ps1`
  puts them today.
- `MajorUpgrade` with a fixed `UpgradeCode`: each new MSI replaces the old
  one. Downgrades are refused.
- Components: the two exes, the HKCU Run value `yk-touch-notifier-windows`
  (same name and value as `install.ps1` writes), and the uninstall entry
  Windows Installer adds by itself.
- File versions come from the version resource added for v1.0.0, so the
  MSI replaces older exes correctly, including ones `install.ps1` put there.

### Custom actions: in Go, not script

The GnuPG work is done by `yktn-notifier.exe` itself, run with a setup
argument, not by PowerShell or a WiX script action. It is a GUI program, so
no console window flashes, and the logic (`gpg-agent.conf` editing,
finding `gpgconf`) moves from `install-common.ps1` into Go with unit tests.
The MSI carries a copy of the new Notifier in its Binary table to run these
actions, so they never depend on which version is installed.

| When | Action | Does |
|---|---|---|
| Before files are replaced | `--yktn-setup prepare` | Asks the running Notifier to quit (and ends it if it does not); if the installed Relay is running, `gpgconf --kill all` so it can be replaced. |
| After files are installed, if "Enable in GnuPG now" | `--yktn-setup connect` | Adds the `scdaemon-program` line, comments out any other one, `gpgconf --kill all`. Never adds a second line. |
| At the end of install | (launch) | Starts the installed Notifier. |
| On uninstall | `--yktn-setup disconnect` | Removes the line, restores commented-out lines, `gpgconf --kill all`, quits the Notifier. |

`gpg-agent.conf` handling keeps today's rules: read as UTF-8 without
changing a byte elsewhere, refuse a file that is not UTF-8, honour
`GNUPGHOME` through `gpgconf --list-dirs homedir`, the same
`# disabled by yk-touch-notifier-windows: ` prefix so either uninstaller can
undo the other's change.

### Updating from the tray

- Releases carry the MSI as an asset, listed in `SHA256SUMS.txt`.
- The new updater downloads the MSI (not the zip), checks its SHA-256, and
  runs `msiexec /i <msi> /qn CONNECTGPG=1 /l*v update.log`, hidden, then
  waits as it does now. The MSI's `prepare` action quits this Notifier; the
  MSI starts the new one, which reports "Updated to vX" as now.
- `ParseRelease` looks for the `.msi` asset instead of the zip, with the
  same rule that it must be this repository's own release download.

### Moving existing installs over

Two kinds of existing install, neither of which knows about MSIs:

1. **Installed by `install.ps1`, updating from the tray (v0.4.0–v1.0.0).**
   Their updater is fixed: it downloads `…-<version>.zip`, needs
   `install.ps1` at its top, and runs it with `-Yes`. So every release keeps
   publishing the zip, now holding the MSI and a short `install.ps1` that
   only runs `msiexec /i <msi> /qn CONNECTGPG=1` and waits. The MSI takes
   over the files, Run entry and `gpg-agent.conf` line already there. After
   that one update, the tray downloads MSIs.
2. **Installed by hand on a SentinelOne machine.** The old updater's
   PowerShell step will probably be blocked there too, so install the MSI
   by double-clicking it once. It takes over the same way.

In both cases there is nothing of the old install to clean up:
`install.ps1` left no uninstall entry and no files beyond the two exes.

### CI

- Build the MSI after the exes; check it with `wix msi validate`.
- Release assets: the MSI, the zip (MSI + shim `install.ps1` + README +
  LICENSE), `SHA256SUMS.txt` covering both.
- When SignPath is in place it signs the exes first, then the MSI built
  from them.

### What goes away

- `install.ps1`'s real work and `install-common.ps1` (replaced by the Go
  setup actions). The shim `install.ps1` stays in the zip for old updaters.
- `uninstall.ps1`: uninstall is through Settings > Apps (or
  `msiexec /x`). A script install that was never moved to the MSI can still
  be removed by hand, as the README describes.
- README "Install" changes to the MSI; `-ExecutionPolicy Bypass` no longer
  appears.

## Tickets (proposed)

1. Go setup actions (`prepare`, `connect`, `disconnect`) in the Notifier,
   with tests, porting `install-common.ps1`'s `gpg-agent.conf` rules.
2. WiX package and CI build; manual install and uninstall on a clean user
   and on a SentinelOne machine.
3. Updater downloads and runs the MSI; release assets and `SHA256SUMS.txt`.
4. Shim `install.ps1` in the zip; checked by updating a v1.0.0 install from
   the tray.
5. README and ADR (why an MSI, why Go custom actions).

## Decisions (2026-12-09)

1. **WiX v5**, which has no maintenance fee.
2. **Silent installs do not connect to GnuPG** unless given `CONNECTNOW=1`.
   The installer's checkbox sets it for interactive installs, and the tray
   updater always passes it. (`CONNECTGPG` above means `CONNECTNOW`.)
3. **The tray gains "Enable in GnuPG…"**, shown only when `gpg-agent.conf`
   does not already use the Relay next to the running Notifier. `connect`
   follows the same rule: if the conf already uses that Relay and no other
   `scdaemon-program` line is active, it changes nothing and does not
   restart GnuPG.
4. **`uninstall.ps1` is dropped.** Uninstall is through Settings > Apps.
5. **SentinelOne and `msiexec` custom actions:** assumed fine; checked on
   the work laptop when ticket 02 builds the first MSI.
