//go:build windows

package windows

import (
  "testing"
  "time"
)

func TestDragIsSelection(t *testing.T) {
  var s clickState
  now := time.Now()
  s.Press(point{10, 10}, now)
  if !s.Release(point{60, 40}, now.Add(200*time.Millisecond)) {
    t.Fatal("a drag should count as a selection")
  }
}

func TestSingleClickIsNotSelection(t *testing.T) {
  var s clickState
  now := time.Now()
  s.Press(point{10, 10}, now)
  if s.Release(point{11, 11}, now.Add(80*time.Millisecond)) {
    t.Fatal("a single click should not count")
  }
}

func TestDoubleClickIsSelection(t *testing.T) {
  var s clickState
  now := time.Now()
  s.Press(point{10, 10}, now)
  s.Release(point{10, 10}, now.Add(60*time.Millisecond))

  s.Press(point{11, 10}, now.Add(200*time.Millisecond))
  if !s.Release(point{11, 10}, now.Add(260*time.Millisecond)) {
    t.Fatal("the second click of a double click should count")
  }
}

func TestSlowSecondClickIsNotSelection(t *testing.T) {
  var s clickState
  now := time.Now()
  s.Press(point{10, 10}, now)
  s.Release(point{10, 10}, now.Add(50*time.Millisecond))

  s.Press(point{10, 10}, now.Add(time.Second))
  if s.Release(point{10, 10}, now.Add(time.Second+50*time.Millisecond)) {
    t.Fatal("clicks a second apart are not a double click")
  }
}

// The release point is where the read hit-tests, so both ends of the drag
// have to survive classification.
func TestGestureKeepsBothPoints(t *testing.T) {
  var s clickState
  now := time.Now()
  s.Press(point{100, 200}, now)
  s.Release(point{300, 400}, now.Add(200*time.Millisecond))

  down, up := s.Gesture()
  if down != (point{100, 200}) || up != (point{300, 400}) {
    t.Fatalf("gesture = %v..%v, want {100 200}..{300 400}", down, up)
  }
}

// A double click is a selection with no drag: both points are the same.
func TestGestureOfDoubleClick(t *testing.T) {
  var s clickState
  now := time.Now()
  s.Press(point{50, 60}, now)
  s.Release(point{50, 60}, now.Add(50*time.Millisecond))
  s.Press(point{50, 60}, now.Add(200*time.Millisecond))
  s.Release(point{50, 60}, now.Add(250*time.Millisecond))

  down, up := s.Gesture()
  if down != up {
    t.Fatalf("gesture = %v..%v, want one point", down, up)
  }
}
