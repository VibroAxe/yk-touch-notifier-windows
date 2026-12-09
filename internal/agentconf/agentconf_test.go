package agentconf_test

import (
	"testing"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/agentconf"
)

const relay = `C:\Users\me\AppData\Local\Programs\yk-touch-notifier-windows\yktn-relay.exe`
const line = "scdaemon-program C:/Users/me/AppData/Local/Programs/yk-touch-notifier-windows/yktn-relay.exe"

func TestLine(t *testing.T) {
	if got := agentconf.Line(relay); got != line {
		t.Fatalf("Line = %q, want %q", got, line)
	}
}

func TestSamePath(t *testing.T) {
	for _, p := range []string{
		relay,
		"c:/users/ME/appdata/local/programs/yk-touch-notifier-windows/YKTN-RELAY.EXE",
		` "` + relay + `" `,
		relay + `\`,
	} {
		if !agentconf.SamePath(p, relay) {
			t.Errorf("SamePath(%q) = false", p)
		}
	}
	if agentconf.SamePath(`C:\other\yktn-relay.exe`, relay) {
		t.Error("different folders compared equal")
	}
}

func TestDecode(t *testing.T) {
	if _, err := agentconf.Decode([]byte{0xff, 0xfe, 'a'}); err != agentconf.ErrNotUTF8 {
		t.Fatalf("Decode(UTF-16) err = %v, want ErrNotUTF8", err)
	}
	bom := "\ufeffenable-ssh-support\r\n"
	if got, err := agentconf.Decode([]byte(bom)); err != nil || got != bom {
		t.Fatalf("Decode kept %q, %v; want %q", got, err, bom)
	}
}

func TestConnect(t *testing.T) {
	p := agentconf.DisabledPrefix
	cases := map[string]struct{ in, want string }{
		"empty file":              {"", line + "\r\n"},
		"CRLF file":               {"enable-ssh-support\r\n", "enable-ssh-support\r\n" + line + "\r\n"},
		"LF file":                 {"enable-ssh-support\n", "enable-ssh-support\n" + line + "\n"},
		"last line has no ending": {"enable-ssh-support", "enable-ssh-support\r\n" + line},
		"another Relay is turned off": {
			"scdaemon-program C:/old/scdproxy.exe\r\nenable-ssh-support\r\n",
			p + "scdaemon-program C:/old/scdproxy.exe\r\nenable-ssh-support\r\n" + line + "\r\n",
		},
		"ours stays, another is turned off": {
			line + "\nscdaemon-program C:/old/x.exe  \n",
			line + "\n" + p + "scdaemon-program C:/old/x.exe  \n",
		},
		"an already disabled line is left alone": {
			p + "scdaemon-program C:/old/x.exe\r\n",
			p + "scdaemon-program C:/old/x.exe\r\n" + line + "\r\n",
		},
	}
	for name, c := range cases {
		got, changed := agentconf.Connect(c.in, relay)
		if got != c.want || !changed {
			t.Errorf("%s: Connect = %q, %v; want %q, true", name, got, changed, c.want)
		}
		if !agentconf.Check(got, relay).Connected() {
			t.Errorf("%s: not connected after Connect: %q", name, got)
		}
	}
}

func TestConnectedIsLeftAlone(t *testing.T) {
	for _, in := range []string{
		line + "\r\n",
		"# comment\n  scdaemon-program  " + relay + "  \nenable-ssh-support",
		"enable-ssh-support\r\nscdaemon-program " + relay, // last line, no ending
	} {
		if !agentconf.Check(in, relay).Connected() {
			t.Errorf("Check(%q) not connected", in)
		}
		if got, changed := agentconf.Connect(in, relay); changed || got != in {
			t.Errorf("Connect changed an already connected file: %q -> %q", in, got)
		}
	}
}

func TestCheck(t *testing.T) {
	in := line + "\r\nscdaemon-program C:/a.exe\r\n# scdaemon-program C:/b.exe\r\n"
	if s := agentconf.Check(in, relay); s.Ours != 1 || s.Others != 1 || s.Connected() {
		t.Fatalf("Check = %+v, connected %v; want 1 ours, 1 other, not connected", s, s.Connected())
	}
}

// Disconnect undoes Connect exactly, whatever the file looked like.
func TestDisconnectRestoresTheFile(t *testing.T) {
	for _, in := range []string{
		"",
		"enable-ssh-support\r\n",
		"enable-ssh-support\n",
		"enable-ssh-support",
		"\ufeffscdaemon-program C:/old/scdproxy.exe\r\nenable-ssh-support\r\n",
		"a\nscdaemon-program C:/old/x.exe",
	} {
		connected, _ := agentconf.Connect(in, relay)
		got, changed := agentconf.Disconnect(connected, relay)
		if got != in || !changed {
			t.Errorf("Disconnect(Connect(%q)) = %q, %v; want the original, true", in, got, changed)
		}
	}
}

func TestDisconnectWithoutOurLine(t *testing.T) {
	in := "scdaemon-program C:/other.exe\r\n"
	if got, changed := agentconf.Disconnect(in, relay); changed || got != in {
		t.Fatalf("Disconnect = %q, %v; want unchanged", got, changed)
	}
}
