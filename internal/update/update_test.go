package update_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/update"
)

func TestOffer(t *testing.T) {
	cases := []struct {
		name            string
		running, latest string
		skipped         string
		want            bool
	}{
		{"a newer release is offered", "v0.3.0", "v0.4.0", "", true},
		{"the same release is not", "v0.3.0", "v0.3.0", "", false},
		{"an older release is not", "v0.4.0", "v0.3.0", "", false},
		{"numbers compare as numbers, not text", "v0.9.0", "v0.10.0", "", true},
		{"a patch release is offered", "v1.2.3", "v1.2.4", "", true},
		{"a skipped version is not offered", "v0.3.0", "v0.4.0", "v0.4.0", false},
		{"a newer one than the skipped version is", "v0.3.0", "v0.5.0", "v0.4.0", true},
		{"a development build never checks", "dev", "v0.4.0", "", false},
		{"nor does one built from a commit after a tag", "v0.3.0-1-g4e5aae6", "v0.4.0", "", false},
		{"nor a dirty one", "v0.3.0-dirty", "v0.4.0", "", false},
		{"nor a CI build of main", "dev-4e5aae6a1b2c", "v0.4.0", "", false},
		{"a tag that is not a version is not offered", "v0.3.0", "nightly", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := update.Offer(c.running, c.latest, c.skipped); got != c.want {
				t.Fatalf("Offer(%q, %q, %q) = %v, want %v", c.running, c.latest, c.skipped, got, c.want)
			}
		})
	}
}

const download = "https://github.com/VibroAxe/yk-touch-notifier-windows/releases/download/"

// releaseJSON is GitHub's reply about a release carrying the MSI, the zip
// kept for older updaters, and the checksums. An empty msiURL leaves the
// MSI out, as in releases before v1.1.0.
func releaseJSON(tag, msiURL, sumsURL string) string {
	msi := ""
	if msiURL != "" {
		msi = `{"name": "yk-touch-notifier-windows-` + tag + `.msi", "browser_download_url": "` + msiURL + `"},`
	}
	return `{
  "tag_name": "` + tag + `",
  "html_url": "https://github.com/VibroAxe/yk-touch-notifier-windows/releases/tag/` + tag + `",
  "draft": false,
  "prerelease": false,
  "body": "## What's new\r\n\r\n- Things",
  "assets": [
    ` + msi + `
    {"name": "SHA256SUMS.txt", "browser_download_url": "` + sumsURL + `"},
    {"name": "yk-touch-notifier-windows-` + tag + `.zip", "browser_download_url": "` + download + tag + `/yk-touch-notifier-windows-` + tag + `.zip"}
  ]
}`
}

func TestParseRelease(t *testing.T) {
	r, err := update.ParseRelease([]byte(releaseJSON("v1.1.0",
		download+"v1.1.0/yk-touch-notifier-windows-v1.1.0.msi", download+"v1.1.0/SHA256SUMS.txt")))
	if err != nil {
		t.Fatal(err)
	}
	want := update.Release{
		Tag:     "v1.1.0",
		Page:    "https://github.com/VibroAxe/yk-touch-notifier-windows/releases/tag/v1.1.0",
		Notes:   "## What's new\r\n\r\n- Things",
		MsiName: "yk-touch-notifier-windows-v1.1.0.msi",
		MsiURL:  download + "v1.1.0/yk-touch-notifier-windows-v1.1.0.msi",
		SumsURL: download + "v1.1.0/SHA256SUMS.txt",
	}
	if r != want {
		t.Fatalf("got %+v\nwant %+v", r, want)
	}
}

func TestParseReleaseRefuses(t *testing.T) {
	msi := download + "v1.1.0/yk-touch-notifier-windows-v1.1.0.msi"
	sums := download + "v1.1.0/SHA256SUMS.txt"
	cases := map[string]string{
		"malformed JSON":              `{"tag_name": "v1.1.0",`,
		"no assets":                   `{"tag_name": "v1.1.0", "html_url": "https://github.com/VibroAxe/yk-touch-notifier-windows/releases/tag/v1.1.0"}`,
		"a release with only the zip": releaseJSON("v1.1.0", "", sums),
		"an MSI from another site":    releaseJSON("v1.1.0", "https://example.com/yk-touch-notifier-windows-v1.1.0.msi", sums),
		"sums from another repo":      releaseJSON("v1.1.0", msi, "https://github.com/someone-else/yk-touch-notifier-windows/releases/download/v1.1.0/SHA256SUMS.txt"),
		"plain HTTP":                  releaseJSON("v1.1.0", "http://github.com/VibroAxe/yk-touch-notifier-windows/releases/download/v1.1.0/yk-touch-notifier-windows-v1.1.0.msi", sums),
		"a lookalike host":            releaseJSON("v1.1.0", "https://github.com.example.net/VibroAxe/yk-touch-notifier-windows/releases/download/v1.1.0/yk-touch-notifier-windows-v1.1.0.msi", sums),
		"a path that climbs out":      releaseJSON("v1.1.0", download+"../../../../x/y.msi", sums),
		"a tag that is not a version": releaseJSON("nightly", msi, sums),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			if r, err := update.ParseRelease([]byte(body)); err == nil {
				t.Fatalf("accepted: %+v", r)
			}
		})
	}
}

func TestVerify(t *testing.T) {
	msi := []byte("the release zip")
	// sha256("the release zip"), worked out independently with Get-FileHash
	const sum = "7084fcbf16571544adf616efd599a5afe267efc293b2939d63fa9bcf69b545d6"
	sums := []byte(sum + "  yk-touch-notifier-windows-v1.1.0.msi\r\n" +
		"0000000000000000000000000000000000000000000000000000000000000000  yktn-relay.exe\r\n")
	if err := update.Verify(msi, "yk-touch-notifier-windows-v1.1.0.msi", sums); err != nil {
		t.Fatalf("a matching MSI was refused: %v", err)
	}
	if err := update.Verify([]byte("something else"), "yk-touch-notifier-windows-v1.1.0.msi", sums); err == nil {
		t.Fatal("an MSI that does not match was accepted")
	}
	if err := update.Verify(msi, "yk-touch-notifier-windows-v1.2.0.msi", sums); err == nil {
		t.Fatal("an MSI with no line in SHA256SUMS.txt was accepted")
	}
	if err := update.Verify(msi, "yk-touch-notifier-windows-v1.1.0.msi", []byte(strings.ToUpper(sum)+"  yk-touch-notifier-windows-v1.1.0.msi\n")); err != nil {
		t.Fatalf("an upper-case checksum was refused: %v", err)
	}
}

func TestStateIsRemembered(t *testing.T) {
	path := filepath.Join(t.TempDir(), "yk-touch-notifier-windows", "state.json")
	if s := update.LoadState(path); s != (update.State{}) {
		t.Fatalf("no file: got %+v, want nothing remembered", s)
	}
	want := update.State{Skipped: "v0.4.0", Updating: "v0.5.0"}
	if err := update.SaveState(path, want); err != nil {
		t.Fatal(err)
	}
	if got := update.LoadState(path); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	os.WriteFile(path, []byte("{not json"), 0o600)
	if s := update.LoadState(path); s != (update.State{}) {
		t.Fatalf("a damaged file: got %+v, want nothing remembered", s)
	}
}

func TestOutcome(t *testing.T) {
	cases := []struct {
		name              string
		updating, running string
		want              update.Result
	}{
		{"no update was started", "", "v0.4.0", update.NoUpdate},
		{"the new version is running", "v0.4.0", "v0.4.0", update.Updated},
		{"the old version is still running", "v0.4.0", "v0.3.0", update.UpdateFailed},
		{"a later version is running than the one recorded", "v0.3.0", "v0.4.0", update.NoUpdate},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := update.Outcome(c.updating, c.running); got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestFollows(t *testing.T) {
	cases := map[string]bool{
		"https://release-assets.githubusercontent.com/github-production-release-asset/1/2?sp=r": true,
		"https://objects.githubusercontent.com/github-production-release-asset-2e65be/1/2":      true,
		"https://github.com/VibroAxe/yk-touch-notifier-windows/releases/download/v0.4.0/x.zip":  true,
		"http://release-assets.githubusercontent.com/x":                                         false,
		"https://githubusercontent.com.example.net/x":                                           false,
		"https://example.com/x":               false,
		"https://evilgithubusercontent.com/x": false,
	}
	for u, want := range cases {
		if got := update.Follows(u); got != want {
			t.Errorf("Follows(%s) = %v, want %v", u, got, want)
		}
	}
}
