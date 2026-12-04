# 05: Touch Prompt placement and look

**What to build:** the Touch Prompt appears where the user is looking and
looks right: top centre of the monitor holding the foreground window, sharp at
every display scaling, click-through except a small close button, with a
distinct icon or colour for Sign, Authenticate and Decrypt, and a 60 s safety
hide.

**Blocked by:** 04

**Status:** ready-for-agent

- [ ] The Touch Prompt appears top centre of the monitor holding the foreground window (checked on both the ultrawide and the second screen).
- [ ] Per-monitor DPI aware: crisp at each monitor's scaling, including when moved between monitors of different scaling.
- [ ] Clicks pass through everywhere except the close button; it is excluded from the taskbar and Alt+Tab.
- [ ] The close button hides it for the current Card Operation only; the next Card Operation shows it again (seam 2 test).
- [ ] The Touch Prompt hides itself 60 s after showing even if no `ended` arrives (seam 2 test).
- [ ] Sign, Authenticate and Decrypt are visually distinct.
