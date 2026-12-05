package selection

import (
  "math"
  "time"
)

type Point struct{ X, Y int }

type ClickState struct {
  down      Point
  downAt    time.Time
  lastClick time.Time
  lastPoint Point
}

const (
  dragThreshold = 5
  clickDelay    = 500 * time.Millisecond
)

func distance(a, b Point) float64 {
  dx, dy := float64(a.X-b.X), float64(a.Y-b.Y)
  return math.Sqrt(dx*dx + dy*dy)
}

func (s *ClickState) Press(p Point, now time.Time) {
  s.down = p
  s.downAt = now
}

// Release reports whether the gesture was a text selection: a drag, or the
// second click of a double click.
func (s *ClickState) Release(p Point, now time.Time) bool {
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
