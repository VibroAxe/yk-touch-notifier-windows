// Package prompt decides when the Touch Prompt shows, escalates and hides. It
// is pure: time comes in as arguments, so it is tested with a fake clock.
package prompt

import (
	"time"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/session"
)

// Highlight is how insistent the Touch Prompt is: it escalates the longer a
// Touch Wait goes on.
type Highlight int

const (
	NoHighlight     Highlight = iota // the Touch Prompt alone
	PromptHighlight                  // plus a glow round the Touch Prompt
	ScreenHighlight                  // plus a glow round the whole monitor
)

// Escalation delays, from the Touch Prompt showing.
const (
	PromptHighlightAfter = 5 * time.Second
	ScreenHighlightAfter = 10 * time.Second
)

// Instruction tells the Prompt Window what to do.
type Instruction struct {
	Show      bool
	Kind      session.Kind // set when Show is true
	Highlight Highlight    // set when Show is true
}

// Controller turns Touch Wait events and clock ticks into Instructions.
type Controller struct {
	threshold time.Duration
	pending   bool // a Touch Wait has started but the Threshold has not passed
	kind      session.Kind
	showAt    time.Time
	shown     bool
	shownAt   time.Time
	highlight Highlight
}

// NewController returns a Controller that waits threshold before showing.
func NewController(threshold time.Duration) *Controller {
	return &Controller{threshold: threshold}
}

// Started records that a Touch Wait began for kind at now.
func (c *Controller) Started(kind session.Kind, now time.Time) []Instruction {
	c.kind = kind
	if c.shown {
		return []Instruction{c.show()}
	}
	c.pending, c.showAt = true, now.Add(c.threshold)
	return c.Tick(now)
}

// Ended records that the Touch Wait ended at now.
func (c *Controller) Ended(now time.Time) []Instruction {
	c.pending = false
	if c.shown {
		c.shown, c.highlight = false, NoHighlight
		return []Instruction{{Show: false}}
	}
	return nil
}

// Tick tells the Controller the time is now; call it at NextDeadline.
func (c *Controller) Tick(now time.Time) []Instruction {
	if c.pending && !now.Before(c.showAt) {
		c.pending, c.shown, c.shownAt, c.highlight = false, true, now, NoHighlight
		return []Instruction{c.show()}
	}
	if at, ok := c.nextHighlight(); ok && !now.Before(at) {
		c.highlight++
		return []Instruction{c.show()}
	}
	return nil
}

// NextDeadline is when Tick next needs calling, if at all.
func (c *Controller) NextDeadline() (time.Time, bool) {
	if c.pending {
		return c.showAt, true
	}
	return c.nextHighlight()
}

func (c *Controller) show() Instruction {
	return Instruction{Show: true, Kind: c.kind, Highlight: c.highlight}
}

// nextHighlight is when the shown Touch Prompt next escalates, if it will.
func (c *Controller) nextHighlight() (time.Time, bool) {
	if !c.shown {
		return time.Time{}, false
	}
	switch c.highlight {
	case NoHighlight:
		return c.shownAt.Add(PromptHighlightAfter), true
	case PromptHighlight:
		return c.shownAt.Add(ScreenHighlightAfter), true
	}
	return time.Time{}, false
}
