// Package agentconf reads and changes the scdaemon-program line in
// gpg-agent.conf. It works on the file's text and changes nothing but that
// line (and the comment marker on other scdaemon-program lines), so the rest
// of the file stays byte for byte as it was.
//
// The rules match those install.ps1 and uninstall.ps1 used, so a change made
// by either can be undone by the other.
package agentconf

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

// DisabledPrefix goes in front of another scdaemon-program line that Connect
// turns off; Disconnect takes it away again.
const DisabledPrefix = "# disabled by yk-touch-notifier-windows: "

// ErrNotUTF8 means the file is not UTF-8 text, so it is left alone.
var ErrNotUTF8 = errors.New("gpg-agent.conf is not UTF-8 text; edit it by hand instead")

// Decode turns the file's bytes into text without changing any of them (a
// byte-order mark stays in the text). Anything that is not UTF-8 is refused.
func Decode(data []byte) (string, error) {
	if !utf8.Valid(data) {
		return "", ErrNotUTF8
	}
	return string(data), nil
}

// Line is the line gpg-agent.conf needs to use the Relay at relayPath, with
// forward slashes as GnuPG prefers.
func Line(relayPath string) string {
	return "scdaemon-program " + strings.ReplaceAll(relayPath, `\`, "/")
}

// SamePath compares two paths as Windows does: ignoring case, quotes, the
// direction of slashes and a trailing slash.
func SamePath(a, b string) bool {
	norm := func(p string) string {
		p = strings.Trim(strings.TrimSpace(p), `"`)
		return strings.TrimRight(strings.ReplaceAll(p, "/", `\`), `\`)
	}
	return strings.EqualFold(norm(a), norm(b))
}

// linePattern matches one scdaemon-program line: with its line ending, or
// as the last line without one (then with the line ending before it, so
// removing it leaves the file exactly as it was before the line was added).
// The path is group 1 in the first form and group 2 in the second.
var linePattern = regexp.MustCompile(`(?m)(?:^[ \t]*scdaemon-program[ \t]+([^\r\n]*?)[ \t]*(?:\r\n|\n|\r))|(?:(?:\r\n|\n|\r)?^[ \t]*scdaemon-program[ \t]+([^\r\n]*?)[ \t]*\z)`)

// activeLine matches an scdaemon-program line without its line ending; the
// line ending's \r, if any, is group 3 so it can be put back.
var activeLine = regexp.MustCompile(`(?m)^([ \t]*scdaemon-program[ \t]+([^\r\n]*?)[ \t]*)(\r?)$`)

var disabled = regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(DisabledPrefix))

type match struct {
	start, end int
	path       string
}

func lines(text string) []match {
	var out []match
	for _, m := range linePattern.FindAllStringSubmatchIndex(text, -1) {
		var p string
		if m[2] >= 0 {
			p = text[m[2]:m[3]]
		} else {
			p = text[m[4]:m[5]]
		}
		out = append(out, match{m[0], m[1], p})
	}
	return out
}

// State is how gpg-agent.conf stands for one Relay.
type State struct {
	Ours   int // scdaemon-program lines naming this Relay
	Others int // active scdaemon-program lines naming anything else
}

// Connected says gpg-agent uses this Relay and nothing else.
func (s State) Connected() bool { return s.Ours > 0 && s.Others == 0 }

// Check reports how text stands for the Relay at relayPath.
func Check(text, relayPath string) State {
	var s State
	for _, m := range lines(text) {
		if SamePath(m.path, relayPath) {
			s.Ours++
		} else {
			s.Others++
		}
	}
	return s
}

// Connect returns text changed so gpg-agent uses the Relay at relayPath:
// every other scdaemon-program line is turned into a comment, and the line
// for this Relay is added at the end unless it is already there. If text is
// already connected it comes back unchanged, with changed false.
func Connect(text, relayPath string) (out string, changed bool) {
	s := Check(text, relayPath)
	if s.Connected() {
		return text, false
	}
	out = activeLine.ReplaceAllStringFunc(text, func(l string) string {
		m := activeLine.FindStringSubmatch(l)
		if SamePath(m[2], relayPath) {
			return l
		}
		return DisabledPrefix + m[1] + m[3]
	})
	if s.Ours == 0 {
		nl := "\r\n"
		if !strings.Contains(out, "\r\n") && strings.Contains(out, "\n") {
			nl = "\n"
		}
		line := Line(relayPath)
		if out != "" && !strings.HasSuffix(out, "\n") && !strings.HasSuffix(out, "\r") {
			out += nl + line // the last line had no ending: keep it that way
		} else {
			out += line + nl
		}
	}
	return out, out != text
}

// Disconnect returns text with the line for the Relay at relayPath removed
// and every line Connect turned into a comment turned back on.
func Disconnect(text, relayPath string) (out string, changed bool) {
	var b strings.Builder
	last := 0
	for _, m := range lines(text) {
		if SamePath(m.path, relayPath) {
			b.WriteString(text[last:m.start])
			last = m.end
		}
	}
	b.WriteString(text[last:])
	out = disabled.ReplaceAllString(b.String(), "")
	return out, out != text
}
