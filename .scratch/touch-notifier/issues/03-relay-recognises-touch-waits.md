# 03: The Relay recognises Touch Waits and can log them

**What to build:** the Relay Session: the line parser and state machine that
watch the stream (keywords only, ADR-0003) and work out when a Touch Wait
starts and ends for a Sign, Authenticate or Decrypt. With `relayLog` turned
on, the Relay writes the keyword-only diagnostic log, including the Touch Wait
events, so the user can watch it recognise real Card Operations. The state
machine is in the spec (taken from the prototype captures).

**Blocked by:** 02

**Status:** done

- [x] Seam 1 tests replay keyword-only fixtures: sign with PIN, SSH auth from WSL, SSH auth from Win32-OpenSSH, wrong PIN, cancelled pinentry, PIN cached, two operations queued.
- [x] For every fixture and every chunking of the input (down to one byte at a time), forwarded bytes are identical to input bytes.
- [x] Each fixture produces exactly the expected `TouchWaitStarted(kind)` / `TouchWaitEnded` sequence and timing; no Touch Wait during PIN Entry, after a wrong PIN or after a cancel.
- [x] A planted secret in `D` lines and in `S PINCACHE_PUT` arguments never appears in any event or log line.
- [x] Lines are timestamped when read, before forwarding; inspection never delays or alters forwarding.
- [x] Diagnostic log: off by default, keyword-only, capped at 1 MB, in `%LOCALAPPDATA%\yk-touch-notifier-windows\`.
- [x] Fixtures re-recorded through the real Relay with the YubiKey and committed (command names and keywords only).
- [x] With the log on, a real `gpg --clearsign` shows `TouchWaitStarted(Sign)` after PIN Entry and `TouchWaitEnded` on touch.

## Comments

2026-12-04: done.

- Relay Session (line parser + state machine) at seam 1; 203 passing test cases:
  9 hand-written fixtures (7 rebuilt from prototype captures, 2 synthetic:
  decrypt and no-PIN) plus 7 recorded through the real Relay, each replayed in
  11 chunkings (1-9 bytes, CRLF, same-moment lines merged); `Feed` never
  modifies its input; planted secrets in `D`, `S PINCACHE_PUT`, `SETDATA`,
  `INQUIRE` prompts, comments and over-long words are never kept.
- Mutation check: letting agent lines keep a second word made the secret and
  line tests fail; restored.
- Change from the spec: chunks are observed before forwarding (pure, in
  memory) so a reply can never be seen ahead of its request; log I/O happens
  afterwards via an ordered queue. `CAN` no longer re-arms the Touch Wait.
  Spec updated.
- Recorded run confirmed live: `=> started sign` after PIN Entry, `=> ended
  sign` on touch; wrong PIN and cancel behave as specified; SSH from WSL with
  the auth PIN cached (`INQUIRE PINCACHE_GET`) is a new recorded case.
- Not done: Go's race detector needs cgo, which is not set up; concurrency in
  the Relay was checked by reasoning and live runs only.