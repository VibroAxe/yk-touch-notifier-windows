# Prove the Decrypt path through the Relay

Status: ready-for-human
Type: research

## Question

Does a Decrypt (`PKDECRYPT`) follow the same shape through the Relay as Sign
and Authenticate: `INQUIRE NEEDPIN` or `INQUIRE PINCACHE_GET` → `END` →
`S PINCACHE_PUT` → Touch Wait → `D`/`OK`?

## Why it is open

The card's encryption key (`F995 0810 3470 369C 9794  C847 B6AA 449F 57AD C7A5`)
has no matching public subkey in the local keyring, so nothing can be encrypted
to it. Every other Card Operation has followed the same pattern, so this is
expected to pass, but it has not been seen.

## To prove it

1. Import the full public key (e.g. `gpg --card-edit` → `fetch`, or a keyserver).
2. Encrypt a short text to yourself, then decrypt it with the Relay in place.
3. Check the Relay log shows `PKDECRYPT` and a Touch Wait, and the Touch Prompt
   says "decrypt".

Not blocking any other work.
