package chat

import (
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/components"
  "github.com/0x-jerry/q-toolbar/internal/icons"
)

func (c *Controller) renderComposer(ctx *ui.Context) {
  ui.Row(ctx).Padding(8, 10).Gap(6).AlignItems(ui.End).Children(func() {
    ui.TextArea(ctx, &c.input).
      Lines(1, 8).
      Grow(1).
      Placeholder(c.deps.T("chat.placeholder")).
      OnTextKey(func(k ui.TextKey) bool {
        if k.Key != ui.KeyEnter || k.Mods != 0 {
          return false
        }
        text := k.Text()
        c.input = ""
        k.SetText("")
        c.session.Send(text)
        return true
      }).
      Bind(&c.composer)

    if c.session.Streaming() {
      components.IconButton{
        Icon:    icons.Get("stop-filled-alt"),
        Label:   c.deps.T("chat.stop"),
        OnClick: c.session.Stop,
      }.Render(ctx)
      return
    }
    components.IconButton{
      Icon:  icons.Get("send"),
      Label: c.deps.T("chat.send"),
      OnClick: func() {
        text := c.input
        c.input = ""
        c.session.Send(text)
      },
    }.Render(ctx)
  })
}
