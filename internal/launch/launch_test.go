package launch_test

import (
	"slices"
	"testing"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/launch"
	"github.com/vibroaxe/yk-touch-notifier-windows/internal/settings"
)

func TestScdaemonArgs(t *testing.T) {
	cases := []struct {
		name string
		args []string
		mode settings.Mode
		want []string
	}{
		{"server mode swaps multi-server for server", []string{"--multi-server"}, settings.ModeServer, []string{"--server"}},
		{"multi-server mode passes it through", []string{"--multi-server"}, settings.ModeMultiServer, []string{"--multi-server"}},
		{"other arguments untouched and in order", []string{"--homedir", `C:\Users\x\gnupg`, "--multi-server", "--debug-level=basic"}, settings.ModeServer, []string{"--homedir", `C:\Users\x\gnupg`, "--server", "--debug-level=basic"}},
		{"no arguments", nil, settings.ModeServer, []string{}},
		{"lookalike arguments are not rewritten", []string{"--multi-server=yes", "--multi-servers"}, settings.ModeServer, []string{"--multi-server=yes", "--multi-servers"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := launch.ScdaemonArgs(c.args, c.mode)
			if !slices.Equal(got, c.want) {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestScdaemonPath(t *testing.T) {
	const fallback = `C:\Program Files\GnuPG\bin\scdaemon.exe`
	cases := []struct {
		name       string
		installDir string // "" when the registry value is absent
		onDisk     []string
		want       string
		wantErr    bool
	}{
		{
			name:       "registry value as Gpg4win writes it",
			installDir: `C:\Program Files\Gpg4win\..\GnuPG`,
			onDisk:     []string{fallback},
			want:       fallback,
		},
		{
			name:       "GnuPG installed somewhere else",
			installDir: `D:\Tools\GnuPG`,
			onDisk:     []string{`D:\Tools\GnuPG\bin\scdaemon.exe`, fallback},
			want:       `D:\Tools\GnuPG\bin\scdaemon.exe`,
		},
		{
			name:   "registry value absent uses the default location",
			onDisk: []string{fallback},
			want:   fallback,
		},
		{
			name:       "registry points nowhere uses the default location",
			installDir: `D:\Gone\GnuPG`,
			onDisk:     []string{fallback},
			want:       fallback,
		},
		{
			name:       "scdaemon nowhere is an error",
			installDir: `D:\Gone\GnuPG`,
			wantErr:    true,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			exists := func(p string) bool { return slices.Contains(c.onDisk, p) }
			got, err := launch.ScdaemonPath(c.installDir, exists)
			if c.wantErr {
				if err == nil {
					t.Fatalf("want an error, got path %q", got)
				}
				return
			}
			if err != nil || got != c.want {
				t.Fatalf("got %q, %v; want %q", got, err, c.want)
			}
		})
	}
}

func TestScdaemonArgsDoesNotModifyItsInput(t *testing.T) {
	in := []string{"--multi-server"}
	launch.ScdaemonArgs(in, settings.ModeServer)
	if in[0] != "--multi-server" {
		t.Fatalf("input slice was modified: %q", in)
	}
}
