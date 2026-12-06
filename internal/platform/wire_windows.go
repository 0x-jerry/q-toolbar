//go:build windows

package platform

import (
  "time"

  "github.com/0x-jerry/q-toolbar/internal/platform/windows"
)

// Start reports selected text wherever Windows lets it be read.
func Start(onSelect func(string)) { windows.Start(onSelect) }

// OnRelease reports every left-button release, wherever it happens.
func OnRelease(fn func(MouseRelease)) {
  windows.OnRelease(func(x, y int, at time.Time) {
    fn(MouseRelease{Point: Point{X: x, Y: y}, At: at})
  })
}
