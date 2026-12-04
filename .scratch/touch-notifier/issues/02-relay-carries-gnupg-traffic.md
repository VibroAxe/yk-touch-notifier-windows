# 02: The Relay carries GnuPG traffic (Go tracer bullet)

**What to build:** `yktn-relay.exe`, written in Go, takes over from the C#
prototype as the program gpg-agent starts via `scdaemon-program`. It finds the
real scdaemon, starts it, and passes every byte between gpg-agent and scdaemon
unchanged, so signing and SSH auth keep working exactly as before. It honours
`scdaemonMode` from the settings file (ADR-0005), defaulting to `"server"`.
This sets up the Go module (`github.com/vibroaxe/yk-touch-notifier-windows`) and
toolchain the later tickets build on, and retires the prototype.

**Blocked by:** None (can start immediately)

**Status:** done

- [x] Go toolchain installed; module initialised; `go build` and `go test` work from the repo root.
- [x] The Relay finds scdaemon from `HKLM\SOFTWARE\GnuPG` → `Install Directory`, falling back to `C:\Program Files\GnuPG\bin`; exits non-zero with a clear stderr message if `scdaemon.exe` is missing.
- [x] Every argument is passed through unchanged, except `--multi-server` becomes `--server` when `scdaemonMode` is `"server"` (default); with `"multi-server"` nothing is rewritten.
- [x] Missing settings file, missing keys or invalid values fall back to defaults; settings can never make the Relay fail.
- [x] Bytes are relayed unchanged in both directions; scdaemon's stderr is inherited; the Relay exits when scdaemon exits, with its exit code.
- [x] Unit tests cover argument rewriting, scdaemon path resolution (value present, absent, pointing nowhere) and settings defaults.
- [x] With the user's OK, `gpg-agent.conf` points at `yktn-relay.exe`; `gpg --card-status`, `gpg --clearsign` and an SSH auth from WSL all succeed through it.
- [x] `scdproxy.cs` removed with `git rm`.

## Comments

2026-12-04: done.

- 19 unit tests (settings 8, argument rewriting 6, scdaemon path 5), all green.
- Standalone smoke test: `GETINFO version` through `yktn-relay.exe --multi-server` returned `D 2.5.18`.
- Live: gpg-agent → `yktn-relay.exe --multi-server` → `scdaemon.exe --server`; no `S.scdaemon` socket.
  `gpg --card-status`, `gpg --clearsign` (good signature) and `ssh-keygen -Y sign` from WSL all succeeded.
- Module path changed to `github.com/vibroaxe/yk-touch-notifier-windows` (the repository's GitHub home).