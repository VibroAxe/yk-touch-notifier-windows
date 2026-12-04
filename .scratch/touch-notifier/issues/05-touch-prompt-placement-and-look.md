# 05: Touch Prompt settings, close button and safety hide

**What to build:** the Touch Prompt (centred on the foreground window, with
the Prompt Highlight and Screen Highlight from ticket 04's addendum) becomes
configurable and safe to live with: its position and colours come from
settings, it has a small close button, Sign, Authenticate and Decrypt look
distinct, and it hides itself after 60 s.

**Blocked by:** 04

**Status:** done

- [x] Settings `promptPosition` (`"centre"` | `"upperThird"`, default `"centre"`), `promptColour` (`"#1F2A44"`), `promptHighlightColour` and `screenHighlightColour`, read by the Notifier at start; missing or invalid values fall back to defaults (settings tests).
- [x] Decide and document how one colour setting drives each glow's fade: a highlight colour is one colour (single-colour glow) or a pair `[edge, fade]`; defaults are today's pairs, `["#B9DCFF", "#3C82FF"]` and `["#FF6E00", "#D21900"]`.
- [x] `"upperThird"` puts the Touch Prompt a third of the way down the foreground window.
- [x] Crisp at each monitor's scaling: scaling is read afresh for the monitor each time the Touch Prompt appears.
- [x] Clicks pass through everywhere except the close button; it is excluded from the taskbar and Alt+Tab.
- [x] The close button hides the Touch Prompt and any highlight for the current Touch Wait only; the next one shows it again (seam 2 test).
- [x] The Touch Prompt and highlights hide 60 s after showing even if no `ended` arrives (seam 2 test).
- [x] Sign, Authenticate and Decrypt are visually distinct: a pen, key or open-padlock badge on the fingerprint.
- [x] Settings `promptHighlightAfterMs` (5000) and `screenHighlightAfterMs` (10000) say when each highlight comes on after the Touch Prompt shows: 0 at once, -1 never (settings and seam 2 tests).

## Comments

2026-12-04: rescoped. Placement (middle of the foreground window),
per-monitor DPI and the Prompt and Screen Highlights were brought forward into
ticket 04 after the first live use; this ticket now carries the settings for
them, plus the close button, distinct kinds and the safety hide.

2026-12-04: done.

- Decisions (confirmed by the user): highlight colours take one colour or an
  `[edge, fade]` pair; kinds are told apart by a badge on the fingerprint.
- Settings tests: position, colours in either case, one colour or a pair,
  malformed values (bad hex, short, one bad colour in a pair, three colours)
  each falling back on their own.
- Seam 2 tests: close hides for the rest of the Touch Wait (a kind change in
  the same Touch Wait stays hidden) and the next shows; close with nothing
  shown does nothing; the safety limit hides at 60 s and the next Touch Wait
  shows.
- Live, over the Event Channel (no GnuPG):
  - badges render for all three kinds;
  - a real mouse click on the close button hid the Touch Prompt without
    moving focus; a kind change in the same Touch Wait stayed hidden; the next
    Touch Wait showed it;
  - test settings (upper third, plum `#4A0F2B` box, single green Prompt
    Highlight, white-to-navy Screen Highlight pair) all applied; upper third
    landed exactly where expected; the user's settings were restored.
- Added at the user's request: a delay setting per highlight. The two
  highlights are now independent (either may come first; both due together
  arrive together). Seam 2 tests for 0, -1, both off, screen first and both
  together; settings tests for 0, -1 and invalid values. Live: defaults gave
  the Prompt Highlight at 5 s and the Screen Highlight at 10 s; with 0 and -1
  the Prompt Highlight showed at once and the Screen Highlight never did.
- Not checked live: the 60 s safety hide (seam 2 only), and moving between
  monitors with different scaling (the two test monitors were not checked
  with different scaling).
