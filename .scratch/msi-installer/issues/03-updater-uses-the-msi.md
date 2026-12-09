# 03: The tray updater downloads and runs the MSI

Status: ready-for-agent

Blocked by: 02

- [ ] `ParseRelease` finds the `.msi` asset (same rule: this repository's
      own release download), and the updater checks it against
      `SHA256SUMS.txt`.
- [ ] It runs `msiexec /i <msi> /qn CONNECTNOW=1 /l*v <update.log>`,
      hidden, and reports success or failure as it does now.
- [ ] Unpacking zips and running PowerShell are removed from the updater.
