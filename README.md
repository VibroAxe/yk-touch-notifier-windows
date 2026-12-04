# YubiKey Touch Notifier for Windows

Shows an on-screen prompt on Windows when a YubiKey is waiting to be touched
during a GnuPG operation, and removes it the moment you touch the key or the
operation ends.

It covers everything that goes through the Windows gpg-agent:

- signing (`gpg --clearsign`, `git commit -S`, …)
- SSH authentication from WSL (via a Pageant relay) and from Win32-OpenSSH
- decryption

FIDO2 and PIV are out of scope.

> **Status: early implementation.** The Relay passes GnuPG traffic through and
> recognises Touch Waits; the Notifier shows the Touch Prompt in the middle of
> the window you are working in, adding a glow round it after 5 s and round
> the whole monitor after 10 s, with a close button and settings for its
> position and colours (tickets 02 to 05). There is no tray icon and no
> installer yet, so nothing here is ready to install.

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
- **Notifier:** a tray program that draws a small always-on-top prompt. The
  prompt never takes focus, and it says whether the card is waiting to
  **sign**, **authenticate (SSH)** or **decrypt**.
- **Failure safety:** if the Notifier is not running or crashes, GnuPG
  carries on as normal.

Both programs are written in Go, as single executables with no runtime to
install.

## Safety

- **PINs:** PINs pass through the Relay on their way to scdaemon. The Relay
  never reads, logs, stores or forwards them anywhere else. See
  [ADR-0003](docs/adr/0003-relay-reads-keywords-only.md).
- **Pipe messages:** only "a touch is needed for X" and "it ended" leave the
  Relay. The pipe is limited to your Windows account.
- **Rollback:** remove the `scdaemon-program` line from
  `%APPDATA%\gnupg\gpg-agent.conf`, then run:

  ```powershell
  gpgconf --kill all
  ```

## Requirements

- Windows 10 or 11, x64
- GnuPG for Windows (Gpg4win), tested with 2.5.18
- A YubiKey with the OpenPGP applet and touch enabled (`ykman openpgp keys set-touch`)
- Unsigned builds will not run while **Smart App Control** is enforcing. Code
  signing is still an open decision.

## Documentation

| Document | What it holds |
|---|---|
| [CONTEXT.md](CONTEXT.md) | Glossary: Relay, Notifier, Card Operation, PIN Entry, Touch Wait, Touch Prompt, Threshold |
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

The throwaway C# prototype that proved the approach (`scdproxy.cs`) has been
removed; it remains in the git history, and its findings are in
[.scratch/touch-notifier/prototype-scd-proxy.md](.scratch/touch-notifier/prototype-scd-proxy.md).

## Licence

[MIT](LICENSE) © 2026 James Kinsman
