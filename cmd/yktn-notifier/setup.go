package main

// Setup actions: what the MSI runs around installing and removing files
// (from a copy of this program in its Binary table, so they never depend on
// which version is installed), and what the tray's "Enable in GnuPG…" uses.
//
//	yktn-notifier.exe --yktn-setup prepare    <path to yktn-relay.exe>
//	yktn-notifier.exe --yktn-setup connect    <path to yktn-relay.exe>
//	yktn-notifier.exe --yktn-setup disconnect <path to yktn-relay.exe>
//
// Each appends what it did to setup.log in the log folder and exits 0, or
// 1 on failure. The gpg-agent.conf rules live in internal/agentconf.

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/agentconf"
)

const setupFlag = "--yktn-setup"

const (
	relayExe    = "yktn-relay.exe"
	notifierExe = "yktn-notifier.exe"
	quitGrace   = 5 * time.Second
)

var errNoGnuPG = errors.New("GnuPG was not found (no gpgconf.exe)")

// setup runs one setup action and returns the process's exit code.
func setup(args []string) int {
	if len(args) != 2 {
		setupLog("usage: %s prepare|connect|disconnect <path to %s>; got %q", setupFlag, relayExe, args)
		return 2
	}
	action, relay := args[0], args[1]
	setupLog("%s %s (setup from %s)", action, relay, version)
	var err error
	switch action {
	case "prepare":
		err = prepare(relay)
	case "connect":
		_, err = connect(relay)
	case "disconnect":
		err = disconnect(relay)
	default:
		err = fmt.Errorf("unknown action %q", action)
	}
	if err != nil {
		setupLog("failed: %v", err)
		return 1
	}
	setupLog("done")
	return 0
}

// prepare makes the installed programs replaceable: running Notifiers are
// asked to quit (and ended if they have not after a few seconds), and if
// the Relay at relay is running, GnuPG is restarted so it lets go of it.
func prepare(relay string) error {
	quitNotifiers()
	var running []uint32
	for _, p := range processes(relayExe) {
		if p.path == "" || agentconf.SamePath(p.path, relay) {
			running = append(running, p.pid)
		}
	}
	if len(running) == 0 {
		return nil
	}
	gpgconf, err := findGpgConf()
	if err != nil {
		return err
	}
	setupLog("the Relay is running; restarting GnuPG so it can be replaced")
	err = restartGnuPG(gpgconf)
	endProcesses(running, quitGrace)
	return err
}

// connect makes gpg-agent use the Relay at relay. If gpg-agent.conf already
// uses it and no other scdaemon-program line is active, nothing is changed
// and GnuPG is not restarted.
func connect(relay string) (changed bool, err error) {
	gpgconf, err := findGpgConf()
	if err != nil {
		return false, err
	}
	conf, err := agentConfPath(gpgconf)
	if err != nil {
		return false, err
	}
	text, err := readConf(conf)
	if err != nil {
		return false, err
	}
	out, changed := agentconf.Connect(text, relay)
	if !changed {
		setupLog("%s already uses %s; nothing changed", conf, relay)
		return false, nil
	}
	if err := writeConf(conf, out); err != nil {
		return false, err
	}
	setupLog("%s now has: %s", conf, agentconf.Line(relay))
	return true, restartGnuPG(gpgconf)
}

// disconnect takes the line for the Relay at relay out of gpg-agent.conf,
// turns back on any line connect turned into a comment, and restarts GnuPG
// if anything changed. With no GnuPG or no file there is nothing to undo.
func disconnect(relay string) error {
	gpgconf, err := findGpgConf()
	if errors.Is(err, errNoGnuPG) {
		setupLog("GnuPG is not installed; nothing to undo")
		return nil
	} else if err != nil {
		return err
	}
	conf, err := agentConfPath(gpgconf)
	if err != nil {
		return err
	}
	text, err := readConf(conf)
	if err != nil {
		return err
	}
	out, changed := agentconf.Disconnect(text, relay)
	if !changed {
		setupLog("%s has no line for %s; nothing changed", conf, relay)
		return nil
	}
	if err := writeConf(conf, out); err != nil {
		return err
	}
	setupLog("removed %s from %s", agentconf.Line(relay), conf)
	return restartGnuPG(gpgconf)
}

func readConf(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	return agentconf.Decode(data)
}

// writeConf replaces the file's contents in place, so its permissions and
// anything else about it stay as they were.
func writeConf(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o600)
}

// findGpgConf finds gpgconf.exe: where the registry says GnuPG is, then the
// usual folders, then PATH.
func findGpgConf() (string, error) {
	var dirs []string
	for _, key := range []string{`SOFTWARE\GnuPG`, `SOFTWARE\WOW6432Node\GnuPG`} {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, key, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		if d, _, err := k.GetStringValue("Install Directory"); err == nil && d != "" {
			dirs = append(dirs, filepath.Join(d, "bin"))
		}
		k.Close()
	}
	dirs = append(dirs, `C:\Program Files\GnuPG\bin`, `C:\Program Files (x86)\GnuPG\bin`)
	for _, d := range dirs {
		p := filepath.Join(d, "gpgconf.exe")
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p, nil
		}
	}
	if p, err := exec.LookPath("gpgconf.exe"); err == nil {
		return p, nil
	}
	return "", errNoGnuPG
}

func runGpgConf(gpgconf string, args ...string) (string, error) {
	cmd := exec.Command(gpgconf, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("gpgconf %s: %w", strings.Join(args, " "), err)
	}
	return string(out), nil
}

// agentConfPath is the gpg-agent.conf gpg-agent reads (honouring GNUPGHOME).
func agentConfPath(gpgconf string) (string, error) {
	out, err := runGpgConf(gpgconf, "--list-dirs", "homedir")
	if err != nil {
		return "", err
	}
	home := strings.TrimSpace(strings.SplitN(out, "\n", 2)[0])
	if home == "" {
		return "", errors.New("gpgconf did not report the GnuPG home directory")
	}
	if u, err := url.PathUnescape(home); err == nil {
		home = u
	}
	return filepath.Join(home, "gpg-agent.conf"), nil
}

// restartGnuPG stops GnuPG's daemons; gpg-agent starts again, reading
// gpg-agent.conf afresh, when next needed.
func restartGnuPG(gpgconf string) error {
	_, err := runGpgConf(gpgconf, "--kill", "all")
	time.Sleep(500 * time.Millisecond)
	if err == nil {
		setupLog("restarted GnuPG (gpgconf --kill all)")
	}
	return err
}

// quitNotifiers asks every other running Notifier to quit, through its tray
// window, and ends any still running after quitGrace. Notifiers before
// v1.1.0 do not quit when asked, so they are always ended.
func quitNotifiers() {
	running := processes(notifierExe)
	if len(running) == 0 {
		return
	}
	self := windows.GetCurrentProcessId()
	class := utf16("yktn-tray")
	var h uintptr
	for {
		h, _, _ = procFindWindowExW.Call(0, h, uintptr(unsafe.Pointer(class)), 0)
		if h == 0 {
			break
		}
		var pid uint32
		procGetWindowThreadProcessId.Call(h, uintptr(unsafe.Pointer(&pid)))
		if pid != self {
			procPostMessageW.Call(h, wmClose, 0, 0)
		}
	}
	var pids []uint32
	for _, p := range running {
		setupLog("asking the Notifier to quit: %d %s", p.pid, p.path)
		pids = append(pids, p.pid)
	}
	endProcesses(pids, quitGrace)
}

type process struct {
	pid  uint32
	path string // "" if Windows would not say
}

// processes lists running programs called name, other than this one.
func processes(name string) []process {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	self := windows.GetCurrentProcessId()
	var out []process
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if e.ProcessID == self || !strings.EqualFold(windows.UTF16ToString(e.ExeFile[:]), name) {
			continue
		}
		out = append(out, process{e.ProcessID, processPath(e.ProcessID)})
	}
	return out
}

func processPath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

// endProcesses waits until grace has passed for the processes to exit, and
// ends any that have not. One this user cannot open is left alone.
func endProcesses(pids []uint32, grace time.Duration) {
	deadline := time.Now().Add(grace)
	for _, pid := range pids {
		h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_TERMINATE, false, pid)
		if err != nil {
			continue // gone already, or not ours
		}
		left := time.Until(deadline)
		if left < 0 {
			left = 0
		}
		if ev, _ := windows.WaitForSingleObject(h, uint32(left/time.Millisecond)); ev != windows.WAIT_OBJECT_0 {
			setupLog("process %d did not stop; ending it", pid)
			windows.TerminateProcess(h, 1)
			windows.WaitForSingleObject(h, 2000)
		}
		windows.CloseHandle(h)
	}
}

func setupLog(format string, a ...any) {
	os.MkdirAll(logDir(), 0o700)
	f, err := os.OpenFile(filepath.Join(logDir(), "setup.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s  %s\r\n", time.Now().Format(time.RFC3339), fmt.Sprintf(format, a...))
}

// The tray's "Enable in GnuPG…".

// companionRelay is the Relay next to this Notifier, or "" if there is none
// (a development build run from the source tree, say).
func companionRelay() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	p := filepath.Join(filepath.Dir(exe), relayExe)
	if fi, err := os.Stat(p); err != nil || fi.IsDir() {
		return ""
	}
	return p
}

var trayConfPath string // found on first use; gpgconf is not asked again

// canConnect says whether to offer "Enable in GnuPG…": there is a Relay
// next to this Notifier, GnuPG is installed, and gpg-agent.conf does not
// already use that Relay and nothing else.
func canConnect() bool {
	relay := companionRelay()
	if relay == "" {
		return false
	}
	if trayConfPath == "" {
		gpgconf, err := findGpgConf()
		if err != nil {
			return false
		}
		if trayConfPath, err = agentConfPath(gpgconf); err != nil {
			return false
		}
	}
	text, err := readConf(trayConfPath)
	return err == nil && !agentconf.Check(text, relay).Connected()
}

// offerConnect asks, then connects gpg-agent to the Relay next to this
// Notifier.
func offerConnect() {
	relay := companionRelay()
	if relay == "" {
		return
	}
	text := "Touch Prompts need gpg-agent to use the Relay. This adds this line to gpg-agent.conf, " +
		"turning any other scdaemon-program line into a comment:\n\n" + agentconf.Line(relay) +
		"\n\nGnuPG is then restarted (gpgconf --kill all), which cancels a card operation in progress.\n\nEnable now?"
	answer, _, _ := procMessageBoxW.Call(trayHwnd, uintptr(unsafe.Pointer(utf16(text))),
		uintptr(unsafe.Pointer(utf16("Enable in GnuPG?"))), mbYesNo|mbIconQuestion|mbSetForeground)
	if answer != idYes {
		return
	}
	setupLog("connect %s (from the tray, %s)", relay, version)
	if _, err := connect(relay); err != nil {
		setupLog("failed: %v", err)
		complain("Could not enable Touch Prompts in GnuPG:\n" + err.Error())
		return
	}
	setupLog("done")
	showBalloon("Enabled in GnuPG", "gpg-agent now uses the Relay, so card operations will show Touch Prompts.", false, balloonNone)
}
