package app

import (
  "strings"
  "time"

  "github.com/egoist/mygo"
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/icons"
  "github.com/0x-jerry/q-toolbar/internal/model"
  "github.com/0x-jerry/q-toolbar/internal/selection"
)

const (
  toolbarItem         = 30
  toolbarDivider      = 1
  toolbarWindowRadius = 10
  toolbarHeight       = toolbarItem
)

// The toolbar casts its own shadow: Windows gives a native one only to a
// window with a caption, which the 30 DIP row is too short for.
const (
  toolbarShadowBlur = 12
  toolbarShadowY    = 4
  // toolbarPad is the room the shadow takes around the row: the window is
  // larger than the row by it on each side.
  toolbarPad = toolbarShadowBlur + toolbarShadowY
)

func (a *App) toolbarSize() (int, int) {
  n := len(a.prompts)
  if n > maxToolbarPrompts {
    n = maxToolbarPrompts
  }
  if n == 0 {
    return 200, toolbarHeight
  }
  width := n*toolbarItem + (n-1)*toolbarDivider
  return width, toolbarHeight
}

func (a *App) showToolbar() {
  w, h := a.toolbarSize()
  a.placeWindow(a.toolbar, w, h, false, toolbarPad)
  // The halo around the row casts the shadow and takes no clicks: they go
  // to what is behind it.
  a.toolbar.SetInputRegion([]mygo.Rectangle{{X: toolbarPad, Y: toolbarPad, Width: w, Height: h}})
  a.toolbarIndex = -1
  a.toolbar.Invalidate()
  a.toolbar.Show()
  a.toolbar.Focus()
  a.toolbarShownAt = time.Now()
}

func (a *App) hideToolbar() {
  if a.toolbar != nil {
    a.toolbar.Hide()
  }
}

// onToolbarRelease hides the toolbar when a click lands anywhere else, so a
// panel that never takes focus still goes away on the next click. The release
// that summoned the toolbar is never a dismissal.
func (a *App) onToolbarRelease(ev selection.MouseRelease) {
  if a.toolbar == nil || !a.toolbar.IsVisible() || !ev.At.After(a.toolbarShownAt) {
    return
  }
  p := mygo.Screen.CursorScreenPoint()
  if inside(inset(a.toolbar.Bounds(), toolbarPad), p.X, p.Y) {
    return
  }
  a.hideToolbar()
}

func inside(r mygo.Rectangle, x, y int) bool {
  return x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height
}

func inset(r mygo.Rectangle, pad int) mygo.Rectangle {
  return mygo.Rectangle{X: r.X + pad, Y: r.Y + pad, Width: r.Width - 2*pad, Height: r.Height - 2*pad}
}

func (a *App) toggleToolbar() {
  if a.toolbar.IsVisible() {
    a.hideToolbar()
    return
  }
  a.selection = ""
  a.showToolbar()
}

// placeWindow puts w beside the cursor, width and height being the size of
// what it shows: pad is the room it keeps around them for a shadow.
func (a *App) placeWindow(w *mygo.Window, width, height int, above bool, pad int) {
  w.SetContentSize(width+2*pad, height+2*pad)

  cursor := mygo.Screen.CursorScreenPoint()
  area := mygo.Screen.DisplayNearestPoint(cursor).WorkArea

  x := cursor.X - 16
  y := cursor.Y + 16
  if above || y+height > area.Y+area.Height {
    y = cursor.Y - height - 16
  }
  if x+width > area.X+area.Width {
    x = area.X + area.Width - width - 8
  }
  if x < area.X {
    x = area.X + 8
  }
  if y < area.Y {
    y = area.Y + 8
  }
  w.SetPosition(x-pad, y-pad)
}

func (a *App) viewToolbar(c *ui.Context) {
  t := c.Theme()
  c.Root().Background(ui.Transparent).Padding(toolbarPad)
  a.toolbarKeys(c)

  card := ui.Row(c).Fill().
    Radius(toolbarWindowRadius).
    Border(1, t.Border).
    Background(t.Background).
    Shadow(0, toolbarShadowY, toolbarShadowBlur, 0, toolbarShadowColor(t))
  card.Children(func() {
    // The clip cuts the shadow away, so it goes inside the card.
    row := ui.Row(c).Fill().
      AlignItems(ui.Center).
      ClipInset(0, 0, 0, 0, toolbarWindowRadius-1)
    if len(a.prompts) == 0 {
      row = row.Justify(ui.Center)
    }
    row.Children(func() {
      if len(a.prompts) == 0 {
        a.toolbarSetup(c)
        return
      }

      visible := a.prompts
      if len(visible) > maxToolbarPrompts {
        visible = visible[:maxToolbarPrompts]
      }

      for i, prompt := range visible {
        if i > 0 {
          ui.Box(c).Width(toolbarDivider).Height(12).Background(t.Border)
        }
        a.toolbarItem(c, i, prompt)
      }
    })
  })
}

func (a *App) toolbarSetup(c *ui.Context) {
  t := c.Theme()
  label := a.tr("toolbar.setup")
  btn := ui.ButtonBase(c).
    Label(label).
    Padding(0, 10).
    Height(toolbarItem)

  hovered := btn.Hovered()
  fg := t.Text
  if hovered {
    btn = btn.Background(toolbarTint(t))
    fg = t.Accent
  }
  btn.Children(func() { ui.Text(c, label).FontSize(11).TextColor(fg) })

  if btn.Clicked() {
    a.hideToolbar()
    a.showHub("prompts")
  }
}

func toolbarShadowColor(t *ui.Theme) ui.Color {
  if t.Dark {
    return ui.RGBA(0, 0, 0, 0.45)
  }
  return ui.RGBA(0, 0, 0, 0.18)
}

func toolbarTint(t *ui.Theme) ui.Color {
  if t.Dark {
    return t.Accent.Alpha(0.18)
  }
  return t.Accent.Alpha(0.12)
}

func (a *App) toolbarItem(c *ui.Context, i int, prompt model.Prompt) {
  t := c.Theme()
  item := ui.ButtonBase(c).
    Label(prompt.Name).
    Size(toolbarItem, toolbarItem)

  press := item.Pressed()
  hovered := item.Hovered()
  fg := t.Text
  switch {
  case press:
    item = item.Background(t.AccentPressed)
    fg = t.AccentText
  case i == a.toolbarIndex:
    item = item.Background(t.Accent)
    fg = t.AccentText
  case hovered:
    item = item.Background(toolbarTint(t))
    fg = t.Accent
  }

  item.Children(func() {
    if svg := icons.Get(prompt.Icon); svg != nil {
      ui.Icon(c, svg).FontSize(16).TextColor(fg)
    } else {
      ui.Text(c, initial(prompt.Name)).FontSize(12).Bold().TextColor(fg)
    }
  })
  if item.Clicked() {
    a.openChat(prompt.ID)
  }
}

func (a *App) toolbarKeys(c *ui.Context) {
  if c.Shortcut(0, ui.KeyEscape) {
    a.hideToolbar()
    return
  }

  n := len(a.prompts)
  if n == 0 {
    return
  }
  if n > maxToolbarPrompts {
    n = maxToolbarPrompts
  }

  if c.Shortcut(0, ui.KeyRight) || c.Shortcut(0, ui.KeyDown) {
    a.toolbarIndex = (a.toolbarIndex + 1) % n
  }
  if c.Shortcut(0, ui.KeyLeft) || c.Shortcut(0, ui.KeyUp) {
    if a.toolbarIndex < 0 {
      a.toolbarIndex = n - 1
    } else {
      a.toolbarIndex = (a.toolbarIndex - 1 + n) % n
    }
  }
  if c.Shortcut(0, ui.KeyEnter) && a.toolbarIndex >= 0 && a.toolbarIndex < n {
    a.openChat(a.prompts[a.toolbarIndex].ID)
    return
  }

  digits := []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6, ui.Key7, ui.Key8, ui.Key9}
  for i, key := range digits {
    if i < n && c.Shortcut(0, key) {
      a.openChat(a.prompts[i].ID)
      return
    }
  }
}

func initial(name string) string {
  runes := []rune(strings.TrimSpace(name))
  if len(runes) == 0 {
    return "?"
  }
  return strings.ToUpper(string(runes[0]))
}
