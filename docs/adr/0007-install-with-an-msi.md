# Install with a per-user MSI, its GnuPG steps done by the Notifier

Replaces `install.ps1`, `install-common.ps1` and `uninstall.ps1` (ticket 07 of the touch-notifier spec) from v1.1.0; see `.scratch/msi-installer/spec.md`.

On 2026-12-09 SentinelOne, the endpoint protection on the author's work laptop, blocked `install.ps1`. Doing the same steps by hand (copying the exes, adding the Run entry, editing `gpg-agent.conf`, `gpgconf --kill all`) raised nothing, so the objection was to a downloaded PowerShell script run with `-ExecutionPolicy Bypass`, not to what it did. Managed Windows machines expect software to arrive as an MSI anyway: it can be deployed silently, appears in **Settings > Apps**, and uninstalls without a script.

So releases ship a per-user MSI (`Scope="perUser"`, built with WiX v5): no administrator rights, installed to `%LOCALAPPDATA%\Programs\yk-touch-notifier-windows\`, the same folder and Run entry as `install.ps1`, so it takes over a script install in place.

The steps that touch GnuPG are not written in WiX or PowerShell. They are the Notifier's own `--yktn-setup prepare|connect|disconnect`, run as custom actions (from the Binary table before files are replaced, from the installed exe after), sharing `internal/agentconf` with the tray's **Enable in GnuPG…**. One implementation, in Go and tested, with no script for endpoint protection to object to. Installed through the MSI on the same laptop, these raised no SentinelOne alerts.

## Consequences

- A silent install leaves GnuPG alone unless given `CONNECTNOW=1`: restarting GnuPG cancels a card operation in progress, which an install pushed by someone else should not do unasked. The interactive install asks with a ticked checkbox; the tray offers it later.
- The tray updater runs the MSI with `/qn CONNECTNOW=1`, since choosing **Update** is the user's yes.
- Updaters in v0.4.0 to v1.0.0 download the release zip and run its `install.ps1 -Yes`. Every release keeps that zip, holding the MSI and an `install.ps1` that only runs it, so those installs move over through their own update offer. That is still a PowerShell script, so on a machine that blocks it, run the MSI by hand.
- The MSI is not code-signed yet; once SignPath signing is in place it is signed with the exes.
- Major upgrades remove the old version after installing the new one; `disconnect` is skipped during an upgrade so GnuPG keeps its line.
