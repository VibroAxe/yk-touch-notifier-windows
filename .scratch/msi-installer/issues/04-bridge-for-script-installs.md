# 04: The zip carries the MSI for older updaters

Status: done (2026-12-09)

Blocked by: 02

v0.4.0–v1.0.0 updaters download `yk-touch-notifier-windows-<tag>.zip`,
need `install.ps1` at its top and run it with `-Yes`.

- [x] Every release keeps the zip: the MSI, a shim `install.ps1` that runs
      `msiexec /i <msi> /qn CONNECTNOW=1` and waits, README, LICENSE.
- [x] `install.ps1`'s real work, `install-common.ps1` and `uninstall.ps1`
      are removed from the repo.
- [x] Checked: a v1.0.0 script install updates from the tray to the MSI,
      and Settings > Apps then lists it.

## Comments

2026-12-09: built and checked locally.

- `install.ps1` is now a shim: it finds the one
  `yk-touch-notifier-windows-*.msi` beside it and runs msiexec, waiting.
  With `-Yes` (as the old updaters call it) that is `/qn CONNECTNOW=1`;
  run by hand, it opens the MSI's wizard. Windows Installer's log goes to
  `%LOCALAPPDATA%\yk-touch-notifier-windows\update-msiexec.log`, the same
  file the new updater uses. Exits with msiexec's code if it fails, and 1
  if there is no MSI (or more than one).
- The release zip now holds only the MSI, `install.ps1`, README and
  LICENSE; the exes stay separate release assets.
- Checked by running the shim exactly as a v1.0.0 updater does
  (`powershell -NoProfile -NonInteractive -ExecutionPolicy Bypass -File
  install.ps1 -Yes`) over the installed 1.0.99: upgraded to a 1.0.100
  test MSI, the new Notifier running, Relay enabled in GnuPG, Windows
  Installer lists 1.0.100. The laptop is left on that build.
- Still to check live, once v1.1.0 is on GitHub: a real v1.0.0 script
  install updating from the tray.
- 2026-12-09: live. The 1.0.100 test build (still the zip updater) took
  the tray offer of v1.1.0 through the shim: Windows Installer lists
  1.1.0, the 1.1.0.0 Notifier is running and gpg-agent.conf still uses
  the installed Relay.
