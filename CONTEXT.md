# YubiKey Touch Notifier for Windows

Shows an on-screen prompt on Windows while a YubiKey is waiting to be touched during a GnuPG card operation, and removes it the moment the operation ends.

## Components

**Relay**:
The program gpg-agent starts in place of scdaemon; it starts the real scdaemon and passes every byte between them unchanged.
_Avoid_: proxy, shim

**Notifier**:
The always-running program that draws the Touch Prompt when told a Touch Wait is under way.
_Avoid_: tray app, UI

## Card activity

**Card Operation**:
One request that needs the card to use a private key: a **Sign**, an **Authenticate** (SSH) or a **Decrypt**.
_Avoid_: touch event, request

**PIN Entry**:
The part of a Card Operation during which pinentry is on screen asking for the card PIN.
_Avoid_: PIN wait

**Touch Wait**:
The part of a Card Operation from the card accepting the PIN (or from the start, when no PIN is needed) until the card returns a result.
_Avoid_: touch pending, touch event

**Touch Prompt**:
What is shown on screen during a Touch Wait.
_Avoid_: popup, HUD, toast, notification

**Prompt Highlight**:
A pulsing glow round the Touch Prompt, added when the Touch Wait goes on for a set time after the Touch Prompt appears (5 s unless set otherwise).
_Avoid_: border, halo

**Screen Highlight**:
A pulsing glow round the edges of the whole monitor, added when the Touch Wait goes on for a set time after the Touch Prompt appears (10 s unless set otherwise).
_Avoid_: screen flash, frame

**Test Prompt**:
The Touch Prompt shown for 3 s on request from the tray, with no Touch Wait behind it; shown even while Touch Prompts are paused, and replaced by a real Touch Prompt if a Touch Wait passes the Threshold meanwhile.
_Avoid_: demo, preview

**Threshold**:
How long a Touch Wait must last before the Touch Prompt appears.
_Avoid_: delay, timeout
