package session_test

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/session"
)

// step is one Assuan line from a fixture, with the events expected from it.
type step struct {
	at   time.Time
	from session.Direction
	line string
	want []string // "started sign", "ended authenticate", …
}

func loadFixture(t *testing.T, name string) []step {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	var steps []step
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		text := sc.Text()
		switch {
		case text == "" || strings.HasPrefix(text, "#"):
		case strings.HasPrefix(text, "=> "):
			last := &steps[len(steps)-1]
			last.want = append(last.want, strings.TrimPrefix(text, "=> "))
		default:
			stamp, rest, _ := strings.Cut(text, " ")
			who, line, _ := strings.Cut(rest, " ")
			at, err := time.Parse("15:04:05.000", stamp)
			if err != nil {
				t.Fatalf("%s: bad time in %q", name, text)
			}
			from := session.FromAgent
			if who == "scd" {
				from = session.FromScdaemon
			}
			steps = append(steps, step{at: at, from: from, line: line})
		}
	}
	return steps
}

func describe(e session.Event) string {
	verb := "started"
	if e.Type == session.TouchWaitEnded {
		verb = "ended"
	}
	return fmt.Sprintf("%s %s @%s", verb, e.Kind, e.At.Format("15:04:05.000"))
}

// replay feeds every fixture line through a fresh Session and returns the
// events it emitted, alongside the events the fixture expects.
func replay(t *testing.T, steps []step) (got, want []string) {
	t.Helper()
	s := session.New()
	for _, st := range steps {
		for _, w := range st.want {
			want = append(want, w+" @"+st.at.Format("15:04:05.000"))
		}
		_, events := s.Feed(st.from, st.at, []byte(st.line+"\n"))
		for _, e := range events {
			got = append(got, describe(e))
		}
	}
	return got, want
}

// fixtures lists every transcript: hand-written ones rebuilt from the
// prototype captures (plus two synthetic cases), and every file recorded
// through the real Relay.
var fixtures = func() []string {
	names := []string{
		"sign-with-pin.txt",
		"wrong-pin.txt",
		"cancel-pinentry.txt",
		"pin-cached.txt",
		"ssh-wsl.txt",
		"ssh-win32-openssh.txt",
		"queued-concurrent.txt",
		"synthetic-decrypt.txt",
		"synthetic-no-pin.txt",
	}
	recorded, _ := filepath.Glob(filepath.Join("testdata", "recorded", "*.txt"))
	for _, r := range recorded {
		names = append(names, filepath.Join("recorded", filepath.Base(r)))
	}
	return names
}()

func TestRecordedFixturesExist(t *testing.T) {
	if len(fixtures) < 16 {
		t.Fatalf("expected the 7 recorded fixtures alongside the 9 hand-written ones, found %d in all", len(fixtures))
	}
}

// chunk is one call to Feed.
type chunk struct {
	at    time.Time
	from  session.Direction
	bytes []byte
}

// feedAll runs chunks through a fresh Session, checks Feed never alters its
// input, and returns the events.
func feedAll(t *testing.T, chunks []chunk) []string {
	t.Helper()
	s := session.New()
	var got []string
	for _, c := range chunks {
		before := slices.Clone(c.bytes)
		_, events := s.Feed(c.from, c.at, c.bytes)
		if !slices.Equal(before, c.bytes) {
			t.Fatalf("Feed modified its input: %q became %q", before, c.bytes)
		}
		for _, e := range events {
			got = append(got, describe(e))
		}
	}
	return got
}

// chunkings returns the same fixture cut into Feed calls in different ways.
func chunkings(steps []step) map[string][]chunk {
	out := map[string][]chunk{}
	for size := 1; size <= 9; size++ {
		var cs []chunk
		for _, st := range steps {
			b := []byte(st.line + "\n")
			for len(b) > 0 {
				n := min(size, len(b))
				cs = append(cs, chunk{st.at, st.from, b[:n]})
				b = b[n:]
			}
		}
		out[fmt.Sprintf("%d bytes at a time", size)] = cs
	}

	var crlf []chunk
	for _, st := range steps {
		crlf = append(crlf, chunk{st.at, st.from, []byte(st.line + "\r\n")})
	}
	out["CRLF line endings"] = crlf

	// Consecutive lines from the same side read at the same moment arrive in
	// one read.
	var merged []chunk
	for _, st := range steps {
		b := []byte(st.line + "\n")
		if n := len(merged); n > 0 && merged[n-1].from == st.from && merged[n-1].at.Equal(st.at) {
			merged[n-1].bytes = append(merged[n-1].bytes, b...)
			continue
		}
		merged = append(merged, chunk{st.at, st.from, b})
	}
	out["same-moment lines merged"] = merged
	return out
}

func TestEveryChunkingGivesTheSameEvents(t *testing.T) {
	for _, name := range fixtures {
		steps := loadFixture(t, name)
		_, want := replay(t, steps)
		for how, cs := range chunkings(steps) {
			t.Run(name+"/"+how, func(t *testing.T) {
				if got := feedAll(t, cs); !slices.Equal(got, want) {
					t.Fatalf("events:\n got  %q\n want %q", got, want)
				}
			})
		}
	}
}

func TestSecretsAreNeverKept(t *testing.T) {
	at := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	stream := []chunk{
		{at, session.FromAgent, []byte("SETDATA 3021SECRETHASH\n")},
		{at, session.FromAgent, []byte("PKSIGN --hash=sha256 OPENPGP.1SECRET\n")},
		{at, session.FromScdaemon, []byte("INQUIRE NEEDPIN ||Please enter the PIN SECRET\n")},
		{at, session.FromAgent, []byte("D 123456SECRETPIN\n")},
		{at, session.FromAgent, []byte("END\n")},
		{at, session.FromScdaemon, []byte("S PINCACHE_PUT OPENPGP.1 SECRETPIN\n")},
		{at, session.FromScdaemon, []byte("D SECRETSIGNATURE\n")},
		{at, session.FromScdaemon, []byte("# SECRETCOMMENT\n")},
		{at, session.FromAgent, []byte(strings.Repeat("SECRET", 20) + " tail\n")},
		{at, session.FromScdaemon, []byte("S " + strings.Repeat("SECRET", 20) + "\n")},
		{at, session.FromScdaemon, []byte("OK\n")},
	}
	s := session.New()
	for _, c := range stream {
		lines, events := s.Feed(c.from, c.at, c.bytes)
		for _, kept := range []string{fmt.Sprintf("%+v", lines), fmt.Sprintf("%+v", events)} {
			if strings.Contains(kept, "SECRET") {
				t.Fatalf("secret kept after %q: %s", c.bytes, kept)
			}
		}
	}
}

func TestLinesKeepVerbAndScdaemonKeywordOnly(t *testing.T) {
	t0 := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		from  session.Direction
		at    time.Duration
		bytes string
		want  []session.Line
	}{
		{"agent command, arguments dropped", session.FromAgent, 0, "PKSIGN --hash=sha256 OPENPGP.1\n",
			[]session.Line{{At: t0, From: session.FromAgent, Verb: "PKSIGN"}}},
		{"scdaemon INQUIRE keeps its keyword", session.FromScdaemon, 3 * time.Millisecond, "INQUIRE NEEDPIN ||prompt\n",
			[]session.Line{{At: t0.Add(3 * time.Millisecond), From: session.FromScdaemon, Verb: "INQUIRE", Keyword: "NEEDPIN", SinceAgent: 3 * time.Millisecond}}},
		{"scdaemon S keeps its keyword", session.FromScdaemon, 57 * time.Millisecond, "S PINCACHE_PUT x y\n",
			[]session.Line{{At: t0.Add(57 * time.Millisecond), From: session.FromScdaemon, Verb: "S", Keyword: "PINCACHE_PUT", SinceAgent: 57 * time.Millisecond}}},
		{"agent INQUIRE-like line gets no keyword", session.FromAgent, 0, "S NOTAKEYWORD\n",
			[]session.Line{{At: t0, From: session.FromAgent, Verb: "S"}}},
		{"empty line is ignored", session.FromAgent, 0, "\n", nil},
		{"over-long first word is ignored", session.FromAgent, 0, strings.Repeat("A", 40) + "\n", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := session.New()
			s.Feed(session.FromAgent, t0, []byte("RESTART\n")) // sets the agent clock
			lines, _ := s.Feed(c.from, t0.Add(c.at), []byte(c.bytes))
			if !slices.Equal(lines, c.want) {
				t.Fatalf("got %+v\nwant %+v", lines, c.want)
			}
		})
	}
}

func TestFixtures(t *testing.T) {
	for _, name := range fixtures {
		t.Run(name, func(t *testing.T) {
			got, want := replay(t, loadFixture(t, name))
			if !slices.Equal(got, want) {
				t.Fatalf("events:\n got  %q\n want %q", got, want)
			}
		})
	}
}
