// Package settings reads the settings file shared by the Relay and the
// Notifier. It never fails: anything missing or invalid falls back to the
// default, so a typo in the file can never stop GnuPG working.
package settings

import (
	"bytes"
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

// Settings holds every user-adjustable value.
type Settings struct {
	ThresholdMs  int
	ScdaemonMode Mode
	RelayLog     bool
}

// Defaults returns the settings used when the file says nothing.
func Defaults() Settings {
	return Settings{ThresholdMs: 250, ScdaemonMode: ModeServer, RelayLog: false}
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
	return s
}
