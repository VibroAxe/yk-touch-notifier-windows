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
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/launch"
	"github.com/vibroaxe/yk-touch-notifier-windows/internal/settings"
)

func main() {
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

	// gpg-agent -> scdaemon. When gpg-agent closes our stdin, close
	// scdaemon's so it sees end of input and shuts down.
	go func() {
		io.Copy(toScd, os.Stdin)
		toScd.Close()
	}()

	// scdaemon -> gpg-agent, until scdaemon closes its output. All reads must
	// finish before Wait, which closes the pipe.
	io.Copy(os.Stdout, fromScd)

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
