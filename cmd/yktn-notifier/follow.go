package main

// Following the active window: when the user switches windows while the Touch
// Prompt shows, and the new window stays active for promptFollowAfterMs, the
// Touch Prompt fades out, moves to that window and fades back in. Everything
// here runs on the main thread (the hook is out of context, so its events
// arrive through the message loop).

import (
	"math"
	"os"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	timerFollow = 2 // the active window has stayed the same long enough
	timerFade   = 3 // a fade step

	fadeMillis = 15
	fadeOutFor = 120 * time.Millisecond
	fadeInFor  = 180 * time.Millisecond
)

const (
	notFading = iota
	fadingOut
	fadingIn
)

// Follow state; touched only on the main thread.
var (
	followAfter    int // ms the active window must stay the same; -1 never
	fading         int
	fadeStart      time.Time
	destination    placement // where a move is going
	moveScreenGlow bool      // the move changes monitor, so the Screen Highlight goes too
)

// Windows that are part of Windows itself rather than somewhere to work, by
// class name: the Touch Prompt stays put when one of these becomes active.
var ignoredClasses = map[string]bool{
	"Progman":                             true, // the desktop
	"WorkerW":                             true,
	"Shell_TrayWnd":                       true, // the taskbar
	"Shell_SecondaryTrayWnd":              true,
	"Windows.UI.Core.CoreWindow":          true, // Start, search, notification and quick settings flyouts
	"XamlExplorerHostIslandWindow":        true, // Alt+Tab, Task View
	"MultitaskingViewFrame":               true,
	"ForegroundStaging":                   true,
	"NotifyIconOverflowWindow":            true, // the tray overflow
	"TopLevelWindowForOverflowXamlIsland": true,
	"#32768":                              true, // menus
}

// watchForeground asks Windows to tell us whenever another window becomes
// active.
func watchForeground() {
	cb := windows.NewCallback(func(hook, event, hwnd, idObject, idChild, thread, at uintptr) uintptr {
		if visible && followAfter >= 0 {
			// (re)start the wait: the move happens once the user has settled
			procSetTimer.Call(promptHwnd, timerFollow, uintptr(max(followAfter, 1)), 0)
		}
		return 0
	})
	procSetWinEventHook.Call(eventSystemForeground, eventSystemForeground, 0, cb, 0, 0, wineventOutOfContext|wineventSkipOwnProcess)
}

// follow runs when the active window has stayed the same for followAfter: it
// moves the Touch Prompt there if that is somewhere new.
func follow() {
	procKillTimer.Call(promptHwnd, timerFollow)
	if !visible {
		return
	}
	if fading != notFading { // a move is under way; look again when it is done
		procSetTimer.Call(promptHwnd, timerFollow, uintptr(fadeOutFor/time.Millisecond+fadeInFor/time.Millisecond), 0)
		return
	}
	fg, _, _ := procGetForegroundWindow.Call()
	if !attracts(fg) {
		return
	}
	p := target(fg)
	if p.box == box {
		return
	}
	destination = p
	moveScreenGlow = screenGlow.on && p.monitor != monitor
	fading, fadeStart = fadingOut, time.Now()
	procSetTimer.Call(promptHwnd, timerFade, fadeMillis, 0)
}

// attracts says if the Touch Prompt should move to window h: a visible,
// non-minimised window of another program that is somewhere to work.
func attracts(h uintptr) bool {
	if h == 0 {
		return false
	}
	if v, _, _ := procIsWindowVisible.Call(h); v == 0 {
		return false
	}
	if iconic, _, _ := procIsIconic.Call(h); iconic != 0 {
		return false
	}
	var pid uint32
	procGetWindowThreadProcessId.Call(h, uintptr(unsafe.Pointer(&pid)))
	if pid == uint32(os.Getpid()) {
		return false
	}
	if ex, _, _ := procGetWindowLongPtrW.Call(h, gwlExStyle); ex&wsExToolWindow != 0 {
		return false
	}
	var cloaked uint32
	if r, _, _ := procDwmGetWindowAttrib.Call(h, dwmwaCloaked, uintptr(unsafe.Pointer(&cloaked)), unsafe.Sizeof(cloaked)); r == 0 && cloaked != 0 {
		return false
	}
	var name [256]uint16
	n, _, _ := procGetClassNameW.Call(h, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
	return !ignoredClasses[windows.UTF16ToString(name[:n])]
}

// fadeStep moves the fade on: out at the old place, the move, then in at the
// new one.
func fadeStep() {
	t := float64(time.Since(fadeStart))
	switch fading {
	case fadingOut:
		f := math.Max(0, 1-t/float64(fadeOutFor))
		promptGlow.out = 1 - f
		if moveScreenGlow {
			screenGlow.out = 1 - f
		}
		promptGlow.pulse()
		screenGlow.pulse()
		setPromptAlpha(f)
		if f == 0 {
			move()
			fading, fadeStart = fadingIn, time.Now()
		}
	case fadingIn:
		f := math.Min(1, t/float64(fadeInFor))
		setPromptAlpha(f)
		if f == 1 {
			procKillTimer.Call(promptHwnd, timerFade)
			fading = notFading
		}
	default:
		procKillTimer.Call(promptHwnd, timerFade)
	}
}

// move puts the invisible Touch Prompt, and the highlights that are on, at
// the destination; the highlights fade back in by themselves.
func move() {
	promptLit := promptGlow.on
	promptGlow.hide()
	apply(destination)
	if moveScreenGlow {
		showScreenGlow(monitor, scaled(screenGlowReach), scaled(screenGlowRing))
	}
	if promptLit {
		showPromptGlow(box, scaled(promptRadius), scaled(promptGlowReach), scaled(promptGlowRing))
	}
	promptGlow.out, screenGlow.out = 0, 0
	restack()
}

func setPromptAlpha(f float64) {
	a := uintptr(math.Round(promptAlpha * f))
	procSetLayeredWindowAttributes.Call(promptHwnd, 0, a, lwaAlpha)
	procSetLayeredWindowAttributes.Call(closeHwnd, 0, a, lwaAlpha)
}

// stopFollowing cancels any wait or move, leaving the Touch Prompt opaque for
// next time.
func stopFollowing() {
	procKillTimer.Call(promptHwnd, timerFollow)
	procKillTimer.Call(promptHwnd, timerFade)
	fading = notFading
	promptGlow.out, screenGlow.out = 0, 0
	setPromptAlpha(1)
}
