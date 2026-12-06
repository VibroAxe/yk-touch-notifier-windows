# 07: Install and uninstall

**What to build:** `install.ps1` and `uninstall.ps1` for a per-user install
with no administrator rights. Install copies both executables, checks the
Relay actually runs (so Smart App Control cannot silently break GnuPG), adds
the Notifier's sign-in entry and starts it, shows the exact
`scdaemon-program` line and adds it to `gpg-agent.conf` only after
confirmation, then restarts GnuPG's daemons. Uninstall reverses exactly that.

**Blocked by:** 04

**Status:** ready-for-human

- [x] Install copies to `%LOCALAPPDATA%\Programs\yk-touch-notifier-windows\` without elevation.
- [x] Install runs `yktn-relay.exe` once (e.g. a harmless version check) and stops, leaving `gpg-agent.conf` untouched, if it is blocked or fails.
- [x] Install adds an `HKCU` Run entry for the Notifier and starts it.
- [x] Install shows the exact `scdaemon-program` line, asks, adds it only on yes, and runs `gpgconf --kill all`; running install twice does not add a second line.
- [x] Uninstall removes only that line (the rest of `gpg-agent.conf` byte-for-byte unchanged), runs `gpgconf --kill all`, stops the Notifier, removes the Run entry and the files.
- [ ] After uninstall, `gpg --clearsign` and SSH from WSL work as before install.
- [x] README updated with real install, uninstall and rollback steps, replacing the "not ready to install" notice.
- [x] Releases: GitHub Actions tests and builds on every push, and publishes a zip (both executables, scripts, README, LICENSE) with `SHA256SUMS.txt` on a `v*` tag; `install.ps1` uses executables next to it, or `-From`, and builds with Go only when there are none.

## Comments

2026-12-04: built; one acceptance step left for a human.

- Added `yktn-relay.exe --yktn-version` (not an scdaemon option, so
  gpg-agent never passes it) for the installer's "will Windows run it" check.
- Sandbox test (temporary `GNUPGHOME`, install folder and Run key; the real
  `gpg-agent.conf` and Run entry untouched), all passing:
  - CRLF file with another `scdaemon-program` line and no final newline,
    built from source: other line commented, ours added in CRLF style, Run
    entry and Notifier right; a second install changes nothing; uninstall
    restores the file byte for byte and removes everything;
  - LF file from prebuilt programs (`-From`): LF line added, restored exactly;
  - no file: created with our line; uninstall leaves it empty;
  - a Relay Windows will not run: install stops, `gpg-agent.conf` untouched,
    no Run entry, the running Notifier left alone.
- Not yet done: the real install on this machine, then `gpg --clearsign` and
  SSH from WSL after uninstall (the last criterion); and the first CI run and
  tagged release on GitHub.
- 2026-12-06 fix: the installer now runs the new Relay before stopping or
  copying anything (on an upgrade, a blocked Relay copied over the working
  one would have stopped GnuPG), and if anything fails after it has stopped
  the installed Notifier (for example, declining the GnuPG restart when the
  Relay is in use) it starts that Notifier again. Sandbox cases D (nothing
  copied) and E (failed upgrade restarts the Notifier) added; 24 checks pass.
