package update_test

import (
	"archive/zip"
	"bytes"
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

func releaseJSON(tag, zipURL, sumsURL string) string {
	return `{
  "tag_name": "` + tag + `",
  "html_url": "https://github.com/VibroAxe/yk-touch-notifier-windows/releases/tag/` + tag + `",
  "draft": false,
  "prerelease": false,
  "body": "## What's new\r\n\r\n- Things",
  "assets": [
    {"name": "SHA256SUMS.txt", "browser_download_url": "` + sumsURL + `"},
    {"name": "yk-touch-notifier-windows-` + tag + `.zip", "browser_download_url": "` + zipURL + `"}
  ]
}`
}

func TestParseRelease(t *testing.T) {
	r, err := update.ParseRelease([]byte(releaseJSON("v0.4.0",
		download+"v0.4.0/yk-touch-notifier-windows-v0.4.0.zip", download+"v0.4.0/SHA256SUMS.txt")))
	if err != nil {
		t.Fatal(err)
	}
	want := update.Release{
		Tag:     "v0.4.0",
		Page:    "https://github.com/VibroAxe/yk-touch-notifier-windows/releases/tag/v0.4.0",
		Notes:   "## What's new\r\n\r\n- Things",
		ZipName: "yk-touch-notifier-windows-v0.4.0.zip",
		ZipURL:  download + "v0.4.0/yk-touch-notifier-windows-v0.4.0.zip",
		SumsURL: download + "v0.4.0/SHA256SUMS.txt",
	}
	if r != want {
		t.Fatalf("got %+v\nwant %+v", r, want)
	}
}

func TestParseReleaseRefuses(t *testing.T) {
	zip := download + "v0.4.0/yk-touch-notifier-windows-v0.4.0.zip"
	sums := download + "v0.4.0/SHA256SUMS.txt"
	cases := map[string]string{
		"malformed JSON":              `{"tag_name": "v0.4.0",`,
		"no assets":                   `{"tag_name": "v0.4.0", "html_url": "https://github.com/VibroAxe/yk-touch-notifier-windows/releases/tag/v0.4.0"}`,
		"a zip from another site":     releaseJSON("v0.4.0", "https://example.com/yk-touch-notifier-windows-v0.4.0.zip", sums),
		"sums from another repo":      releaseJSON("v0.4.0", zip, "https://github.com/someone-else/yk-touch-notifier-windows/releases/download/v0.4.0/SHA256SUMS.txt"),
		"plain HTTP":                  releaseJSON("v0.4.0", "http://github.com/VibroAxe/yk-touch-notifier-windows/releases/download/v0.4.0/yk-touch-notifier-windows-v0.4.0.zip", sums),
		"a lookalike host":            releaseJSON("v0.4.0", "https://github.com.example.net/VibroAxe/yk-touch-notifier-windows/releases/download/v0.4.0/yk-touch-notifier-windows-v0.4.0.zip", sums),
		"a path that climbs out":      releaseJSON("v0.4.0", download+"../../../../x/y.zip", sums),
		"a tag that is not a version": releaseJSON("nightly", zip, sums),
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
	zip := []byte("the release zip")
	// sha256("the release zip"), worked out independently with Get-FileHash
	const sum = "7084fcbf16571544adf616efd599a5afe267efc293b2939d63fa9bcf69b545d6"
	sums := []byte(sum + "  yk-touch-notifier-windows-v0.4.0.zip\r\n" +
		"0000000000000000000000000000000000000000000000000000000000000000  yktn-relay.exe\r\n")
	if err := update.Verify(zip, "yk-touch-notifier-windows-v0.4.0.zip", sums); err != nil {
		t.Fatalf("a matching zip was refused: %v", err)
	}
	if err := update.Verify([]byte("something else"), "yk-touch-notifier-windows-v0.4.0.zip", sums); err == nil {
		t.Fatal("a zip that does not match was accepted")
	}
	if err := update.Verify(zip, "yk-touch-notifier-windows-v0.5.0.zip", sums); err == nil {
		t.Fatal("a zip with no line in SHA256SUMS.txt was accepted")
	}
	if err := update.Verify(zip, "yk-touch-notifier-windows-v0.4.0.zip", []byte(strings.ToUpper(sum)+"  yk-touch-notifier-windows-v0.4.0.zip\n")); err != nil {
		t.Fatalf("an upper-case checksum was refused: %v", err)
	}
}

func zipOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, body := range files {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		f.Write([]byte(body))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestExtract(t *testing.T) {
	dir := t.TempDir()
	data := zipOf(t, map[string]string{
		"install.ps1":       "installer",
		"yktn-relay.exe":    "relay",
		`docs\notes.txt`:    "Windows PowerShell 5.1 writes backslashes",
		"docs/images/a.png": "png",
	})
	if err := update.Extract(data, dir); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"install.ps1":                            "installer",
		"yktn-relay.exe":                         "relay",
		filepath.Join("docs", "notes.txt"):       "Windows PowerShell 5.1 writes backslashes",
		filepath.Join("docs", "images", "a.png"): "png",
	} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v; want %q", name, got, err, want)
		}
	}
}

func TestExtractRefuses(t *testing.T) {
	cases := map[string]map[string]string{
		"an entry that climbs out":         {"install.ps1": "x", "../evil.ps1": "x"},
		"one that climbs out with \\":      {"install.ps1": "x", `..\evil.ps1`: "x"},
		"an absolute path":                 {"install.ps1": "x", "/evil.ps1": "x"},
		"a drive path":                     {"install.ps1": "x", `C:\evil.ps1`: "x"},
		"a zip with no installer":          {"yktn-relay.exe": "x"},
		"an installer only in a subfolder": {"sub/install.ps1": "x"},
		"not a zip at all":                 nil,
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			parent := t.TempDir()
			dir := filepath.Join(parent, "out")
			data := []byte("not a zip")
			if files != nil {
				data = zipOf(t, files)
			}
			if err := update.Extract(data, dir); err == nil {
				t.Fatal("accepted")
			}
			if _, err := os.Stat(filepath.Join(parent, "evil.ps1")); err == nil {
				t.Fatal("wrote outside the folder")
			}
			if _, err := os.Stat(`C:\evil.ps1`); err == nil {
				t.Fatal(`wrote C:\evil.ps1`)
			}
		})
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
