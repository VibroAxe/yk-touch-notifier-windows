# YubiKey Touch Notifier for Windows

Shows an on-screen prompt on Windows when a YubiKey is waiting to be touched
during a GnuPG operation, and removes it the moment you touch the key or the
operation ends.

![The Touch Prompt over a terminal during an SSH login: "Touch your YubiKey, to authenticate (SSH)", with a key badge on the fingerprint and a close button](docs/images/touch-prompt.png)

It covers everything that goes through the Windows gpg-agent:

- signing (`gpg --clearsign`, `git commit -S`, …)
- SSH authentication from WSL (via a Pageant relay) and from Win32-OpenSSH
- decryption

FIDO2 and PIV are out of scope.

> **Status: early implementation.** The Relay passes GnuPG traffic through and
> recognises Touch Waits; the Notifier shows the Touch Prompt in the middle of
> the window you are working in, adding a glow round it after 5 s and round
> the whole monitor after 10 s, with a close button and settings for its
> position and colours (tickets 02 to 05). It has a tray icon (ticket 06),
> installs per user from an MSI without administrator rights, and offers
> new releases when it starts (ticket 10).

## Install

1. Download `yk-touch-notifier-windows-<version>.msi` from
   [Releases](https://github.com/VibroAxe/yk-touch-notifier-windows/releases).
   `SHA256SUMS.txt` on the same page lets you check the download. See the
   [Code signing policy](#code-signing-policy) for how releases are signed.
2. Double-click it. It installs for your account only, so there is no
   administrator prompt.

The MSI puts both programs in
`%LOCALAPPDATA%\Programs\yk-touch-notifier-windows\`, starts the Notifier now
and whenever you sign in, adds a **YubiKey Touch Notifier** shortcut to the
Start menu (to start it again after **Quit**), and lists it in
**Settings > Apps**. Installing a newer MSI over it upgrades in place.

GnuPG has to be told to use the Relay. The last page of the installer has a
ticked box, **Enable in GnuPG now**: it adds
`scdaemon-program <path to yktn-relay.exe>` to `gpg-agent.conf` and restarts
GnuPG's daemons (`gpgconf --kill all`, which cancels a card operation in
progress). Any other `scdaemon-program` line is turned into a comment, and
uninstalling turns it back. It never adds a second line. If you untick it,
the tray's **Enable in GnuPG…** does the same later.

For a silent install (for example, deployed by your IT team), add
`CONNECTNOW=1` to enable it in GnuPG as well; without it, GnuPG is left
alone:

```powershell
msiexec /i yk-touch-notifier-windows-v1.2.3.msi /qn CONNECTNOW=1
```

### Moving over from install.ps1

Releases up to v1.0.0 installed with `install.ps1`. The MSI takes over that
install: same folder, same sign-in entry, and it stops the old Notifier
first. Either run the MSI, or let the old version's tray **Update to…**
do it: the release zip still holds an `install.ps1`, which now just runs
the MSI inside it silently with `CONNECTNOW=1`. The old `uninstall.ps1` is
gone; uninstall from **Settings > Apps**.

## Updates

When the Notifier starts, it asks GitHub whether there is a newer release. If
there is, a notification says so, and the tray menu gains **Update to
v<version>…** and **What's new in v<version>**. Update asks first: **Yes**
updates now, **No** skips that version until a newer one comes out, and
**Cancel** asks again next time.

Updating downloads the release's MSI from this repository's Releases page,
refuses it unless it matches its SHA-256 in `SHA256SUMS.txt`, and runs it
silently (`msiexec /qn CONNECTNOW=1`). That replaces both programs and
starts the new Notifier; GnuPG is restarted only if it is using the Relay
(or was not yet enabled). If the update fails, the Notifier you had keeps
running, and a notification points at `update.log` in the log folder, next
to Windows Installer's own log, `update-msiexec.log`.

The check sends GitHub nothing beyond an ordinary request for the latest
release. Development builds (anything not built from a release tag) never
check. To turn the check off, set
`"checkForUpdates": false` (see [Settings](#settings)). Offline or with GitHub
unavailable, nothing is shown.

## Uninstall

In **Settings > Apps**, find **YubiKey Touch Notifier** and choose
**Uninstall**. Or:

```powershell
msiexec /x yk-touch-notifier-windows-v1.2.3.msi /qn
```

This removes the `scdaemon-program` line, turns back anything the install
turned into a comment, and leaves the rest of `gpg-agent.conf` exactly as it
was. It then restarts GnuPG's daemons, stops the Notifier, and removes the
sign-in entry and the programs. Settings and logs are kept, in
`%APPDATA%\yk-touch-notifier-windows\` and
`%LOCALAPPDATA%\yk-touch-notifier-windows\`.

## Tray icon

The Notifier shows a fingerprint icon in the notification area (grey while
paused; Windows may put it in the overflow until you pin it). Click it for:

- **Pause prompts / Resume prompts:** stops or restarts Touch Prompts. GnuPG
  is not affected either way.
- **Enable in GnuPG…:** shown only when `gpg-agent.conf` does not already
  use the Relay next to this Notifier. Adds the `scdaemon-program` line and
  restarts GnuPG's daemons, after asking; see [Install](#install).
- **Update to v<version>… / What's new in v<version>:** shown only when a
  newer release is available; see [Updates](#updates).
- **Show test prompt:** shows the Touch Prompt for 3 s, even while paused,
  so you can check its position and colours.
- **Open settings file:** creates the settings file with every default if it
  is not there yet, then opens it (in Notepad if no editor is set for `.json`).
- **Open log folder:** where the Relay's diagnostic log goes when `relayLog`
  is on.
- **Check for updates:** asks GitHub now, even with `checkForUpdates` off
  or a version skipped. A newer release goes straight to the update
  question; otherwise a notification says you are up to date, or why the
  check failed.
- **Quit:** stops the Notifier. GnuPG carries on; the Notifier starts again
  when you next sign in, or from its Start menu shortcut.

## How it works

```
gpg / ssh / git
      │
  gpg-agent ──stdio──► yktn-relay ──stdio──► scdaemon ──► YubiKey
                            │
                   named pipe: "touch needed: sign" / "ended"
                            ▼
                      yktn-notifier ──► Touch Prompt on screen
```

- **Relay:** `gpg-agent.conf` gets one line,
  `scdaemon-program <path to yktn-relay.exe>`. gpg-agent then starts the
  Relay instead of scdaemon. The Relay starts the real scdaemon and passes
  every byte between them unchanged.
- **Detecting the touch:** the Relay reads only command names and status
  keywords, never arguments or data. That is enough to tell when the card
  has accepted the PIN and is waiting for a touch. It never shows a prompt
  while pinentry is asking for the PIN.
- **Notifier:** a background program that draws an always-on-top prompt. The
  prompt never takes focus, and it says whether the card is waiting to
  **sign**, **authenticate (SSH)** or **decrypt**.
- **Failure safety:** if the Notifier is not running or crashes, GnuPG
  carries on as normal.

Both programs are written in Go, as single executables with no runtime to
install.

## Settings

`%APPDATA%\yk-touch-notifier-windows\settings.json` (the tray's **Open
settings file** creates it). Every key is optional, and a missing or invalid
value uses the default:

```json
{
  "thresholdMs": 250,
  "promptPosition": "centre",
  "promptColour": "#1F2A44",
  "promptHighlightColour": ["#B9DCFF", "#3C82FF"],
  "screenHighlightColour": ["#FF6E00", "#D21900"],
  "promptHighlightAfterMs": 5000,
  "screenHighlightAfterMs": 10000,
  "promptFollowAfterMs": 1000,
  "scdaemonMode": "multi-server",
  "relayLog": false,
  "checkForUpdates": true
}
```

- `promptPosition`: `"centre"` or `"upperThird"` of the window you are
  working in.
- Highlight colours: one colour, or a pair `[edge, fade]`.
- Highlight delays: milliseconds after the prompt appears. `0` turns it on at
  once and `-1` turns it off.
- `promptFollowAfterMs`: if you switch to another window while the prompt is
  showing, the prompt fades out and back in on that window once it has stayed
  active this long (milliseconds). The desktop, taskbar, Start menu and Alt+Tab
  don't count. `-1` keeps the prompt where it first appeared.
- `scdaemonMode`: `"multi-server"` (the default, GnuPG's normal behaviour)
  or `"server"`.
  - In `"multi-server"` mode, a card operation that starts while another
    program is still using the card gets no Touch Prompt. A single operation,
    the usual case, always gets one. A program counts as using the card for
    as long as it stays connected, even when idle: a `gpg --card-edit`
    session left open, Kleopatra's smartcard view, or an `ssh` session left
    at a password prompt. If prompts stop appearing, close those first.
  - `"server"` mode prompts for every operation. The catch: a program that
    has used the card but stays connected locks every other program out of
    it until it closes. An `ssh` session left at a password prompt is enough.
    That is why v0.2.0 changed the default; see
    [ADR-0006](docs/adr/0006-multi-server-is-the-default.md).
  - If your settings file was created by v0.1.0, it names `"server"`; change
    it to `"multi-server"`.
- `checkForUpdates`: `false` stops the Notifier asking GitHub for a newer
  release when it starts.
- `scdaemonMode` and `relayLog` take effect after `gpgconf --kill all`. The
  Notifier reads its settings when it starts.

## Safety

- **PINs:** PINs pass through the Relay on their way to scdaemon. The Relay
  never reads, logs, stores or forwards them anywhere else. See
  [ADR-0003](docs/adr/0003-relay-reads-keywords-only.md).
- **Pipe messages:** only "a touch is needed for X" and "it ended" leave the
  Relay. The pipe is limited to your Windows account.
- **Rollback by hand:** remove the `scdaemon-program` line from
  `%APPDATA%\gnupg\gpg-agent.conf`, then run:

  ```powershell
  gpgconf --kill all
  ```

## Requirements

- Windows 10 or 11, x64
- GnuPG for Windows (Gpg4win), tested with 2.5.18
- A YubiKey with the OpenPGP applet and touch enabled (`ykman openpgp keys set-touch`)
- Unsigned builds will not run while **Smart App Control** is enforcing.
  Releases are to be signed through SignPath; see
  [Code signing policy](#code-signing-policy).

## Documentation

| Document | What it holds |
|---|---|
| [CONTEXT.md](CONTEXT.md) | Glossary: Relay, Notifier, Card Operation, PIN Entry, Touch Wait, Touch Prompt, highlights, Test Prompt, Threshold |
| [docs/adr/](docs/adr/) | Architecture decisions and why they were made |
| [.scratch/touch-notifier/spec.md](.scratch/touch-notifier/spec.md) | The full spec: user stories, design, testing |
| [.scratch/touch-notifier/prototype-scd-proxy.md](.scratch/touch-notifier/prototype-scd-proxy.md) | Prototype evidence: captured protocol sequences and timings |
| [.scratch/touch-notifier/issues/](.scratch/touch-notifier/issues/) | Tickets (local Markdown issue tracker) |
| [docs/agents/](docs/agents/) | Configuration for the coding-agent skills used on this repo |

## Building

Requires Go (see `go.mod` for the version).

```powershell
go test ./...
```
```powershell
go build -o bin\yktn-relay.exe ./cmd/yktn-relay
```
```powershell
go build -ldflags -H=windowsgui -o bin\yktn-notifier.exe ./cmd/yktn-notifier
```

The MSI is built from [installer/Package.wxs](installer/Package.wxs) with
WiX v5 (needs the .NET SDK), from exes in `dist\`:

```powershell
dotnet tool install --global wix --version 5.0.2
```
```powershell
wix extension add -g WixToolset.UI.wixext/5.0.2
```
```powershell
wix build installer\Package.wxs -ext WixToolset.UI.wixext -arch x64 -d Version=1.2.3 -d BinDir=dist\ -o dist\yk-touch-notifier-windows-v1.2.3.msi
```

Its two ICE91 warnings are expected for a per-user package. The install
steps that touch GnuPG are the Notifier's own `--yktn-setup` actions
(`prepare`, `connect`, `disconnect`), run by the MSI; see
[ADR-0007](docs/adr/0007-install-with-an-msi.md).

GitHub Actions ([ci.yml](.github/workflows/ci.yml)) runs the same checks and
builds, including the MSI, on every push; each run keeps the MSI as an
artifact of its own. Pushing an annotated version tag publishes a release
with the MSI, the zip (for updaters before v1.1.0) and `SHA256SUMS.txt`,
which also lists both exes inside the MSI; the tag's message becomes the
release notes.
Create the tag with `--cleanup=verbatim`, or git drops every line starting
with `#` as a comment, Markdown headings included:

```powershell
git tag -a --cleanup=verbatim v1.2.3
```
```powershell
git push origin v1.2.3
```

The repository uses SHA-256 object IDs, so the workflow fetches it by hand
rather than with `actions/checkout`.

CI gives both exes a Windows version resource (product name
`yk-touch-notifier-windows`, version `1.2.3.0` from tag `v1.2.3`) with
[go-winres](https://github.com/tc-hib/go-winres), and fails the build if it
is missing; code signing requires it. Local builds go without it, which
only affects what Explorer shows under **Properties > Details**.

The throwaway C# prototype that proved the approach (`scdproxy.cs`) has been
removed; it remains in the git history, and its findings are in
[.scratch/touch-notifier/prototype-scd-proxy.md](.scratch/touch-notifier/prototype-scd-proxy.md).

## Code signing policy

Free code signing provided by [SignPath.io](https://about.signpath.io),
certificate by [SignPath Foundation](https://signpath.org).

This applies from the first signed release; earlier releases are unsigned.
Signed releases contain `yktn-relay.exe`, `yktn-notifier.exe` and the MSI
that installs them, built from this repository's source by GitHub Actions
([ci.yml](.github/workflows/ci.yml)) on GitHub-hosted runners, and signed
only after the release has been approved by hand. Nothing from another
project is signed under this policy.

Team roles:

- Committers and reviewers: [VibroAxe](https://github.com/VibroAxe)
- Approvers: [VibroAxe](https://github.com/VibroAxe)

### Privacy

- **Update check:** when the Notifier starts, a release build sends one
  ordinary HTTPS request to the GitHub API for this repository's latest
  release (see [Updates](#updates)). It sends nothing about you, your keys or
  your use of GnuPG. GitHub's own
  [privacy statement](https://docs.github.com/site-policy/privacy-policies/github-general-privacy-statement)
  covers that request. Set `"checkForUpdates": false` in
  [Settings](#settings) to turn it off. Development builds never check.
- **Updating:** downloads the release's MSI and `SHA256SUMS.txt` from this
  repository's Releases page, and only when you choose **Update**.
- **Everything else stays on your PC.** The Relay talks only to gpg-agent,
  scdaemon and the Notifier on your own machine, never reads PINs or data
  (see [Safety](#safety)), and its optional log (`relayLog`) is written to a
  local folder and never sent anywhere.

## Licence

[MIT](LICENSE) © 2026 James Kinsman
