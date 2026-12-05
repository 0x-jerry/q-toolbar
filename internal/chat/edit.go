package chat

import (
  "strings"

  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/components"
)

// messageEdit is the dialog editing the content of a message, which changes
// the chat's history only once it is saved.
type messageEdit struct {
  open    bool
  chatID  int64
  id      int64
  content string
}

func (c *Controller) editMessage(index int) {
  s := c.session
  if !s.Active() || s.Streaming() || index < 0 || index >= len(s.Messages()) {
    return
  }
  m := s.Messages()[index]
  c.edit = messageEdit{open: true, chatID: s.ActiveID(), id: m.ID, content: m.Content}
  c.win.Invalidate()
}

func (c *Controller) renderEdit(ctx *ui.Context) {
  e := &c.edit
  if !e.open {
    return
  }
  if e.chatID != c.session.ActiveID() {
    e.open = false
    return
  }
  t := ctx.Theme()
  // The modal keeps Space(10) of the window and pads it Space(5) on each
  // side: the dialog fits in what is left, as the chat window is narrow.
  w, _ := ctx.Size()
  width := min(480, max(w-t.Space(20), 200))

  components.Dialog{
    Open: &e.open,
    Body: func(ctx *ui.Context) {
      ui.Column(ctx).Width(width).Gap(t.Space(2.5)).Children(func() {
        ui.Text(ctx, c.deps.T("chat.editMessage")).FontSize(15).Bold()
        ui.TextArea(ctx, &e.content).Lines(2, 12).AutoFocus()
        components.DialogFooter{
          Cancel:          c.deps.T("common.cancel"),
          Confirm:         c.deps.T("common.save"),
          ConfirmDisabled: strings.TrimSpace(e.content) == "",
          OnCancel:        func() { e.open = false },
          OnConfirm:       c.saveEdit,
        }.Render(ctx)
      })
    },
  }.Render(ctx)
}

// saveEdit keeps the edited message, drops the ones after it, and asks for
// the reply to be written again. The list is building the rows after the
// message as this runs, so the history changes once that frame is done.
func (c *Controller) saveEdit() {
  e := &c.edit
  s := c.session
  if !s.Active() || s.ActiveID() != e.chatID {
    e.open = false
    return
  }
  text := strings.TrimSpace(e.content)
  if text == "" {
    return
  }
  id := e.id
  e.open = false

  c.deps.Update(func() {
    if !s.Active() || s.ActiveID() != e.chatID || s.Streaming() {
      return
    }
    if err := s.EditMessage(id, text); err != nil {
      s.SetError(err)
      return
    }
    s.Start()
    c.deps.Changed()
  })
}
