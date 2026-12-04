# 04: First Touch Prompt, end to end

**What to build:** the first visible Touch Prompt. The Relay sends
`started <kind>` / `ended` over the Event Channel (a per-user named pipe,
restricted to the current user, written without ever blocking the relay
pumps). A minimal `yktn-notifier.exe` listens, runs the Touch Prompt
Controller (Threshold 250 ms), and shows a plain topmost, no-activate window
on the primary monitor reading "Touch your YubiKey to sign" / "… to
authenticate (SSH)" / "… to decrypt", hiding it when the Touch Wait ends.

**Blocked by:** 03

**Status:** ready-for-agent

- [ ] Seam 2 tests with a fake clock: show after the Threshold; no show when `ended` arrives first; hide on `ended`.
- [ ] Event Channel message round-trip test; nothing but `started <sign|authenticate|decrypt>` and `ended` crosses the pipe.
- [ ] The pipe name includes the user's SID and its ACL admits only the current user.
- [ ] A real `gpg --clearsign` shows the Touch Prompt after the PIN is accepted and hides it on touch; no prompt during pinentry, after a wrong PIN or after a cancel.
- [ ] The Touch Prompt never takes focus: typing continues in the terminal or pinentry.
- [ ] With the Notifier stopped, hung (e.g. suspended in a debugger) or never started, GnuPG operations complete normally.
- [ ] Restarting the Notifier picks up the next Touch Wait without restarting GnuPG.
