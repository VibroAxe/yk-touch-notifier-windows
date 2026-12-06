# Prototype verdict: scdaemon proxy on Windows

Date: 2026-12-04
Status: resolved (feasible, with open risks below)
Prototype: `scdproxy.cs` (throwaway; built to `scd-proxy.exe`, logs to `%TEMP%\scd-proxy.log`)

## Question

Does gpg-agent 2.5.18 on Windows honour `scdaemon-program`, and does a
byte-transparent stdio relay between gpg-agent and the real scdaemon work for
signing and SSH auth, so a touch wait can be timed?

## Answer: yes

- `scdaemon-program C:/…/scd-proxy.exe` in `gpg-agent.conf` is honoured.
  Process tree: `gpg-agent.exe` → `scd-proxy.exe --multi-server` →
  `scdaemon.exe --multi-server`.
- `gpg --clearsign` (Windows) and SSH auth from WSL both succeeded through the
  relay, and both operations travelled over the proxied pipe (not the
  scdaemon socket).
- WSL path confirmed: `socat` on `~/.ssh/sock/…_ssh_auth_sock` →
  `wsl2-ssh-pageant.exe` → Windows gpg-agent (PuTTY/Pageant support).

## Observed sequences (verbs only)

Sign (PIN not cached):

```
agent -> SETDATA, PKSIGN
scd   <- INQUIRE            +2 ms      pinentry shown (~12 s)
agent -> D, END
scd   <- S                  +57 ms
scd   <- D, OK              +1108 ms   touch wait ≈ 1.05 s
```

SSH auth from WSL (PIN asked again; auth uses a separate PIN verification):

```
agent -> SETDATA, PKAUTH
scd   <- INQUIRE            +2 ms      pinentry shown (~4 s)
agent -> D, END
scd   <- S                  +9 ms
scd   <- D, OK              +2951 ms   touch wait ≈ 2.94 s
```

Each SSH auth is preceded by several rounds of
`SERIALNO / KEYINFO / READKEY / GETATTR` (key enumeration), all answered in
under 60 ms. These must never trigger the popup.

## Consequences for the design

- Arm the touch timer at `PKSIGN`/`PKAUTH`/`PKDECRYPT`, but pause it while an
  `INQUIRE` is outstanding and restart it at the agent's `END`. Starting at the
  command would fire during PIN entry.
- A primed user touches in about 1 s, so a 1 s threshold will often show
  nothing or a flash. Threshold is still an open decision.
- Timestamp each line as it is read, before forwarding. The prototype logs
  after forwarding on two threads, so log order is occasionally inverted.

## Follow-up: telling PIN entry apart from the touch wait

The proxy was changed to log the second word (keyword) of `INQUIRE` and `S`
lines from scdaemon only; never arguments, never agent lines. Four signatures
were run after a fresh `gpgconf --kill all`:

| Test | After `PKSIGN` | Then | Result | Touch wait |
|---|---|---|---|---|
| Wrong PIN | `INQUIRE NEEDPIN` (pinentry, 11 s) | `D`, `END` | `ERR` +6 ms | none |
| Cancel | `INQUIRE NEEDPIN` (pinentry, 4 s) | agent `CAN` | `ERR` +1 ms | none |
| Correct PIN | `INQUIRE NEEDPIN` (pinentry, 8 s) | `D`, `END`, `S PINCACHE_PUT` +57 ms | `D`, `OK` | 3.98 s |
| PIN cached | `INQUIRE PINCACHE_GET` (no pinentry, answered in 2 ms) | `D`, `END`, `S PINCACHE_PUT` +9 ms | `D`, `OK` | 3.17 s |

Findings:

- `INQUIRE NEEDPIN` means pinentry is on screen. `INQUIRE PINCACHE_GET` is an
  invisible cache lookup the agent answers in milliseconds.
- `S PINCACHE_PUT` arrives only once the card has accepted the PIN, and the
  touch wait starts from there. Wrong PIN and cancel never emit it.
- `S PINCACHE_PUT` carries PIN material in its arguments. Only the keyword
  may ever be read or logged.
- Cancel shows up as `CAN` from the agent followed by `ERR`.

State machine rule: arm on `PKSIGN`/`PKAUTH`/`PKDECRYPT`; while an
`INQUIRE NEEDPIN` is outstanding, no timer and no popup; restart the timer at
the agent's `END` (or `CAN`, which leads to `ERR`); `S PINCACHE_PUT` confirms
the card is waiting for a touch; `OK`/`ERR` returns to idle. Not yet seen: an
operation where scdaemon asks for no PIN at all (card PIN still verified);
the timer must then run straight from the command.

## Follow-up: other paths and concurrency (2026-12-04, 10:25)

- **Win32-OpenSSH:** `ssh-keygen -Y sign` through the Windows agent pipe went
  through the Relay as `PKAUTH` → `INQUIRE NEEDPIN` → `END` →
  `S PINCACHE_PUT` → `D`/`OK` (touch wait 2.23 s). Same shape as WSL.
- **Concurrency — socket bypass confirmed.** A WSL `ssh-keygen -Y sign` was
  left waiting for a touch, then `gpg --clearsign` was started. The SSH
  `PKAUTH` went through the Relay; the clearsign succeeded (signature made
  10:25:59) but **no `PKSIGN` for it ever crossed the Relay**. gpg-agent sent
  that second session to scdaemon's own socket (`%LOCALAPPDATA%\gnupg\S.scdaemon`),
  which the Relay cannot see.
- **Decrypt:** not testable at the time. The card's encryption key
  (`F995 0810 … 57AD C7A5`) had no matching public subkey in the local
  keyring, so nothing could be encrypted to it. Confirmed later through the
  Relay with a new key (issue 01, 2026-12-06).

## Follow-up: --server removes the bypass (2026-12-04, 10:28)

The proxy was changed to start the real scdaemon with `--server` in place of
`--multi-server`. No `S.scdaemon` socket was created, gpg-agent's
`GETINFO socket_name` got `ERR`, and `gpg --card-status` worked normally.
Repeating the concurrency test:

```
10:28:30.518  agent -> PKAUTH            WSL ssh sign
10:28:30.520  scd   <- INQUIRE NEEDPIN
              (gpg clearsign started here, queued by gpg-agent)
10:28:38.455  scd   <- S PINCACHE_PUT
10:28:50.395  scd   <- D / OK  (+11996 ms)
10:28:51.806  agent -> PKSIGN            gpg clearsign, now on the same pipe
10:28:51.808  scd   <- INQUIRE NEEDPIN
10:28:56.444  scd   <- S PINCACHE_PUT
10:28:57.754  scd   <- D / OK  (+1319 ms)
```

Both signatures succeeded and both crossed the Relay. Recorded as ADR-0005.

## Not yet proven / open risks

- ~~Socket bypass~~: confirmed, then resolved with `--server` (ADR-0005).
- ~~`PKDECRYPT` (decrypt) not exercised~~: confirmed through the Relay with a
  new key whose encryption subkey is in the keyring (issue 01).
- ~~PIN already cached~~: exercised (`INQUIRE PINCACHE_GET`).
- ~~Win32-OpenSSH path~~: exercised, same shape as WSL.
- **Smart App Control:** the unsigned build is blocked while SAC is enforcing
  (it was turned off for this test). Distribution needs a trusted signature or
  SAC off.
