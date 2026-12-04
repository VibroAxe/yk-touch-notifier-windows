// Package session watches the Assuan stream between gpg-agent and scdaemon
// and works out when a Touch Wait starts and ends.
//
// It reads keywords only (ADR-0003): the first word of every line, and the
// second word of INQUIRE and S lines from scdaemon. Nothing after that is
// ever looked at or kept: D lines from gpg-agent carry the PIN, and
// S PINCACHE_PUT from scdaemon carries PIN material in its arguments.
package session

import (
	"sync"
	"time"
)

// Direction says which side a chunk of bytes came from.
type Direction int

const (
	FromAgent Direction = iota
	FromScdaemon
)

func (d Direction) String() string {
	if d == FromAgent {
		return "agent"
	}
	return "scd"
}

// Kind is the kind of Card Operation.
type Kind string

const (
	Sign         Kind = "sign"
	Authenticate Kind = "authenticate"
	Decrypt      Kind = "decrypt"
)

// EventType is what happened to the Touch Wait.
type EventType int

const (
	TouchWaitStarted EventType = iota
	TouchWaitEnded
)

// Event is a change in the Touch Wait.
type Event struct {
	Type EventType
	Kind Kind
	At   time.Time
}

// Line is everything the Session keeps of one Assuan line.
type Line struct {
	At      time.Time
	From    Direction
	Verb    string
	Keyword string // only for INQUIRE and S lines from scdaemon
	// SinceAgent is the time since the last line from gpg-agent; set on
	// scdaemon lines only.
	SinceAgent time.Duration
}

// maxWord caps how much of a word is buffered. Longer words make the whole
// line uninteresting; their bytes are never kept.
const maxWord = 32

type phase int

const (
	readingVerb phase = iota
	readingKeyword
	skippingRest
)

// lineReader splits one direction's bytes into Lines, across chunk
// boundaries, keeping at most maxWord bytes of the current word.
type lineReader struct {
	from     Direction
	word     [maxWord]byte
	n        int
	phase    phase
	verb     string
	keyword  string
	overflow bool
}

func (r *lineReader) feed(at time.Time, chunk []byte, emit func(Line)) {
	for _, b := range chunk {
		switch {
		case b == '\n':
			r.endWord()
			if !r.overflow && r.verb != "" {
				emit(Line{At: at, From: r.from, Verb: r.verb, Keyword: r.keyword})
			}
			*r = lineReader{from: r.from}
		case r.phase == skippingRest:
		case b == ' ' || b == '\r':
			r.endWord()
		case r.n < maxWord:
			r.word[r.n] = b
			r.n++
		default:
			r.overflow = true
			r.phase = skippingRest
		}
	}
}

// endWord finishes the word being read and decides whether the next word is
// wanted. Only scdaemon's INQUIRE and S lines get a second word.
func (r *lineReader) endWord() {
	w := string(r.word[:r.n])
	r.n = 0
	switch r.phase {
	case readingVerb:
		r.verb = w
		if r.from == FromScdaemon && (w == "INQUIRE" || w == "S") {
			r.phase = readingKeyword
			return
		}
	case readingKeyword:
		r.keyword = w
	}
	r.phase = skippingRest
}

type state int

const (
	idle      state = iota
	pending         // Card Operation under way; Touch Wait assumed
	pinEntry        // pinentry on screen (INQUIRE NEEDPIN outstanding)
	inquiry         // another INQUIRE, e.g. PINCACHE_GET, answered in ms
	touchWait       // card accepted the PIN (S PINCACHE_PUT)
)

var kinds = map[string]Kind{"PKSIGN": Sign, "PKAUTH": Authenticate, "PKDECRYPT": Decrypt}

// Session holds the state of one gpg-agent ↔ scdaemon connection. It is safe
// for the two relay pumps to call Feed concurrently.
type Session struct {
	mu        sync.Mutex
	readers   [2]lineReader
	state     state
	kind      Kind
	lastAgent time.Time
}

// New returns a Session with no Card Operation in progress.
func New() *Session {
	s := &Session{}
	s.readers[FromAgent].from = FromAgent
	s.readers[FromScdaemon].from = FromScdaemon
	return s
}

// Feed observes a chunk of bytes read at time at, and returns the Lines it
// completed and any Touch Wait events. It never modifies chunk. Call it
// before forwarding the chunk, so a reply can never be observed ahead of the
// request that caused it.
func (s *Session) Feed(from Direction, at time.Time, chunk []byte) ([]Line, []Event) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var lines []Line
	var events []Event
	s.readers[from].feed(at, chunk, func(l Line) {
		if l.From == FromAgent {
			s.lastAgent = l.At
		} else if !s.lastAgent.IsZero() {
			l.SinceAgent = l.At.Sub(s.lastAgent)
		}
		lines = append(lines, l)
		events = append(events, s.step(l)...)
	})
	return lines, events
}

// step advances the state machine by one line. The machine comes from the
// prototype captures; see the spec.
func (s *Session) step(l Line) []Event {
	started := func() []Event { return []Event{{Type: TouchWaitStarted, Kind: s.kind, At: l.At}} }
	ended := func() []Event { return []Event{{Type: TouchWaitEnded, Kind: s.kind, At: l.At}} }

	if l.From == FromAgent {
		switch {
		case kinds[l.Verb] != "" && s.state == idle:
			s.kind, s.state = kinds[l.Verb], pending
			return started()
		case l.Verb == "END" && s.state == pinEntry:
			s.state = pending
			return started()
		case l.Verb == "END" && s.state == inquiry:
			s.state = pending
		}
		return nil
	}

	switch {
	case l.Verb == "INQUIRE" && s.state == pending && l.Keyword == "NEEDPIN":
		s.state = pinEntry
		return ended()
	case l.Verb == "INQUIRE" && s.state == pending:
		s.state = inquiry
	case l.Verb == "S" && l.Keyword == "PINCACHE_PUT" && s.state == pending:
		s.state = touchWait
	case (l.Verb == "OK" || l.Verb == "ERR") && s.state != idle:
		wasPinEntry := s.state == pinEntry
		s.state = idle
		if !wasPinEntry {
			return ended()
		}
	}
	return nil
}
