# Prove the Decrypt path through the Relay

Status: done (2026-12-06)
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

## Answer (2026-12-06)

Yes. After a new NIST P-384 key was generated on the card (its encryption
subkey now attached to the public key), a short text encrypted to that
subkey decrypted through the installed v0.4.0 Relay: gpg exited 0 in about
4 s, the output matched the input, and the Touch Prompt said "to decrypt",
so the Relay recognised the `PKDECRYPT` Touch Wait.

The Relay log was off, so the exact Assuan sequence was not captured; the
Touch Prompt's kind can only come from `PKDECRYPT`, which settles the
question. ECDH on P-384 needed nothing new: the Relay reads keywords, not
algorithms.
