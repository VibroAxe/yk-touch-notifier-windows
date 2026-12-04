# 07: Install and uninstall

**What to build:** `install.ps1` and `uninstall.ps1` for a per-user install
with no administrator rights. Install copies both executables, checks the
Relay actually runs (so Smart App Control cannot silently break GnuPG), adds
the Notifier's sign-in entry and starts it, shows the exact
`scdaemon-program` line and adds it to `gpg-agent.conf` only after
confirmation, then restarts GnuPG's daemons. Uninstall reverses exactly that.

**Blocked by:** 04

**Status:** ready-for-agent

- [ ] Install copies to `%LOCALAPPDATA%\Programs\yk-touch-notifier-windows\` without elevation.
- [ ] Install runs `yktn-relay.exe` once (e.g. a harmless version check) and stops, leaving `gpg-agent.conf` untouched, if it is blocked or fails.
- [ ] Install adds an `HKCU` Run entry for the Notifier and starts it.
- [ ] Install shows the exact `scdaemon-program` line, asks, adds it only on yes, and runs `gpgconf --kill all`; running install twice does not add a second line.
- [ ] Uninstall removes only that line (the rest of `gpg-agent.conf` byte-for-byte unchanged), runs `gpgconf --kill all`, stops the Notifier, removes the Run entry and the files.
- [ ] After uninstall, `gpg --clearsign` and SSH from WSL work as before install.
- [ ] README updated with real install, uninstall and rollback steps, replacing the "not ready to install" notice.
