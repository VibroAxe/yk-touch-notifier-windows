// Package launch decides how the Relay starts the real scdaemon.
package launch

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/settings"
)

// ScdaemonArgs returns the arguments to start the real scdaemon with: the
// Relay's own arguments, unchanged and in order, except that in server mode
// --multi-server becomes --server (ADR-0005). The input is never modified.
func ScdaemonArgs(args []string, mode settings.Mode) []string {
	out := make([]string, len(args))
	for i, a := range args {
		if a == "--multi-server" && mode == settings.ModeServer {
			a = "--server"
		}
		out[i] = a
	}
	return out
}

// DefaultScdaemon is where Gpg4win puts scdaemon when nothing says otherwise.
const DefaultScdaemon = `C:\Program Files\GnuPG\bin\scdaemon.exe`

// ScdaemonPath works out where the real scdaemon is. installDir is GnuPG's
// "Install Directory" from the registry, or "" when absent; it is checked
// afresh on every start so a Gpg4win upgrade or move needs no reinstall.
func ScdaemonPath(installDir string, exists func(path string) bool) (string, error) {
	var tried []string
	if installDir != "" {
		p := filepath.Join(installDir, "bin", "scdaemon.exe") // Join also cleans `Gpg4win\..`
		if exists(p) {
			return p, nil
		}
		tried = append(tried, p)
	}
	if exists(DefaultScdaemon) {
		return DefaultScdaemon, nil
	}
	tried = append(tried, DefaultScdaemon)
	return "", fmt.Errorf("scdaemon.exe not found (tried %s)", strings.Join(tried, ", "))
}
