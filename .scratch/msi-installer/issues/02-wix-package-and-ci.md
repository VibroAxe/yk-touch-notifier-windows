# 02: WiX v5 package, built in CI

Status: done (2026-12-09)

Blocked by: 01

- [x] `installer/` holds a per-user (`Scope="perUser"`) WiX v5 package:
      both exes in `%LOCALAPPDATA%\Programs\yk-touch-notifier-windows`,
      the HKCU Run value, `MajorUpgrade`, fixed `UpgradeCode`.
- [x] Custom actions from ticket 01 run from a Binary-table copy of the
      Notifier: `prepare` before files change (install, upgrade and
      uninstall), `connect` after install when `CONNECTNOW=1`,
      `disconnect` on uninstall; the installed Notifier starts at the end.
- [x] Last page has "Enable in GnuPG now" (ticked); silent installs
      connect only with `CONNECTNOW=1`.
- [x] CI builds and validates the MSI on every push and attaches it to
      releases; `SHA256SUMS.txt` lists it.
- [x] Checked on the work laptop (SentinelOne): install over the existing
      hand install, connect, sign, upgrade, uninstall, with no detection.

## Comments

2026-12-09: built; CI step written, not yet run on GitHub.

- `ProgramFiles6432Folder` is not redirected for a pure per-user package
  (only for dual-purpose ones), so the folder is named outright under
  `LocalAppDataFolder`. Components with an HKCU key path need fixed GUIDs.
  `ARPNOMODIFY` comes from WixUI_Minimal. The two ICE91 warnings are
  expected for a per-user-only package.
- The last page's checkbox runs `connect` from the UI (immediate); silent
  installs run it deferred, only with `CONNECTNOW=1`. `disconnect` is
  skipped when a major upgrade removes the old version.
- Checked on the work laptop (SentinelOne, no alerts): interactive install
  over the v1.0.0 hand install (ended the `~\bin` Notifier, enabled in
  GnuPG, signing works); three silent upgrades with `CONNECTNOW=1` (new
  Notifiers quit when asked, GnuPG restarted because the Relay was running,
  `connect` changed nothing); silent uninstall (line removed, the `~\bin`
  line turned back on, files, Run entry and Apps entry gone); silent
  install with `CONNECTNOW=1` (enabled, GnuPG restarted). Left installed
  as a test build numbered 1.0.99 so the real v1.1.0 upgrades it.
- Testing trap: this Claude desktop session runs as a packaged app, whose
  writes to `%LOCALAPPDATA%` go to a private copy under
  `Packages\Claude_…\LocalCache`, and reads see that copy. Programs started
  from it (test Notifiers) logged there; the MSI's actions, run by Windows
  Installer, wrote the real `setup.log`.
- 2026-12-09: CI run 48327554436 on 202965e passed: the MSI built and
  validated on the GitHub runner; the artifact grew to 12 MB with it. The
  release half (attach, SHA256SUMS.txt) runs on the next tag.
