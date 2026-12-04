// Package relaylog writes the Relay's optional diagnostic log.
//
// It writes only what a session.Line or session.Event holds (command names,
// scdaemon keywords and timings, ADR-0003), in the same format as the
// session test fixtures, so a recording can be turned into a fixture by
// checking its "=>" lines by hand. Every failure is swallowed: the log must
// never affect the relay.
package relaylog

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/session"
)

// MaxSize is the size at which the log is moved to relay.log.old and
// started afresh, so at most about twice this is ever kept.
const MaxSize = 1 << 20

// Log is an open diagnostic log. A nil *Log discards everything.
type Log struct {
	mu   sync.Mutex
	path string
	f    *os.File
	size int64
}

// Open opens (or creates) relay.log in dir. It returns nil if it cannot.
func Open(dir string) *Log {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil
	}
	l := &Log{path: filepath.Join(dir, "relay.log")}
	if !l.reopen() {
		return nil
	}
	return l
}

func (l *Log) reopen() bool {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return false
	}
	l.f, l.size = f, info.Size()
	return true
}

// Comment writes a "# …" line (fixtures ignore these).
func (l *Log) Comment(format string, args ...any) {
	l.write("# " + fmt.Sprintf(format, args...))
}

// Record writes the lines and events from one Feed call.
func (l *Log) Record(lines []session.Line, events []session.Event) {
	if l == nil || (len(lines) == 0 && len(events) == 0) {
		return
	}
	for _, ln := range lines {
		text := stamp(ln.At) + " " + ln.From.String() + " " + ln.Verb
		if ln.Keyword != "" {
			text += " " + ln.Keyword
		}
		if ln.From == session.FromScdaemon {
			text += fmt.Sprintf(" +%dms", ln.SinceAgent.Milliseconds())
		}
		l.write(text)
	}
	for _, e := range events {
		verb := "started"
		if e.Type == session.TouchWaitEnded {
			verb = "ended"
		}
		l.write("=> " + verb + " " + string(e.Kind))
	}
}

// Close closes the log.
func (l *Log) Close() {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f != nil {
		l.f.Close()
		l.f = nil
	}
}

func (l *Log) write(text string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return
	}
	b := []byte(text + "\n")
	if l.size+int64(len(b)) > MaxSize {
		l.f.Close()
		os.Rename(l.path, l.path+".old")
		if !l.reopen() {
			l.f = nil
			return
		}
	}
	n, _ := l.f.Write(b)
	l.size += int64(n)
}

func stamp(t time.Time) string { return t.Format("15:04:05.000") }
