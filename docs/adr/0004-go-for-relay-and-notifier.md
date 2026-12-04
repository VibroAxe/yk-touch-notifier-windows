# Go for both the Relay and the Notifier, with Win32 called directly

Both programs are written in Go: one toolchain, small dependency-free executables, no .NET runtime to install or chase through end-of-support (.NET 8 ended November 2026). The Notifier draws its Touch Prompt by calling Win32 directly through `golang.org/x/sys/windows` (a topmost, no-activate, click-through layered window and a `Shell_NotifyIcon` tray icon) because Go's cross-platform GUI toolkits cannot produce a window that never takes focus.

## Considered Options

- C# on .NET 10 for both: easiest UI (WPF/WinForms handle DPI and window styles), but a runtime to install and keep current.
- Go Relay with a C# Notifier: easy UI, but two toolchains and still a runtime.

## Consequences

- The Notifier owns its own DPI awareness (manifest or `SetProcessDpiAwarenessContext`) and window plumbing.
- Unsigned Go executables are more prone to antivirus false positives, which raises the stakes of the code-signing decision.
