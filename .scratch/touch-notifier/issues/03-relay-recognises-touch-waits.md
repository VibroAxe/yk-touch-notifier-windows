# 03: The Relay recognises Touch Waits and can log them

**What to build:** the Relay Session: the line parser and state machine that
watch the stream (keywords only, ADR-0003) and work out when a Touch Wait
starts and ends for a Sign, Authenticate or Decrypt. With `relayLog` turned
on, the Relay writes the keyword-only diagnostic log, including the Touch Wait
events, so the user can watch it recognise real Card Operations. The state
machine is in the spec (taken from the prototype captures).

**Blocked by:** 02

**Status:** ready-for-agent

- [ ] Seam 1 tests replay keyword-only fixtures: sign with PIN, SSH auth from WSL, SSH auth from Win32-OpenSSH, wrong PIN, cancelled pinentry, PIN cached, two operations queued.
- [ ] For every fixture and every chunking of the input (down to one byte at a time), forwarded bytes are identical to input bytes.
- [ ] Each fixture produces exactly the expected `TouchWaitStarted(kind)` / `TouchWaitEnded` sequence and timing; no Touch Wait during PIN Entry, after a wrong PIN or after a cancel.
- [ ] A planted secret in `D` lines and in `S PINCACHE_PUT` arguments never appears in any event or log line.
- [ ] Lines are timestamped when read, before forwarding; inspection never delays or alters forwarding.
- [ ] Diagnostic log: off by default, keyword-only, capped at 1 MB, in `%LOCALAPPDATA%\yk-touch-notifier-windows\`.
- [ ] Fixtures re-recorded through the real Relay with the YubiKey and committed (command names and keywords only).
- [ ] With the log on, a real `gpg --clearsign` shows `TouchWaitStarted(Sign)` after PIN Entry and `TouchWaitEnded` on touch.
