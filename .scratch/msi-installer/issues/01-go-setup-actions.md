# 01: Setup actions in the Notifier, and "Enable in GnuPG…" in the tray

Status: done (2026-12-09)

**What to build:** `yktn-notifier.exe --yktn-setup <action>` for the MSI's
custom actions, with the `gpg-agent.conf` rules from `install-common.ps1`
moved into a tested Go package. A tray item uses the same `connect`.

- [x] `internal/agentconf`: decode (UTF-8 only, bytes elsewhere untouched),
      the `scdaemon-program` line for a Relay path, whether the conf is
      already connected to it, connect (comment out other lines with the
      `# disabled by yk-touch-notifier-windows: ` prefix, add ours once,
      keep the file's line endings) and disconnect (remove ours, restore
      commented lines). Same results as the PowerShell for the same input.
- [x] `--yktn-setup prepare <install dir>`: quit running Notifiers (ask
      first, end them if they have not gone after a few seconds), and if
      the installed Relay is running, `gpgconf --kill all`.
- [x] `--yktn-setup connect <relay path>`: nothing at all if already
      connected; otherwise write the conf and `gpgconf --kill all`.
- [x] `--yktn-setup disconnect <relay path>`: remove the line, restore
      others, `gpgconf --kill all` if anything changed.
- [x] Every action appends what it did to `setup.log` in the log folder and
      exits non-zero on failure. GnuPG missing is not a failure for
      `prepare` or `disconnect`.
- [x] A running Notifier quits when asked (its tray window takes
      `WM_CLOSE`), removing its tray icon.
- [x] Tray: "Enable in GnuPG…" appears only when the conf does not use
      the Relay next to this Notifier, asks before restarting GnuPG, and
      reports the result.

## Comments

2026-12-09: built.

- All setup actions take the Relay's path (not the install folder): an MSI
  folder property ends in `\`, which breaks a quoted argument.
- Checked, with `GNUPGHOME` pointing at a temporary folder (the real
  `gpg-agent.conf` untouched): `connect` commented out another
  `scdaemon-program` line and added ours; a second `connect` left the file
  alone and did not restart GnuPG; `disconnect` restored the file byte for
  byte. `setup.log` records each step.
- `prepare` ended a v1.0.0 Notifier after the 5 s wait (it has no
  `WM_CLOSE` handling) and a new one quit at once.
- Found on the work laptop: the hand install has the Relay in
  `~\bin\yk-touch-notifier-windows\` (that is what `gpg-agent.conf` names)
  while the Run entry starts the copy in `%LOCALAPPDATA%\Programs\…`. The
  MSI's `connect` will move `gpg-agent.conf` to the MSI's Relay and comment
  out the `~\bin` line, and `prepare` ends whichever Notifier is running.
- Not yet tried by hand: the tray's "Enable in GnuPG…" item.
- 2026-12-09, by hand: with a test Notifier on a temporary `GNUPGHOME`,
  the tray showed the item, asked, enabled (old line commented out, ours
  added, GnuPG restarted) and the item was gone afterwards. Renamed from
  "Connect to GnuPG…" to "Enable in GnuPG…" at the user's request; the
  setup action and the `CONNECTNOW` property keep their names.
