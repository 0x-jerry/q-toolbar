package toolbar

import "github.com/egoist/mygo/ui"

func (c *Controller) Render(ctx *ui.Context) {
  t := ctx.Theme()
  ctx.Root().Background(ui.Transparent).Padding(pad)
  c.keys(ctx)

  card := ui.Row(ctx).Fill().
    Radius(windowRadius).
    Border(1, t.Border).
    Background(t.Background).
    Shadow(0, shadowY, shadowBlur, 0, shadowColor(t))
  card.Children(func() {
    // The clip cuts the shadow away, so it goes inside the card.
    row := ui.Row(ctx).Fill().
      AlignItems(ui.Center).
      ClipInset(0, 0, 0, 0, windowRadius-1)
    prompts := c.deps.Prompts()
    if len(prompts) == 0 {
      row = row.Justify(ui.Center)
    }
    row.Children(func() {
      if len(prompts) == 0 {
        c.setup(ctx)
        return
      }
      if len(prompts) > maxPrompts {
        prompts = prompts[:maxPrompts]
      }
      for i, prompt := range prompts {
        if i > 0 {
          ui.Box(ctx).Width(divider).Height(12).Background(t.Border)
        }
        c.item(ctx, i, prompt)
      }
    })
  })
}

func (c *Controller) setup(ctx *ui.Context) {
  t := ctx.Theme()
  label := c.deps.T("toolbar.setup")
  btn := ui.ButtonBase(ctx).
    Label(label).
    Padding(0, 10).
    Height(Item)

  hovered := btn.Hovered()
  fg := t.Text
  if hovered {
    btn = btn.Background(tint(t))
    fg = t.Accent
  }
  btn.Children(func() { ui.Text(ctx, label).FontSize(11).TextColor(fg) })

  if btn.Clicked() {
    c.Hide()
    c.deps.ShowHub("prompts")
  }
}

func (c *Controller) keys(ctx *ui.Context) {
  if ctx.Shortcut(0, ui.KeyEscape) {
    c.Hide()
    return
  }

  prompts := c.deps.Prompts()
  n := len(prompts)
  if n == 0 {
    return
  }
  if n > maxPrompts {
    n = maxPrompts
  }

  if ctx.Shortcut(0, ui.KeyRight) || ctx.Shortcut(0, ui.KeyDown) {
    c.index = (c.index + 1) % n
  }
  if ctx.Shortcut(0, ui.KeyLeft) || ctx.Shortcut(0, ui.KeyUp) {
    if c.index < 0 {
      c.index = n - 1
    } else {
      c.index = (c.index - 1 + n) % n
    }
  }
  if ctx.Shortcut(0, ui.KeyEnter) && c.index >= 0 && c.index < n {
    c.deps.OpenChat(prompts[c.index].ID)
    return
  }

  digits := []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6, ui.Key7, ui.Key8, ui.Key9}
  for i, key := range digits {
    if i < n && ctx.Shortcut(0, key) {
      c.deps.OpenChat(prompts[i].ID)
      return
    }
  }
}

func shadowColor(t *ui.Theme) ui.Color {
  if t.Dark {
    return ui.RGBA(0, 0, 0, 0.45)
  }
  return ui.RGBA(0, 0, 0, 0.18)
}

func tint(t *ui.Theme) ui.Color {
  if t.Dark {
    return t.Accent.Alpha(0.18)
  }
  return t.Accent.Alpha(0.12)
}
