# 02: WiX v5 package, built in CI

Status: ready-for-agent

Blocked by: 01

- [ ] `installer/` holds a per-user (`Scope="perUser"`) WiX v5 package:
      both exes in `%LOCALAPPDATA%\Programs\yk-touch-notifier-windows`,
      the HKCU Run value, `MajorUpgrade`, fixed `UpgradeCode`.
- [ ] Custom actions from ticket 01 run from a Binary-table copy of the
      Notifier: `prepare` before files change (install, upgrade and
      uninstall), `connect` after install when `CONNECTNOW=1`,
      `disconnect` on uninstall; the installed Notifier starts at the end.
- [ ] Last page has "Enable in GnuPG now" (ticked); silent installs
      connect only with `CONNECTNOW=1`.
- [ ] CI builds and validates the MSI on every push and attaches it to
      releases; `SHA256SUMS.txt` lists it.
- [ ] Checked on the work laptop (SentinelOne): install over the existing
      hand install, connect, sign, upgrade, uninstall, with no detection.
