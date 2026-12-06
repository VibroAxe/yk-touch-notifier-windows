# 09: Touch Prompt follows the active window

**What to build:** when the user switches to another window while the Touch
Prompt is on screen, the Touch Prompt moves to the newly active window: it
fades out where it is and fades back in at its usual place on the new window
(and on that window's monitor, at that monitor's scaling). It never takes
focus while doing so.

**Blocked by:** 05

**Status:** done

- [x] Switching windows while the Touch Prompt shows moves it to the new
      window, with a fade out and a fade in.
- [x] The Touch Prompt never takes focus, before, during or after the move.
- [x] Highlights already lit stay lit after the move and follow it (the Screen
      Highlight moves monitor if the new window is on another one).
- [x] Nothing moves when the new position would be the same (in the code; not exercised live).
- [x] The close button keeps working after a move.
- [x] `promptFollowAfterMs` sets the wait (default 1000); `-1` turns following
      off; missing or invalid values fall back to the default.

## Decisions (grilled 2026-12-06)

- **Animation:** fade out over 120 ms, move while invisible, fade in over
  180 ms.
- **Which windows attract it:** only a normal, visible, non-minimised window.
  The desktop, taskbar, Start menu, Alt+Tab switcher, notification flyouts,
  menus and the Notifier's own windows leave it where it is.
- **Settling:** it moves once the active window has stayed the same for 1 s
  (people take longer than a fraction of a second to switch windows on
  purpose), to wherever the user settled.
- **Dragging or resizing** the active window does not move it; only a change
  of active window does.
- **Highlights:** the Prompt Highlight fades out with the Touch Prompt and
  comes back round it at the new place. The Screen Highlight stays unless the
  new window is on another monitor, when it moves there.
- **Setting:** `promptFollowAfterMs`, default 1000, `-1` never (the same
  shape as the highlight delays).
- **Testing:** no new seam. The setting is tested in the settings package.
  The move itself is Prompt Window behaviour, checked live.

## Comments

- Live check (two titled test windows, one per monitor, settings in a sandbox
  `APPDATA`; the user's Notifier stopped and restarted), 21 checks passing:
  - the prompt waited about 1 s after the switch, faded out in about 100 ms,
    moved onto the window on the other monitor and was opaque again about
    200 ms later; the new window stayed active throughout and the prompt
    never took focus;
  - with both highlights on, the Prompt Highlight came back round the moved
    prompt and the Screen Highlight moved to the other monitor;
  - the close button hid everything after a move;
  - with `promptFollowAfterMs` -1 the prompt stayed where it was;
  - after the Touch Wait ended the prompt was hidden and opaque for next time.
- Not exercised live: the "same place" no-op and the list of shell windows
  that leave the prompt where it is (desktop, taskbar, Start, Alt+Tab,
  menus). They are in the code (`attracts`), checked by reading only.
- Test windows had to make themselves active by attaching to the active
  window's input queue, because Windows does not let a background process
  take focus.
