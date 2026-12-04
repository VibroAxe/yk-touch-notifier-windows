// Package prompt decides when the Touch Prompt shows and hides. It is pure:
// time comes in as arguments, so it is tested with a fake clock.
package prompt

import (
	"time"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/session"
)

// Instruction tells the Prompt Window what to do.
type Instruction struct {
	Show bool
	Kind session.Kind // set when Show is true
}

// Controller turns Touch Wait events and clock ticks into Instructions.
type Controller struct {
	threshold time.Duration
	pending   bool // a Touch Wait has started but the Threshold has not passed
	kind      session.Kind
	showAt    time.Time
	shown     bool
}

// NewController returns a Controller that waits threshold before showing.
func NewController(threshold time.Duration) *Controller {
	return &Controller{threshold: threshold}
}

// Started records that a Touch Wait began for kind at now.
func (c *Controller) Started(kind session.Kind, now time.Time) []Instruction {
	c.kind = kind
	if c.shown {
		return []Instruction{{Show: true, Kind: kind}}
	}
	c.pending, c.showAt = true, now.Add(c.threshold)
	return c.Tick(now)
}

// Ended records that the Touch Wait ended at now.
func (c *Controller) Ended(now time.Time) []Instruction {
	c.pending = false
	if c.shown {
		c.shown = false
		return []Instruction{{Show: false}}
	}
	return nil
}

// Tick tells the Controller the time is now; call it at NextDeadline.
func (c *Controller) Tick(now time.Time) []Instruction {
	if c.pending && !now.Before(c.showAt) {
		c.pending, c.shown = false, true
		return []Instruction{{Show: true, Kind: c.kind}}
	}
	return nil
}

// NextDeadline is when Tick next needs calling, if at all.
func (c *Controller) NextDeadline() (time.Time, bool) {
	return c.showAt, c.pending
}
