# 04: First Touch Prompt, end to end

**What to build:** the first visible Touch Prompt. The Relay sends
`started <kind>` / `ended` over the Event Channel (a per-user named pipe,
restricted to the current user, written without ever blocking the relay
pumps). A minimal `yktn-notifier.exe` listens, runs the Touch Prompt
Controller (Threshold 250 ms), and shows a plain topmost, no-activate window
on the primary monitor reading "Touch your YubiKey to sign" / "… to
authenticate (SSH)" / "… to decrypt", hiding it when the Touch Wait ends.

**Blocked by:** 03

**Status:** done

- [x] Seam 2 tests with a fake clock: show after the Threshold; no show when `ended` arrives first; hide on `ended`.
- [x] Event Channel message round-trip test; nothing but `started <sign|authenticate|decrypt>` and `ended` crosses the pipe.
- [x] The pipe name includes the user's SID and its ACL admits only the current user.
- [x] A real `gpg --clearsign` shows the Touch Prompt after the PIN is accepted and hides it on touch; no prompt during pinentry, after a wrong PIN or after a cancel.
- [x] The Touch Prompt never takes focus: typing continues in the terminal or pinentry.
- [x] With the Notifier stopped, hung (e.g. suspended in a debugger) or never started, GnuPG operations complete normally.
- [x] Restarting the Notifier picks up the next Touch Wait without restarting GnuPG.

## Comments

2026-12-04: done.

- Seam 2: Touch Prompt Controller tests with a fake clock (threshold, ended
  first, hide on end, wrong-PIN blip, threshold restart after PIN Entry,
  queued operations). Event Channel wire-format tests (only
  `started <kind>` / `ended`; anything else rejected; per-user pipe name).
- Standalone smoke test (no GnuPG): hidden at 100 ms, shown at 500 ms, hidden
  on `ended`, a 100 ms Touch Wait never shown, focus unchanged; pipe ACL is
  only the current user; a second Notifier exits with code 1.
- Live, with the YubiKey (watcher polling every 20 ms):
  - wrong PIN and cancel: pinentry only, prompt never shown;
  - correct PIN: pinentry closed 11:16:57.258, prompt shown 11:16:57.537
    (Threshold + polling), hidden 25 ms after the signature completed; the
    prompt was never the foreground window;
  - Notifier stopped: sign succeeded in 1.4 s; Notifier suspended: sign
    succeeded in 1.8 s; no prompt in either case;
  - Notifier restarted without restarting GnuPG: prompt shown again.
- The Relay also sends a final `ended` if it loses gpg-agent or scdaemon mid
  Touch Wait, so no prompt is left behind.

2026-12-04, addendum: in live use the top-centre prompt went unnoticed on the
5120 px ultrawide. A throwaway prototype tried eight variants (discarded, not
kept); the chosen design is now in the Notifier:

- the Touch Prompt is a 560 × 120 navy box with a fingerprint icon, "Touch
  your YubiKey" and "to sign" / "to authenticate (SSH)" / "to decrypt", in the
  middle of the foreground window, per-monitor DPI aware;
- it escalates: Prompt Highlight (pale-blue glow round the box, 2 s pulse)
  5 s after showing, Screen Highlight (deep orange/red glow round the monitor,
  1 s pulse) 5 s later; the box itself never pulses;
- seam 2 tests: highlight at 5 s and 10 s, none if touched sooner, the next
  Touch Wait starts unhighlighted, a new kind keeps the highlight reached;
- checked live over the Event Channel: each stage appears on time, focus never
  moves, everything hides on `ended`, the next Touch Wait starts plain.

Settings for position and colours move to ticket 05.
