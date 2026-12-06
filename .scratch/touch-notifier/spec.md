# Spec: YubiKey Touch Notifier for Windows

Status: ready-for-agent

Vocabulary follows `CONTEXT.md`. Decisions referenced as ADR-NNNN live in
`docs/adr/`. Evidence for the protocol behaviour is in
`.scratch/touch-notifier/prototype-scd-proxy.md`.

## Problem Statement

My YubiKey is set to require a touch for every signing, authentication and
decryption operation. When GnuPG (from Windows, from WSL via gpg-agent, or from
Win32-OpenSSH) is waiting for that touch, nothing on screen says so: the only
signal is a small flashing light on the key, which is easy to miss. Commands
appear to hang, `git commit -S` or `ssh` stalls, and I only notice after the
card gives up and the operation fails. The PIN dialog does appear on screen,
which makes it worse: after typing the PIN I assume the job is done and look
away while the card is still waiting for my touch.

## Solution

A small Windows tool that shows a Touch Prompt the moment the YubiKey is
actually waiting to be touched, says what it is waiting to do (sign,
authenticate or decrypt), and disappears the instant the touch happens or the
operation ends. It never shows while I am typing my PIN, never takes focus
from what I am typing in, and never gets in the way of GnuPG: if the tool fails
or is not running, GnuPG keeps working exactly as before.

It is made of two programs (ADR-0002):

- the **Relay**, which gpg-agent starts in place of scdaemon. It starts the
  real scdaemon, passes every byte between them unchanged, works out from the
  command and status keywords alone when a Touch Wait begins and ends, and
  sends those two facts to the Notifier;
- the **Notifier**, a tray program started at sign-in, which draws the Touch
  Prompt.

Installing adds one line to `gpg-agent.conf`; uninstalling removes it.

## User Stories

### Seeing when a touch is needed

1. As a YubiKey user, I want a Touch Prompt to appear when the card is waiting
   for my touch, so that I do not leave an operation hanging unnoticed.
2. As a YubiKey user, I want the Touch Prompt to appear for signing from
   Windows gpg, so that commit signing and clearsigning are covered.
3. As a YubiKey user, I want the Touch Prompt to appear for SSH authentication
   from WSL, so that `ssh` and `git push` from WSL are covered.
4. As a YubiKey user, I want the Touch Prompt to appear for SSH authentication
   from Win32-OpenSSH, so that Windows-native SSH is covered.
5. As a YubiKey user, I want the Touch Prompt to appear for decryption, so that
   decrypting files and mail is covered.
6. As a YubiKey user, I want the Touch Prompt to say whether it is waiting to
   sign, authenticate (SSH) or decrypt, so that I can tell whether the request
   is the one I expect.
7. As a YubiKey user, I want each kind of Card Operation to look slightly
   different (icon or colour), so that I can tell them apart at a glance.
8. As a YubiKey user, I want the Touch Prompt to disappear the moment I touch
   the key, so that it never lingers after the job is done.
9. As a YubiKey user, I want the Touch Prompt to disappear when the operation
   fails or the card times out, so that a failed operation does not leave a
   stale prompt.

### Not being bothered when no touch is needed

10. As a YubiKey user, I want no Touch Prompt while pinentry is asking for my
    PIN, so that the two prompts never compete.
11. As a YubiKey user, I want no Touch Prompt when I type a wrong PIN, so that
    a rejected PIN does not look like a pending touch.
12. As a YubiKey user, I want no Touch Prompt when I cancel pinentry, so that
    cancelling is final.
13. As a YubiKey user, I want no Touch Prompt for the card queries GnuPG makes
    in the background (serial number, key info, reading public keys), so that
    routine housekeeping never flashes anything.
14. As a YubiKey user, I want no Touch Prompt for operations that finish
    within the Threshold, so that operations that need no touch never flash
    a prompt.
15. As a YubiKey user, I want the Touch Prompt to appear only after the card
    has accepted my PIN, so that a prompt always means "touch now".
16. As a YubiKey user, I want the Touch Prompt to appear straight away when no
    PIN is needed (PIN cached or still verified on the card), so that cached
    operations are covered too.

### Where and how the Touch Prompt appears

17. As a YubiKey user, I want the Touch Prompt on the monitor that holds the
    window I am working in, so that it appears where I am looking.
18. As a YubiKey user, I want the Touch Prompt in the middle of the window I
    am working in, so that it appears where my eyes already are, even on an
    ultrawide monitor.
19. As a YubiKey user, I want the Touch Prompt never to take keyboard focus,
    so that my typing keeps going to the terminal or pinentry.
20. As a YubiKey user, I want clicks to pass through the Touch Prompt (except
    its close button), so that it never blocks what is underneath.
21. As a YubiKey user, I want a small close button on the Touch Prompt, so
    that I can dismiss it for the current Card Operation if it is in the way.
22. As a YubiKey user, I want a dismissed Touch Prompt to come back for the
    next Card Operation, so that dismissing is never permanent by accident.
23. As a YubiKey user, I want the Touch Prompt to hide itself after 60 s even
    if no end is ever reported, so that a lost message cannot leave it on
    screen for ever.
24. As a YubiKey user, I want the Touch Prompt to stay on top of other windows,
    so that it is never hidden behind the terminal that triggered it.
25. As a YubiKey user, I want the Touch Prompt to look sharp at my display
    scaling on every monitor, so that it is readable on both my ultrawide and
    my second screen.
26. As a YubiKey user, I want no sound, so that the prompt is not intrusive.

### Two operations at once

27. As a YubiKey user, I want card use from one program never to be blocked
    by another program that has finished with the card but stays connected,
    so that GnuPG keeps working (ADR-0006).
28. As a YubiKey user, I want the PIN I type to go to the operation actually on
    the card, so that I cannot accidentally unlock the wrong one.
29. As a YubiKey user, I want a setting for server mode, so that I can have
    a Touch Prompt for every operation, including one started while another
    is under way, accepting that a lingering client then locks the card.

### Staying safe and out of the way

30. As a YubiKey user, I want GnuPG to keep working if the Notifier has crashed,
    hung or is not running, so that the tool can never lock me out of my keys.
31. As a YubiKey user, I want the Relay to pass every byte between gpg-agent
    and scdaemon unchanged, so that it cannot alter what my card does.
32. As a YubiKey user, I want my PIN never to be read, logged, stored or sent
    anywhere except to the real scdaemon, so that the tool cannot leak it.
33. As a YubiKey user, I want the Relay to be small enough to read in one
    sitting, so that I can audit the code that sees my PIN traffic.
34. As a YubiKey user, I want nothing that leaves the Relay to be sensitive,
    so that another program listening for its messages learns only "a touch
    is needed for X" and "it ended".
35. As a YubiKey user, I want only my own user account to be able to receive
    or send the Relay's messages, so that another account cannot spoof or
    watch them.

### Controlling the Notifier

36. As a YubiKey user, I want a tray icon, so that I can see the Notifier is
    running.
37. As a YubiKey user, I want to pause Touch Prompts from the tray, so that I
    can silence them during a screen share without affecting GnuPG.
38. As a YubiKey user, I want a "Show test prompt" tray item that shows the
    Touch Prompt for 3 s, so that I can check its position and look.
39. As a YubiKey user, I want "Open settings file" and "Open log folder" tray
    items, so that I can change settings and find the log without hunting.
40. As a YubiKey user, I want a Quit tray item, so that I can stop the
    Notifier; GnuPG keeps working without it.
41. As a YubiKey user, I want the Notifier to start when I sign in, so that I
    never have to remember to start it.
42. As a YubiKey user, I want the Notifier to pick up Touch Waits again after
    it restarts, so that restarting it needs no restart of GnuPG.

### Settings and diagnostics

43. As a YubiKey user, I want one settings file holding the Threshold, the
    scdaemon mode and the log switch, so that the configuration is in one
    place.
44. As a YubiKey user, I want the Threshold to default to 250 ms and be
    adjustable, so that I can tune it if prompts feel too eager or too slow.
45. As a YubiKey user, I want the Relay's diagnostic log to be off by default,
    so that nothing is written unless I ask.
46. As a YubiKey user, I want to turn on a diagnostic log that records only
    command names, keywords and timings, so that I can investigate a GnuPG
    upgrade that changes behaviour without exposing secrets.
47. As a YubiKey user, I want the diagnostic log capped in size, so that
    leaving it on cannot fill my disk.
48. As a YubiKey user, I want sensible defaults when the settings file is
    missing or invalid, so that a typo cannot break GnuPG.

### Installing, upgrading and removing

49. As a YubiKey user, I want to install without administrator rights, so that
    the tool stays within my own account.
50. As a YubiKey user, I want the installer to show me the exact line it will
    add to `gpg-agent.conf` and ask before adding it, so that nothing changes
    my GnuPG setup without my say-so.
51. As a YubiKey user, I want the installer to restart GnuPG's daemons after
    changing the config, so that the change takes effect at once.
52. As a YubiKey user, I want the uninstaller to remove only that one line, so
    that the rest of my `gpg-agent.conf` is untouched.
53. As a YubiKey user, I want rollback to be one line removed plus
    `gpgconf --kill all`, so that I can always undo it by hand.
54. As a YubiKey user, I want the tool to keep working after a Gpg4win
    upgrade, so that upgrading GnuPG needs no reinstall.
55. As a YubiKey user, I want the Relay to fail clearly if it cannot find the
    real scdaemon, so that the cause is obvious rather than a silent hang.
56. As a YubiKey user, I want both programs to be single executables with no
    runtime to install, so that installation is just copying files.

### Escalation and appearance (added after the first live use)

57. As a YubiKey user, I want a pulsing glow to appear round the Touch Prompt
    (the Prompt Highlight) if I have not touched the key after 5 s, so that a
    prompt I missed catches my eye.
58. As a YubiKey user, I want a pulsing glow round the whole monitor (the
    Screen Highlight) if I still have not touched after 10 s, so that I notice
    even when looking elsewhere on the screen.
59. As a YubiKey user, I want the Touch Prompt itself to stay still (only the
    highlights pulse), so that its text is always easy to read.
60. As a YubiKey user, I want to choose whether the Touch Prompt sits in the
    middle or the upper third of the window, so that it suits how I work.
61. As a YubiKey user, I want to set the colours of the Touch Prompt, the
    Prompt Highlight and the Screen Highlight, so that they suit my screens and
    eyes.
62. As a YubiKey user, I want to set when each highlight comes on, or have it
    on from the start, or turn it off, so that the escalation suits how easily
    I miss the prompt.
63. As a YubiKey user, I want the Touch Prompt to move to the window I switch
    to while it is showing, so that it stays where I am looking.
64. As a YubiKey user, I want that move to fade out and back in, after I have
    settled on the new window, so that it is calm rather than jumpy.
65. As a YubiKey user, I want to set how long I must settle before it moves,
    or turn moving off, so that it suits how I work.

### Updates (ticket 10)

66. As a YubiKey user, I want to be told when a newer release is out, so that
    I get fixes without watching the Releases page.
67. As a YubiKey user, I want to update from the tray with one approval, so
    that I do not have to download, unzip and run the installer myself.
68. As a YubiKey user, I want an update refused unless it matches the
    release's published checksums, so that only that release is installed.
69. As a YubiKey user, I want to skip a version, so that I am not asked about
    it again.
70. As a YubiKey user, I want to turn the check off, so that the Notifier
    makes no network requests.
71. As a YubiKey user, I want a failed update to leave my working Notifier
    running and tell me where to look, so that I am never left without
    Touch Prompts.

## Implementation Decisions

### Shape

- Two Go programs, `yktn-relay.exe` and `yktn-notifier.exe` (ADR-0004), in one
  Go module, `github.com/vibroaxe/yk-touch-notifier-windows`. No third-party GUI
  toolkit: the Notifier calls Win32 directly through `golang.org/x/sys/windows`.
  Named pipes via Microsoft's `go-winio`.
- Deep modules, each behind a small interface:
  - **Relay Session** (pure): consumes timestamped byte chunks from either
    direction, returns them to forward unchanged, and emits Touch Wait
    events. Holds the line parser and the state machine. No I/O.
  - **Relay Launcher**: works out the real scdaemon path and arguments,
    starts it, wires the two pumps through the Relay Session, exits with
    scdaemon's exit code.
  - **Event Channel**: the message format between Relay and Notifier, plus a
    non-blocking sender (Relay side) and a listener (Notifier side).
  - **Touch Prompt Controller** (pure): consumes events, clock ticks, settings
    and user actions; emits show/hide instructions.
  - **Prompt Window** and **Tray**: thin Win32 shells driven by the
    controller.
  - **Settings**: reads the shared settings file with defaults.

### Relay Session: reading the stream (ADR-0003)

- Lines are split on LF across chunk boundaries; CR before LF is tolerated.
- Only the first word of each line is read. The second word is read only for
  `INQUIRE` and `S` lines coming from scdaemon. Nothing after that is ever
  read, stored or emitted: `D` lines from gpg-agent carry the PIN, and
  `S PINCACHE_PUT` from scdaemon carries PIN material in its arguments.
- Words are capped in length; a line with an over-long first word is
  treated as uninteresting, never buffered.
- Each chunk is timestamped when read and observed by the Relay Session
  (pure, in memory, under a lock) before it is forwarded, so a reply can never
  be observed ahead of the request that caused it (the prototype logged after
  forwarding and occasionally showed replies before requests). Observation
  never alters the bytes. Anything that does I/O (the log, the Event Channel)
  happens after forwarding.

### Relay Session: state machine

Derived from the prototype captures (sign, SSH auth from WSL and
Win32-OpenSSH, wrong PIN, cancel, PIN cached, queued concurrent operation):

```
Idle
  agent PKSIGN    -> Pending(Sign)
  agent PKAUTH    -> Pending(Authenticate)
  agent PKDECRYPT -> Pending(Decrypt)

Pending(kind)          # Touch Wait not yet confirmed
  scd INQUIRE NEEDPIN      -> PinEntry(kind)        # pinentry on screen
  scd INQUIRE <other>      -> Inquiry(kind)         # e.g. PINCACHE_GET, answered in ms
  scd S PINCACHE_PUT       -> TouchWait(kind)       # card accepted PIN
  (no INQUIRE at all)      -> stays Pending; emit TouchWaitStarted(kind) at entry
  scd OK | ERR             -> Idle

PinEntry(kind) / Inquiry(kind)
  agent END                -> Pending(kind)
  agent CAN                -> (no change)            # ERR follows
  scd OK | ERR             -> Idle

TouchWait(kind)
  scd OK | ERR             -> Idle
```

Events: `TouchWaitStarted(kind)` is emitted on entering Pending from Idle and
on returning to Pending after `END`; `TouchWaitEnded` is emitted on returning
to Idle, and whenever PinEntry is entered (so a prompt can never show during
PIN entry). Every other line (`SERIALNO`, `KEYINFO`, `READKEY`, `GETATTR`,
`SETDATA`, `RESTART`, `S <anything else>`, `D`, `#`) leaves the state
unchanged. The Notifier's Threshold absorbs the few milliseconds between
`END` and `S PINCACHE_PUT` and the brief Pending before `INQUIRE NEEDPIN`.

### Relay Launcher

- Finds the real scdaemon from `HKLM\SOFTWARE\GnuPG` → `Install Directory`
  each time it starts, falling back to `C:\Program Files\GnuPG\bin`. If
  `scdaemon.exe` is not there it exits non-zero with a clear message on
  stderr; gpg-agent then reports no card.
- Passes every argument through unchanged, except `--multi-server`, which
  becomes `--server` when `scdaemonMode` is `"server"` (ADR-0005). With
  `"multi-server"` (default since v0.2.0, ADR-0006) nothing is rewritten.
- stdin/stdout of the Relay are piped to scdaemon's; scdaemon's stderr is
  inherited. Exits when scdaemon exits, with its exit code.

### Event Channel

- Per-user named pipe (name includes the user's SID), created by the
  Notifier with an ACL limited to the current user.
- Messages: one small line each, `started <sign|authenticate|decrypt>` or
  `ended`. Nothing else crosses.
- The Relay sends without ever blocking the relay pumps: a send that cannot
  complete within a few milliseconds, or any pipe error, is dropped and
  treated as "nobody listening". It reconnects on the next event.

### Touch Prompt Controller

- On `started`: if not paused, schedule show after the Threshold
  (default 250 ms).
- On `ended`: cancel any scheduled show; hide, with any highlight.
- Escalation while shown: Prompt Highlight `promptHighlightAfterMs` after
  showing (default 5 s), Screen Highlight `screenHighlightAfterMs` after
  showing (default 10 s); each independent, 0 meaning at once and -1 never;
  highlights due together arrive together. A new kind while shown keeps the highlight
  reached; the next Touch Wait starts unhighlighted.
- Safety limit: hide 60 s after showing, highlights included.
- Close button: hide for the rest of the current Touch Wait (the Card
  Operation's touch); the next Touch Wait shows again.
- After either, nothing shows until `ended`, even if a new kind arrives.
- Pause: hides anything shown and cancels a scheduled show; while paused,
  Touch Waits never show. Resume takes effect from the next Touch Wait.
- "Show test prompt" (the Test Prompt): a Sign Touch Prompt shown at once for
  3 s regardless of pause, escalating by the same highlight settings. The
  close button hides it without silencing the next Touch Wait; an `ended`
  leaves it alone; a Touch Wait that passes the Threshold meanwhile replaces
  it with the real Touch Prompt.

### Prompt Window and Tray

- Borderless, topmost, layered, no-activate, click-through except the close
  button, excluded from the taskbar and Alt+Tab.
- Placed in the middle of the foreground window (DWM frame bounds), kept
  within its monitor's work area; the middle of that monitor's work area if
  there is no suitable foreground window. 560 × 120 logical pixels, rounded
  corners, navy, slightly translucent; per-monitor DPI aware.
- Text: a fingerprint icon, "Touch your YubiKey" and below it "to sign", "to
  authenticate (SSH)" or "to decrypt"; a white badge on the fingerprint's lower
  right holds a pen (Sign), key (Authenticate) or open padlock (Decrypt).
- Close button: a small cross in the top-right corner; a separate,
  clickable, no-activate window above the click-through Touch Prompt.
- Prompt Highlight: a soft glow round the Touch Prompt, pale blue fading to
  blue, pulsing once every 2 s. Screen Highlight: a soft glow lining the edges
  of the monitor, deep orange fading to red, pulsing once a second. Both are
  separate click-through, no-activate windows with per-pixel alpha, fade in
  and sit below the Touch Prompt; the Touch Prompt never pulses.
- Following the active window (ticket 09): when another window becomes
  active while the Touch Prompt shows and stays active for
  `promptFollowAfterMs`, the Touch Prompt fades out (120 ms), moves to that
  window by the same placement rules, and fades in (180 ms), never taking
  focus. Only a visible, non-minimised window of another program that is not
  a tool window counts; the desktop, taskbar, Start and other shell flyouts,
  Alt+Tab, menus and the tray overflow leave it where it is. Nothing happens
  if the new place is the same. The Prompt Highlight fades with it and comes
  back round it; the Screen Highlight moves only if the monitor changes.
  Moving or resizing the active window does not move the Touch Prompt.
- Tray icon with: Pause prompts / Resume prompts, Show test prompt, Open
  settings file, Open log folder, Quit. The icon is drawn at run time: the
  fingerprint glyph in white on a disc of the prompt colour, grey while
  paused; the tooltip says on or paused. A greyed menu line says that
  `scdaemonMode` and `relayLog` apply after `gpgconf --kill all`. Open settings
  file creates the file with every default if missing, then opens it with the
  `.json` handler, or Notepad if there is none. The icon is added again if
  Explorer restarts.

### Update check

- Release builds only (a version of the form vX.Y.Z; `dev`, `dev-…` and
  `git describe` suffixes never check), only at start, only if
  `checkForUpdates`. One request to GitHub's latest-release API in the
  background; any failure is silent and nothing waits on it.
- A newer release that is not the skipped one gives a tray notification and
  the menu items "Update to vX…" and "What's new in vX" (its release page).
  The dialog: Yes updates now, No skips that version, Cancel asks again next
  start; it says GnuPG is restarted.
- Update downloads the zip and `SHA256SUMS.txt` only from this repository's
  release download URLs for that tag over HTTPS (redirects only to GitHub's
  asset hosts), refuses a zip that does not match its SHA-256, unpacks it
  into `%TEMP%yktn-update-<tag>` (refusing entries that would land outside
  it, or a zip without `install.ps1`), and runs its `install.ps1 -Yes` as a
  hidden process with output to `update.log` in the log folder. The installer
  stops this Notifier and starts the new one.
- `state.json` in `%LOCALAPPDATA%yk-touch-notifier-windows` remembers the
  skipped version and the version an update was started for. The next start
  compares that with its own version and says whether the update worked. If
  the installer exits while this Notifier is still running, the update did
  not happen: a notification points at `update.log`. Each start removes
  `yktn-update-*` folders older than 10 minutes.

### Settings

- One JSON file in `%APPDATA%\yk-touch-notifier-windows\`, read by both
  programs: `thresholdMs` (250), `scdaemonMode` (`"server"` |
  `"multi-server"`, default `"multi-server"`), `relayLog` (false), and for the
  Touch Prompt (ticket 05): `promptPosition` (`"centre"` | `"upperThird"`,
  default `"centre"`), `promptColour` (`"#1F2A44"`),
  `promptHighlightColour` (`["#B9DCFF", "#3C82FF"]`),
  `screenHighlightColour` (`["#FF6E00", "#D21900"]`). Colours are `#RRGGBB`,
  either case. A highlight colour is one colour (a single-colour glow) or a
  pair `[edge, fade]` (the glow fades from the first, next to what it
  surrounds, to the second). `promptHighlightAfterMs` (5000) and
  `screenHighlightAfterMs` (10000): when each highlight comes on, in ms after
  the Touch Prompt shows; 0 at once, -1 never; anything below -1 or not a
  whole number falls back. `promptFollowAfterMs` (1000): how long another
  window must stay active before the Touch Prompt moves to it; -1 never;
  same fallback. `checkForUpdates` (true): whether the Notifier asks
  GitHub for a newer release when it starts. Read by the Notifier when it starts.
- Missing file, missing keys or invalid values fall back to defaults; the Relay
  never fails because of settings.
- Changing `scdaemonMode` or `relayLog` takes effect the next time gpg-agent
  starts the Relay (`gpgconf --kill all`); the tray and docs say so.

### Diagnostic log

- Off by default. When on, the Relay writes one line per Assuan line:
  timestamp, direction, first word, and (for scdaemon `INQUIRE`/`S`) the
  keyword, plus the elapsed time since the last gpg-agent line. Same format as
  the prototype. Capped at 1 MB in `%LOCALAPPDATA%\yk-touch-notifier-windows\`.

### Install and uninstall

- Per-user install to `%LOCALAPPDATA%\Programs\yk-touch-notifier-windows\`;
  no administrator rights.
- Programs come from a release (built by GitHub Actions on a version tag:
  a zip of both executables, the scripts, README and LICENSE, plus
  `SHA256SUMS.txt`). `install.ps1` uses executables next to it or in
  `-From`; only in a source checkout without them does it build with Go.
- `install.ps1`: copies the executables (stopping only an installed Notifier
  first; replacing a Relay gpg-agent holds needs `gpgconf --kill all`, asked
  first); removes the internet mark; runs `yktn-relay.exe --yktn-version` and
  stops, leaving `gpg-agent.conf` untouched, if Windows will not run it; adds
  an `HKCU` Run entry for the Notifier and starts it (stopping any other
  Notifier, which would hold the Event Channel); shows the exact
  `scdaemon-program <path to yktn-relay.exe>` line for the `gpg-agent.conf`
  that `gpgconf --list-dirs homedir` names, adds it only after confirmation
  (any other `scdaemon-program` line is turned into a marked comment) and runs
  `gpgconf --kill all`. Idempotent: never a second line.
- `uninstall.ps1`: removes only that line and turns marked comments back,
  leaving every other byte of `gpg-agent.conf` unchanged; runs
  `gpgconf --kill all`; stops the installed Notifier; removes the Run entry
  and the files; keeps settings and logs unless `-RemoveSettings`.
- Edits keep the file's line endings and any byte-order mark; a file that is
  not UTF-8 is refused rather than rewritten.
- Gpg4win upgrades need nothing: `gpg-agent.conf` survives, and the Relay finds
  scdaemon afresh each start.

## Testing Decisions

- Good tests exercise external behaviour through the seams below and
  nothing else: what bytes come out, what events are emitted, what the prompt
  is told to do. They never reach into parser or state internals, so either
  can be rewritten without touching the tests.
- **Seam 1: Relay Session.** Table-driven Go tests replay keyword-only
  transcripts (fixtures) of real runs: sign with PIN, SSH auth from WSL, SSH
  auth from Win32-OpenSSH, wrong PIN, cancelled pinentry, PIN cached, and two
  operations queued. Each test asserts:
  - forwarded bytes are identical to input bytes, for every chunking of the
    input (including one byte at a time);
  - the exact sequence and timing of `TouchWaitStarted(kind)` /
    `TouchWaitEnded`;
  - no event or log line ever contains a planted secret placed in `D` lines and
    `S PINCACHE_PUT` arguments.
  Fixtures are rebuilt from the sequences in the prototype verdict note, or
  re-recorded through the real Relay with its log on. They hold command names
  and keywords only and are safe to commit.
- **Seam 2: Touch Prompt Controller.** Go tests with a fake clock: show after
  the Threshold; no show when `ended` arrives first; hide on `ended`;
  Prompt Highlight and Screen Highlight at their delays, at once (0) or never
  (-1), in either order; 60 s safety hide; pause; close button for this operation only; test prompt.
- **Seam 3: Update decisions** (ticket 10). Go tests, no network: which
  versions are offered (newer, skipped, development builds); GitHub's reply
  parsed, and refused when its downloads are not this repository's release
  URLs over HTTPS; which redirects a download may follow; checksum matching;
  unpacking that refuses entries outside the folder or a zip without
  `install.ps1`; the state file; whether an earlier update worked.
- Small unit tests outside the seams: Event Channel message round-trip;
  argument rewriting per `scdaemonMode`; scdaemon path resolution with
  registry value present, absent and pointing nowhere; settings defaults on
  missing or invalid input.
- Checked by hand, as acceptance steps on the tickets: the Win32 window and
  tray; the real pipe between processes; install and uninstall; real card runs
  for each path, using `gpg --clearsign`, `ssh-keygen -Y sign` from WSL and
  Windows, and the concurrent case.
- Prior art: none in the repository yet; the prototype logs and
  `.scratch/touch-notifier/prototype-scd-proxy.md` are the reference
  behaviour.

## Out of Scope

- FIDO2/WebAuthn and PIV touches; only GnuPG card operations through gpg-agent.
- Linux GnuPG inside WSL talking to the YubiKey directly (for example via
  usbipd); WSL is covered only through the Windows gpg-agent.
- Showing which key, host, file or program requested the operation (ADR-0003).
- Toast notifications, Notification Centre history, and sound.
- A settings window; settings are edited in the file.
- Code signing and an MSI/winget package; Smart App Control is off for now and
  signing will be decided before anyone else uses the tool.
- Other smartcards or tokens; only tested with a YubiKey OpenPGP 3.4.

## Further Notes

- The Decrypt path was confirmed through the Relay on 2026-12-06 with a NIST
  P-384 key: the Touch Prompt said "to decrypt" (`issues/01-prove-decrypt-path.md`).
- In `"server"` mode a queued operation makes gpg-agent show "insert the
  smartcard with serial …" (ADR-0005), and a client that stays connected
  locks every other card user out; hence the `"multi-server"` default
  (ADR-0006, issue 08).
- `scdproxy.cs` stays in the repository until the Go Relay replaces it, then
  is removed with `git rm`.
- With Smart App Control enforcing, unsigned builds will not run at all, and
  pointing `scdaemon-program` at a blocked executable breaks GnuPG. The
  installer should check that `yktn-relay.exe` runs before touching
  `gpg-agent.conf`.
