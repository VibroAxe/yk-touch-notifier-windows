// yktn-notifier is the Notifier: it listens on the Event Channel and shows
// the Touch Prompt while a Touch Wait lasts longer than the Threshold,
// escalating to a Prompt Highlight and then a Screen Highlight the longer
// the Touch Wait goes on.
//
// Close button and safety hide come in ticket 05, with settings for the
// position and colours; tray and pause in ticket 06.
package main

import (
	"fmt"
	"math"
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

// Touch Prompt size and styling at 100 % display scaling.
const (
	promptWidth  = 560
	promptHeight = 120
	promptRadius = 10
	promptAlpha  = 235

	promptGlowReach = 28
	promptGlowRing  = 2
	screenGlowReach = 60
	screenGlowRing  = 4

	timerPulse  = 1
	pulseMillis = 30
)

// kinds maps the wParam of wmShow to a Kind; the order is the wire contract
// between the controller goroutine and the window.
var kinds = []session.Kind{session.Sign, session.Authenticate, session.Decrypt}

var subtitle = map[session.Kind]string{
	session.Sign:         "to sign",
	session.Authenticate: "to authenticate (SSH)",
	session.Decrypt:      "to decrypt",
}

const (
	title       = "Touch your YubiKey"
	fingerprint = rune(0xE928) // Segoe MDL2 Assets
)

func init() { runtime.LockOSThread() } // the windows and their message loop live on the main thread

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

	procSetProcessDpiAwarenessContext.Call(dpiPerMonitorAwareV2)
	hwnd, err := createWindows()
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
func control(msgs <-chan channel.Message, threshold time.Duration, hwnd uintptr) {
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
				procPostMessageW.Call(hwnd, wmHide, 0, 0)
				continue
			}
			for i, k := range kinds {
				if k == in.Kind {
					procPostMessageW.Call(hwnd, wmShow, uintptr(i), uintptr(in.Highlight))
				}
			}
		}
	}
}

// Window state; touched only on the main thread.
var (
	promptHwnd uintptr
	visible    bool
	current    session.Kind
	scale      = 1.0
	box        rect // where the Touch Prompt is, in screen pixels
	monitor    rect // the monitor it is on

	navy  = rgb(0x1F, 0x2A, 0x44)
	white = rgb(0xFF, 0xFF, 0xFF)
)

func createWindows() (uintptr, error) {
	var instance windows.Handle
	windows.GetModuleHandleEx(0, nil, &instance)
	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)

	class := utf16("yktn-touch-prompt")
	wc := wndClassEx{
		wndProc:   windows.NewCallback(wndProc),
		instance:  instance,
		cursor:    windows.Handle(cursor),
		className: class,
	}
	wc.size = uint32(unsafe.Sizeof(wc))
	if r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return 0, fmt.Errorf("RegisterClassEx: %w", err)
	}

	create := func(name string) (uintptr, error) {
		h, _, err := procCreateWindowExW.Call(
			wsExTopmost|wsExTransparent|wsExToolWindow|wsExLayered|wsExNoActivate,
			uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(utf16(name))),
			wsPopup, 0, 0, promptWidth, promptHeight,
			0, 0, uintptr(instance), 0)
		if h == 0 {
			return 0, fmt.Errorf("CreateWindowEx %s: %w", name, err)
		}
		return h, nil
	}
	var err error
	if screenGlow.hwnd, err = create("YubiKey Touch Prompt screen highlight"); err != nil {
		return 0, err
	}
	if promptGlow.hwnd, err = create("YubiKey Touch Prompt highlight"); err != nil {
		return 0, err
	}
	if promptHwnd, err = create("YubiKey Touch Prompt"); err != nil {
		return 0, err
	}
	procSetLayeredWindowAttributes.Call(promptHwnd, 0, promptAlpha, lwaAlpha)
	return promptHwnd, nil
}

func scaled(n int) int32 { return int32(math.Round(float64(n) * scale)) }

// place puts the Touch Prompt in the middle of the foreground window (or of
// its monitor, if there is no suitable window), at that monitor's scaling.
func place() {
	fg, _, _ := procGetForegroundWindow.Call()
	shell, _, _ := procGetShellWindow.Call()
	if iconic, _, _ := procIsIconic.Call(fg); fg == shell || iconic != 0 || fg == promptHwnd {
		fg = 0
	}

	var mon uintptr
	if fg != 0 {
		mon, _, _ = procMonitorFromWindow.Call(fg, monitorDefaultToNearest)
	} else {
		mon, _, _ = procMonitorFromPoint.Call(0, monitorDefaultToPrimary)
	}
	mi := monitorInfo{}
	mi.size = uint32(unsafe.Sizeof(mi))
	procGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))
	monitor = mi.monitor

	var dx, dy uint32
	scale = 1
	if r, _, _ := procGetDpiForMonitor.Call(mon, mdtEffectiveDpi, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy))); r == 0 && dx > 0 {
		scale = float64(dx) / 96
	}
	w, h := scaled(promptWidth), scaled(promptHeight)

	area := mi.work
	if fg != 0 {
		var wr rect
		if r, _, _ := procDwmGetWindowAttrib.Call(fg, dwmwaExtendedFrameBounds, uintptr(unsafe.Pointer(&wr)), unsafe.Sizeof(wr)); r != 0 {
			procGetWindowRect.Call(fg, uintptr(unsafe.Pointer(&wr)))
		}
		if wr.width() >= w && wr.height() >= h {
			area = wr
		}
	}
	x := clamp(area.left+(area.width()-w)/2, mi.work.left, mi.work.right-w)
	y := clamp(area.top+(area.height()-h)/2, mi.work.top, mi.work.bottom-h)
	box = rect{x, y, x + w, y + h}

	rgn, _, _ := procCreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), uintptr(2*scaled(promptRadius)), uintptr(2*scaled(promptRadius)))
	procSetWindowRgn.Call(promptHwnd, rgn, 1) // the window owns rgn from here
	procSetWindowPos.Call(promptHwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoActivate|swpShowWindow)
}

func clamp(v, lo, hi int32) int32 { return max(lo, min(v, hi)) }

func show(kind session.Kind, highlight prompt.Highlight) {
	current = kind
	if !visible {
		place()
		visible = true
	}
	procInvalidateRect.Call(promptHwnd, 0, 1)

	if highlight >= prompt.ScreenHighlight && !screenGlow.on {
		showScreenGlow(monitor, scaled(screenGlowReach), scaled(screenGlowRing))
	}
	if highlight >= prompt.PromptHighlight && !promptGlow.on {
		showPromptGlow(box, scaled(promptRadius), scaled(promptGlowReach), scaled(promptGlowRing))
	}
	if highlight > prompt.NoHighlight {
		procSetTimer.Call(promptHwnd, timerPulse, pulseMillis, 0)
	}
	// stacking, bottom to top: Screen Highlight, Prompt Highlight, Touch Prompt
	for _, h := range []uintptr{promptGlow.hwnd, promptHwnd} {
		procSetWindowPos.Call(h, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
	}
}

func hide() {
	procKillTimer.Call(promptHwnd, timerPulse)
	procShowWindow.Call(promptHwnd, swHide)
	promptGlow.hide()
	screenGlow.hide()
	visible = false
}

func wndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmShow:
		if int(wParam) < len(kinds) {
			show(kinds[wParam], prompt.Highlight(lParam))
		}
		return 0
	case wmHide:
		hide()
		return 0
	case wmTimer:
		promptGlow.pulse()
		screenGlow.pulse()
		return 0
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if hwnd == promptHwnd {
			paintPrompt(hdc)
		}
		procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmDestroy:
		procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

func paintPrompt(hdc uintptr) {
	var rc rect
	procGetClientRect.Call(promptHwnd, uintptr(unsafe.Pointer(&rc)))
	brush, _, _ := procCreateSolidBrush.Call(navy)
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), brush)
	procDeleteObject.Call(brush)
	procSetTextColor.Call(hdc, white)
	procSetBkMode.Call(hdc, transparent)

	icon := rc.height()
	mid := (rc.top + rc.bottom) / 2
	drawText(hdc, string(fingerprint), rect{rc.left, rc.top, rc.left + icon, rc.bottom}, "Segoe MDL2 Assets", 56, 400, dtCenter|dtVCenter)
	drawText(hdc, title, rect{rc.left + icon, rc.top, rc.right, mid + scaled(4)}, "Segoe UI Semibold", 32, 600, dtLeft|dtBottom)
	drawText(hdc, subtitle[current], rect{rc.left + icon, mid + scaled(6), rc.right, rc.bottom}, "Segoe UI", 22, 400, dtLeft)
}

func drawText(hdc uintptr, s string, r rect, face string, px, weight int, flags uintptr) {
	font, _, _ := procCreateFontW.Call(uintptr(-scaled(px)), 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(utf16(face)))) // ClearType
	old, _, _ := procSelectObject.Call(hdc, font)
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(utf16(s))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags|dtSingleLine|dtNoPrefix)
	procSelectObject.Call(hdc, old)
	procDeleteObject.Call(font)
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
