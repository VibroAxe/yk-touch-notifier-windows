# 05: README and ADR for the MSI

Status: done (2026-12-09)

Blocked by: 03, 04

- [x] README: install by MSI, `CONNECTNOW=1` for silent installs, the tray
      "Enable in GnuPG…" item, uninstall from Settings > Apps, moving
      over from a script install; no `-ExecutionPolicy Bypass`.
- [x] ADR: why an MSI (SentinelOne findings), why Go custom actions, why
      the zip stays.

## Comments

2026-12-09: README rewritten for the MSI (install, CONNECTNOW=1, moving over,
uninstall, the tray item, building with WiX); ADR-0007 written.
