# The Relay runs scdaemon with --server by default, with --multi-server as an option

> **Default superseded by [ADR-0006](0006-multi-server-is-the-default.md)** (v0.2.0): `"multi-server"` is now the default, because in `"server"` mode a client that stays connected locks every other card user out. The setting and the rest of this record stand.

gpg-agent starts the Relay with `--multi-server`, but by default the Relay starts the real scdaemon with `--server` instead. In `--multi-server` mode scdaemon also opens its own socket (`%LOCALAPPDATA%\gnupg\S.scdaemon`), and gpg-agent sends a second, concurrent session through it, so a Card Operation started while another is in its Touch Wait never crosses the Relay and gets no Touch Prompt (confirmed 2026-12-04). With `--server` there is no socket: gpg-agent's `GETINFO socket_name` gets `ERR`, and it queues the second session on the Relay's pipe until the first finishes. Both operations then succeed and both are seen.

While a session is queued, gpg-agent shows pinentry asking to insert the smartcard with the card's serial number. That is arguably the right signal (it makes the queuing visible, and the PIN can only go to the operation actually on the card), but it reads like an error, so the mode is a setting: `scdaemonMode` in `settings.json`, `"server"` (default) or `"multi-server"` (pass the argument through unchanged: no queuing, no confusing prompt, but no Touch Prompt for concurrent operations).

The mode switch is the only thing the Relay changes, and it changes a command-line argument, never Assuan bytes. Every other argument is passed through unchanged.

## Consequences

- In `"server"` mode Card Operations are strictly serialised through one scdaemon connection; a second operation waits (13 s in the test) instead of racing. The card can only do one thing at a time anyway.
- A change of mode takes effect the next time gpg-agent starts the Relay, so it needs `gpgconf --kill all`.
- If a future GnuPG relies on the scdaemon socket for something else, this decision is the first place to look.
