package prompt_test

import (
	"slices"
	"testing"
	"time"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/prompt"
	"github.com/vibroaxe/yk-touch-notifier-windows/internal/session"
)

var t0 = time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)

func ms(n int) time.Time { return t0.Add(time.Duration(n) * time.Millisecond) }

var (
	showSign = prompt.Instruction{Show: true, Kind: session.Sign}
	showAuth = prompt.Instruction{Show: true, Kind: session.Authenticate}
	hide     = prompt.Instruction{Show: false}

	signPromptHighlight = prompt.Instruction{Show: true, Kind: session.Sign, Highlight: prompt.PromptHighlight}
	signScreenHighlight = prompt.Instruction{Show: true, Kind: session.Sign, Highlight: prompt.ScreenHighlight}
	authPromptHighlight = prompt.Instruction{Show: true, Kind: session.Authenticate, Highlight: prompt.PromptHighlight}
)

// script drives a Controller (Threshold 250 ms) through calls and collects
// every Instruction it gives, with the time it gave it.
type call struct {
	at      time.Time
	started *session.Kind // nil: tick or ended
	ended   bool
}

func started(at time.Time, k session.Kind) call { return call{at: at, started: &k} }
func ended(at time.Time) call                   { return call{at: at, ended: true} }
func tick(at time.Time) call                    { return call{at: at} }

type given struct {
	at time.Time
	in prompt.Instruction
}

func run(calls ...call) []given {
	c := prompt.NewController(250 * time.Millisecond)
	var out []given
	for _, cl := range calls {
		var ins []prompt.Instruction
		switch {
		case cl.started != nil:
			ins = c.Started(*cl.started, cl.at)
		case cl.ended:
			ins = c.Ended(cl.at)
		default:
			ins = c.Tick(cl.at)
		}
		for _, in := range ins {
			out = append(out, given{cl.at, in})
		}
	}
	return out
}

func TestTouchPromptController(t *testing.T) {
	cases := []struct {
		name  string
		calls []call
		want  []given
	}{
		{
			name:  "shows once the Threshold has passed",
			calls: []call{started(ms(0), session.Sign), tick(ms(100)), tick(ms(249)), tick(ms(250)), tick(ms(400))},
			want:  []given{{ms(250), showSign}},
		},
		{
			name:  "never shows when the Touch Wait ends within the Threshold",
			calls: []call{started(ms(0), session.Sign), tick(ms(100)), ended(ms(200)), tick(ms(300)), tick(ms(1000))},
			want:  nil,
		},
		{
			name:  "hides when the Touch Wait ends",
			calls: []call{started(ms(0), session.Authenticate), tick(ms(300)), ended(ms(2900)), tick(ms(3000))},
			want:  []given{{ms(300), showAuth}, {ms(2900), hide}},
		},
		{
			name: "wrong PIN: the brief Touch Wait after PIN Entry never shows",
			// started at PKSIGN, ended at NEEDPIN, started at END, ended at ERR 6 ms later
			calls: []call{started(ms(0), session.Sign), ended(ms(3)), started(ms(11000), session.Sign), ended(ms(11006)), tick(ms(11300))},
			want:  nil,
		},
		{
			name: "the Threshold restarts after PIN Entry",
			calls: []call{
				started(ms(0), session.Sign), ended(ms(3)), // PIN Entry begins
				tick(ms(5000)),                  // typing the PIN: nothing
				started(ms(8000), session.Sign), // END
				tick(ms(8200)), tick(ms(8250)),
				ended(ms(12000)),
			},
			want: []given{{ms(8250), showSign}, {ms(12000), hide}},
		},
		{
			name: "a queued operation is prompted for in turn",
			calls: []call{
				started(ms(0), session.Authenticate), tick(ms(300)), ended(ms(12000)),
				started(ms(13400), session.Sign), tick(ms(13700)), ended(ms(14700)),
			},
			want: []given{{ms(300), showAuth}, {ms(12000), hide}, {ms(13700), showSign}, {ms(14700), hide}},
		},
		{
			name: "highlights the prompt 5 s after showing, then the screen 5 s later",
			calls: []call{
				started(ms(0), session.Sign), tick(ms(250)),
				tick(ms(5249)), tick(ms(5250)),
				tick(ms(10249)), tick(ms(10250)),
				tick(ms(30000)), ended(ms(31000)),
			},
			want: []given{{ms(250), showSign}, {ms(5250), signPromptHighlight}, {ms(10250), signScreenHighlight}, {ms(31000), hide}},
		},
		{
			name:  "a touch within 5 s is never highlighted",
			calls: []call{started(ms(0), session.Sign), tick(ms(250)), ended(ms(4000)), tick(ms(5250)), tick(ms(10250))},
			want:  []given{{ms(250), showSign}, {ms(4000), hide}},
		},
		{
			name: "the next Touch Wait starts unhighlighted",
			calls: []call{
				started(ms(0), session.Authenticate), tick(ms(250)), tick(ms(5250)), ended(ms(6000)),
				started(ms(7000), session.Sign), tick(ms(7250)), ended(ms(8000)),
			},
			want: []given{{ms(250), showAuth}, {ms(5250), authPromptHighlight}, {ms(6000), hide}, {ms(7250), showSign}, {ms(8000), hide}},
		},
		{
			name: "a new kind while shown keeps the highlight reached",
			calls: []call{
				started(ms(0), session.Authenticate), tick(ms(250)), tick(ms(5250)),
				started(ms(6000), session.Sign), tick(ms(10250)),
			},
			want: []given{{ms(250), showAuth}, {ms(5250), authPromptHighlight}, {ms(6000), signPromptHighlight}, {ms(10250), signScreenHighlight}},
		},
		{
			name:  "ended with nothing shown or pending gives nothing",
			calls: []call{ended(ms(0)), tick(ms(500))},
			want:  nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := run(c.calls...); !slices.Equal(got, c.want) {
				t.Fatalf("got  %+v\nwant %+v", got, c.want)
			}
		})
	}
}

func TestNextDeadlineSaysWhenToTick(t *testing.T) {
	c := prompt.NewController(250 * time.Millisecond)
	if _, ok := c.NextDeadline(); ok {
		t.Fatal("idle controller should need no tick")
	}
	c.Started(session.Sign, ms(1000))
	if d, ok := c.NextDeadline(); !ok || !d.Equal(ms(1250)) {
		t.Fatalf("got %v, %v; want %v", d, ok, ms(1250))
	}
	c.Tick(ms(1250))
	if d, ok := c.NextDeadline(); !ok || !d.Equal(ms(6250)) {
		t.Fatalf("shown: got %v, %v; want the prompt highlight at %v", d, ok, ms(6250))
	}
	c.Tick(ms(6250))
	if d, ok := c.NextDeadline(); !ok || !d.Equal(ms(11250)) {
		t.Fatalf("prompt highlighted: got %v, %v; want the screen highlight at %v", d, ok, ms(11250))
	}
	c.Tick(ms(11250))
	if _, ok := c.NextDeadline(); ok {
		t.Fatal("fully highlighted: no tick is needed until something changes")
	}
}
