# Relay and Notifier are separate processes

The Relay only passes bytes on and sends fire-and-forget events over a named pipe; a separate, always-running Notifier draws the Touch Prompt. This keeps the code that sees PINs small and auditable, and means a crashed, hung or absent Notifier can never stall or break GnuPG: the Relay writes without blocking and treats any pipe failure as "nobody listening".

## Considered Options

- One process (Relay draws the Touch Prompt itself): simpler to install, but UI code would share a process with PIN traffic and a UI fault could hang gpg-agent's card access.
