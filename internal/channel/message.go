// Package channel is the Event Channel between the Relay and the Notifier:
// a per-user named pipe carrying one short line per event and nothing else.
package channel

import (
	"strings"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/session"
)

// Message is the only thing that crosses the Event Channel: a Touch Wait
// started (for a kind of Card Operation) or ended.
type Message struct {
	Started bool
	Kind    session.Kind
}

// Encode returns the wire form of m: "started <kind>\n" or "ended\n".
func Encode(m Message) []byte {
	if !m.Started {
		return []byte("ended\n")
	}
	return []byte("started " + string(m.Kind) + "\n")
}

// Decode parses one line (without its newline). Anything that is not exactly
// a message Encode could have produced is rejected.
func Decode(line string) (Message, bool) {
	if line == "ended" {
		return Message{}, true
	}
	kind, ok := strings.CutPrefix(line, "started ")
	if !ok {
		return Message{}, false
	}
	switch k := session.Kind(kind); k {
	case session.Sign, session.Authenticate, session.Decrypt:
		return Message{Started: true, Kind: k}, true
	}
	return Message{}, false
}

// PipeName is the per-user pipe for the user with the given SID.
func PipeName(sid string) string {
	return `\\.\pipe\yk-touch-notifier-windows-` + sid
}
