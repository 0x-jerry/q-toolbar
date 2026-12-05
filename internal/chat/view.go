package chat

import "github.com/egoist/mygo/ui"

func (c *Controller) renderBody(ctx *ui.Context, panel bool) {
  t := ctx.Theme()
  ctx.Root().Background(t.Background)

  s := c.session
  if !s.Active() {
    ui.Text(ctx, c.deps.T("chat.selectChat")).TextColor(t.TextMuted).Margin(ui.Auto)
    return
  }

  c.handleKeys(ctx, panel)

  ui.Column(ctx).Fill().Children(func() {
    c.renderHeader(ctx, panel)
    ui.Divider(ctx)

    c.list.FollowEnd = true
    c.list.FollowAnimation = &ui.Smooth
    c.list.Key = func(i int) any {
      // An edit drops the rows after the message it edits as the frame
      // builds them.
      if i >= len(s.Messages()) {
        return i
      }
      return s.Messages()[i].ID
    }

    ui.List(ctx, &c.list, len(s.Messages()), func(i int) {
      c.renderRow(ctx, i)
    }).Grow(1).Padding(10, 12).Gap(6).Children(func() {
      if len(s.Messages()) == 0 {
        ui.Text(ctx, c.deps.T("chat.empty")).TextColor(t.TextMuted).Margin(ui.Auto)
      }
    })

    if s.Err() != "" || s.Missing() != "" {
      c.renderNotice(ctx)
    }

    c.renderComposer(ctx)
  })

  c.renderEdit(ctx)
}

func (c *Controller) handleKeys(ctx *ui.Context, panel bool) {
  if !ctx.Shortcut(0, ui.KeyEscape) {
    return
  }
  if c.session.Streaming() {
    c.session.Stop()
    return
  }
  if panel {
    c.Hide()
  }
}
