# 05: Touch Prompt settings, close button and safety hide

**What to build:** the Touch Prompt (centred on the foreground window, with
the Prompt Highlight and Screen Highlight from ticket 04's addendum) becomes
configurable and safe to live with: its position and colours come from
settings, it has a small close button, Sign, Authenticate and Decrypt look
distinct, and it hides itself after 60 s.

**Blocked by:** 04

**Status:** ready-for-agent

- [ ] Settings `promptPosition` (`"centre"` | `"upperThird"`, default `"centre"`), `promptColour` (`"#1F2A44"`), `promptHighlightColour` (`"#3C82FF"`) and `screenHighlightColour` (`"#FF6E00"`), read by the Notifier at start; missing or invalid values fall back to defaults (settings tests).
- [ ] Decide and document how one colour setting drives each glow's fade (today: #B9DCFF to #3C82FF, and #FF6E00 to #D21900), then implement it.
- [ ] `"upperThird"` puts the Touch Prompt a third of the way down the foreground window; checked on both the ultrawide and the second screen.
- [ ] Crisp at each monitor's scaling, including when the foreground window is on a monitor with different scaling from the last prompt.
- [ ] Clicks pass through everywhere except the close button; it is excluded from the taskbar and Alt+Tab.
- [ ] The close button hides the Touch Prompt and any highlight for the current Card Operation only; the next Card Operation shows it again (seam 2 test).
- [ ] The Touch Prompt and highlights hide 60 s after showing even if no `ended` arrives (seam 2 test).
- [ ] Sign, Authenticate and Decrypt are visually distinct.

## Comments

2026-12-04: rescoped. Placement (middle of the foreground window),
per-monitor DPI and the Prompt and Screen Highlights were brought forward into
ticket 04 after the first live use; this ticket now carries the settings for
them, plus the close button, distinct kinds and the safety hide.
