package chat

import (
  "time"

  "github.com/egoist/mygo/ui"
  "github.com/egoist/mygo/ui/markdown"

  "github.com/0x-jerry/q-toolbar/internal/components"
  "github.com/0x-jerry/q-toolbar/internal/icons"
  "github.com/0x-jerry/q-toolbar/internal/model"
)

// copiedFor is how long a message's copy button shows that it copied.
const copiedFor = 2 * time.Second

func (c *Controller) renderRow(ctx *ui.Context, index int) {
  messages := c.session.Messages()
  if index >= len(messages) {
    return
  }
  t := ctx.Theme()
  m := messages[index]
  row := ui.Column(ctx).Padding(2, 4).Gap(4)

  row.Children(func() {
    if m.Role == model.RoleUser {
      ui.Row(ctx).Justify(ui.End).Children(func() {
        markdown.View(ctx, m.Content, &c.md).
          Padding(8, 10).
          Background(t.Surface).
          Radius(10).
          MaxWidth(320)
      })
      ui.Row(ctx).Justify(ui.End).Gap(2).Children(func() {
        c.copyButton(ctx, m)
        components.IconButton{
          Icon:     icons.Get("edit"),
          Label:    c.deps.T("chat.editMessage"),
          Disabled: c.session.Streaming(),
          OnClick:  func() { c.editMessage(index) },
        }.Render(ctx)
      })
      return
    }

    if m.Reasoning != "" {
      open := ui.Local(row, "reasoning", func() bool { return false })
      ui.Collapsible(ctx, c.deps.T("chat.reasoning"), open, func() {
        markdown.View(ctx, m.Reasoning, &c.md)
      })
    }

    last := index == len(messages)-1
    switch {
    case m.Content == "" && c.session.Streaming() && last:
      ui.Spinner(ctx)
    case m.Content == "":
      ui.Text(ctx, "…").TextColor(t.TextMuted)
    case c.session.Streaming() && last:
      markdown.Stream(ctx, m.Content, &c.md)
    default:
      markdown.View(ctx, m.Content, &c.md)
    }

    if m.Content == "" && c.session.Streaming() {
      return
    }

    ui.Row(ctx).Gap(2).Children(func() {
      c.copyButton(ctx, m)

      if m.Role != model.RoleAssistant || !last {
        return
      }
      components.IconButton{
        Icon:    icons.Get("renew"),
        Label:   c.deps.T("chat.regenerate"),
        OnClick: func() { c.session.Regenerate(index) },
      }.Render(ctx)
    })
  })
}

// copyButton copies a message, and shows on the button that it did for a
// while.
func (c *Controller) copyButton(ctx *ui.Context, m model.Message) {
  icon, label := icons.Get("copy"), c.deps.T("common.copy")
  var tint *ui.Color
  if c.showsCopied(ctx, m.ID) {
    icon, label = icons.Get("checkmark"), c.deps.T("common.copied")
    success := ctx.Theme().Success
    tint = &success
  }
  components.IconButton{
    Icon:  icon,
    Label: label,
    Tint:  tint,
    OnClick: func() {
      c.deps.Copy(m.Content)
      c.markCopied(ctx, m.ID)
    },
  }.Render(ctx)
}

// markCopied shows on the message's copy button that it copied, and asks for
// the frame that puts the icon back once copiedFor has gone.
func (c *Controller) markCopied(ctx *ui.Context, id int64) {
  if c.copied == nil {
    c.copied = map[int64]time.Time{}
  }
  c.copied[id] = ctx.Now()
  ctx.After(copiedFor)
}

// showsCopied reports whether the copy button of message id still shows that
// it copied.
func (c *Controller) showsCopied(ctx *ui.Context, id int64) bool {
  at, ok := c.copied[id]
  return ok && ctx.Now().Sub(at) < copiedFor
}
