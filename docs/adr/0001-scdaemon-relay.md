# Detect Touch Waits with an scdaemon Relay

We detect Touch Waits by inserting a Relay between gpg-agent and scdaemon (`scdaemon-program` in `gpg-agent.conf`) and watching the Assuan stream, rather than tailing gpg-agent debug logs or polling scdaemon for hangs. A 2026-12-04 prototype proved gpg-agent 2.5.18 on Windows honours `scdaemon-program`, that a stdio Relay is transparent for signing and SSH auth from WSL, and that `INQUIRE NEEDPIN` and `S PINCACHE_PUT` separate PIN Entry from the Touch Wait exactly (see `.scratch/touch-notifier/prototype-scd-proxy.md`).

## Consequences

- Rollback is one line removed from `gpg-agent.conf` plus `gpgconf --kill all`.
- In `--multi-server` mode scdaemon also listens on a socket, and gpg-agent routes concurrent sessions there, out of the Relay's sight. Confirmed by test; ADR-0005 made `--server` the default to keep them in sight, and ADR-0006 went back to `--multi-server` because `--server` lets one lingering client lock the card.
