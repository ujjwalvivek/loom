// Package loop times and paces a game loop. It has no dependencies, so every front end can use it.
package loop

import (
	"time"
)

type Loop struct {
	TargetFPS     int
	FixedTimestep float32
	Accumulator   float32
	LastTime      time.Time
	Running       bool

	nextFrame time.Time
}

func New(targetFPS int) *Loop {
	if targetFPS <= 0 {
		targetFPS = 60
	}
	return &Loop{
		TargetFPS:     targetFPS,
		FixedTimestep: 1.0 / float32(targetFPS),
		LastTime:      time.Now(),
		Running:       false,
	}
}

// Reset resets the timing baseline of the loop, preventing massive delta jumps.
func (l *Loop) Reset() {
	l.LastTime = time.Now()
	l.Accumulator = 0
	l.nextFrame = time.Time{}
}

// Wait sleeps until the next frame is due, capping the loop at TargetFPS.
// Deadlines advance by a fixed period so oversleeping does not lower the average rate.
func (l *Loop) Wait() {
	period := time.Second / time.Duration(l.TargetFPS)
	now := time.Now()
	l.nextFrame = l.nextFrame.Add(period)
	if behind := now.Sub(l.nextFrame); behind > period {
		// First frame, or a long stall: start again from here instead of rushing to catch up
		l.nextFrame = now
		return
	}
	time.Sleep(l.nextFrame.Sub(now))
}

// Tick updates the timer, returns the number of fixed updates to run, the frame's total delta time, and the alpha interpolation factor.
func (l *Loop) Tick() (int, float32, float32) {
	now := time.Now()
	dt := float32(now.Sub(l.LastTime).Seconds())
	l.LastTime = now

	// Prevent "spiral of death" (large spikes running too many ticks)
	if dt > 0.25 {
		dt = 0.25
	}

	l.Accumulator += dt

	ticks := 0
	for l.Accumulator >= l.FixedTimestep {
		ticks++
		l.Accumulator -= l.FixedTimestep
	}

	alpha := l.Accumulator / l.FixedTimestep
	return ticks, dt, alpha
}
