package chat

import (
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/components"
  "github.com/0x-jerry/q-toolbar/internal/icons"
)

const (
  // The composer's padding: the action sits in the text area's bottom
  // right corner, inside the padding the row gives it.
  composerPadY = 8
  composerPadX = 10
  // actionInset is how far the action stays from the text area's right
  // edge, which is the room its scroll bar takes.
  actionInset = 8
)

func (c *Controller) renderComposer(ctx *ui.Context) {
  t := ctx.Theme()

  ui.Row(ctx).Padding(composerPadY, composerPadX).Children(func() {
    ui.TextArea(ctx, &c.input).
      Lines(1, 8).
      Grow(1).
      // Keep the text, and the caret on it, out from under the action.
      PaddingRight(t.Space(10)).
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

    c.action().Render(ctx).
      Attach(ui.AnchorBottomRight, ui.AnchorBottomRight).
      Right(composerPadX + actionInset).
      Bottom(composerPadY + 4)
  })
}

// action is the button beside the input: stop while a reply streams in,
// send otherwise.
func (c *Controller) action() components.IconButton {
  if c.session.Streaming() {
    return components.IconButton{
      Icon:    icons.Get("stop-filled-alt"),
      Label:   c.deps.T("chat.stop"),
      OnClick: c.session.Stop,
    }
  }
  return components.IconButton{
    Icon:  icons.Get("send"),
    Label: c.deps.T("chat.send"),
    OnClick: func() {
      text := c.input
      c.input = ""
      c.session.Send(text)
    },
  }
}
