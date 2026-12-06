package chat

import "github.com/egoist/mygo/ui"

func (c *Controller) renderNotice(ctx *ui.Context) {
  t := ctx.Theme()
  ui.Row(ctx).Padding(8, 12).Gap(8).AlignItems(ui.Center).Background(t.Surface).Children(func() {
    message := c.session.Err()
    switch c.session.Missing() {
    case "provider":
      message = c.deps.T("error.providerMissing")
    case "key":
      message = c.deps.T("error.noKey")
    }
    ui.Text(ctx, message).FontSize(12).TextColor(t.Danger).Grow(1)
    if c.session.Missing() != "" {
      if ui.Button(ctx, c.deps.T("error.openProviders")).Clicked() {
        c.deps.ShowHub("providers")
      }
    }
  })
}
