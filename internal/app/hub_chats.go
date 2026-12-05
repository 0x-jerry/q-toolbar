package app

import (
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/icons"
)

// chatRowAction is the side of the square the delete button of a chat row
// takes, and chatRowHeight the height the row keeps whether the button shows
// or not: the button over the row's 6 above and below.
const (
  chatRowAction = 26
  chatRowHeight = chatRowAction + 12
)

func (a *App) viewChats(c *ui.Context) {
  t := c.Theme()

  ui.Row(c).Fill().Children(func() {
    ui.Column(c).Width(270).FillHeight().Children(func() {
      ui.Row(c).Padding(10, 12).Children(func() {
        search := ui.TextInput(c, &a.hubSearch).
          Placeholder(a.tr("chat.searchPlaceholder")).
          Grow(1)
        if search.Changed() {
          a.reloadChats()
        }
      })
      ui.Divider(c)

      ui.Scroll(c).Grow(1).Children(func() {
        ui.Column(c).Padding(6).Gap(2).Children(func() {
          if len(a.hubChats) == 0 {
            ui.Text(c, a.tr("chat.noChats")).TextColor(t.TextMuted).Padding(12)
            return
          }

          group := ""
          for _, chat := range a.hubChats {
            next := groupFor(chat.CreatedAt)
            if next != group {
              ui.Text(c, a.tr("chat."+next)).
                FontSize(11).
                TextColor(t.TextMuted).
                Padding(10, 8, 4, 8)
              group = next
            }

            row := ui.Box(c).Padding(6, 10).Radius(8).
              Height(chatRowHeight).
              Justify(ui.Center)
            if a.chat != nil && a.chat.chat.ID == chat.ID {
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
                if iconButton(c, icons.Get("trash-can"), a.tr("common.delete")).
                  Size(chatRowAction, chatRowAction).Clicked() {
                  a.ask("hub", a.tr("chat.deleteConfirm"), func() {
                    a.deleteChat(chat.ID)
                  })
                }
              })
            })
            row.OnClick(func() { a.loadChat(chat.ID) })
          }
        })
      })
    })

    ui.Divider(c)

    ui.Box(c).Grow(1).Fill().Children(func() {
      a.viewChatBody(c, false)
    })
  })
}
