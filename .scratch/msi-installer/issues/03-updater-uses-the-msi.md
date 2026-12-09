# 03: The tray updater downloads and runs the MSI

Status: done (2026-12-09)

Blocked by: 02

- [x] `ParseRelease` finds the `.msi` asset (same rule: this repository's
      own release download), and the updater checks it against
      `SHA256SUMS.txt`.
- [x] It runs `msiexec /i <msi> /qn CONNECTNOW=1 /l*v <update.log>`,
      hidden, and reports success or failure as it does now.
- [x] Unpacking zips and running PowerShell are removed from the updater.

## Comments

2026-12-09: built; unit tests pass.

- `Release` has `MsiName`/`MsiURL` instead of the zip's; a release with
  only a zip (anything before v1.1.0) is refused, which is fine because
  only newer releases are ever offered. `Extract` and its tests are gone.
- The MSI goes to `%TEMP%\yktn-update-<tag>\` and runs as
  `msiexec /i <msi> /qn CONNECTNOW=1 /l*v update-msiexec.log` (in the log
  folder, beside `update.log`). An msiexec exit code (such as 1618,
  another installation in progress) is reported in the failure balloon's
  log.
- Still to check live, once v1.1.0 is on GitHub: install a build of this
  code numbered v1.0.98, accept the tray's offer of v1.1.0, and see the
  "Updated" balloon, the new Notifier and `update-msiexec.log`.
- 2026-12-09: live. v1.1.0 offered v1.1.1 from the tray; accepting it
  downloaded and ran the MSI, and v1.1.1 came up as expected.
