# 08: Server mode locks every other card user out while one client lingers

**What to build:** card use from one program must never be blocked
indefinitely by another program that has finished with the card but keeps its
gpg-agent connection open.

**Blocked by:** None (can start immediately)

**Status:** done (2026-12-06: the card lockout is fixed; the gpg-agent SSH pipe limit is tracked in issue 11)

- [ ] With one SSH session sitting at a password prompt, `git push` over SSH,
      `ssh-add -l` and `gpg --card-status` still work. (`gpg --card-status`
      does; the SSH ones do not, for a reason outside the Relay: see the live
      check.)
- [x] Concurrent Card Operations still get a Touch Prompt, or the loss is a
      deliberate, documented choice.
- [x] ADR-0005 is amended or superseded.

## What happened (2026-12-04/05, v0.1.0 installed, `scdaemonMode` `"server"`)

- `ssh vibs@portal` (Win32-OpenSSH, agent via gpg-agent) authenticated with
  the card (Touch Prompt shown), was refused by the server, and sat at a
  password prompt with its agent connection still open.
- Meanwhile `git push` over SSH, `ssh-add -L` and `gpg --card-status` all
  failed or hung: gpg-agent answered `SCD GETINFO version` with
  `ERR 67108983 No SmartCard daemon`, although the Relay and scdaemon were
  running.
- Leaving the SSH session cleared it at once; no restart was needed. The same
  error was seen once earlier (23:27, dev Relay).

## Why

In `--server` mode scdaemon has no socket, so gpg-agent has only its primary
connection (through the Relay). A gpg-agent client that has used the card
keeps that connection until it disconnects. ADR-0005 saw a second operation
queue for 13 s behind one that finished; it did not consider a client that
lingers, which blocks every other card user for as long as it stays open.

## Options

1. **Default to `"multi-server"`.** Simplest and what GnuPG expects; a second
   concurrent Card Operation goes through scdaemon's socket and gets no Touch
   Prompt (the common single operation still does).
2. **Relay the socket too.** Run scdaemon with `--multi-server`, have the
   Relay listen on a socket of its own and answer gpg-agent's
   `GETINFO socket_name` with it, relaying each socket session to scdaemon's
   real socket and watching it like the pipe. Every operation is seen, but the
   Relay then rewrites one Assuan reply, which ADR-0001/0005's "only an
   argument changes, never Assuan bytes" rules out today.
3. **Keep `"server"` and document it.** Leaves this failure in place.

## Decision

Option 1, in v0.2.0: `"multi-server"` is the default
([ADR-0006](../../../docs/adr/0006-multi-server-is-the-default.md)), and
ADR-0005 is marked superseded. The loss of a Touch Prompt for a concurrent
Card Operation is documented in the README and the ADR. Still to do: repeat
the lingering-`ssh` case live with v0.2.0 installed and `scdaemonMode`
`"multi-server"`, and tick the first box.

## Live check (2026-12-06, v0.4.0 installed, `scdaemonMode` `"multi-server"`)

`ssh vibs@portal` was left at a password prompt after the server refused the
card key. Meanwhile:

- `gpg-connect-agent "SCD GETINFO version"` answered `2.5.18` (in server
  mode it was `No SmartCard daemon`), `SCD SERIALNO openpgp` answered at once,
  and `gpg --card-status` took 0.2 s. **The card lockout is fixed.**
- `ssh-add -l` hung, and finished the moment the ssh session was quit
  (14:10:22), listing both card keys. `git push` over SSH goes through the
  same pipe.

The second lockout is in gpg-agent, not the card path: with
`enable-win32-openssh-support`, gpg-agent serves `\.\pipe\openssh-ssh-agent`
itself, and it appears to serve that pipe to one client at a time. An ssh
session keeps its agent connection open while it waits at a password prompt,
so every other Win32-OpenSSH agent user waits behind it, whatever
`scdaemonMode` is. GnuPG's own commands (its main socket) are unaffected. The
Relay can't see or change that pipe.

Closed: the card lockout this ticket is about is fixed. The SSH pipe limit
is tracked separately in
[11-gpg-agent-ssh-pipe-serves-one-client.md](11-gpg-agent-ssh-pipe-serves-one-client.md).
