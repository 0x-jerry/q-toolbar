package app

import (
  "context"
  "strings"

  "github.com/egoist/mygo/ui"
)

// messageEdit is the dialog editing the content of a message, which changes
// the chat's history only once it is saved.
type messageEdit struct {
  open    bool
  chatID  int64
  id      int64
  content string
}

// editMessage opens the dialog editing a user message.
func (a *App) editMessage(index int) {
  s := a.chat
  if s == nil || s.streaming || index < 0 || index >= len(s.messages) {
    return
  }
  m := s.messages[index]
  a.edit = messageEdit{open: true, chatID: s.chat.ID, id: m.ID, content: m.Content}
  a.refreshChatWindows()
}

func (a *App) viewMessageEdit(c *ui.Context, s *chatSession) {
  e := &a.edit
  if !e.open {
    return
  }
  if e.chatID != s.chat.ID {
    e.open = false
    return
  }
  t := c.Theme()
  // The modal keeps Space(10) of the window and pads it Space(5) on each
  // side: the dialog fits in what is left, as the chat window is narrow.
  w, _ := c.Size()
  width := min(480, max(w-t.Space(20), 200))

  ui.Modal(c, &e.open, func() {
    ui.Column(c).Width(width).Gap(t.Space(2.5)).Children(func() {
      ui.Text(c, a.tr("chat.editMessage")).FontSize(15).Bold()
      ui.TextArea(c, &e.content).Lines(2, 12).AutoFocus()

      ui.Row(c).Justify(ui.End).Gap(t.Space(2)).Children(func() {
        if ui.Button(c, a.tr("common.cancel")).Clicked() {
          e.open = false
        }
        save := ui.PrimaryButton(c, a.tr("common.save"))
        save.Disabled(strings.TrimSpace(e.content) == "")
        if save.Clicked() {
          a.saveMessageEdit()
        }
      })
    })
  })
}

// saveMessageEdit keeps the edited message, drops the ones after it, and asks
// for the reply to be written again. The list is building the rows after the
// message as this runs, so the history changes once that frame is done.
func (a *App) saveMessageEdit() {
  e := &a.edit
  s := a.chat
  if s == nil || s.chat.ID != e.chatID {
    e.open = false
    return
  }
  text := strings.TrimSpace(e.content)
  if text == "" {
    return
  }
  id := e.id
  e.open = false

  a.chatWin.Update(func() {
    if a.chat != s || s.streaming {
      return
    }
    at := -1
    for i := range s.messages {
      if s.messages[i].ID == id {
        at = i
        break
      }
    }
    if at < 0 {
      return
    }

    ctx := context.Background()
    if err := a.store.UpdateMessage(ctx, id, text, s.messages[at].Reasoning); err != nil {
      s.err = err.Error()
      return
    }
    var base int64
    if at > 0 {
      base = s.messages[at-1].ID
    }
    if err := a.store.DeleteMessagesAfter(ctx, s.chat.ID, base); err != nil {
      s.err = err.Error()
      return
    }

    s.messages = s.messages[:at+1]
    s.messages[at].Content = text
    a.startStream(s)
    a.hub.Invalidate()
  })
}
