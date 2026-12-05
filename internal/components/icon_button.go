package components

import "github.com/egoist/mygo/ui"

// IconButton draws a small ghost button around an icon: no face at rest,
// and a tinted, outlined one while the pointer is over it or it is
// pressed. The border keeps its width at rest, transparent, so that
// nothing moves as the face shows. Tint colors the icon instead of the
// theme's text.
type IconButton struct {
  Icon     *ui.SVG
  Label    string
  Tint     *ui.Color
  Width    float32
  Height   float32
  Disabled bool
  OnClick  func()
}

func (b IconButton) Render(c *ui.Context) ui.Element {
  t := c.Theme()
  btn := ui.ButtonBase(c).
    Label(b.Label).
    Tooltip(b.Label).
    Padding(4).
    Radius(6).
    BorderWidth(1).
    BorderColor(ui.Transparent)

  if b.Width > 0 {
    btn = btn.Size(b.Width, b.Height)
  }
  btn = btn.Disabled(b.Disabled)

  fg := t.TextMuted
  if b.Tint != nil {
    fg = *b.Tint
  }
  if btn.Hovered() || btn.Pressed() {
    btn = btn.Background(t.SurfaceHover).BorderColor(t.Border)
    if b.Tint == nil {
      fg = t.Text
    }
  }

  if b.Icon != nil {
    btn = btn.Children(func() {
      ui.Icon(c, b.Icon).FontSize(14).TextColor(fg)
    })
  }
  if btn.Clicked() && !b.Disabled && b.OnClick != nil {
    b.OnClick()
  }
  return btn
}
