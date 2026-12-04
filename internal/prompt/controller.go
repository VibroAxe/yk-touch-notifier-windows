// Package prompt decides when the Touch Prompt shows, escalates and hides. It
// is pure: time comes in as arguments, so it is tested with a fake clock.
package prompt

import (
	"time"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/session"
)

// Never, as a highlight delay, turns that highlight off.
const Never time.Duration = -1

// TestPromptFor is how long the test prompt shows.
const TestPromptFor = 3 * time.Second

// SafetyHideAfter is how long after showing the Touch Prompt hides itself if
// the Touch Wait never ends.
const SafetyHideAfter = 60 * time.Second

// Timing says when things happen. The highlight delays count from the Touch
// Prompt showing: 0 means at once, Never means not at all.
type Timing struct {
	Threshold            time.Duration
	PromptHighlightAfter time.Duration
	ScreenHighlightAfter time.Duration
}

// Instruction tells the Prompt Window what to do.
type Instruction struct {
	Show            bool
	Kind            session.Kind // the rest are set when Show is true
	PromptHighlight bool         // a glow round the Touch Prompt
	ScreenHighlight bool         // a glow round the whole monitor
}

// Controller turns Touch Wait events and clock ticks into Instructions.
type Controller struct {
	timing  Timing
	pending bool // a Touch Wait has started but the Threshold has not passed
	kind    session.Kind
	showAt  time.Time
	shown   bool
	shownAt time.Time
	lit     struct{ prompt, screen bool }
	// silenced: closed, or hidden by the safety limit; nothing shows again
	// until the Touch Wait ends
	silenced bool
	paused   bool // Pause prompts from the tray: Touch Waits never show
	test     bool // what is shown is the test prompt, not a Touch Wait
}

// NewController returns a Controller working to timing.
func NewController(timing Timing) *Controller {
	return &Controller{timing: timing}
}

// Started records that a Touch Wait began for kind at now.
func (c *Controller) Started(kind session.Kind, now time.Time) []Instruction {
	c.kind = kind
	if c.silenced || c.paused {
		return nil
	}
	if c.shown && !c.test {
		return []Instruction{c.show()}
	}
	c.pending, c.showAt = true, now.Add(c.timing.Threshold)
	return c.Tick(now)
}

// Ended records that the Touch Wait ended at now.
func (c *Controller) Ended(now time.Time) []Instruction {
	c.pending, c.silenced = false, false
	if c.shown && !c.test {
		c.hide()
		return []Instruction{{Show: false}}
	}
	return nil
}

// Dismissed records that the close button was pressed at now: the Touch
// Prompt hides for the rest of this Touch Wait.
func (c *Controller) Dismissed(now time.Time) []Instruction {
	if !c.shown {
		return nil
	}
	if c.test {
		c.hide()
		return []Instruction{{Show: false}}
	}
	return c.silence()
}

// TestPrompt shows the Touch Prompt for TestPromptFor, as the tray's Show
// test prompt asks.
func (c *Controller) TestPrompt(now time.Time) []Instruction {
	c.test, c.shown, c.shownAt, c.kind = true, true, now, session.Sign
	c.light(now)
	return []Instruction{c.show()}
}

// Paused records that Touch Prompts were paused at now.
func (c *Controller) Paused(now time.Time) []Instruction {
	c.paused, c.pending = true, false
	if c.shown {
		c.hide()
		return []Instruction{{Show: false}}
	}
	return nil
}

// Resumed records that Touch Prompts were resumed at now.
func (c *Controller) Resumed(now time.Time) []Instruction {
	c.paused = false
	return nil
}

// Tick tells the Controller the time is now; call it at NextDeadline.
func (c *Controller) Tick(now time.Time) []Instruction {
	if c.pending && !now.Before(c.showAt) {
		c.hide() // a test prompt gives way to the real one
		c.pending, c.shown, c.shownAt = false, true, now
		c.light(now)
		return []Instruction{c.show()}
	}
	if !c.shown {
		return nil
	}
	if c.test && !now.Before(c.shownAt.Add(TestPromptFor)) {
		c.hide()
		return []Instruction{{Show: false}}
	}
	if !now.Before(c.shownAt.Add(SafetyHideAfter)) {
		return c.silence()
	}
	if c.light(now) {
		return []Instruction{c.show()}
	}
	return nil
}

// NextDeadline is when Tick next needs calling, if at all.
func (c *Controller) NextDeadline() (time.Time, bool) {
	var next time.Time
	soonest := func(at time.Time) {
		if next.IsZero() || at.Before(next) {
			next = at
		}
	}
	if c.pending {
		soonest(c.showAt)
	}
	if c.shown {
		if c.test {
			soonest(c.shownAt.Add(TestPromptFor))
		}
		soonest(c.shownAt.Add(SafetyHideAfter))
		for _, h := range c.highlights() {
			if at, ok := h.due(); ok {
				soonest(at)
			}
		}
	}
	return next, !next.IsZero()
}

// highlight is one highlight's switch and its delay.
type highlight struct {
	lit   *bool
	after time.Duration
	from  time.Time
}

// due is when an unlit, enabled highlight lights.
func (h highlight) due() (time.Time, bool) {
	if *h.lit || h.after < 0 {
		return time.Time{}, false
	}
	return h.from.Add(h.after), true
}

func (c *Controller) highlights() []highlight {
	return []highlight{
		{&c.lit.prompt, c.timing.PromptHighlightAfter, c.shownAt},
		{&c.lit.screen, c.timing.ScreenHighlightAfter, c.shownAt},
	}
}

// light switches on every highlight due by now, saying if any changed.
func (c *Controller) light(now time.Time) bool {
	changed := false
	for _, h := range c.highlights() {
		if at, ok := h.due(); ok && !now.Before(at) {
			*h.lit, changed = true, true
		}
	}
	return changed
}

func (c *Controller) show() Instruction {
	return Instruction{Show: true, Kind: c.kind, PromptHighlight: c.lit.prompt, ScreenHighlight: c.lit.screen}
}

func (c *Controller) hide() {
	c.shown, c.test = false, false
	c.lit.prompt, c.lit.screen = false, false
}

func (c *Controller) silence() []Instruction {
	c.hide()
	c.silenced = true
	return []Instruction{{Show: false}}
}
