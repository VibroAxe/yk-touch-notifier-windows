// yktn-relay is the Relay: gpg-agent starts it in place of scdaemon (via
// scdaemon-program in gpg-agent.conf). It starts the real scdaemon and passes
// every byte between them unchanged.
//
// This file is deliberately thin wiring; the decisions live in internal/.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/channel"
	"github.com/vibroaxe/yk-touch-notifier-windows/internal/launch"
	"github.com/vibroaxe/yk-touch-notifier-windows/internal/relaylog"
	"github.com/vibroaxe/yk-touch-notifier-windows/internal/session"
	"github.com/vibroaxe/yk-touch-notifier-windows/internal/settings"
)

// version is set at release build time (-ldflags "-X main.version=v1.2.3").
var version = "dev"

// versionFlag makes the Relay print its version and exit without starting
// scdaemon. The installer uses it to check Windows will run the Relay before
// pointing gpg-agent at it. It is not an scdaemon option, so gpg-agent never
// passes it.
const versionFlag = "--yktn-version"

func main() {
	if len(os.Args) == 2 && os.Args[1] == versionFlag {
		fmt.Println("yktn-relay", version)
		return
	}
	os.Exit(run())
}

func run() int {
	cfg := settings.Load(settingsPath())

	scdaemon, err := launch.ScdaemonPath(gnupgInstallDir(), fileExists)
	if err != nil {
		fmt.Fprintln(os.Stderr, "yktn-relay:", err)
		return 2
	}

	cmd := exec.Command(scdaemon, launch.ScdaemonArgs(os.Args[1:], cfg.ScdaemonMode)...)
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}

	toScd, err := cmd.StdinPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "yktn-relay:", err)
		return 2
	}
	fromScd, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Fprintln(os.Stderr, "yktn-relay:", err)
		return 2
	}
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "yktn-relay: starting scdaemon:", err)
		return 2
	}

	var log *relaylog.Log
	if cfg.RelayLog {
		log = relaylog.Open(logDir())
		log.Comment("relay started %s; scdaemon %s %s", time.Now().Format(time.RFC3339), scdaemon, strings.Join(cmd.Args[1:], " "))
	}
	obs := newObserver(log, notifierSender())

	// gpg-agent -> scdaemon. When gpg-agent closes our stdin, close
	// scdaemon's so it sees end of input and shuts down.
	go func() {
		pump(session.FromAgent, os.Stdin, toScd, obs)
		toScd.Close()
	}()

	// scdaemon -> gpg-agent, until scdaemon closes its output. All reads must
	// finish before Wait, which closes the pipe.
	pump(session.FromScdaemon, fromScd, os.Stdout, obs)
	obs.close()
	log.Close()

	err = cmd.Wait()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "yktn-relay:", err)
		return 2
	}
	return 0
}

// pump copies src to dst unchanged. Each chunk is timestamped and observed
// before it is forwarded, so a reply can never be seen ahead of its request.
func pump(from session.Direction, src io.Reader, dst io.Writer, obs *observer) {
	buf := make([]byte, 32*1024)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			obs.observe(from, time.Now(), buf[:n])
			if _, werr := dst.Write(buf[:n]); werr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// record is what one Feed call produced.
type record struct {
	lines  []session.Line
	events []session.Event
}

// observer feeds the Session and queues what it saw, in the order it saw
// it, for a separate goroutine to log and send to the Notifier. The pumps
// never wait on I/O: if the queue is full, the record is dropped.
type observer struct {
	mu     sync.Mutex
	sess   *session.Session
	out    chan record
	done   chan struct{}
	closed bool
}

func newObserver(log *relaylog.Log, notifier *channel.Sender) *observer {
	o := &observer{sess: session.New(), out: make(chan record, 1024), done: make(chan struct{})}
	go func() {
		touchWait := false
		for r := range o.out {
			log.Record(r.lines, r.events)
			for _, e := range r.events {
				touchWait = e.Type == session.TouchWaitStarted
				notifier.Send(channel.Message{Started: touchWait, Kind: e.Kind})
			}
		}
		// If scdaemon or gpg-agent went away mid Touch Wait, say it ended so
		// no Touch Prompt is left behind.
		if touchWait {
			notifier.Send(channel.Message{Started: false})
		}
		notifier.Close()
		close(o.done)
	}()
	return o
}

func (o *observer) observe(from session.Direction, at time.Time, chunk []byte) {
	o.mu.Lock()
	defer o.mu.Unlock()
	lines, events := o.sess.Feed(from, at, chunk)
	if o.closed || (len(lines) == 0 && len(events) == 0) {
		return
	}
	select {
	case o.out <- record{lines, events}:
	default:
	}
}

// close stops the queue and waits for what is in it to be written.
func (o *observer) close() {
	o.mu.Lock()
	o.closed = true // the agent pump may still be running
	close(o.out)
	o.mu.Unlock()
	<-o.done
}

// notifierSender returns the Event Channel sender for this user, or a sender
// to a pipe nobody can own if the user's SID cannot be read.
func notifierSender() *channel.Sender {
	sid, err := channel.CurrentUserSID()
	if err != nil {
		return channel.NewSender(`\\.\pipe\yk-touch-notifier-windows-unavailable`)
	}
	return channel.NewSender(channel.PipeName(sid))
}

func logDir() string {
	dir, err := os.UserCacheDir() // %LOCALAPPDATA% on Windows
	if err != nil {
		return os.TempDir()
	}
	return filepath.Join(dir, "yk-touch-notifier-windows")
}

func settingsPath() string {
	dir, err := os.UserConfigDir() // %APPDATA% on Windows
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "yk-touch-notifier-windows", "settings.json")
}

// gnupgInstallDir returns GnuPG's "Install Directory" from the registry, or ""
// if it is not there.
func gnupgInstallDir() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\GnuPG`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	dir, _, err := k.GetStringValue("Install Directory")
	if err != nil {
		return ""
	}
	return dir
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
