// yktn-notifier is the Notifier: it listens on the Event Channel and shows
// the Touch Prompt while a Touch Wait lasts longer than the Threshold, adding
// the Prompt Highlight and the Screen Highlight as the Touch Wait goes on.
//
// The Threshold, position, colours and highlight delays come from settings,
// read at start. A tray icon pauses and resumes Touch Prompts, shows a test
// prompt, opens the settings file and log folder, offers a newer release
// when the start-up check finds one, and quits.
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

	closeSize   = 24 // the close button, square, in the top-right corner
	closeMargin = 8
	badgeSize   = 30 // the per-kind badge on the fingerprint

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

// Glyphs from Segoe MDL2 Assets.
const (
	title       = "Touch your YubiKey"
	fingerprint = rune(0xE928)
	cross       = rune(0xE711)
)

// badge marks the kind of Card Operation on the fingerprint.
var badge = map[session.Kind]rune{
	session.Sign:         0xE70F, // pen
	session.Authenticate: 0xE8D7, // key
	session.Decrypt:      0xE785, // open padlock
}

func init() { runtime.LockOSThread() } // the windows and their message loop live on the main thread

func main() {
	if len(os.Args) >= 2 && os.Args[1] == setupFlag {
		os.Exit(setup(os.Args[2:]))
	}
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

	useSettings(cfg)
	procSetProcessDpiAwarenessContext.Call(dpiPerMonitorAwareV2)
	hwnd, err := createWindows()
	if err != nil {
		return err
	}
	if err := createTray(); err != nil {
		return err
	}
	defer removeTray()
	startUpdates(cfg.CheckForUpdates)
	watchForeground()

	msgs := make(chan channel.Message, 64)
	go channel.Serve(l, func(m channel.Message) {
		select {
		case msgs <- m:
		default: // never let a Relay wait on us
		}
	})
	go control(msgs, dismissals, requests, timing(cfg), hwnd)

	messageLoop()
	return nil
}

// timing turns the settings' milliseconds into the Controller's Timing.
func timing(cfg settings.Settings) prompt.Timing {
	after := func(ms int) time.Duration {
		if ms < 0 {
			return prompt.Never
		}
		return time.Duration(ms) * time.Millisecond
	}
	return prompt.Timing{
		Threshold:            time.Duration(cfg.ThresholdMs) * time.Millisecond,
		PromptHighlightAfter: after(cfg.PromptHighlightAfterMs),
		ScreenHighlightAfter: after(cfg.ScreenHighlightAfterMs),
	}
}

// wmShow's lParam bits.
const (
	litPrompt = 1 << iota
	litScreen
)

// control runs the Touch Prompt Controller and posts its Instructions to the
// window.
func control(msgs <-chan channel.Message, dismiss <-chan struct{}, reqs <-chan request, tm prompt.Timing, hwnd uintptr) {
	ctl := prompt.NewController(tm)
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
		case <-dismiss:
			ins = ctl.Dismissed(time.Now())
		case r := <-reqs:
			switch r {
			case requestPause:
				ins = ctl.Paused(time.Now())
			case requestResume:
				ins = ctl.Resumed(time.Now())
			case requestTest:
				ins = ctl.TestPrompt(time.Now())
			}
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
					var lit uintptr
					if in.PromptHighlight {
						lit |= litPrompt
					}
					if in.ScreenHighlight {
						lit |= litScreen
					}
					procPostMessageW.Call(hwnd, wmShow, uintptr(i), lit)
				}
			}
		}
	}
}

// dismissals carries close-button presses from the window to control.
var dismissals = make(chan struct{}, 1)

// Window state; touched only on the main thread.
var (
	promptHwnd uintptr
	closeHwnd  uintptr
	position   settings.Position
	visible    bool
	current    session.Kind
	scale      = 1.0
	box        rect // where the Touch Prompt is, in screen pixels
	monitor    rect // the monitor it is on

	fill  uintptr // the Touch Prompt's colour
	white = rgb(0xFF, 0xFF, 0xFF)
	muted = rgb(0xC8, 0xCE, 0xDA) // the close cross
)

func useSettings(cfg settings.Settings) {
	position = cfg.PromptPosition
	followAfter = cfg.PromptFollowAfterMs
	fill = rgb(cfg.PromptColour.R, cfg.PromptColour.G, cfg.PromptColour.B)
	promptGlow.colours(cfg.PromptHighlight)
	screenGlow.colours(cfg.ScreenHighlight)
}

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

	create := func(name string, clickThrough uintptr) (uintptr, error) {
		h, _, err := procCreateWindowExW.Call(
			wsExTopmost|clickThrough|wsExToolWindow|wsExLayered|wsExNoActivate,
			uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(utf16(name))),
			wsPopup, 0, 0, promptWidth, promptHeight,
			0, 0, uintptr(instance), 0)
		if h == 0 {
			return 0, fmt.Errorf("CreateWindowEx %s: %w", name, err)
		}
		return h, nil
	}
	var err error
	if screenGlow.hwnd, err = create("YubiKey Touch Prompt screen highlight", wsExTransparent); err != nil {
		return 0, err
	}
	if promptGlow.hwnd, err = create("YubiKey Touch Prompt highlight", wsExTransparent); err != nil {
		return 0, err
	}
	if promptHwnd, err = create("YubiKey Touch Prompt", wsExTransparent); err != nil {
		return 0, err
	}
	if closeHwnd, err = create("YubiKey Touch Prompt close", 0); err != nil { // the only part that takes clicks
		return 0, err
	}
	procSetLayeredWindowAttributes.Call(promptHwnd, 0, promptAlpha, lwaAlpha)
	procSetLayeredWindowAttributes.Call(closeHwnd, 0, promptAlpha, lwaAlpha)
	return promptHwnd, nil
}

func scaled(n int) int32 { return int32(math.Round(float64(n) * scale)) }

// place puts the Touch Prompt on the foreground window, or on the primary
// monitor if there is no suitable window.
func place() {
	fg, _, _ := procGetForegroundWindow.Call()
	shell, _, _ := procGetShellWindow.Call()
	if iconic, _, _ := procIsIconic.Call(fg); fg == shell || iconic != 0 || fg == promptHwnd {
		fg = 0
	}
	apply(target(fg))
}

// placement is where the Touch Prompt goes, in screen pixels, with the
// monitor it is on and that monitor's scaling.
type placement struct {
	box, monitor rect
	scale        float64
}

// target works out where the Touch Prompt goes for window fg: its middle (or
// upper third), kept within its monitor's work area. With fg 0, the middle of
// the primary monitor's work area.
func target(fg uintptr) placement {
	var mon uintptr
	if fg != 0 {
		mon, _, _ = procMonitorFromWindow.Call(fg, monitorDefaultToNearest)
	} else {
		mon, _, _ = procMonitorFromPoint.Call(0, monitorDefaultToPrimary)
	}
	mi := monitorInfo{}
	mi.size = uint32(unsafe.Sizeof(mi))
	procGetMonitorInfoW.Call(mon, uintptr(unsafe.Pointer(&mi)))

	var dx, dy uint32
	s := 1.0
	if r, _, _ := procGetDpiForMonitor.Call(mon, mdtEffectiveDpi, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy))); r == 0 && dx > 0 {
		s = float64(dx) / 96
	}
	w, h := int32(math.Round(promptWidth*s)), int32(math.Round(promptHeight*s))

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
	down := (area.height() - h) / 2
	if position == settings.PositionUpperThird {
		down = (area.height() - h) / 3
	}
	y := clamp(area.top+down, mi.work.top, mi.work.bottom-h)
	return placement{rect{x, y, x + w, y + h}, mi.monitor, s}
}

// apply moves the Touch Prompt and its close button to p and shows them.
func apply(p placement) {
	box, monitor, scale = p.box, p.monitor, p.scale
	x, y, w, h := box.left, box.top, box.width(), box.height()
	rgn, _, _ := procCreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), uintptr(2*scaled(promptRadius)), uintptr(2*scaled(promptRadius)))
	procSetWindowRgn.Call(promptHwnd, rgn, 1) // the window owns rgn from here
	procSetWindowPos.Call(promptHwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoActivate|swpShowWindow)

	cs := scaled(closeSize)
	cx, cy := box.right-scaled(closeMargin)-cs, box.top+scaled(closeMargin)
	procSetWindowPos.Call(closeHwnd, hwndTopmost, uintptr(cx), uintptr(cy), uintptr(cs), uintptr(cs), swpNoActivate|swpShowWindow)
	procInvalidateRect.Call(closeHwnd, 0, 1)
	procInvalidateRect.Call(promptHwnd, 0, 1)
}

func clamp(v, lo, hi int32) int32 { return max(lo, min(v, hi)) }

func show(kind session.Kind, lit uintptr) {
	current = kind
	if !visible {
		place()
		visible = true
	}
	procInvalidateRect.Call(promptHwnd, 0, 1)

	if lit&litScreen != 0 && !screenGlow.on {
		showScreenGlow(monitor, scaled(screenGlowReach), scaled(screenGlowRing))
	}
	if lit&litPrompt != 0 && !promptGlow.on {
		showPromptGlow(box, scaled(promptRadius), scaled(promptGlowReach), scaled(promptGlowRing))
	}
	if lit != 0 {
		procSetTimer.Call(promptHwnd, timerPulse, pulseMillis, 0)
	}
	restack()
}

// restack orders the windows, bottom to top: Screen Highlight, Prompt
// Highlight, Touch Prompt, close button.
func restack() {
	for _, h := range []uintptr{promptGlow.hwnd, promptHwnd, closeHwnd} {
		procSetWindowPos.Call(h, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
	}
}

func hide() {
	stopFollowing()
	procKillTimer.Call(promptHwnd, timerPulse)
	procShowWindow.Call(promptHwnd, swHide)
	procShowWindow.Call(closeHwnd, swHide)
	promptGlow.hide()
	screenGlow.hide()
	visible = false
}

func wndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmShow:
		if int(wParam) < len(kinds) {
			show(kinds[wParam], lParam)
		}
		return 0
	case wmHide:
		hide()
		return 0
	case wmMouseActivate:
		return maNoActivate // a click on the close button never takes focus
	case wmLButtonUp:
		if hwnd == closeHwnd {
			select {
			case dismissals <- struct{}{}:
			default: // one is already on its way
			}
		}
		return 0
	case wmTimer:
		switch wParam {
		case timerFollow:
			follow()
			return 0
		case timerFade:
			fadeStep()
			return 0
		}
		promptGlow.pulse()
		screenGlow.pulse()
		return 0
	case wmPaint:
		var ps paintStruct
		hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		switch hwnd {
		case promptHwnd:
			paintPrompt(hdc)
		case closeHwnd:
			paintClose(hdc)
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
	brush, _, _ := procCreateSolidBrush.Call(fill)
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), brush)
	procDeleteObject.Call(brush)
	procSetTextColor.Call(hdc, white)
	procSetBkMode.Call(hdc, transparent)

	icon := rc.height()
	mid := (rc.top + rc.bottom) / 2
	drawText(hdc, string(fingerprint), rect{rc.left, rc.top, rc.left + icon, rc.bottom}, "Segoe MDL2 Assets", 56, 400, dtCenter|dtVCenter)

	// the kind badge: a white disc on the fingerprint's lower right, holding
	// the kind's glyph in the Touch Prompt's colour
	b := scaled(badgeSize)
	bx, by := rc.left+icon/2+scaled(10), mid+scaled(8)
	disc, _, _ := procCreateSolidBrush.Call(white)
	oldBrush, _, _ := procSelectObject.Call(hdc, disc)
	pen, _, _ := procGetStockObject.Call(nullPen)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)
	procEllipse.Call(hdc, uintptr(bx), uintptr(by), uintptr(bx+b), uintptr(by+b))
	procSelectObject.Call(hdc, oldPen)
	procSelectObject.Call(hdc, oldBrush)
	procDeleteObject.Call(disc)
	procSetTextColor.Call(hdc, fill)
	drawText(hdc, string(badge[current]), rect{bx, by, bx + b, by + b}, "Segoe MDL2 Assets", 16, 400, dtCenter|dtVCenter)
	procSetTextColor.Call(hdc, white)
	drawText(hdc, title, rect{rc.left + icon, rc.top, rc.right, mid + scaled(4)}, "Segoe UI Semibold", 32, 600, dtLeft|dtBottom)
	drawText(hdc, subtitle[current], rect{rc.left + icon, mid + scaled(6), rc.right, rc.bottom}, "Segoe UI", 22, 400, dtLeft)
}

func paintClose(hdc uintptr) {
	var rc rect
	procGetClientRect.Call(closeHwnd, uintptr(unsafe.Pointer(&rc)))
	brush, _, _ := procCreateSolidBrush.Call(fill)
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), brush)
	procDeleteObject.Call(brush)
	procSetTextColor.Call(hdc, muted)
	procSetBkMode.Call(hdc, transparent)
	drawText(hdc, string(cross), rc, "Segoe MDL2 Assets", 12, 400, dtCenter|dtVCenter)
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
