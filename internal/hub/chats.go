package hub

import (
  "context"
  "time"

  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/components"
  "github.com/0x-jerry/q-toolbar/internal/icons"
)

// chatRowAction is the side of the square the delete button of a chat row
// takes, and chatRowHeight the height the row keeps whether the button shows
// or not: the button over the row's 6 above and below.
const (
  chatRowAction = 26
  chatRowHeight = chatRowAction + 12
)

func (h *Controller) renderChats(c *ui.Context) {
  t := c.Theme()

  ui.Row(c).Fill().Children(func() {
    ui.Column(c).Width(270).FillHeight().Children(func() {
      ui.Row(c).Padding(10, 12).Children(func() {
        search := ui.TextInput(c, &h.search).
          Placeholder(h.deps.T("chat.searchPlaceholder")).
          Grow(1)
        if search.Changed() {
          h.ReloadChats()
        }
      })
      ui.Divider(c)

      ui.Scroll(c).Grow(1).Children(func() {
        ui.Column(c).Padding(6).Gap(2).Children(func() {
          if len(h.chats) == 0 {
            ui.Text(c, h.deps.T("chat.noChats")).TextColor(t.TextMuted).Padding(12)
            return
          }

          group := ""
          for _, chat := range h.chats {
            next := groupFor(chat.CreatedAt)
            if next != group {
              ui.Text(c, h.deps.T("chat."+next)).
                FontSize(11).
                TextColor(t.TextMuted).
                Padding(10, 8, 4, 8)
              group = next
            }

            row := ui.Box(c).Padding(6, 10).Radius(8).
              Height(chatRowHeight).
              Justify(ui.Center)
            if h.deps.Chat.ActiveID() == chat.ID {
              row = row.Background(t.SurfacePressed)
            }

            // The delete button shows only on the row the pointer is on. The
            // row's height is fixed, so the list does not move as it comes and
            // goes.
            hovered := row.Hovered()
            row = row.Children(func() {
              ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
                ui.Text(c, chat.Title).SingleLine().Grow(1)
                if !hovered {
                  return
                }
                components.IconButton{
                  Icon:  icons.Get("trash-can"),
                  Label: h.deps.T("common.delete"),
                  Width: chatRowAction,
                  Height: chatRowAction,
                  OnClick: func() {
                    h.ask(h.deps.T("chat.deleteConfirm"), func() {
                      h.deleteChat(chat.ID)
                    })
                  },
                }.Render(c)
              })
            })
            row.OnClick(func() { h.loadChat(chat.ID) })
          }
        })
      })
    })

    ui.Divider(c)

    ui.Box(c).Grow(1).Fill().Children(func() {
      h.deps.Chat.RenderBody(c)
    })
  })
}

func (h *Controller) loadChat(id int64) {
  h.deps.Chat.Load(id)
  h.deps.InvalidateChat()
}

func (h *Controller) deleteChat(id int64) {
  if h.deps.Chat.ActiveID() == id {
    h.deps.Chat.Stop()
    h.deps.Chat.Reset()
  }
  if err := h.deps.Store.DeleteChat(context.Background(), id); err != nil {
    return
  }
  h.ReloadChats()
  h.deps.InvalidateChat()
}

func groupFor(ts int64) string {
  created := time.Unix(ts, 0)
  now := time.Now()
  startToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
  if !created.Before(startToday) {
    return "today"
  }
  if !created.Before(startToday.AddDate(0, 0, -1)) {
    return "yesterday"
  }
  return "earlier"
}
