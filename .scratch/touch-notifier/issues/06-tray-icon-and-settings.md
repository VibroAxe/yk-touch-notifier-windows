# 06: Tray icon and settings

**What to build:** a tray icon for the Notifier with Pause prompts / Resume
prompts, Show test prompt (3 s), Open settings file, Open log folder and Quit.
The Notifier reads `thresholdMs` from the shared settings file, and the user is
told that `scdaemonMode` and `relayLog` changes need `gpgconf --kill all`.

**Blocked by:** 04

**Status:** done

- [x] Tray icon visible while the Notifier runs, with the five menu items working.
- [x] Pause stops Touch Prompts without affecting GnuPG; Resume restores them (seam 2 test).
- [x] Show test prompt shows the Touch Prompt for 3 s even while paused (seam 2 test).
- [x] Open settings file creates the file with defaults if it does not exist, then opens it.
- [x] `thresholdMs` from the settings file is honoured; missing or invalid values fall back to 250 ms.
- [x] The tray tooltip or menu notes that `scdaemonMode` and `relayLog` need `gpgconf --kill all` to take effect.
- [x] Quit stops the Notifier; GnuPG keeps working.

## Comments

- Seam 2 tests cover pause (hides what is shown, cancels a pending show,
  resume from the next Touch Wait) and the Test Prompt (3 s, even paused,
  follows the highlight settings, close does not silence the next Touch Wait,
  a short Touch Wait leaves it alone, a real one replaces it, and
  `NextDeadline` wakes for its end). `settings.Create` is tested in the
  settings package.
- Live check in a sandbox `APPDATA`/`LOCALAPPDATA`, driving the real menu: all
  five items worked, and the menu and the icon (on and paused) were checked by
  eye. The first run found that `.json` had no handler, so Windows showed
  "Pick an application"; Open settings file now falls back to Notepad.
- Quit: GnuPG keeps working because the Relay drops Event Channel sends that
  nobody receives (ticket 03); not rechecked against a real card here.
- Notifier settings are still read only when it starts.
