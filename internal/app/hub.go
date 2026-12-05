package app

import (
  "context"
  "strings"
  "time"

  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/icons"
)

// hubTitleBarHeight is the band the window controls take at the top of the
// hub, and the least room its title bar keeps for them.
const hubTitleBarHeight = 36

func (a *App) viewHub(c *ui.Context) {
  t := c.Theme()
  c.Root().Background(t.Background)

  c.OnWindowShortcut(ui.Cmd, ui.KeyT, a.showToolbar)

  ui.Column(c).Fill().Children(func() {
    a.hubTitleBar(c)

    ui.Row(c).Grow(1).Children(func() {
      ui.Column(c).Width(170).FillHeight().Children(func() {
        ui.Sidebar(c, &a.hubTab, func() {
          ui.SidebarItem(c, "chats", icons.Get("chat"), a.tr("nav.chats"))
          ui.SidebarItem(c, "prompts", icons.Get("magic-wand"), a.tr("nav.prompts"))
          ui.SidebarItem(c, "settings", icons.Get("settings"), a.tr("nav.settings"))
        }).Grow(1)
      })

      ui.Divider(c)

      ui.Box(c).Grow(1).Fill().Children(func() {
        switch a.hubTab {
        case "prompts":
          a.viewPrompts(c)
        case "settings":
          a.viewSettings(c)
        default:
          a.viewChats(c)
        }
      })
    })
  })

  a.viewConfirm(c, "hub")
}

// hubTitleBar draws the title bar under the window controls the system
// keeps: minimize, maximize and close sit in the band it leaves clear, and
// dragging or double-clicking the bar moves or zooms the window.
func (a *App) hubTitleBar(c *ui.Context) {
  t := c.Theme()
  bar := c.TitleBar()

  ui.Row(c).
    Height(max(bar.Height, hubTitleBarHeight)).
    Shrink(0).
    Padding(0, bar.Right+12, 0, bar.Left+12).
    Gap(8).
    AlignItems(ui.Center).
    Background(t.Surface).
    DragWindow().
    Children(func() {
      if a.logo != nil {
        ui.Image(c, a.logo).Width(18).Height(18)
      }
      ui.Text(c, a.tr("app.name")).Bold().FontSize(12)
    })
  ui.Divider(c)
}

func (a *App) renameChat(s *chatSession) {
  title := strings.TrimSpace(s.chat.Title)
  if title == "" {
    return
  }
  if err := a.store.RenameChat(context.Background(), s.chat.ID, title); err != nil {
    s.err = err.Error()
    return
  }
  a.reloadChats()
}

func (a *App) deleteChat(id int64) {
  if a.chat != nil && a.chat.chat.ID == id {
    a.stopStream()
    a.chat = nil
  }
  if err := a.store.DeleteChat(context.Background(), id); err != nil {
    return
  }
  a.reloadChats()
  a.refreshChatWindows()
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
