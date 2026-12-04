# The Relay reads keywords only, never arguments

The Relay inspects only the first word of each Assuan line, plus the second word of `INQUIRE` and `S` lines coming from scdaemon; it never reads, logs, stores or forwards anything beyond that. `D` lines from gpg-agent carry the PIN, and `S PINCACHE_PUT` from scdaemon carries PIN material in its arguments, so this limit is what keeps PINs out of the Relay's reach. As a result the Touch Prompt can say which kind of Card Operation is waiting (from `PKSIGN`, `PKAUTH`, `PKDECRYPT`) but never which key, host or file it is for.
