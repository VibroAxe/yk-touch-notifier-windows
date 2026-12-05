# The Relay passes --multi-server through by default

Supersedes the default chosen in ADR-0005; the `scdaemonMode` setting and both modes stay.

`"server"` mode gives gpg-agent a single connection to scdaemon, through the Relay. gpg-agent lends that connection to whichever client is using the card and gets it back only when that client disconnects. A client that has finished with the card but stays connected therefore locks every other card user out, for as long as it stays open. On 2026-12-04 an `ssh` login was refused by the server after authenticating with the card and sat at a password prompt; until it was closed, `git push` over SSH, `ssh-add` and `gpg --card-status` all failed, and gpg-agent answered `SCD GETINFO version` with `No SmartCard daemon` although the Relay and scdaemon were running (issue 08). ADR-0005 had seen a second operation wait 13 s for one that finished; it had not considered one that lingers.

That breaks the project's first rule: whatever happens on the prompt side, GnuPG must keep working. So the default is now `"multi-server"`, GnuPG's own behaviour: the Relay passes the argument through, scdaemon opens its socket, and a second client gets a connection of its own.

## Consequences

- The cost is the one ADR-0005 avoided: a Card Operation that starts while another holds the primary connection goes through scdaemon's socket, out of the Relay's sight, and gets no Touch Prompt. A lone Card Operation, the usual case, still gets one.
- `"server"` stays available for anyone who wants every operation prompted and accepts the lock-out.
- Seeing socket sessions too would mean the Relay answering gpg-agent's `GETINFO socket_name` with a socket of its own, which changes Assuan bytes (ADR-0003, ADR-0005); not done.
- A settings file that names `"scdaemonMode": "server"` explicitly, as files created by v0.1.0's **Open settings file** do, keeps server mode until it is edited.
