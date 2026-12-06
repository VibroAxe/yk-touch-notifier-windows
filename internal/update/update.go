// Package update decides whether a newer release of yk-touch-notifier-windows
// is worth offering, reads GitHub's reply about the latest release, and
// checks and unpacks what is downloaded. It does no networking itself.
package update

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// repoURL is the only place updates come from.
const repoURL = "https://github.com/VibroAxe/yk-touch-notifier-windows"

// LatestURL is GitHub's API address for the latest release (pre-releases
// and drafts are never "latest").
const LatestURL = "https://api.github.com/repos/VibroAxe/yk-touch-notifier-windows/releases/latest"

const sumsName = "SHA256SUMS.txt"

var versionPattern = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

// parse returns a release version's three numbers, or false for anything
// that is not a plain release (dev builds, git describe suffixes, other tags).
func parse(v string) ([3]int, bool) {
	var n [3]int
	m := versionPattern.FindStringSubmatch(v)
	if m == nil {
		return n, false
	}
	for i := range n {
		x, err := strconv.Atoi(m[i+1])
		if err != nil {
			return n, false
		}
		n[i] = x
	}
	return n, true
}

func newer(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

// Releasable says whether version is a plain release, which is the only
// kind of build that checks for updates.
func Releasable(version string) bool {
	_, ok := parse(version)
	return ok
}

// Offer says whether to offer the latest release to a Notifier running
// version running, given a version the user chose to skip.
func Offer(running, latest, skipped string) bool {
	r, ok := parse(running)
	if !ok {
		return false
	}
	l, ok := parse(latest)
	if !ok || !newer(l, r) {
		return false
	}
	if s, ok := parse(skipped); ok && !newer(l, s) {
		return false
	}
	return true
}

// Release is what the Notifier needs from GitHub's latest release.
type Release struct {
	Tag     string // e.g. v0.4.0
	Page    string // the release's page, for its notes
	Notes   string // the release notes as written (Markdown)
	ZipName string
	ZipURL  string
	SumsURL string
}

// ParseRelease reads GitHub's reply about the latest release. It refuses a
// reply whose tag is not a plain version or whose zip and checksums are not
// both downloads from this repository's own release of that tag over HTTPS.
func ParseRelease(body []byte) (Release, error) {
	var reply struct {
		Tag    string `json:"tag_name"`
		Page   string `json:"html_url"`
		Body   string `json:"body"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &reply); err != nil {
		return Release{}, err
	}
	if !Releasable(reply.Tag) {
		return Release{}, fmt.Errorf("latest release %q is not a version", reply.Tag)
	}
	r := Release{Tag: reply.Tag, Notes: reply.Body, ZipName: "yk-touch-notifier-windows-" + reply.Tag + ".zip"}
	if reply.Page == repoURL+"/releases/tag/"+reply.Tag {
		r.Page = reply.Page
	}
	for _, a := range reply.Assets {
		switch a.Name {
		case r.ZipName:
			r.ZipURL = a.URL
		case sumsName:
			r.SumsURL = a.URL
		}
	}
	for _, f := range []struct{ name, url string }{{r.ZipName, r.ZipURL}, {sumsName, r.SumsURL}} {
		if f.url == "" {
			return Release{}, fmt.Errorf("release %s has no %s", r.Tag, f.name)
		}
		if f.url != repoURL+"/releases/download/"+r.Tag+"/"+f.name {
			return Release{}, fmt.Errorf("refusing to download %s from %s", f.name, f.url)
		}
	}
	return r, nil
}

// Verify checks data, the file called name, against its line in
// SHA256SUMS.txt (lines of "<hex sha256>  <name>").
func Verify(data []byte, name string, sums []byte) error {
	got := sha256.Sum256(data)
	for _, line := range strings.Split(string(sums), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || fields[1] != name {
			continue
		}
		want, err := hex.DecodeString(strings.ToLower(fields[0]))
		if err != nil || len(want) != sha256.Size {
			return fmt.Errorf("%s: malformed checksum for %s", sumsName, name)
		}
		if subtle.ConstantTimeCompare(got[:], want) != 1 {
			return fmt.Errorf("%s does not match its SHA-256 in %s", name, sumsName)
		}
		return nil
	}
	return fmt.Errorf("%s has no line for %s", sumsName, name)
}

// maxExtract caps what one release zip may unpack to; a release is a few MB.
const maxExtract = 256 << 20

// Extract unpacks a release zip into dir, which it creates. It refuses the
// whole zip, before writing anything, if any entry would land outside dir
// or there is no install.ps1 at the top.
func Extract(data []byte, dir string) error {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	type entry struct {
		f    *zip.File
		path string
	}
	var entries []entry
	installer := false
	for _, f := range zr.File {
		name := strings.ReplaceAll(f.Name, `\`, "/")
		if strings.HasSuffix(name, "/") {
			continue // folders are made as files need them
		}
		local := filepath.FromSlash(name)
		if !filepath.IsLocal(local) {
			return fmt.Errorf("refusing zip entry %q", f.Name)
		}
		if name == "install.ps1" {
			installer = true
		}
		entries = append(entries, entry{f, filepath.Join(dir, local)})
	}
	if !installer {
		return fmt.Errorf("the zip has no install.ps1")
	}
	var total int64
	for _, e := range entries {
		if err := os.MkdirAll(filepath.Dir(e.path), 0o700); err != nil {
			return err
		}
		n, err := writeEntry(e.f, e.path, maxExtract-total)
		if err != nil {
			return err
		}
		total += n
	}
	return nil
}

func writeEntry(f *zip.File, path string, room int64) (int64, error) {
	r, err := f.Open()
	if err != nil {
		return 0, err
	}
	defer r.Close()
	w, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(w, io.LimitReader(r, room+1))
	if cerr := w.Close(); err == nil {
		err = cerr
	}
	if err == nil && n > room {
		err = fmt.Errorf("the zip unpacks to more than %d bytes", maxExtract)
	}
	return n, err
}

// State is what the Notifier remembers between starts, kept apart from the
// user's settings file.
type State struct {
	Skipped  string `json:"skipped,omitempty"`  // the release the user chose to skip
	Updating string `json:"updating,omitempty"` // the release an update was started for
}

// LoadState reads the state file; a missing or damaged one remembers nothing.
func LoadState(path string) State {
	var s State
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &s) != nil {
		return State{}
	}
	return s
}

// SaveState writes the state file, creating its folder.
func SaveState(path string, s State) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\r', '\n'), 0o600)
}

// Result is how an update started on an earlier run turned out.
type Result int

const (
	NoUpdate     Result = iota // none was started
	Updated                    // the version it was started for is running
	UpdateFailed               // something else is running
)

// Outcome compares the release an update was started for with the version
// now running. A later version than the one recorded means something else
// has updated since (such as an older Notifier that never cleared the
// record), so there is nothing to report.
func Outcome(updating, running string) Result {
	u, okU := parse(updating)
	r, okR := parse(running)
	switch {
	case updating == "":
		return NoUpdate
	case updating == running:
		return Updated
	case okU && okR && newer(r, u):
		return NoUpdate
	default:
		return UpdateFailed
	}
}

// Follows says whether a download may follow a redirect to u: GitHub sends
// release downloads on to its asset host. What arrives is checked against
// SHA256SUMS.txt either way; this keeps downloads on GitHub over HTTPS.
func Follows(u string) bool {
	p, err := url.Parse(u)
	if err != nil || p.Scheme != "https" || p.User != nil || p.Port() != "" {
		return false
	}
	h := p.Hostname()
	return h == "github.com" || strings.HasSuffix(h, ".githubusercontent.com")
}
