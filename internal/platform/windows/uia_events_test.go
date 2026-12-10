//go:build windows

package windows

import (
  "testing"
  "time"
)

func at(now time.Time, since time.Duration) int64 {
  return now.Add(-since).UnixNano()
}

func TestPumpWaitsForTheSelectionToSettle(t *testing.T) {
  now := time.Now()
  p := pumpState{event: at(now, 100*time.Millisecond)}

  if p.due(now, time.Second, false) {
    t.Fatal("an event 100ms old is still settling")
  }
  if !p.due(now.Add(quietWindow), time.Second, false) {
    t.Fatal("a settled event should be read")
  }
}

func TestPumpWaitsForTheMouseButton(t *testing.T) {
  now := time.Now()
  p := pumpState{event: at(now, time.Second)}

  if p.due(now, time.Second, true) {
    t.Fatal("a selection being dragged is not final")
  }
}

// Every caret move while typing raises the event; reading each one would read
// twice a second for as long as someone types.
func TestPumpWaitsForTheKeyboard(t *testing.T) {
  now := time.Now()
  p := pumpState{event: at(now, time.Second)}

  if p.due(now, 50*time.Millisecond, false) {
    t.Fatal("typing is still in progress")
  }
  if !p.due(now, quietWindow, false) {
    t.Fatal("a quiet keyboard should let the read through")
  }
}

func TestPumpReadsEachEventOnce(t *testing.T) {
  now := time.Now()
  p := pumpState{event: at(now, time.Second)}

  if !p.due(now, time.Second, false) {
    t.Fatal("the event should be due")
  }
  p.handled()
  if p.due(now.Add(time.Second), time.Second, false) {
    t.Fatal("the same event should not be read twice")
  }

  p.event = at(now, 10*time.Millisecond)
  if p.due(now, time.Second, false) {
    t.Fatal("a newer event is still settling")
  }
}

func TestPumpWithoutEvents(t *testing.T) {
  var p pumpState
  if p.due(time.Now(), time.Second, false) {
    t.Fatal("no event, nothing to read")
  }
}

func TestMouseMade(t *testing.T) {
  now := time.Now()

  if mouseMade(now, 0) {
    t.Fatal("no click, so the selection is not the mouse's")
  }
  if !mouseMade(now, at(now, 200*time.Millisecond)) {
    t.Fatal("a selection right after a click belongs to the mouse")
  }
  if mouseMade(now, at(now, mouseWindow)) {
    t.Fatal("a click older than the window does not")
  }
}
