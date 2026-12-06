package main

// Glows: the Prompt Highlight round the Touch Prompt and the Screen Highlight
// round the monitor. Each is a click-through layered window holding a soft,
// premultiplied ARGB bitmap drawn once; pulsing changes only the window's
// overall opacity.

import (
	"math"
	"time"
	"unsafe"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/settings"
)

type colour [3]float64

func fromSetting(c settings.Colour) colour { return colour{float64(c.R), float64(c.G), float64(c.B)} }

type glow struct {
	hwnd       uintptr
	edge, fade colour  // colour at the edge, and the colour it fades to
	period     float64 // pulse period, seconds
	memDC, bmp uintptr
	on         bool
	since      time.Time
	out        float64 // how far faded out for a move: 0 not at all, 1 invisible
}

// Colours come from settings at start (useSettings).
var (
	promptGlow = glow{period: 2} // slow
	screenGlow = glow{period: 1}
)

func (g *glow) colours(s settings.Glow) { g.edge, g.fade = fromSetting(s.Edge), fromSetting(s.Fade) }

// show draws the glow over r. shade gives each pixel's opacity (0-1) and how
// far it has faded from the edge colour (0-1).
func (g *glow) show(r rect, shade func(i, j int32) (a, t float64)) {
	g.hide()
	w, h := r.width(), r.height()
	screen, _, _ := procGetDC.Call(0)
	g.memDC, _, _ = procCreateCompatibleDC.Call(screen)
	procReleaseDC.Call(0, screen)
	bi := bitmapInfoHeader{width: w, height: -h, planes: 1, bitCount: 32}
	bi.size = uint32(unsafe.Sizeof(bi))
	var bits unsafe.Pointer
	g.bmp, _, _ = procCreateDIBSection.Call(g.memDC, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if g.bmp == 0 || bits == nil {
		procDeleteDC.Call(g.memDC)
		g.memDC = 0
		return
	}
	procSelectObject.Call(g.memDC, g.bmp)

	px := unsafe.Slice((*uint32)(bits), int(w)*int(h))
	for j := int32(0); j < h; j++ {
		for i := int32(0); i < w; i++ {
			a, t := shade(i, j)
			if a <= 0 {
				continue // a new DIB is all zeros: fully transparent
			}
			a = math.Min(a, 1)
			c := func(k int) uint32 { return uint32((g.edge[k] + t*(g.fade[k]-g.edge[k])) * a) }
			px[int(j)*int(w)+int(i)] = uint32(a*255)<<24 | c(0)<<16 | c(1)<<8 | c(2) // premultiplied BGRA
		}
	}

	pt, sz, src := point{r.left, r.top}, size{w, h}, point{}
	bf := blendFunction{format: acSrcAlpha} // starts invisible and fades in
	procUpdateLayeredWindow.Call(g.hwnd, 0, uintptr(unsafe.Pointer(&pt)), uintptr(unsafe.Pointer(&sz)), g.memDC, uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&bf)), ulwAlpha)
	procShowWindow.Call(g.hwnd, swShowNoActivate)
	g.on, g.since = true, time.Now()
}

// pulse sets the glow's opacity: between 25 % and 100 % once per period,
// after a half-second fade in.
func (g *glow) pulse() {
	if !g.on {
		return
	}
	t := time.Since(g.since).Seconds()
	a := (0.625 + 0.375*math.Cos(2*math.Pi*t/g.period)) * math.Min(1, t/0.5) * (1 - g.out)
	bf := blendFunction{alpha: byte(255 * a), format: acSrcAlpha}
	procUpdateLayeredWindow.Call(g.hwnd, 0, 0, 0, 0, 0, 0, uintptr(unsafe.Pointer(&bf)), ulwAlpha)
}

func (g *glow) hide() {
	if g.memDC != 0 {
		procShowWindow.Call(g.hwnd, swHide)
		procDeleteDC.Call(g.memDC)
		procDeleteObject.Call(g.bmp)
		g.memDC, g.bmp = 0, 0
	}
	g.on = false
}

// showPromptGlow surrounds box (the Touch Prompt, with rounded corners of
// radius) with a glow reaching out by reach.
func showPromptGlow(box rect, radius, reach, ring int32) {
	r := rect{box.left - reach, box.top - reach, box.right + reach, box.bottom + reach}
	cx, cy := float64(r.width())/2, float64(r.height())/2
	hx, hy, rr := float64(box.width())/2, float64(box.height())/2, float64(radius)
	promptGlow.show(r, func(i, j int32) (float64, float64) {
		// distance outside the Touch Prompt's rounded edge
		qx := math.Abs(float64(i)+0.5-cx) - (hx - rr)
		qy := math.Abs(float64(j)+0.5-cy) - (hy - rr)
		d := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - rr
		switch {
		case d < -1:
			return 0, 0
		case d < float64(ring):
			return 1, 0
		}
		f := (d - float64(ring)) / float64(reach)
		if f >= 1 {
			return 0, 0
		}
		return 0.85 * (1 - f) * (1 - f), f
	})
}

// showScreenGlow lines the inside of monitor with a glow reaching in by reach.
func showScreenGlow(monitor rect, reach, ring int32) {
	w, h := monitor.width(), monitor.height()
	screenGlow.show(monitor, func(i, j int32) (float64, float64) {
		e := float64(min(i, j, w-1-i, h-1-j)) // distance in from the nearest edge
		switch {
		case e < float64(ring):
			return 1, 0
		case e >= float64(reach):
			return 0, 0
		}
		f := (e - float64(ring)) / float64(reach-ring)
		return 0.85 * (1 - f) * (1 - f), f
	})
}
