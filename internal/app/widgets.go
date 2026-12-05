package app

import (
  "github.com/egoist/mygo/ui"
)

// iconButton draws a small ghost button around an icon: no face at rest, and
// a tinted, outlined one while the pointer is over it or it is pressed. The
// border keeps its width at rest, transparent, so that nothing moves as the
// face shows. tint, when given, colors the icon instead of the theme's.
func iconButton(c *ui.Context, svg *ui.SVG, label string, tint ...ui.Color) ui.Element {
  t := c.Theme()
  btn := ui.ButtonBase(c).
    Label(label).
    Tooltip(label).
    Padding(4).
    Radius(6).
    BorderWidth(1).
    BorderColor(ui.Transparent)

  fg := t.TextMuted
  if len(tint) > 0 {
    fg = tint[0]
  }
  if btn.Hovered() || btn.Pressed() {
    btn = btn.Background(t.SurfaceHover).BorderColor(t.Border)
    if len(tint) == 0 {
      fg = t.Text
    }
  }

  if svg != nil {
    btn = btn.Children(func() {
      ui.Icon(c, svg).FontSize(14).TextColor(fg)
    })
  }
  return btn
}

func sectionTitle(c *ui.Context, text string) {
  ui.Text(c, text).FontSize(15).Bold().Padding(0, 0, 4, 0)
}

func labelFor(ids, labels []string, id string) string {
  for i, candidate := range ids {
    if candidate == id && i < len(labels) {
      return labels[i]
    }
  }
  if len(labels) > 0 {
    return labels[0]
  }
  return ""
}

func idFor(labels, ids []string, label string) string {
  for i, candidate := range labels {
    if candidate == label && i < len(ids) {
      return ids[i]
    }
  }
  if len(ids) > 0 {
    return ids[0]
  }
  return ""
}
