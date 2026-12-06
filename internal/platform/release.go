package platform

import "time"

type Point struct{ X, Y int }

// MouseRelease is a left-button release, reported wherever it happens.
// Point is in screen pixels; At is when the button came up.
type MouseRelease struct {
  Point Point
  At    time.Time
}
