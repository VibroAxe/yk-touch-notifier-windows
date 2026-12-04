// Package settings reads the settings file shared by the Relay and the
// Notifier. It never fails: anything missing or invalid falls back to the
// default, so a typo in the file can never stop GnuPG working.
package settings

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
)

// Mode is how the Relay starts the real scdaemon (ADR-0005).
type Mode string

const (
	// ModeServer starts scdaemon with --server: no socket, so concurrent
	// Card Operations queue on the Relay's pipe and every one is seen.
	ModeServer Mode = "server"
	// ModeMultiServer passes --multi-server through unchanged.
	ModeMultiServer Mode = "multi-server"
)

// Position is where the Touch Prompt sits on the foreground window.
type Position string

const (
	PositionCentre     Position = "centre"
	PositionUpperThird Position = "upperThird"
)

// Colour is an sRGB colour, written "#RRGGBB" in the file.
type Colour struct{ R, G, B uint8 }

// Glow is a highlight's colouring: Edge next to what it surrounds, fading to
// Fade at its outer reach. Written as one colour (Edge and Fade the same) or
// a pair [edge, fade] in the file.
type Glow struct{ Edge, Fade Colour }

// Settings holds every user-adjustable value.
type Settings struct {
	ThresholdMs  int
	ScdaemonMode Mode
	RelayLog     bool

	PromptPosition  Position
	PromptColour    Colour
	PromptHighlight Glow // round the Touch Prompt
	ScreenHighlight Glow // round the monitor

	// When each highlight comes on, in ms after the Touch Prompt shows:
	// 0 at once, -1 never.
	PromptHighlightAfterMs int
	ScreenHighlightAfterMs int
}

// Defaults returns the settings used when the file says nothing.
func Defaults() Settings {
	return Settings{
		ThresholdMs:     250,
		ScdaemonMode:    ModeServer,
		RelayLog:        false,
		PromptPosition:  PositionCentre,
		PromptColour:    Colour{0x1F, 0x2A, 0x44},                                 // navy
		PromptHighlight: Glow{Colour{0xB9, 0xDC, 0xFF}, Colour{0x3C, 0x82, 0xFF}}, // pale blue to blue
		ScreenHighlight: Glow{Colour{0xFF, 0x6E, 0x00}, Colour{0xD2, 0x19, 0x00}}, // deep orange to red

		PromptHighlightAfterMs: 5000,
		ScreenHighlightAfterMs: 10000,
	}
}

// Load reads the settings file at path. Each key is decoded on its own, so a
// bad value loses only that key.
func Load(path string) Settings {
	s := Defaults()

	data, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	data = bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF"))

	var raw map[string]json.RawMessage
	if json.Unmarshal(data, &raw) != nil {
		return s
	}

	var threshold int
	if json.Unmarshal(raw["thresholdMs"], &threshold) == nil && threshold >= 0 {
		s.ThresholdMs = threshold
	}
	var mode Mode
	if json.Unmarshal(raw["scdaemonMode"], &mode) == nil && (mode == ModeServer || mode == ModeMultiServer) {
		s.ScdaemonMode = mode
	}
	var relayLog bool
	if json.Unmarshal(raw["relayLog"], &relayLog) == nil {
		s.RelayLog = relayLog
	}
	var position Position
	if json.Unmarshal(raw["promptPosition"], &position) == nil && (position == PositionCentre || position == PositionUpperThird) {
		s.PromptPosition = position
	}
	if c, ok := colour(raw["promptColour"]); ok {
		s.PromptColour = c
	}
	if g, ok := glow(raw["promptHighlightColour"]); ok {
		s.PromptHighlight = g
	}
	if g, ok := glow(raw["screenHighlightColour"]); ok {
		s.ScreenHighlight = g
	}
	if ms, ok := delay(raw["promptHighlightAfterMs"]); ok {
		s.PromptHighlightAfterMs = ms
	}
	if ms, ok := delay(raw["screenHighlightAfterMs"]); ok {
		s.ScreenHighlightAfterMs = ms
	}
	return s
}

// delay decodes a highlight delay: whole milliseconds, or -1 for never.
func delay(raw json.RawMessage) (int, bool) {
	var ms int
	if json.Unmarshal(raw, &ms) != nil || ms < -1 {
		return 0, false
	}
	return ms, true
}

// colour decodes "#RRGGBB" (either case).
func colour(raw json.RawMessage) (Colour, bool) {
	var str string
	if json.Unmarshal(raw, &str) != nil || len(str) != 7 || str[0] != '#' {
		return Colour{}, false
	}
	b, err := hex.DecodeString(str[1:])
	if err != nil {
		return Colour{}, false
	}
	return Colour{b[0], b[1], b[2]}, true
}

// glow decodes one colour or a pair [edge, fade].
func glow(raw json.RawMessage) (Glow, bool) {
	if c, ok := colour(raw); ok {
		return Glow{c, c}, true
	}
	var pair []json.RawMessage
	if json.Unmarshal(raw, &pair) != nil || len(pair) != 2 {
		return Glow{}, false
	}
	edge, ok1 := colour(pair[0])
	fade, ok2 := colour(pair[1])
	return Glow{edge, fade}, ok1 && ok2
}
