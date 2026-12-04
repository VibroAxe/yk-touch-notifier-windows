# 02: The Relay carries GnuPG traffic (Go tracer bullet)

**What to build:** `yktn-relay.exe`, written in Go, takes over from the C#
prototype as the program gpg-agent starts via `scdaemon-program`. It finds the
real scdaemon, starts it, and passes every byte between gpg-agent and scdaemon
unchanged, so signing and SSH auth keep working exactly as before. It honours
`scdaemonMode` from the settings file (ADR-0005), defaulting to `"server"`.
This sets up the Go module (`tnnt.co.uk/yk-touch-notifier-windows`) and
toolchain the later tickets build on, and retires the prototype.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] Go toolchain installed; module initialised; `go build` and `go test` work from the repo root.
- [ ] The Relay finds scdaemon from `HKLM\SOFTWARE\GnuPG` → `Install Directory`, falling back to `C:\Program Files\GnuPG\bin`; exits non-zero with a clear stderr message if `scdaemon.exe` is missing.
- [ ] Every argument is passed through unchanged, except `--multi-server` becomes `--server` when `scdaemonMode` is `"server"` (default); with `"multi-server"` nothing is rewritten.
- [ ] Missing settings file, missing keys or invalid values fall back to defaults; settings can never make the Relay fail.
- [ ] Bytes are relayed unchanged in both directions; scdaemon's stderr is inherited; the Relay exits when scdaemon exits, with its exit code.
- [ ] Unit tests cover argument rewriting, scdaemon path resolution (value present, absent, pointing nowhere) and settings defaults.
- [ ] With the user's OK, `gpg-agent.conf` points at `yktn-relay.exe`; `gpg --card-status`, `gpg --clearsign` and an SSH auth from WSL all succeed through it.
- [ ] `scdproxy.cs` removed with `git rm`.
