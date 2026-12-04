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

	signPromptHighlight = prompt.Instruction{Show: true, Kind: session.Sign, PromptHighlight: true}
	signScreenHighlight = prompt.Instruction{Show: true, Kind: session.Sign, PromptHighlight: true, ScreenHighlight: true}
	signScreenOnly      = prompt.Instruction{Show: true, Kind: session.Sign, ScreenHighlight: true}
	authPromptHighlight = prompt.Instruction{Show: true, Kind: session.Authenticate, PromptHighlight: true}
)

// standard is the default timing: Threshold 250 ms, Prompt Highlight 5 s and
// Screen Highlight 10 s after showing.
var standard = prompt.Timing{Threshold: 250 * time.Millisecond, PromptHighlightAfter: 5 * time.Second, ScreenHighlightAfter: 10 * time.Second}

func timing(promptAfter, screenAfter time.Duration) *prompt.Timing {
	t := standard
	t.PromptHighlightAfter, t.ScreenHighlightAfter = promptAfter, screenAfter
	return &t
}

// run drives a Controller through calls and collects every Instruction it
// gives, with the time it gave it.
type call struct {
	at        time.Time
	started   *session.Kind // nil: one of the others, or a tick
	ended     bool
	dismissed bool
	paused    bool
	resumed   bool
	test      bool
}

func started(at time.Time, k session.Kind) call { return call{at: at, started: &k} }
func ended(at time.Time) call                   { return call{at: at, ended: true} }
func tick(at time.Time) call                    { return call{at: at} }
func dismissed(at time.Time) call               { return call{at: at, dismissed: true} }
func paused(at time.Time) call                  { return call{at: at, paused: true} }
func resumed(at time.Time) call                 { return call{at: at, resumed: true} }
func testPrompt(at time.Time) call              { return call{at: at, test: true} }

type given struct {
	at time.Time
	in prompt.Instruction
}

func run(tm prompt.Timing, calls ...call) []given {
	c := prompt.NewController(tm)
	var out []given
	for _, cl := range calls {
		var ins []prompt.Instruction
		switch {
		case cl.started != nil:
			ins = c.Started(*cl.started, cl.at)
		case cl.ended:
			ins = c.Ended(cl.at)
		case cl.dismissed:
			ins = c.Dismissed(cl.at)
		case cl.paused:
			ins = c.Paused(cl.at)
		case cl.resumed:
			ins = c.Resumed(cl.at)
		case cl.test:
			ins = c.TestPrompt(cl.at)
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
		name   string
		timing *prompt.Timing // nil: standard
		calls  []call
		want   []given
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
			name: "the close button hides the prompt for the rest of this Touch Wait only",
			calls: []call{
				started(ms(0), session.Sign), tick(ms(250)), dismissed(ms(2000)),
				tick(ms(5250)), tick(ms(10250)), started(ms(11000), session.Sign), ended(ms(12000)),
				started(ms(13000), session.Authenticate), tick(ms(13250)),
			},
			want: []given{{ms(250), showSign}, {ms(2000), hide}, {ms(13250), showAuth}},
		},
		{
			name:  "the close button with nothing shown does nothing",
			calls: []call{dismissed(ms(0)), started(ms(100), session.Sign), dismissed(ms(200)), tick(ms(350))},
			want:  []given{{ms(350), showSign}},
		},
		{
			name: "hides itself 60 s after showing if the Touch Wait never ends",
			calls: []call{
				started(ms(0), session.Sign), tick(ms(250)), tick(ms(5250)), tick(ms(10250)),
				tick(ms(60249)), tick(ms(60250)), tick(ms(90000)), ended(ms(120000)),
				started(ms(121000), session.Sign), tick(ms(121250)),
			},
			want: []given{{ms(250), showSign}, {ms(5250), signPromptHighlight}, {ms(10250), signScreenHighlight}, {ms(60250), hide}, {ms(121250), showSign}},
		},
		{
			name:   "a highlight set to 0 is on from the moment the prompt shows",
			timing: timing(0, 10*time.Second),
			calls:  []call{started(ms(0), session.Sign), tick(ms(250)), tick(ms(5250)), tick(ms(10250))},
			want:   []given{{ms(250), signPromptHighlight}, {ms(10250), signScreenHighlight}},
		},
		{
			name:   "a highlight set to Never never comes",
			timing: timing(prompt.Never, 10*time.Second),
			calls:  []call{started(ms(0), session.Sign), tick(ms(250)), tick(ms(5250)), tick(ms(10250)), ended(ms(12000))},
			want:   []given{{ms(250), showSign}, {ms(10250), signScreenOnly}, {ms(12000), hide}},
		},
		{
			name:   "both highlights off: the prompt alone until the safety limit",
			timing: timing(prompt.Never, prompt.Never),
			calls:  []call{started(ms(0), session.Sign), tick(ms(250)), tick(ms(5250)), tick(ms(10250)), tick(ms(60250))},
			want:   []given{{ms(250), showSign}, {ms(60250), hide}},
		},
		{
			name:   "the Screen Highlight may come first",
			timing: timing(8*time.Second, 3*time.Second),
			calls:  []call{started(ms(0), session.Sign), tick(ms(250)), tick(ms(3250)), tick(ms(8250))},
			want:   []given{{ms(250), showSign}, {ms(3250), signScreenOnly}, {ms(8250), signScreenHighlight}},
		},
		{
			name:   "highlights due together come in one Instruction",
			timing: timing(4*time.Second, 4*time.Second),
			calls:  []call{started(ms(0), session.Sign), tick(ms(250)), tick(ms(4250))},
			want:   []given{{ms(250), showSign}, {ms(4250), signScreenHighlight}},
		},
		{
			name:  "paused: a Touch Wait never shows",
			calls: []call{paused(ms(0)), started(ms(100), session.Sign), tick(ms(350)), tick(ms(10350)), ended(ms(12000))},
			want:  nil,
		},
		{
			name:  "pausing hides the Touch Prompt, highlights included",
			calls: []call{started(ms(0), session.Sign), tick(ms(250)), tick(ms(5250)), paused(ms(6000)), tick(ms(10250)), ended(ms(12000))},
			want:  []given{{ms(250), showSign}, {ms(5250), signPromptHighlight}, {ms(6000), hide}},
		},
		{
			name:  "pausing within the Threshold stops the Touch Prompt showing",
			calls: []call{started(ms(0), session.Sign), paused(ms(100)), tick(ms(250)), ended(ms(3000))},
			want:  nil,
		},
		{
			name: "resuming prompts again from the next Touch Wait",
			calls: []call{
				paused(ms(0)), started(ms(100), session.Sign), resumed(ms(1000)), tick(ms(1250)), ended(ms(3000)),
				started(ms(4000), session.Authenticate), tick(ms(4250)), ended(ms(5000)),
			},
			want: []given{{ms(4250), showAuth}, {ms(5000), hide}},
		},
		{
			name:  "the test prompt shows at once for 3 s",
			calls: []call{testPrompt(ms(0)), tick(ms(2999)), tick(ms(3000)), tick(ms(5000))},
			want:  []given{{ms(0), showSign}, {ms(3000), hide}},
		},
		{
			name:  "the test prompt shows even while paused",
			calls: []call{paused(ms(0)), testPrompt(ms(1000)), tick(ms(4000))},
			want:  []given{{ms(1000), showSign}, {ms(4000), hide}},
		},
		{
			name:   "the test prompt follows the highlight settings",
			timing: timing(0, 2*time.Second),
			calls:  []call{testPrompt(ms(0)), tick(ms(2000)), tick(ms(3000))},
			want:   []given{{ms(0), signPromptHighlight}, {ms(2000), signScreenHighlight}, {ms(3000), hide}},
		},
		{
			name:  "closing the test prompt does not silence the next Touch Wait",
			calls: []call{testPrompt(ms(0)), dismissed(ms(1000)), tick(ms(3000)), started(ms(4000), session.Sign), tick(ms(4250))},
			want:  []given{{ms(0), showSign}, {ms(1000), hide}, {ms(4250), showSign}},
		},
		{
			name:  "a Touch Wait ending within the Threshold leaves the test prompt alone",
			calls: []call{testPrompt(ms(0)), started(ms(500), session.Authenticate), ended(ms(600)), tick(ms(3000))},
			want:  []given{{ms(0), showSign}, {ms(3000), hide}},
		},
		{
			name: "a Touch Wait during the test prompt takes it over",
			calls: []call{
				testPrompt(ms(0)), started(ms(1000), session.Authenticate), tick(ms(1250)),
				tick(ms(3000)), tick(ms(6250)), ended(ms(7000)),
			},
			want: []given{{ms(0), showSign}, {ms(1250), showAuth}, {ms(6250), authPromptHighlight}, {ms(7000), hide}},
		},
		{
			name:  "ended with nothing shown or pending gives nothing",
			calls: []call{ended(ms(0)), tick(ms(500))},
			want:  nil,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tm := standard
			if c.timing != nil {
				tm = *c.timing
			}
			if got := run(tm, c.calls...); !slices.Equal(got, c.want) {
				t.Fatalf("got  %+v\nwant %+v", got, c.want)
			}
		})
	}
}

func TestNextDeadlineSaysWhenToTick(t *testing.T) {
	c := prompt.NewController(standard)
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
	if d, ok := c.NextDeadline(); !ok || !d.Equal(ms(61250)) {
		t.Fatalf("fully highlighted: got %v, %v; want the safety hide at %v", d, ok, ms(61250))
	}
	c.Tick(ms(61250))
	if _, ok := c.NextDeadline(); ok {
		t.Fatal("hidden by the safety limit: no tick is needed until something changes")
	}
}

func TestNextDeadlineEndsTheTestPrompt(t *testing.T) {
	c := prompt.NewController(standard)
	c.TestPrompt(ms(0))
	if d, ok := c.NextDeadline(); !ok || !d.Equal(ms(3000)) {
		t.Fatalf("got %v, %v; want the test prompt's end at %v", d, ok, ms(3000))
	}
	c.Started(session.Sign, ms(2900))
	if d, ok := c.NextDeadline(); !ok || !d.Equal(ms(3000)) {
		t.Fatalf("Threshold pending: got %v, %v; want the test prompt's end at %v", d, ok, ms(3000))
	}
}
