# 11: gpg-agent's Windows SSH pipe serves one client at a time

**What to build:** nothing in this project yet. Find out whether gpg-agent's
Win32-OpenSSH pipe really serves only one client at a time, and if so, get it
reported to GnuPG and tell users how to live with it.

**Blocked by:** None (can start immediately)

**Status:** needs-triage

- [ ] Confirmed with a minimal case that doesn't involve the Relay (for
      example, gpg-agent with no `scdaemon-program` line): one `ssh` left at
      a password prompt, then `ssh-add -l` from another terminal.
- [ ] Checked GnuPG's tracker (dev.gnupg.org) for an existing report; if
      there is none, a report written for the user to file.
- [ ] If it is confirmed, the README says so, with a workaround if one
      exists.

## What was seen (2026-12-06, issue 08's live check)

GnuPG 2.5.18 with `enable-win32-openssh-support`, the v0.4.0 Relay and
`scdaemonMode` `"multi-server"`. `ssh vibs@portal` was refused the card key
and left at a password prompt. Meanwhile:

- `ssh-add -l` hung for over two minutes, and finished the moment that ssh
  session was quit, listing both card keys. `git push` over SSH uses the same
  pipe, so it would hang the same way.
- GnuPG's own card use went straight through: `gpg --card-status` took
  0.2 s, and `SCD GETINFO version` and `SCD SERIALNO openpgp` answered at
  once.

gpg-agent itself serves `\\.\pipe\openssh-ssh-agent` (Windows' own ssh-agent
service is disabled), and ssh keeps its agent connection open while it waits
at a password prompt. That points at the pipe handling one client at a time.
The Relay only sits between gpg-agent and scdaemon, so it can neither see
nor change this.

## Ideas to check

- Whether PuTTY-style agent access (`enable-putty-support`, already on) is
  affected the same way.
- Whether the limit is per pipe connection or per ssh operation, and whether
  ssh options can make it let go of the agent before the password prompt.
