package components

import (
  "testing"

  "github.com/egoist/mygo/ui"
)

func TestAccelerator(t *testing.T) {
  cases := []struct {
    mods ui.Modifiers
    key  ui.Key
    want string
  }{
    {ui.Alt | ui.Shift, ui.KeySpace, "Alt+Shift+Space"},
    {ui.Ctrl | ui.Alt, ui.KeyQ, "Ctrl+Alt+Q"},
    {ui.Super, ui.KeyF10, "Super+F10"},
    {ui.Ctrl | ui.Shift, ui.KeySlash, "Ctrl+Shift+/"},
    {ui.Shift, ui.Key1, "Shift+1"},
  }
  for _, c := range cases {
    got, ok := accelerator(c.mods, c.key)
    if !ok || got != c.want {
      t.Errorf("accelerator(%v, %v) = %q, %v, want %q", c.mods, c.key, got, ok, c.want)
    }
  }

  for _, c := range []struct {
    mods ui.Modifiers
    key  ui.Key
  }{
    {0, ui.KeyA},
    {ui.Ctrl, ui.KeyUnknown},
    {ui.Ctrl, ui.KeyEscape},
  } {
    if got, ok := accelerator(c.mods, c.key); ok {
      t.Errorf("accelerator(%v, %v) = %q, want no shortcut", c.mods, c.key, got)
    }
  }
}
