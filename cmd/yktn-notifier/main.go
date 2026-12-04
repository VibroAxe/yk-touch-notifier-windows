// yktn-notifier is the Notifier: it listens on the Event Channel and shows
// the Touch Prompt while a Touch Wait lasts longer than the Threshold.
//
// Ticket 04 scope: a plain prompt, top centre of the primary monitor.
// Placement, DPI, close button and safety hide come in ticket 05; tray and
// pause in ticket 06.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/channel"
	"github.com/vibroaxe/yk-touch-notifier-windows/internal/prompt"
	"github.com/vibroaxe/yk-touch-notifier-windows/internal/session"
	"github.com/vibroaxe/yk-touch-notifier-windows/internal/settings"
)

const (
	promptWidth  = 420
	promptHeight = 80
	promptTop    = 24
)

// kinds maps the wParam of wmShow to a Kind; the order is the wire contract
// between the controller goroutine and the window.
var kinds = []session.Kind{session.Sign, session.Authenticate, session.Decrypt}

var promptText = map[session.Kind]string{
	session.Sign:         "Touch your YubiKey to sign",
	session.Authenticate: "Touch your YubiKey to authenticate (SSH)",
	session.Decrypt:      "Touch your YubiKey to decrypt",
}

func init() { runtime.LockOSThread() } // the window and its message loop live on the main thread

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "yktn-notifier:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := settings.Load(settingsPath())

	sid, err := channel.CurrentUserSID()
	if err != nil {
		return err
	}
	l, err := channel.Listen(channel.PipeName(sid), sid)
	if err != nil {
		return fmt.Errorf("listening (is another Notifier running?): %w", err)
	}
	defer l.Close()

	hwnd, err := createPromptWindow()
	if err != nil {
		return err
	}

	msgs := make(chan channel.Message, 64)
	go channel.Serve(l, func(m channel.Message) {
		select {
		case msgs <- m:
		default: // never let a Relay wait on us
		}
	})
	go control(msgs, time.Duration(cfg.ThresholdMs)*time.Millisecond, hwnd)

	messageLoop()
	return nil
}

// control runs the Touch Prompt Controller and posts its Instructions to the
// window.
func control(msgs <-chan channel.Message, threshold time.Duration, hwnd windows.HWND) {
	ctl := prompt.NewController(threshold)
	for {
		var tick <-chan time.Time
		var timer *time.Timer
		if at, ok := ctl.NextDeadline(); ok {
			timer = time.NewTimer(time.Until(at))
			tick = timer.C
		}

		var ins []prompt.Instruction
		select {
		case m := <-msgs:
			if m.Started {
				ins = ctl.Started(m.Kind, time.Now())
			} else {
				ins = ctl.Ended(time.Now())
			}
		case <-tick:
			ins = ctl.Tick(time.Now())
		}
		if timer != nil {
			timer.Stop()
		}

		for _, in := range ins {
			if !in.Show {
				procPostMessageW.Call(uintptr(hwnd), wmHide, 0, 0)
				continue
			}
			for i, k := range kinds {
				if k == in.Kind {
					procPostMessageW.Call(uintptr(hwnd), wmShow, uintptr(i), 0)
				}
			}
		}
	}
}

var (
	current     session.Kind
	background  uintptr
	font        uintptr
	textColour  = rgb(0xFF, 0xFF, 0xFF)
	fillColour  = rgb(0x1F, 0x2A, 0x44)
	promptAlpha = 235
)

func createPromptWindow() (windows.HWND, error) {
	var instance windows.Handle
	windows.GetModuleHandleEx(0, nil, &instance)

	background, _, _ = procCreateSolidBrush.Call(fillColour)
	font, _, _ = procCreateFontW.Call(^uintptr(21), 0, 0, 0, 600, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16("Segoe UI")))) // height -22, semibold, ClearType
	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)

	class := utf16("yktn-touch-prompt")
	wc := wndClassEx{
		wndProc:    windows.NewCallback(wndProc),
		instance:   instance,
		cursor:     windows.Handle(cursor),
		background: windows.Handle(background),
		className:  class,
	}
	wc.size = uint32(unsafe.Sizeof(wc))
	if r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return 0, fmt.Errorf("RegisterClassEx: %w", err)
	}

	screenW, _, _ := procGetSystemMetrics.Call(smCxScreen)
	x := (int(screenW) - promptWidth) / 2
	h, _, err := procCreateWindowExW.Call(
		wsExTopmost|wsExTransparent|wsExToolWindow|wsExLayered|wsExNoActivate,
		uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(utf16("YubiKey Touch Prompt"))),
		wsPopup,
		uintptr(x), promptTop, promptWidth, promptHeight,
		0, 0, uintptr(instance), 0)
	if h == 0 {
		return 0, fmt.Errorf("CreateWindowEx: %w", err)
	}
	procSetLayeredWindowAttributes.Call(h, 0, uintptr(promptAlpha), lwaAlpha)
	return windows.HWND(h), nil
}

func wndProc(hwnd windows.HWND, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmShow:
		if int(wParam) < len(kinds) {
			current = kinds[wParam]
		}
		procInvalidateRect.Call(uintptr(hwnd), 0, 1)
		procShowWindow.Call(uintptr(hwnd), swShowNoActivate)
		procSetWindowPos.Call(uintptr(hwnd), hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate|swpShowWindow)
		return 0
	case wmHide:
		procShowWindow.Call(uintptr(hwnd), swHide)
		return 0
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
		var rc rect
		procGetClientRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rc)))
		procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), background)
		procSelectObject.Call(hdc, font)
		procSetTextColor.Call(hdc, textColour)
		procSetBkMode.Call(hdc, transparent)
		procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(utf16(promptText[current]))), ^uintptr(0), uintptr(unsafe.Pointer(&rc)), dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)
		procEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(message), wParam, lParam)
	return r
}

func messageLoop() {
	var m msg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func settingsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "yk-touch-notifier-windows", "settings.json")
}
