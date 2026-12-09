package main

// The Tray: a notification-area icon whose menu pauses and resumes Touch
// Prompts, shows a test prompt, opens the settings file and the log folder,
// checks for and offers a newer release (see updater.go), offers to connect gpg-agent to
// the Relay when it does not use it (see setup.go), and quits. It owns a
// hidden window of its own for the icon's messages, and passes requests to
// control; apart from that connect, it never touches GnuPG itself.

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/settings"
)

// request is something the Tray asks of the Touch Prompt Controller.
type request int

const (
	requestPause request = iota
	requestResume
	requestTest
)

// requests carries the Tray's requests to control.
var requests = make(chan request, 8)

// Menu item IDs.
const (
	menuPause = iota + 1
	menuTest
	menuSettings
	menuLogs
	menuQuit
	menuNote
	menuUpdate
	menuWhatsNew
	menuConnect
	menuCheck
)

const trayID = 1

const relayNote = "scdaemonMode and relayLog apply after gpgconf --kill all"

// Tray state; touched only on the main thread.
var (
	trayHwnd       uintptr
	taskbarCreated uintptr // sent when Explorer restarts: the icon must be added again
	paused         bool
	iconOn         uintptr
	iconPaused     uintptr
)

func createTray() error {
	var instance windows.Handle
	windows.GetModuleHandleEx(0, nil, &instance)
	class := utf16("yktn-tray")
	wc := wndClassEx{
		wndProc:   windows.NewCallback(trayProc),
		instance:  instance,
		className: class,
	}
	wc.size = uint32(unsafe.Sizeof(wc))
	if r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx tray: %w", err)
	}
	h, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(utf16("YubiKey Touch Prompt tray"))),
		wsPopup, 0, 0, 0, 0, 0, 0, uintptr(instance), 0) // never shown
	if h == 0 {
		return fmt.Errorf("CreateWindowEx tray: %w", err)
	}
	trayHwnd = h
	taskbarCreated, _, _ = procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(utf16("TaskbarCreated"))))

	n, _, _ := procGetSystemMetrics.Call(smCxSmIcon)
	iconOn = makeIcon(int32(n), fill)
	iconPaused = makeIcon(int32(n), rgb(0x6E, 0x76, 0x81))
	if !notifyIcon(nimAdd) {
		return fmt.Errorf("Shell_NotifyIcon: could not add the tray icon")
	}
	return nil
}

// notifyIcon adds, updates or removes the icon, with the tooltip and picture
// for the current state.
func notifyIcon(op uintptr) bool {
	d := notifyIconData{hwnd: trayHwnd, id: trayID, flags: nifMessage | nifIcon | nifTip, callback: wmTray}
	d.size = uint32(unsafe.Sizeof(d))
	tip := "YubiKey Touch Prompts: on"
	d.icon = iconOn
	if paused {
		d.icon, tip = iconPaused, "YubiKey Touch Prompts: paused"
	}
	tip16, _ := windows.UTF16FromString(tip)
	copy(d.tip[:len(d.tip)-1], tip16)
	r, _, _ := procShellNotifyIconW.Call(op, uintptr(unsafe.Pointer(&d)))
	return r != 0
}

func removeTray() {
	if trayHwnd != 0 {
		notifyIcon(nimDelete)
	}
}

func trayProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch {
	case message == wmTray:
		switch lParam {
		case wmLButtonUp, wmRButtonUp:
			trayMenu()
		case ninBalloonUserClick:
			onBalloonClick()
		}
		return 0
	case message == wmUpdateAvailable:
		onUpdateAvailable()
		return 0
	case message == wmUpdateFailed:
		onUpdateFailed()
		return 0
	case message == wmUpdateChecked:
		onUpdateChecked()
		return 0
	case message == wmClose: // the installer asking this Notifier to quit
		removeTray()
		procPostQuitMessage.Call(0)
		return 0
	case taskbarCreated != 0 && uintptr(message) == taskbarCreated:
		notifyIcon(nimAdd)
		return 0
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

func trayMenu() {
	menu, _, _ := procCreatePopupMenu.Call()
	defer procDestroyMenu.Call(menu)
	item := func(flags uintptr, id int, text string) {
		procAppendMenuW.Call(menu, flags, uintptr(id), uintptr(unsafe.Pointer(utf16(text))))
	}
	switch {
	case updating && available != nil:
		item(mfString|mfGrayed, menuUpdate, "Updating to "+available.Tag+"…")
		item(mfSeparator, 0, "")
	case available != nil:
		item(mfString, menuUpdate, "Update to "+available.Tag+"…")
		if available.Page != "" {
			item(mfString, menuWhatsNew, "What's new in "+available.Tag)
		}
		item(mfSeparator, 0, "")
	}
	if canConnect() {
		item(mfString, menuConnect, "Enable in GnuPG…")
		item(mfSeparator, 0, "")
	}
	if paused {
		item(mfString, menuPause, "Resume prompts")
	} else {
		item(mfString, menuPause, "Pause prompts")
	}
	item(mfString, menuTest, "Show test prompt")
	item(mfSeparator, 0, "")
	item(mfString, menuSettings, "Open settings file")
	item(mfString, menuLogs, "Open log folder")
	item(mfString|mfGrayed, menuNote, relayNote)
	item(mfSeparator, 0, "")
	switch {
	case checking:
		item(mfString|mfGrayed, menuCheck, "Checking for updates…")
	case !updating:
		item(mfString, menuCheck, "Check for updates")
	}
	item(mfString, menuQuit, "Quit")

	var pt point
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	procSetForegroundWindow.Call(trayHwnd) // so the menu closes when the user clicks elsewhere
	cmd, _, _ := procTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightButton|tpmNoNotify, uintptr(pt.x), uintptr(pt.y), 0, trayHwnd, 0)
	procPostMessageW.Call(trayHwnd, wmNull, 0, 0)

	switch cmd {
	case menuPause:
		paused = !paused
		if paused {
			ask(requestPause)
		} else {
			ask(requestResume)
		}
		notifyIcon(nimModify)
	case menuTest:
		ask(requestTest)
	case menuUpdate:
		offerUpdate()
	case menuConnect:
		offerConnect()
	case menuCheck:
		checkNow()
	case menuWhatsNew:
		if available != nil && available.Page != "" {
			shellOpen("open", available.Page, "")
		}
	case menuSettings:
		openSettings()
	case menuLogs:
		openFolder(logDir())
	case menuQuit:
		removeTray()
		procPostQuitMessage.Call(0)
	}
}

func ask(r request) {
	select {
	case requests <- r:
	default: // control is far behind; dropping a click is harmless
	}
}

// openSettings creates the settings file with every default if it is not
// there yet, then opens it in the user's editor for .json files, or in
// Notepad if .json has none (rather than Windows' "Pick an application").
func openSettings() {
	path := settingsPath()
	if path == "" {
		complain("The settings folder could not be found.")
		return
	}
	if err := settings.Create(path); err != nil {
		complain("The settings file could not be created:\n" + err.Error())
		return
	}
	if !hasOpener(filepath.Ext(path)) || !shellOpen("open", path, "") {
		shellOpen("open", "notepad.exe", `"`+path+`"`)
	}
}

// hasOpener says if files with extension ext have a program to open them.
func hasOpener(ext string) bool {
	var buf [windows.MAX_PATH]uint16
	n := uint32(len(buf))
	r, _, _ := procAssocQueryStringW.Call(assocfInitIgnoreUnknown, assocstrExecutable,
		uintptr(unsafe.Pointer(utf16(ext))), uintptr(unsafe.Pointer(utf16("open"))), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	return r == 0 // S_OK
}

func openFolder(dir string) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		complain("The log folder could not be created:\n" + err.Error())
		return
	}
	shellOpen("open", dir, "")
}

// shellOpen runs ShellExecute, saying if it worked.
func shellOpen(verb, file, params string) bool {
	var p *uint16
	if params != "" {
		p = utf16(params)
	}
	r, _, _ := procShellExecuteW.Call(trayHwnd, uintptr(unsafe.Pointer(utf16(verb))), uintptr(unsafe.Pointer(utf16(file))), uintptr(unsafe.Pointer(p)), 0, swShowNormal)
	return r > 32
}

func complain(text string) {
	procMessageBoxW.Call(trayHwnd, uintptr(unsafe.Pointer(utf16(text))), uintptr(unsafe.Pointer(utf16("YubiKey Touch Prompt"))), mbOK|mbIconWarning)
}

// makeIcon draws the tray icon: the fingerprint glyph in white on a disc of
// colour, n pixels square, with soft edges.
func makeIcon(n int32, colour uintptr) uintptr {
	screen, _, _ := procGetDC.Call(0)
	dc, _, _ := procCreateCompatibleDC.Call(screen)
	procReleaseDC.Call(0, screen)
	defer procDeleteDC.Call(dc)

	bi := bitmapInfoHeader{width: n, height: -n, planes: 1, bitCount: 32}
	bi.size = uint32(unsafe.Sizeof(bi))
	var bits unsafe.Pointer
	bmp, _, _ := procCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return 0
	}
	defer procDeleteObject.Call(bmp)
	old, _, _ := procSelectObject.Call(dc, bmp)

	// the glyph in white on black: its brightness is its coverage
	font, _, _ := procCreateFontW.Call(uintptr(-n*3/4), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, antialiasedQuality, 0, uintptr(unsafe.Pointer(utf16("Segoe MDL2 Assets"))))
	oldFont, _, _ := procSelectObject.Call(dc, font)
	procSetTextColor.Call(dc, rgb(0xFF, 0xFF, 0xFF))
	procSetBkMode.Call(dc, transparent)
	r := rect{0, 0, n, n}
	procDrawTextW.Call(dc, uintptr(unsafe.Pointer(utf16(string(fingerprint)))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), dtCenter|dtVCenter|dtSingleLine|dtNoPrefix)
	procSelectObject.Call(dc, oldFont)
	procDeleteObject.Call(font)
	procSelectObject.Call(dc, old)

	base := [3]float64{float64(colour & 0xFF), float64(colour >> 8 & 0xFF), float64(colour >> 16 & 0xFF)} // r, g, b
	px := unsafe.Slice((*uint32)(bits), int(n)*int(n))
	c, radius := float64(n)/2, float64(n)/2-0.5
	for j := int32(0); j < n; j++ {
		for i := int32(0); i < n; i++ {
			p := px[int(j)*int(n)+int(i)]
			g := float64(max(p&0xFF, p>>8&0xFF, p>>16&0xFF)) / 255
			a := math.Max(0, math.Min(1, radius-math.Hypot(float64(i)+0.5-c, float64(j)+0.5-c)+0.5))
			ch := func(k int) uint32 { return uint32((base[k] + g*(255-base[k])) * a) }
			px[int(j)*int(n)+int(i)] = uint32(a*255)<<24 | ch(0)<<16 | ch(1)<<8 | ch(2) // premultiplied BGRA
		}
	}

	mask, _, _ := procCreateBitmap.Call(uintptr(n), uintptr(n), 1, 1, 0) // ignored with 32-bit colour, but required
	defer procDeleteObject.Call(mask)
	ii := iconInfo{isIcon: 1, mask: mask, colour: bmp}
	icon, _, _ := procCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	return icon
}

// logDir is the Relay's diagnostic log folder (its logDir).
func logDir() string {
	dir, err := os.UserCacheDir() // %LOCALAPPDATA% on Windows
	if err != nil {
		return os.TempDir()
	}
	return filepath.Join(dir, "yk-touch-notifier-windows")
}
