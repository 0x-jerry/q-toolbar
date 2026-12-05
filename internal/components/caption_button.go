package components

import "github.com/egoist/mygo/ui"

// CaptionButton sizes like the caption buttons of a window: a flat, wide
// target holding a thin glyph, which fills on hover and turns red when it
// closes.
const (
  CaptionButtonWidth  = 46
  CaptionButtonHeight = 36
)

type CaptionButton struct {
  Icon    *ui.SVG
  Label   string
  Closes  bool
  OnClick func()
}

func (b CaptionButton) Render(c *ui.Context) ui.Element {
  t := c.Theme()
  btn := ui.ButtonBase(c).
    Label(b.Label).
    Tooltip(b.Label).
    Size(CaptionButtonWidth, CaptionButtonHeight)

  fg := t.Text
  switch {
  case b.Closes && (btn.Hovered() || btn.Pressed()):
    btn = btn.Background(t.Danger)
    fg = t.AccentText
  case btn.Pressed():
    btn = btn.Background(t.SurfacePressed)
  case btn.Hovered():
    btn = btn.Background(t.SurfaceHover)
  }

  btn = btn.Children(func() {
    if b.Icon != nil {
      ui.Icon(c, b.Icon).FontSize(16).TextColor(fg)
    }
  })
  if btn.Clicked() && b.OnClick != nil {
    b.OnClick()
  }
  return btn
}
