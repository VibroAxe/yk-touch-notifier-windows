package main

// The few Win32 calls the Touch Prompt needs, called directly (ADR-0004).

import "golang.org/x/sys/windows"

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")
	dwmapi = windows.NewLazySystemDLL("dwmapi.dll")
	shcore = windows.NewLazySystemDLL("shcore.dll")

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
)

var (
	hwndTopmost = ^uintptr(0) // (HWND)-1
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
