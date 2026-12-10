//go:build windows

package windows

import (
  "math"
  "time"
)

type point struct{ X, Y int }

type clickState struct {
  down      point
  up        point
  downAt    time.Time
  lastClick time.Time
  lastPoint point
}

const (
  dragThreshold = 5
  clickDelay    = 500 * time.Millisecond
)

func distance(a, b point) float64 {
  dx, dy := float64(a.X-b.X), float64(a.Y-b.Y)
  return math.Sqrt(dx*dx + dy*dy)
}

func (s *clickState) Press(p point, now time.Time) {
  s.down = p
  s.downAt = now
}

// Release reports whether the gesture was a text selection: a drag, or the
// second click of a double click. The release point is kept either way, so
// the read can hit-test where the selection was made.
func (s *clickState) Release(p point, now time.Time) bool {
  s.up = p

  if distance(s.down, p) >= dragThreshold {
    s.lastClick = time.Time{}
    return true
  }

  doubleClick := !s.lastClick.IsZero() &&
    now.Sub(s.lastClick) < clickDelay &&
    distance(s.lastPoint, p) < dragThreshold

  s.lastClick = now
  s.lastPoint = p
  return doubleClick
}

// Gesture returns the points of the last press and release.
func (s *clickState) Gesture() (down, up point) { return s.down, s.up }
