package settings_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/settings"
)

func TestMissingFileGivesDefaults(t *testing.T) {
	got := settings.Load(filepath.Join(t.TempDir(), "does-not-exist.json"))

	want := settings.Settings{
		ThresholdMs:     250,
		ScdaemonMode:    settings.ModeMultiServer,
		RelayLog:        false,
		PromptPosition:  settings.PositionCentre,
		PromptColour:    settings.Colour{R: 0x1F, G: 0x2A, B: 0x44},
		PromptHighlight: settings.Glow{Edge: settings.Colour{R: 0xB9, G: 0xDC, B: 0xFF}, Fade: settings.Colour{R: 0x3C, G: 0x82, B: 0xFF}},
		ScreenHighlight: settings.Glow{Edge: settings.Colour{R: 0xFF, G: 0x6E, B: 0x00}, Fade: settings.Colour{R: 0xD2, G: 0x19, B: 0x00}},

		PromptHighlightAfterMs: 5000,
		ScreenHighlightAfterMs: 10000,
		PromptFollowAfterMs:    1000,
		CheckForUpdates:        true,
	}
	if got != want {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}

func TestCreateWritesEveryDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "yk-touch-notifier-windows", "settings.json")
	if err := settings.Create(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"thresholdMs": 250`, `"scdaemonMode": "multi-server"`, `"relayLog": false`,
		`"promptPosition": "centre"`, `"promptColour": "#1F2A44"`,
		`"promptHighlightColour": [`, `"#B9DCFF"`, `"#3C82FF"`,
		`"screenHighlightColour": [`, `"#FF6E00"`, `"#D21900"`,
		`"promptHighlightAfterMs": 5000`, `"screenHighlightAfterMs": 10000`,
		`"promptFollowAfterMs": 1000`,
		`"checkForUpdates": true`,
	} {
		if !strings.Contains(string(data), want) {
			t.Errorf("file lacks %s:\n%s", want, data)
		}
	}
	if got := settings.Load(path); got != settings.Defaults() {
		t.Fatalf("reading it back: got %+v", got)
	}
}

func TestCreateLeavesAnExistingFileAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	mine := []byte(`{"thresholdMs": 900}`)
	if err := os.WriteFile(path, mine, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := settings.Create(path); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != string(mine) {
		t.Fatalf("file changed to %s", data)
	}
}

// with returns the defaults changed by change.
func with(change func(*settings.Settings)) settings.Settings {
	s := settings.Defaults()
	change(&s)
	return s
}

var unchanged = func(*settings.Settings) {}

func TestFileValues(t *testing.T) {
	cases := []struct {
		name string
		json string
		want settings.Settings
	}{
		{
			name: "all Relay keys set",
			json: `{"thresholdMs": 500, "scdaemonMode": "server", "relayLog": true}`,
			want: with(func(s *settings.Settings) {
				s.ThresholdMs, s.ScdaemonMode, s.RelayLog = 500, settings.ModeServer, true
			}),
		},
		{
			name: "only one key set",
			json: `{"relayLog": true}`,
			want: with(func(s *settings.Settings) { s.RelayLog = true }),
		},
		{
			name: "unknown mode falls back",
			json: `{"scdaemonMode": "turbo"}`,
			want: with(unchanged),
		},
		{
			name: "negative threshold falls back",
			json: `{"thresholdMs": -5}`,
			want: with(unchanged),
		},
		{
			name: "wrong type falls back for that key only",
			json: `{"thresholdMs": "fast", "relayLog": true}`,
			want: with(func(s *settings.Settings) { s.RelayLog = true }),
		},
		{
			name: "not JSON at all",
			json: `thresholdMs = 500`,
			want: with(unchanged),
		},
		{
			name: "UTF-8 byte-order mark from Notepad is tolerated",
			json: "\xEF\xBB\xBF" + `{"thresholdMs": 400}`,
			want: with(func(s *settings.Settings) { s.ThresholdMs = 400 }),
		},
		{
			name: "prompt in the upper third",
			json: `{"promptPosition": "upperThird"}`,
			want: with(func(s *settings.Settings) { s.PromptPosition = settings.PositionUpperThird }),
		},
		{
			name: "unknown position falls back",
			json: `{"promptPosition": "bottom"}`,
			want: with(unchanged),
		},
		{
			name: "prompt colour, either case",
			json: `{"promptColour": "#4a0f2B"}`,
			want: with(func(s *settings.Settings) { s.PromptColour = settings.Colour{R: 0x4A, G: 0x0F, B: 0x2B} }),
		},
		{
			name: "one highlight colour gives a single-colour glow",
			json: `{"promptHighlightColour": "#00C853"}`,
			want: with(func(s *settings.Settings) {
				green := settings.Colour{R: 0x00, G: 0xC8, B: 0x53}
				s.PromptHighlight = settings.Glow{Edge: green, Fade: green}
			}),
		},
		{
			name: "a pair of highlight colours fades from the first to the second",
			json: `{"screenHighlightColour": ["#FFFFFF", "#000080"]}`,
			want: with(func(s *settings.Settings) {
				s.ScreenHighlight = settings.Glow{Edge: settings.Colour{R: 0xFF, G: 0xFF, B: 0xFF}, Fade: settings.Colour{R: 0x00, G: 0x00, B: 0x80}}
			}),
		},
		{
			name: "malformed colours fall back, each on its own",
			json: `{"promptColour": "navy", "promptHighlightColour": "#12345", "screenHighlightColour": ["#FFFFFF"], "relayLog": true}`,
			want: with(func(s *settings.Settings) { s.RelayLog = true }),
		},
		{
			name: "a pair with one bad colour falls back",
			json: `{"screenHighlightColour": ["#FFFFFF", "#GG0000"]}`,
			want: with(unchanged),
		},
		{
			name: "highlight delays: 0 is at once, -1 is off",
			json: `{"promptHighlightAfterMs": 0, "screenHighlightAfterMs": -1}`,
			want: with(func(s *settings.Settings) { s.PromptHighlightAfterMs, s.ScreenHighlightAfterMs = 0, -1 }),
		},
		{
			name: "highlight delays below -1 or not whole numbers fall back",
			json: `{"promptHighlightAfterMs": -2, "screenHighlightAfterMs": 2.5}`,
			want: with(unchanged),
		},
		{
			name: "follow delay: whole milliseconds, -1 is off",
			json: `{"promptFollowAfterMs": -1}`,
			want: with(func(s *settings.Settings) { s.PromptFollowAfterMs = -1 }),
		},
		{
			name: "follow delay below -1 or not a whole number falls back",
			json: `{"promptFollowAfterMs": 0.5}`,
			want: with(unchanged),
		},
		{
			name: "the update check can be turned off",
			json: `{"checkForUpdates": false}`,
			want: with(func(s *settings.Settings) { s.CheckForUpdates = false }),
		},
		{
			name: "a check setting that is not true or false falls back",
			json: `{"checkForUpdates": "no"}`,
			want: with(unchanged),
		},
		{
			name: "three colours is not a pair",
			json: `{"promptHighlightColour": ["#FFFFFF", "#000000", "#FF0000"]}`,
			want: with(unchanged),
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, []byte(c.json), 0o600); err != nil {
				t.Fatal(err)
			}
			if got := settings.Load(path); got != c.want {
				t.Fatalf("got  %+v\nwant %+v", got, c.want)
			}
		})
	}
}
