package main

// The few Win32 calls the Touch Prompt needs, called directly (ADR-0004).

import "golang.org/x/sys/windows"

var (
	user32  = windows.NewLazySystemDLL("user32.dll")
	gdi32   = windows.NewLazySystemDLL("gdi32.dll")
	dwmapi  = windows.NewLazySystemDLL("dwmapi.dll")
	shcore  = windows.NewLazySystemDLL("shcore.dll")
	shell32 = windows.NewLazySystemDLL("shell32.dll")

	procCreatePopupMenu        = user32.NewProc("CreatePopupMenu")
	procAppendMenuW            = user32.NewProc("AppendMenuW")
	procTrackPopupMenu         = user32.NewProc("TrackPopupMenu")
	procDestroyMenu            = user32.NewProc("DestroyMenu")
	procSetForegroundWindow    = user32.NewProc("SetForegroundWindow")
	procGetCursorPos           = user32.NewProc("GetCursorPos")
	procRegisterWindowMessageW = user32.NewProc("RegisterWindowMessageW")
	procCreateIconIndirect     = user32.NewProc("CreateIconIndirect")
	procGetSystemMetrics       = user32.NewProc("GetSystemMetrics")
	procMessageBoxW            = user32.NewProc("MessageBoxW")
	procCreateBitmap           = gdi32.NewProc("CreateBitmap")
	procShellNotifyIconW       = shell32.NewProc("Shell_NotifyIconW")
	procShellExecuteW          = shell32.NewProc("ShellExecuteW")
	procFindWindowExW          = user32.NewProc("FindWindowExW")

	procSetWinEventHook          = user32.NewProc("SetWinEventHook")
	procIsWindowVisible          = user32.NewProc("IsWindowVisible")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procGetWindowLongPtrW        = user32.NewProc("GetWindowLongPtrW")
	procGetClassNameW            = user32.NewProc("GetClassNameW")
	procAssocQueryStringW        = windows.NewLazySystemDLL("shlwapi.dll").NewProc("AssocQueryStringW")

	procRegisterClassExW              = user32.NewProc("RegisterClassExW")
	procCreateWindowExW               = user32.NewProc("CreateWindowExW")
	procDefWindowProcW                = user32.NewProc("DefWindowProcW")
	procGetMessageW                   = user32.NewProc("GetMessageW")
	procTranslateMessage              = user32.NewProc("TranslateMessage")
	procDispatchMessageW              = user32.NewProc("DispatchMessageW")
	procPostMessageW                  = user32.NewProc("PostMessageW")
	procPostQuitMessage               = user32.NewProc("PostQuitMessage")
	procShowWindow                    = user32.NewProc("ShowWindow")
	procSetWindowPos                  = user32.NewProc("SetWindowPos")
	procInvalidateRect                = user32.NewProc("InvalidateRect")
	procBeginPaint                    = user32.NewProc("BeginPaint")
	procEndPaint                      = user32.NewProc("EndPaint")
	procGetClientRect                 = user32.NewProc("GetClientRect")
	procFillRect                      = user32.NewProc("FillRect")
	procDrawTextW                     = user32.NewProc("DrawTextW")
	procSetLayeredWindowAttributes    = user32.NewProc("SetLayeredWindowAttributes")
	procUpdateLayeredWindow           = user32.NewProc("UpdateLayeredWindow")
	procLoadCursorW                   = user32.NewProc("LoadCursorW")
	procSetTimer                      = user32.NewProc("SetTimer")
	procKillTimer                     = user32.NewProc("KillTimer")
	procGetForegroundWindow           = user32.NewProc("GetForegroundWindow")
	procGetShellWindow                = user32.NewProc("GetShellWindow")
	procIsIconic                      = user32.NewProc("IsIconic")
	procGetWindowRect                 = user32.NewProc("GetWindowRect")
	procMonitorFromWindow             = user32.NewProc("MonitorFromWindow")
	procMonitorFromPoint              = user32.NewProc("MonitorFromPoint")
	procGetMonitorInfoW               = user32.NewProc("GetMonitorInfoW")
	procSetWindowRgn                  = user32.NewProc("SetWindowRgn")
	procGetDC                         = user32.NewProc("GetDC")
	procReleaseDC                     = user32.NewProc("ReleaseDC")
	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")

	procCreateSolidBrush   = gdi32.NewProc("CreateSolidBrush")
	procCreateFontW        = gdi32.NewProc("CreateFontW")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procSetTextColor       = gdi32.NewProc("SetTextColor")
	procSetBkMode          = gdi32.NewProc("SetBkMode")
	procCreateRoundRectRgn = gdi32.NewProc("CreateRoundRectRgn")
	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procEllipse            = gdi32.NewProc("Ellipse")
	procGetStockObject     = gdi32.NewProc("GetStockObject")
	procDwmGetWindowAttrib = dwmapi.NewProc("DwmGetWindowAttribute")
	procGetDpiForMonitor   = shcore.NewProc("GetDpiForMonitor")
)

const (
	wsPopup = 0x80000000

	wsExTopmost     = 0x00000008
	wsExTransparent = 0x00000020 // click-through (with layered)
	wsExToolWindow  = 0x00000080 // no taskbar or Alt+Tab entry
	wsExLayered     = 0x00080000
	wsExNoActivate  = 0x08000000 // never takes focus

	swHide           = 0
	swShowNoActivate = 4

	swpNoSize     = 0x0001
	swpNoMove     = 0x0002
	swpNoActivate = 0x0010
	swpShowWindow = 0x0040

	wmDestroy = 0x0002
	wmPaint   = 0x000F
	wmTimer   = 0x0113

	wmMouseActivate = 0x0021
	wmLButtonUp     = 0x0202
	maNoActivate    = 3
	nullPen         = 8
	wmApp           = 0x8000
	wmShow          = wmApp + 1 // wParam: index into kinds; lParam: prompt.Highlight
	wmHide          = wmApp + 2

	lwaAlpha    = 0x2
	ulwAlpha    = 0x2
	acSrcAlpha  = 0x1
	transparent = 1

	monitorDefaultToPrimary  = 1
	monitorDefaultToNearest  = 2
	dwmwaExtendedFrameBounds = 9
	mdtEffectiveDpi          = 0

	dtLeft       = 0x00
	dtCenter     = 0x01
	dtVCenter    = 0x04
	dtBottom     = 0x08
	dtSingleLine = 0x20
	dtNoPrefix   = 0x800

	idcArrow = 32512
	idcHand  = 32649

	// the Tray
	wmNull              = 0x0000
	wmClose             = 0x0010 // the setup's prepare asks a running Notifier to quit
	wmRButtonUp         = 0x0205
	wmTray              = wmApp + 3 // the tray icon's callback message
	wmUpdateAvailable   = wmApp + 4 // the update check found a release
	wmUpdateFailed      = wmApp + 5 // an update gave up
	wmUpdateChecked     = wmApp + 6 // a check from the menu found nothing to offer
	ninBalloonUserClick = 0x0405    // WM_USER + 5, in the callback's lParam

	nimAdd      = 0
	nimModify   = 1
	nimDelete   = 2
	nifMessage  = 0x1
	nifIcon     = 0x2
	nifTip      = 0x4
	nifInfo     = 0x10
	niifInfo    = 0x1
	niifWarning = 0x2

	mfString    = 0x0
	mfGrayed    = 0x1
	mfSeparator = 0x800

	tpmRightButton = 0x0002
	tpmNoNotify    = 0x0080
	tpmReturnCmd   = 0x0100

	smCxSmIcon         = 49
	antialiasedQuality = 4
	swShowNormal       = 1
	mbOK               = 0x0
	mbIconWarning      = 0x30
	mbYesNoCancel      = 0x3
	mbYesNo            = 0x4
	mbIconQuestion     = 0x20
	mbIconInformation  = 0x40
	mbSetForeground    = 0x10000
	idYes              = 6
	idNo               = 7

	// following the active window
	eventSystemForeground  = 0x0003
	wineventOutOfContext   = 0x0000
	wineventSkipOwnProcess = 0x0002
	dwmwaCloaked           = 14

	assocfInitIgnoreUnknown = 0x400 // no "Pick an application" stand-in
	assocstrExecutable      = 2
)

type notifyIconData struct {
	size        uint32
	hwnd        uintptr
	id          uint32
	flags       uint32
	callback    uint32
	icon        uintptr
	tip         [128]uint16
	state       uint32
	stateMask   uint32
	info        [256]uint16
	version     uint32
	infoTitle   [64]uint16
	infoFlags   uint32
	guid        windows.GUID
	balloonIcon uintptr
}

type iconInfo struct {
	isIcon       int32
	xHot, yHot   uint32
	mask, colour uintptr
}

var (
	hwndTopmost = ^uintptr(0)  // (HWND)-1
	gwlExStyle  = ^uintptr(19) // GWL_EXSTYLE, -20
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2
	dpiPerMonitorAwareV2 = ^uintptr(3) // (HANDLE)-4
)

type wndClassEx struct {
	size       uint32
	style      uint32
	wndProc    uintptr
	clsExtra   int32
	wndExtra   int32
	instance   windows.Handle
	icon       windows.Handle
	cursor     windows.Handle
	background windows.Handle
	menuName   *uint16
	className  *uint16
	iconSm     windows.Handle
}

type point struct{ x, y int32 }

type size struct{ cx, cy int32 }

type msg struct {
	hwnd    windows.HWND
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
	private uint32
}

type rect struct{ left, top, right, bottom int32 }

func (r rect) width() int32  { return r.right - r.left }
func (r rect) height() int32 { return r.bottom - r.top }

type paintStruct struct {
	hdc         windows.Handle
	erase       int32
	paint       rect
	restore     int32
	incUpdate   int32
	rgbReserved [32]byte
}

type monitorInfo struct {
	size    uint32
	monitor rect
	work    rect
	flags   uint32
}

type bitmapInfoHeader struct {
	size                   uint32
	width, height          int32
	planes, bitCount       uint16
	compression, sizeImage uint32
	xPels, yPels           int32
	clrUsed, clrImportant  uint32
}

type blendFunction struct{ op, flags, alpha, format byte }

func rgb(r, g, b byte) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }

func utf16(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s)
	return p
}
