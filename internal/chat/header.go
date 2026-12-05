package chat

import (
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/components"
  "github.com/0x-jerry/q-toolbar/internal/icons"
)

func (c *Controller) renderHeader(ctx *ui.Context, panel bool) {
  t := ctx.Theme()
  s := c.session

  header := ui.Row(ctx).Gap(2).AlignItems(ui.Center)
  if panel {
    // The caption buttons fill the header, so the window's own band sets
    // its padding.
    header = header.PaddingLeft(12).DragWindow()
  } else {
    header = header.Padding(6, 12)
  }
  header.Children(func() {
    if svg := icons.Get(s.Prompt().Icon); svg != nil {
      ui.Icon(ctx, svg).FontSize(16).TextColor(t.Accent)
    }

    if !panel {
      if ui.EditableText(ctx, &s.chat.Title).Grow(1).Changed() {
        s.Rename(s.chat.Title)
      }
      components.IconButton{
        Icon:    icons.Get("launch"),
        Label:   c.deps.T("chat.openInWindow"),
        OnClick: c.Show,
      }.Render(ctx)
      return
    }

    ui.Text(ctx, s.Chat().Title).Bold().SingleLine().Grow(1)

    pinIcon := "pin"
    pinLabel := c.deps.T("chat.pin")
    if c.deps.Pinned() {
      pinIcon = "pin-filled"
      pinLabel = c.deps.T("chat.unpin")
    }
    components.CaptionButton{
      Icon:  icons.Line(pinIcon),
      Label: pinLabel,
      OnClick: func() {
        c.deps.SetPinned(!c.deps.Pinned())
      },
    }.Render(ctx)
    components.CaptionButton{
      Icon:    icons.Line("open-panel-left"),
      Label:   c.deps.T("chat.openInHub"),
      OnClick: func() { c.deps.ShowHub("chats") },
    }.Render(ctx)
    components.CaptionButton{
      Icon:    icons.Line("close"),
      Label:   c.deps.T("common.close"),
      Closes:  true,
      OnClick: c.Hide,
    }.Render(ctx)
  })
}
