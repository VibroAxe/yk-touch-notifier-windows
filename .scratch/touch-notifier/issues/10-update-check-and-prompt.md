# 10: Check GitHub Releases at start and offer to update

**What to build:** when the Notifier starts, it asks GitHub whether a newer
release of yk-touch-notifier-windows exists. If one does, it tells the user
(from the tray) and offers to update. On yes, it downloads that release,
checks it against the release's checksums, and runs its installer, which
replaces both programs and restarts the Notifier. If the check fails for any
reason (offline, GitHub down, rate-limited), nothing is shown and nothing
else changes.

**Blocked by:** 06, 07

**Status:** done (2026-12-06)

- [x] The Notifier knows its own version (built in, as the Relay's already
      is) and compares it with the latest release's tag.
- [x] A newer release produces one prompt per start, naming the new version
      and linking its release notes; an equal or older one produces nothing.
- [x] Update downloads the release zip, refuses it unless its SHA-256
      matches `SHA256SUMS.txt`, and installs it; the new Notifier is running
      afterwards and the Relay is replaced.
- [x] "Skip this version" stops prompting until a newer one appears.
- [x] A setting turns the check off.
- [x] Offline, a GitHub error or a malformed reply: no prompt, no delay to
      the Notifier starting, GnuPG unaffected.
- [x] The update never runs `gpgconf --kill all` without the user agreeing
      to it.

## Facts found

- The Relay has a built-in version (`-X main.version`, `--yktn-version`);
  the Notifier has none yet, and the CI build would need to stamp it too.
- `install.ps1` already upgrades in place and asks before
  `gpgconf --kill all` when the Relay is in use; `-Yes` answers every
  question, including that one.
- `https://api.github.com/repos/VibroAxe/yk-touch-notifier-windows/releases/latest`
  answers without authentication (60 requests an hour per address), and each
  release carries the zip and `SHA256SUMS.txt`.

## Decisions (grilled 2026-12-06)

- **Trust:** install after the user's yes, provided the zip's SHA-256
  matches `SHA256SUMS.txt`. This is the same trust as the manual route (the
  same zip from the same release). Downloads come only from this repository's
  own release download URLs over HTTPS; any other address is refused. Code
  signing, when it comes, strengthens both routes.
- **Prompt:** a tray balloon ("yk-touch-notifier-windows 0.4.0 is
  available") and a tray menu item "Update to v0.4.0…" that stays until acted
  on. Either opens a small dialog: Update, Skip this version, Not now, and a
  link to the release notes. The dialog says that updating restarts GnuPG.
- **Update runs silently:** the dialog's Update is the approval, including
  for restarting GnuPG. The Notifier downloads, checks, extracts and starts
  the new release's `install.ps1 -Yes` as a separate, hidden process, then
  leaves it to the installer to stop the old Notifier, replace both programs,
  start the new Notifier and stop any stray copy.
- **When:** only when the Notifier starts.
- **Privacy:** on by default; `"checkForUpdates": false` turns it off,
  documented in the README.
- **Pre-releases:** ignored (`releases/latest` already skips them).
- **Smart App Control:** left to the installer, which now checks the new
  Relay runs before stopping or replacing anything.
- **Development builds** (`dev`, `dev-…`, or a `git describe` with a commit
  suffix) never check.
- **Skip this version** is remembered in
  `%LOCALAPPDATA%\yk-touch-notifier-windows\state.json`, not in the user's
  settings file.
- **Downloads** go into a fresh `%TEMP%\yktn-update-<version>`; each start
  deletes any `yktn-update-*` folders left from earlier updates.
- **A failed update** never leaves the user without a Notifier: the
  installer starts the old one again if it fails after stopping it (fixed in
  ticket 07, 2026-12-06).

## Settled when building

- **A failed update** is reported by a tray notification pointing at
  `update.log` in the log folder, which holds the installer's output. Either
  the Notifier that started the update sees the installer exit while it is
  still running, or the old Notifier, restarted by the installer, finds
  `state.json` naming a version other than its own.
- **Release notes** are shown shortened in the dialog (a message box has no
  links); the full notes open from "What's new in vX" in the tray menu.
- The Notifier is now about 7.7 MB rather than 3.3 MB: Go's HTTPS client.

## Checked

- Unit tests: the update decisions (`internal/update`) and the
  `checkForUpdates` setting.
- Against the real v0.3.0 release: GitHub's reply parses, the zip matches
  `SHA256SUMS.txt` and unpacks to the seven expected files.
- Live, 2026-12-06: a Notifier built as v0.2.0 offered v0.3.0 from the tray;
  Update downloaded, checked and installed it, the installer replaced the
  test Notifier with the installed one, and `update.log` holds its output.
  The installed v0.3.0 predates the update code, so it left
  `"updating": "v0.3.0"` in `state.json`; a later version than the one
  recorded is now treated as nothing to report, not a failure.
- Not checked live: `"checkForUpdates": false` (covered by the settings
  tests and a single `if` at start).
