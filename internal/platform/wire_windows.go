//go:build windows

package platform

import (
  "time"

  "github.com/0x-jerry/q-toolbar/internal/platform/windows"
)

// Start reports selected text wherever Windows lets it be read.
func Start(onSelect func(string)) { windows.Start(onSelect) }

// SetSelectionEvents turns the selection-changed trigger on or off. It also
// catches selections made from the keyboard, which no mouse gesture reports.
func SetSelectionEvents(on bool) { windows.SetSelectionEvents(on) }

// SetGesture turns the mouse trigger on or off: a drag, or a double click.
func SetGesture(on bool) { windows.SetGesture(on) }

// ReadSelection reads the selection now, for the global shortcut, which has no
// gesture behind it. onText runs off the main thread and is not called when
// nothing is selected.
func ReadSelection(onText func(string)) { windows.ReadSelection(onText) }

// OnRelease reports every left-button release, wherever it happens.
func OnRelease(fn func(MouseRelease)) {
  windows.OnRelease(func(x, y int, at time.Time) {
    fn(MouseRelease{Point: Point{X: x, Y: y}, At: at})
  })
}
