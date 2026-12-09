package main

// The update check: at start, a release build asks GitHub for the latest
// release and, if it is newer and not skipped, says so from the Tray. The
// user's Update downloads the release's MSI, checks it against the release's
// SHA256SUMS.txt and runs it silently with msiexec (CONNECTNOW=1); the MSI
// stops this Notifier, replaces both programs and starts the new Notifier.
// The next start reports how it went.

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/update"
)

// version is set at release build time (-ldflags "-X main.version=v1.2.3").
var version = "dev"

const (
	checkTimeout    = 15 * time.Second
	downloadTimeout = 5 * time.Minute
	maxReply        = 1 << 20  // GitHub's reply about a release
	maxDownload     = 64 << 20 // a release MSI is about 12 MB
	staleDownloads  = 10 * time.Minute
	downloadPrefix  = "yktn-update-"
)

// What a balloon click does.
const (
	balloonNone = iota
	balloonOffer
	balloonLog
)

// Update state. available, updating and balloon are touched only on the
// main thread; posted carries a message from a goroutine to it.
var (
	available *update.Release // a release on offer, until acted on
	updating  bool
	checking  bool // a check from the menu is under way
	balloon   int

	postedMu sync.Mutex
	posted   struct {
		release *update.Release
		manual  bool   // release came from a check from the menu
		checked string // what a check from the menu found instead
		failure string
	}
)

func statePath() string { return filepath.Join(logDir(), "state.json") }

func updateLog() string { return filepath.Join(logDir(), "update.log") }

// msiLog is Windows Installer's own log of the last update (msiexec /l*v).
func msiLog() string { return filepath.Join(logDir(), "update-msiexec.log") }

// startUpdates reports how an update started on an earlier run went, clears
// away old downloads and, if allowed, checks for a newer release in the
// background. It never delays the Notifier starting.
func startUpdates(check bool) {
	st := update.LoadState(statePath())
	switch update.Outcome(st.Updating, version) {
	case update.Updated:
		showBalloon("Updated to "+version, "yk-touch-notifier-windows "+version+" is installed and running.", false, balloonNone)
	case update.UpdateFailed:
		showBalloon("The update did not finish", "The update to "+st.Updating+" failed, so "+version+" is still running. Click to open the log folder (update.log).", true, balloonLog)
	}
	if st.Updating != "" {
		st.Updating = ""
		update.SaveState(statePath(), st)
	}
	go removeOldDownloads()
	if check && update.Releasable(version) {
		go checkForUpdate(st.Skipped, false)
	}
}

// removeOldDownloads deletes download folders from earlier updates, leaving
// any young enough that msiexec might still be running from it.
func removeOldDownloads() {
	dirs, _ := filepath.Glob(filepath.Join(os.TempDir(), downloadPrefix+"*"))
	for _, d := range dirs {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() && time.Since(fi.ModTime()) > staleDownloads {
			os.RemoveAll(d)
		}
	}
}

var client = &http.Client{
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || !update.Follows(req.URL.String()) {
			return fmt.Errorf("refusing to follow a redirect to %s", req.URL.Redacted())
		}
		return nil
	},
}

// get fetches u, refusing anything but a 200 or more than limit bytes.
func get(u string, timeout time.Duration, limit int64) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "yk-touch-notifier-windows/"+version)
	if strings.HasPrefix(u, "https://api.github.com/") {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	c := *client
	c.Timeout = timeout
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", u, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = fmt.Errorf("%s: more than %d bytes", u, limit)
	}
	return data, err
}

// checkForUpdate asks GitHub for the latest release. The check at start is
// silent unless it finds one; a check from the menu (manual) ignores a
// skipped release and always reports what it found.
func checkForUpdate(skipped string, manual bool) {
	found := func(text string) {
		if !manual {
			return
		}
		postedMu.Lock()
		posted.checked = text
		postedMu.Unlock()
		procPostMessageW.Call(trayHwnd, wmUpdateChecked, 0, 0)
	}
	body, err := get(update.LatestURL, checkTimeout, maxReply)
	if err != nil {
		found("Could not check for updates: " + err.Error())
		return
	}
	r, err := update.ParseRelease(body)
	if err != nil {
		found("Could not check for updates: " + err.Error())
		return
	}
	if !update.Offer(version, r.Tag, skipped) {
		found(fmt.Sprintf("yk-touch-notifier-windows %s is the latest release.", version))
		return
	}
	postedMu.Lock()
	posted.release = &r
	posted.manual = manual
	postedMu.Unlock()
	procPostMessageW.Call(trayHwnd, wmUpdateAvailable, 0, 0)
}

// checkNow is the menu's Check for updates.
func checkNow() {
	if checking || updating {
		return
	}
	if !update.Releasable(version) {
		showBalloon("No update check", "This is a development build ("+version+"), which never checks for updates.", false, balloonNone)
		return
	}
	checking = true
	go checkForUpdate("", true)
}

// onUpdateChecked runs on the main thread when a check from the menu found
// nothing to offer.
func onUpdateChecked() {
	checking = false
	postedMu.Lock()
	text := posted.checked
	postedMu.Unlock()
	if text == "" {
		return
	}
	if strings.HasPrefix(text, "Could not") {
		showBalloon("Update check failed", text, true, balloonNone)
		return
	}
	showBalloon("Up to date", text, false, balloonNone)
}

// onUpdateAvailable runs on the main thread when a check finds a release.
// A check from the menu goes straight to the question.
func onUpdateAvailable() {
	postedMu.Lock()
	r, manual := posted.release, posted.manual
	posted.release, posted.manual = nil, false
	postedMu.Unlock()
	if manual {
		checking = false
	}
	if r == nil || updating {
		return
	}
	available = r
	if manual {
		offerUpdate()
		return
	}
	showBalloon("Update available", "yk-touch-notifier-windows "+r.Tag+" is available (you have "+version+"). Click to update.", false, balloonOffer)
}

// offerUpdate asks whether to update now, skip this release or wait.
func offerUpdate() {
	r := available
	if r == nil || updating {
		return
	}
	text := fmt.Sprintf("yk-touch-notifier-windows %s is available. You have %s.\n\n", r.Tag, version)
	if notes := plainNotes(r.Notes, 700); notes != "" {
		text += notes + "\n\n"
	}
	text += "Updating downloads the release from GitHub, checks it against its SHA-256 checksums and installs it. " +
		"GnuPG is restarted (gpgconf --kill all), so a card operation in progress is cancelled.\n\n" +
		"Yes: update now\nNo: skip this version\nCancel: not now\n\n" +
		"The full release notes are under \"What's new in " + r.Tag + "\" in the tray menu."
	answer, _, _ := procMessageBoxW.Call(trayHwnd, uintptr(unsafe.Pointer(utf16(text))),
		uintptr(unsafe.Pointer(utf16("Update to "+r.Tag+"?"))), mbYesNoCancel|mbIconInformation|mbSetForeground)
	switch answer {
	case idYes:
		updating = true
		go runUpdate(*r)
	case idNo:
		st := update.LoadState(statePath())
		st.Skipped = r.Tag
		update.SaveState(statePath(), st)
		available = nil
	}
}

// plainNotes shortens release notes (Markdown) for a message box.
func plainNotes(notes string, limit int) string {
	notes = strings.ReplaceAll(notes, "\r\n", "\n")
	var lines []string
	for _, line := range strings.Split(notes, "\n") {
		lines = append(lines, strings.TrimLeft(line, "# "))
	}
	notes = strings.TrimSpace(strings.Join(lines, "\n"))
	if len(notes) <= limit {
		return notes
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(notes[cut]) {
		cut--
	}
	return strings.TrimSpace(notes[:cut]) + "…"
}

// runUpdate downloads and checks r's MSI, then runs it and waits. The MSI
// normally stops this process; if it is still here when msiexec exits, the
// update did not happen.
func runUpdate(r update.Release) {
	fail := func(err error) {
		os.WriteFile(updateLog(), []byte(fmt.Sprintf("%s  update to %s: %v\r\n", time.Now().Format(time.RFC3339), r.Tag, err)), 0o600)
		postedMu.Lock()
		posted.failure = fmt.Sprintf("The update to %s failed: %v", r.Tag, err)
		postedMu.Unlock()
		procPostMessageW.Call(trayHwnd, wmUpdateFailed, 0, 0)
	}
	os.MkdirAll(logDir(), 0o700)

	sums, err := get(r.SumsURL, checkTimeout, maxReply)
	if err != nil {
		fail(err)
		return
	}
	msi, err := get(r.MsiURL, downloadTimeout, maxDownload)
	if err != nil {
		fail(err)
		return
	}
	if err := update.Verify(msi, r.MsiName, sums); err != nil {
		fail(err)
		return
	}
	dir := filepath.Join(os.TempDir(), downloadPrefix+r.Tag)
	os.RemoveAll(dir)
	msiPath := filepath.Join(dir, r.MsiName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		fail(err)
		return
	}
	if err := os.WriteFile(msiPath, msi, 0o600); err != nil {
		fail(err)
		return
	}

	st := update.LoadState(statePath())
	st.Updating = r.Tag
	if err := update.SaveState(statePath(), st); err != nil {
		fail(err)
		return
	}
	log, err := os.Create(updateLog())
	if err != nil {
		fail(err)
		return
	}
	defer log.Close()
	fmt.Fprintf(log, "%s  updating %s to %s with %s (Windows Installer's log: %s)\r\n",
		time.Now().Format(time.RFC3339), version, r.Tag, msiPath, msiLog())

	// CONNECTNOW=1: the update is the user's yes to restarting GnuPG, and
	// the MSI changes gpg-agent.conf only if it does not already use the
	// installed Relay.
	msiexec := filepath.Join(os.Getenv("SystemRoot"), "System32", "msiexec.exe")
	cmd := exec.Command(msiexec, "/i", msiPath, "/qn", "CONNECTNOW=1", "/l*v", msiLog())
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	if err := cmd.Start(); err != nil {
		st.Updating = ""
		update.SaveState(statePath(), st)
		fail(err)
		return
	}
	err = cmd.Wait()

	// Still running: the MSI stopped before replacing this Notifier.
	st = update.LoadState(statePath())
	st.Updating = ""
	update.SaveState(statePath(), st)
	if err == nil {
		err = fmt.Errorf("msiexec finished but this Notifier was not replaced")
	} else {
		err = fmt.Errorf("msiexec: %w", err) // e.g. exit status 1618: another installation is in progress
	}
	fmt.Fprintf(log, "%s  %v\r\n", time.Now().Format(time.RFC3339), err)
	postedMu.Lock()
	posted.failure = fmt.Sprintf("The update to %s did not finish, so %s is still running. Click to open the log folder (update.log).", r.Tag, version)
	postedMu.Unlock()
	procPostMessageW.Call(trayHwnd, wmUpdateFailed, 0, 0)
}

// onUpdateFailed runs on the main thread when an update gives up.
func onUpdateFailed() {
	postedMu.Lock()
	text := posted.failure
	postedMu.Unlock()
	updating = false
	showBalloon("The update did not finish", text, true, balloonLog)
}

// showBalloon shows a notification from the tray icon; a click on it does
// action.
func showBalloon(title, text string, warning bool, action int) {
	d := notifyIconData{hwnd: trayHwnd, id: trayID, flags: nifInfo}
	d.size = uint32(unsafe.Sizeof(d))
	d.infoFlags = niifInfo
	if warning {
		d.infoFlags = niifWarning
	}
	t16, _ := windows.UTF16FromString(title)
	copy(d.infoTitle[:len(d.infoTitle)-1], t16)
	x16, _ := windows.UTF16FromString(text)
	copy(d.info[:len(d.info)-1], x16)
	balloon = action
	procShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(&d)))
}

// onBalloonClick does what the last balloon offered.
func onBalloonClick() {
	switch balloon {
	case balloonOffer:
		offerUpdate()
	case balloonLog:
		openFolder(logDir())
	}
	balloon = balloonNone
}
