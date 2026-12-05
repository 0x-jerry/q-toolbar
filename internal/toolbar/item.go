package toolbar

import (
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/components"
  "github.com/0x-jerry/q-toolbar/internal/icons"
  "github.com/0x-jerry/q-toolbar/internal/model"
)

func (c *Controller) item(ctx *ui.Context, i int, prompt model.Prompt) {
  t := ctx.Theme()
  item := ui.ButtonBase(ctx).
    Label(prompt.Name).
    Size(Item, Item)

  press := item.Pressed()
  hovered := item.Hovered()
  fg := t.Text
  switch {
  case press:
    item = item.Background(t.AccentPressed)
    fg = t.AccentText
  case i == c.index:
    item = item.Background(t.Accent)
    fg = t.AccentText
  case hovered:
    item = item.Background(tint(t))
    fg = t.Accent
  }

  item.Children(func() {
    if svg := icons.Get(prompt.Icon); svg != nil {
      ui.Icon(ctx, svg).FontSize(16).TextColor(fg)
    } else {
      ui.Text(ctx, components.Initial(prompt.Name)).FontSize(12).Bold().TextColor(fg)
    }
  })
  if item.Clicked() {
    c.deps.OpenChat(prompt.ID)
  }
}
