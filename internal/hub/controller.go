// Package hub draws the main window: chats, prompts and settings.
package hub

import (
  "context"
  "log"

  "github.com/egoist/mygo"
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/chat"
  "github.com/0x-jerry/q-toolbar/internal/config"
  "github.com/0x-jerry/q-toolbar/internal/icons"
  "github.com/0x-jerry/q-toolbar/internal/library"
  "github.com/0x-jerry/q-toolbar/internal/model"
  "github.com/0x-jerry/q-toolbar/internal/store"
)

// TitleBarHeight is the band the window controls take at the top of the
// hub, and the least room its title bar keeps for them.
const TitleBarHeight = 36

type Deps struct {
  Store   *store.Store
  Library *library.Library
  Config  *config.Config
  Chat    *chat.Controller
  T       func(key string, args ...any) string
  Logo    ui.ImageSource

  Models func(ctx context.Context, baseURL, apiKey string) ([]string, error)

  SaveConfig     func()
  ApplyTheme     func()
  ApplyLanguage  func()
  SetProxy       func()
  ApplyShortcut  func()
  ApplyAutostart func()
  UpdateTray     func()
  ShortcutError  func() string
  OpenDataFolder func()

  Refresh        func()
  InvalidateChat func()
  ShowToolbar    func()
}

type Controller struct {
  win  *mygo.Window
  deps Deps

  tab    string
  chats  []model.Chat
  search string

  providerDraft providerDraft
  promptDraft   promptDraft
  confirm       confirmState

  shortcutRecording bool
}

func New(win *mygo.Window, deps Deps) *Controller {
  return &Controller{win: win, deps: deps, tab: "chats"}
}

func (h *Controller) Show(tab ...string) {
  if len(tab) > 0 {
    h.tab = tab[0]
  }
  h.ReloadChats()
  h.win.Show()
  h.win.Focus()
}

func (h *Controller) ReloadChats() {
  chats, err := h.deps.Store.Chats(context.Background(), h.search, 0, 100)
  if err != nil {
    log.Printf("load chats: %v", err)
    return
  }
  h.chats = chats
}

func (h *Controller) Render(c *ui.Context) {
  t := c.Theme()
  c.Root().Background(t.Background)

  c.OnWindowShortcut(ui.Cmd, ui.KeyT, h.deps.ShowToolbar)

  ui.Column(c).Fill().Children(func() {
    h.renderTitleBar(c)

    ui.Row(c).Grow(1).Children(func() {
      ui.Column(c).Width(170).FillHeight().Children(func() {
        ui.Sidebar(c, &h.tab, func() {
          ui.SidebarItem(c, "chats", icons.Get("chat"), h.deps.T("nav.chats"))
          ui.SidebarItem(c, "prompts", icons.Get("magic-wand"), h.deps.T("nav.prompts"))
          ui.SidebarItem(c, "providers", icons.Get("link"), h.deps.T("nav.providers"))
          ui.SidebarItem(c, "settings", icons.Get("settings"), h.deps.T("nav.settings"))
        }).Grow(1)
      })

      ui.Divider(c)

      ui.Box(c).Grow(1).Fill().Children(func() {
        switch h.tab {
        case "prompts":
          h.renderPrompts(c)
        case "providers":
          h.renderProviders(c)
        case "settings":
          h.renderSettings(c)
        default:
          h.renderChats(c)
        }
      })
    })
  })

  h.renderConfirm(c)
}

// renderTitleBar draws the title bar under the window controls the system
// keeps: minimize, maximize and close sit in the band it leaves clear, and
// dragging or double-clicking the bar moves or zooms the window.
func (h *Controller) renderTitleBar(c *ui.Context) {
  t := c.Theme()
  bar := c.TitleBar()

  ui.Row(c).
    Height(max(bar.Height, TitleBarHeight)).
    Shrink(0).
    Padding(0, bar.Right+12, 0, bar.Left+12).
    Gap(8).
    AlignItems(ui.Center).
    Background(t.Surface).
    DragWindow().
    Children(func() {
      if h.deps.Logo != nil {
        ui.Image(c, h.deps.Logo).Width(18).Height(18)
      }
      ui.Text(c, h.deps.T("app.name")).Bold().FontSize(12)
    })
  ui.Divider(c)
}
