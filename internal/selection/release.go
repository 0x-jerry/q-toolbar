package selection

import "time"

// MouseRelease is a left-button release, reported wherever it happens.
// Point is in screen pixels; At is when the button came up.
type MouseRelease struct {
  Point Point
  At    time.Time
}
