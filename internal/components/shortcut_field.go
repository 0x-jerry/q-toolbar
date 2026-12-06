package components

import (
  "strconv"
  "strings"

  "github.com/egoist/mygo/ui"
)

// ShortcutField shows an accelerator and records the one whose keys are
// pressed while it has the focus. A click starts recording; the keys taken,
// Escape, or the focus leaving it stop.
type ShortcutField struct {
  Value       *string
  Recording   *bool
  Placeholder string
  OnChange    func()
}

func (f ShortcutField) Render(c *ui.Context) ui.Element {
  t := c.Theme()

  el := ui.Box(c).
    Focusable().
    Grow(1).
    Padding(t.Space(1.5), t.Space(2.5)).
    Radius(t.Radius).
    Background(t.Surface).
    Border(1, t.Border).
    HandleInput(func(ev ui.InputEvent) bool {
      if !*f.Recording || ev.Kind != ui.InputKeyDown {
        return false
      }
      if ev.Key == ui.KeyEscape {
        *f.Recording = false
        return true
      }
      key := ev.Key
      if key == ui.KeyUnknown {
        key = ev.PhysicalKey
      }
      acc, ok := accelerator(ev.Mods, key)
      if !ok {
        return true
      }
      *f.Value, *f.Recording = acc, false
      if f.OnChange != nil {
        f.OnChange()
      }
      return true
    })

  focused := el.Focused()
  if *f.Recording && !focused {
    *f.Recording = false
  }
  if focused && el.Clicked() {
    *f.Recording = true
  }

  label, color := *f.Value, t.Text
  if label == "" || *f.Recording {
    label, color = f.Placeholder, t.TextMuted
  }
  if *f.Recording {
    el.Border(1, t.Accent)
  }

  el.Children(func() {
    ui.Text(c, label).TextColor(color)
  })
  return el
}

// accelerator writes the keys of a shortcut the way mygo.GlobalShortcut
// reads them, as in Ctrl+Alt+Space, and reports false for a key a global
// shortcut cannot take.
func accelerator(mods ui.Modifiers, key ui.Key) (string, bool) {
  if mods == 0 {
    return "", false
  }
  name, ok := keyName(key)
  if !ok {
    return "", false
  }

  var parts []string
  if mods&ui.Super != 0 {
    parts = append(parts, "Super")
  }
  if mods&ui.Ctrl != 0 {
    parts = append(parts, "Ctrl")
  }
  if mods&ui.Alt != 0 {
    parts = append(parts, "Alt")
  }
  if mods&ui.Shift != 0 {
    parts = append(parts, "Shift")
  }
  return strings.Join(append(parts, name), "+"), true
}

func keyName(key ui.Key) (string, bool) {
  switch {
  case key >= ui.KeyA && key <= ui.KeyZ:
    return string(rune('A' + key - ui.KeyA)), true
  case key >= ui.Key0 && key <= ui.Key9:
    return string(rune('0' + key - ui.Key0)), true
  case key >= ui.KeyF1 && key <= ui.KeyF12:
    return "F" + strconv.Itoa(int(key-ui.KeyF1)+1), true
  }

  switch key {
  case ui.KeyEnter:
    return "Enter", true
  case ui.KeyTab:
    return "Tab", true
  case ui.KeySpace:
    return "Space", true
  case ui.KeyBackspace:
    return "Backspace", true
  case ui.KeyDelete:
    return "Delete", true
  case ui.KeyInsert:
    return "Insert", true
  case ui.KeyHome:
    return "Home", true
  case ui.KeyEnd:
    return "End", true
  case ui.KeyPageUp:
    return "PageUp", true
  case ui.KeyPageDown:
    return "PageDown", true
  case ui.KeyLeft:
    return "Left", true
  case ui.KeyRight:
    return "Right", true
  case ui.KeyUp:
    return "Up", true
  case ui.KeyDown:
    return "Down", true
  case ui.KeyMinus:
    return "-", true
  case ui.KeyEqual:
    return "=", true
  case ui.KeyComma:
    return ",", true
  case ui.KeyPeriod:
    return ".", true
  case ui.KeySlash:
    return "/", true
  case ui.KeySemicolon:
    return ";", true
  case ui.KeyQuote:
    return "'", true
  case ui.KeyBracketLeft:
    return "[", true
  case ui.KeyBracketRight:
    return "]", true
  case ui.KeyBackslash:
    return "\\", true
  case ui.KeyBackquote:
    return "`", true
  }
  return "", false
}
