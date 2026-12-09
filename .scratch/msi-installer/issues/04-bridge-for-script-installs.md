# 04: The zip carries the MSI for older updaters

Status: ready-for-agent

Blocked by: 02

v0.4.0–v1.0.0 updaters download `yk-touch-notifier-windows-<tag>.zip`,
need `install.ps1` at its top and run it with `-Yes`.

- [ ] Every release keeps the zip: the MSI, a shim `install.ps1` that runs
      `msiexec /i <msi> /qn CONNECTNOW=1` and waits, README, LICENSE.
- [ ] `install.ps1`'s real work, `install-common.ps1` and `uninstall.ps1`
      are removed from the repo.
- [ ] Checked: a v1.0.0 script install updates from the tray to the MSI,
      and Settings > Apps then lists it.
