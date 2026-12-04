package settings_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/settings"
)

func TestMissingFileGivesDefaults(t *testing.T) {
	got := settings.Load(filepath.Join(t.TempDir(), "does-not-exist.json"))

	want := settings.Settings{ThresholdMs: 250, ScdaemonMode: settings.ModeServer, RelayLog: false}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestFileValues(t *testing.T) {
	cases := []struct {
		name string
		json string
		want settings.Settings
	}{
		{
			name: "all keys set",
			json: `{"thresholdMs": 500, "scdaemonMode": "multi-server", "relayLog": true}`,
			want: settings.Settings{ThresholdMs: 500, ScdaemonMode: settings.ModeMultiServer, RelayLog: true},
		},
		{
			name: "only one key set",
			json: `{"relayLog": true}`,
			want: settings.Settings{ThresholdMs: 250, ScdaemonMode: settings.ModeServer, RelayLog: true},
		},
		{
			name: "unknown mode falls back",
			json: `{"scdaemonMode": "turbo"}`,
			want: settings.Settings{ThresholdMs: 250, ScdaemonMode: settings.ModeServer, RelayLog: false},
		},
		{
			name: "negative threshold falls back",
			json: `{"thresholdMs": -5}`,
			want: settings.Settings{ThresholdMs: 250, ScdaemonMode: settings.ModeServer, RelayLog: false},
		},
		{
			name: "wrong type falls back for that key only",
			json: `{"thresholdMs": "fast", "relayLog": true}`,
			want: settings.Settings{ThresholdMs: 250, ScdaemonMode: settings.ModeServer, RelayLog: true},
		},
		{
			name: "not JSON at all",
			json: `thresholdMs = 500`,
			want: settings.Settings{ThresholdMs: 250, ScdaemonMode: settings.ModeServer, RelayLog: false},
		},
		{
			name: "UTF-8 byte-order mark from Notepad is tolerated",
			json: "\xEF\xBB\xBF" + `{"thresholdMs": 400}`,
			want: settings.Settings{ThresholdMs: 400, ScdaemonMode: settings.ModeServer, RelayLog: false},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, []byte(c.json), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := settings.Load(path); got != c.want {
				t.Fatalf("got %+v, want %+v", got, c.want)
			}
		})
	}
}
