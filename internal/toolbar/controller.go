// Package toolbar shows the prompt bar beside the cursor.
package toolbar

import (
  "time"

  "github.com/egoist/mygo"

  "github.com/0x-jerry/q-toolbar/internal/model"
  "github.com/0x-jerry/q-toolbar/internal/placement"
  "github.com/0x-jerry/q-toolbar/internal/selection"
)

const (
  Item         = 30
  Height       = Item
  divider      = 1
  windowRadius = 10
  maxPrompts   = 12

  // The toolbar casts its own shadow: Windows gives a native one only to
  // a window with a caption, which the 30 DIP row is too short for.
  shadowBlur = 12
  shadowY    = 4
  // pad is the room the shadow takes around the row.
  pad = shadowBlur + shadowY
)

type Deps struct {
  Prompts        func() []model.Prompt
  OpenChat       func(promptID int64)
  ShowHub        func(tab string)
  ClearSelection func()
  T              func(key string, args ...any) string
}

type Controller struct {
  win     *mygo.Window
  deps    Deps
  index   int
  shownAt time.Time
}

func New(win *mygo.Window, deps Deps) *Controller {
  return &Controller{win: win, deps: deps, index: -1}
}

func (c *Controller) Show() {
  w, h := c.size()
  placement.Place(c.win, w, h, false, pad)
  // The halo around the row casts the shadow and takes no clicks: they go
  // to what is behind it.
  c.win.SetInputRegion([]mygo.Rectangle{{X: pad, Y: pad, Width: w, Height: h}})
  c.index = -1
  c.win.Invalidate()
  c.win.Show()
  c.win.Focus()
  c.shownAt = time.Now()
}

func (c *Controller) Hide() {
  if c.win != nil {
    c.win.Hide()
  }
}

func (c *Controller) Toggle() {
  if c.win.IsVisible() {
    c.Hide()
    return
  }
  if c.deps.ClearSelection != nil {
    c.deps.ClearSelection()
  }
  c.Show()
}

// OnRelease hides the toolbar when a click lands anywhere else, so a panel
// that never takes focus still goes away on the next click. The release
// that summoned the toolbar is never a dismissal.
func (c *Controller) OnRelease(ev selection.MouseRelease) {
  if c.win == nil || !c.win.IsVisible() || !ev.At.After(c.shownAt) {
    return
  }
  p := mygo.Screen.CursorScreenPoint()
  if placement.Inside(placement.Inset(c.win.Bounds(), pad), p.X, p.Y) {
    return
  }
  c.Hide()
}

func (c *Controller) size() (int, int) {
  n := len(c.deps.Prompts())
  if n > maxPrompts {
    n = maxPrompts
  }
  if n == 0 {
    return 200, Height
  }
  return n*Item + (n-1)*divider, Height
}
