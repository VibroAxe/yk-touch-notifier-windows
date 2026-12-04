# 06: Tray icon and settings

**What to build:** a tray icon for the Notifier with Pause prompts / Resume
prompts, Show test prompt (3 s), Open settings file, Open log folder and Quit.
The Notifier reads `thresholdMs` from the shared settings file, and the user is
told that `scdaemonMode` and `relayLog` changes need `gpgconf --kill all`.

**Blocked by:** 04

**Status:** ready-for-agent

- [ ] Tray icon visible while the Notifier runs, with the five menu items working.
- [ ] Pause stops Touch Prompts without affecting GnuPG; Resume restores them (seam 2 test).
- [ ] Show test prompt shows the Touch Prompt for 3 s even while paused (seam 2 test).
- [ ] Open settings file creates the file with defaults if it does not exist, then opens it.
- [ ] `thresholdMs` from the settings file is honoured; missing or invalid values fall back to 250 ms.
- [ ] The tray tooltip or menu notes that `scdaemonMode` and `relayLog` need `gpgconf --kill all` to take effect.
- [ ] Quit stops the Notifier; GnuPG keeps working.
