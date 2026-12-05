package app

import (
  "context"

  "github.com/egoist/mygo"
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/ai"
  "github.com/0x-jerry/q-toolbar/internal/chat"
  "github.com/0x-jerry/q-toolbar/internal/hub"
  "github.com/0x-jerry/q-toolbar/internal/toolbar"
)

func (a *App) createWindows() {
  a.hubWin = mygo.NewWindow(mygo.WindowOptions{
    Title:          "Quick Toolbar",
    Width:          900,
    Height:         640,
    MinWidth:       720,
    MinHeight:      480,
    Hidden:         true,
    TitleBarStyle:  mygo.TitleBarHidden,
    TitleBarHeight: hub.TitleBarHeight,
    CornerRadius:   12,
    Content:        ui.View(func(ctx *ui.Context) {
      if a.hub != nil {
        a.hub.Render(ctx)
      }
    }),
  })
  a.hubWin.OnClose(func(e *mygo.CloseEvent) {
    if !a.quitting {
      e.PreventDefault()
      a.hubWin.Hide()
    }
  })

  a.toolbarWin = mygo.NewWindow(mygo.WindowOptions{
    Title:         "Quick Toolbar",
    Panel:         true,
    Hidden:        true,
    Frameless:     true,
    Transparent:   true,
    AlwaysOnTop:   true,
    SkipTaskbar:   true,
    DisableResize: true,
    DisableShadow: true,
    Width:         240,
    Height:        toolbar.Height,
    Content:       ui.View(func(ctx *ui.Context) {
      if a.toolbar != nil {
        a.toolbar.Render(ctx)
      }
    }),
  })
  a.toolbar = toolbar.New(a.toolbarWin, toolbar.Deps{
    Prompts:        a.library.Prompts,
    OpenChat:       a.openChat,
    ShowHub:        func(tab string) { a.showHub(tab) },
    ClearSelection: func() { a.selection = "" },
    T:              a.tr,
  })
  a.toolbarWin.OnBlur(a.toolbar.Hide)

  a.chatWin = mygo.NewWindow(mygo.WindowOptions{
    Title:        "Quick Toolbar",
    Panel:        true,
    Hidden:       true,
    Frameless:    true,
    AlwaysOnTop:  true,
    SkipTaskbar:  true,
    CornerRadius: 12,
    Width:        440,
    Height:       640,
    MinWidth:     360,
    MinHeight:    420,
    Content:      ui.View(func(ctx *ui.Context) {
      if a.chat != nil {
        a.chat.RenderWindow(ctx)
      }
    }),
  })
  a.chat = chat.New(a.chatWin, chat.Deps{
    Store:   a.store,
    Catalog: a.library,
    Stream: func(ctx context.Context, req ai.Request, onDelta func(ai.Delta)) error {
      return a.client.Stream(ctx, req, onDelta)
    },
    Update:  a.chatUpdate,
    Changed: a.chatChanged,
    T:       a.tr,
    Pinned:  func() bool { return a.cfg.PinnedChat },
    SetPinned: func(v bool) {
      a.cfg.PinnedChat = v
      a.saveConfig()
    },
    Copy:    a.copy,
    ShowHub: func(tab string) { a.showHub(tab) },
    Hide:    func() { a.chatWin.Hide() },
  })
  a.chatWin.OnClose(func(e *mygo.CloseEvent) {
    if a.quitting {
      return
    }
    e.PreventDefault()
    a.hideChat()
  })
  a.chatWin.OnBlur(func() {
    if !a.cfg.PinnedChat {
      a.hideChat()
    }
  })

  a.hub = hub.New(a.hubWin, hub.Deps{
    Store:   a.store,
    Library: a.library,
    Config:  &a.cfg,
    Chat:    a.chat,
    T:       a.tr,
    Logo:    a.logo,
    Models: func(ctx context.Context, baseURL, apiKey string) ([]string, error) {
      return a.client.Models(ctx, baseURL, apiKey)
    },
    SaveConfig:     a.saveConfig,
    ApplyTheme:     a.applyTheme,
    ApplyLanguage:  a.applyLanguage,
    SetProxy:       a.setProxy,
    ApplyShortcut:  a.applyShortcut,
    ApplyAutostart: a.applyAutostart,
    UpdateTray:     a.updateTray,
    ShortcutError:  func() string { return a.shortcutErr },
    OpenDataFolder: func() { mygo.Shell.OpenPath(a.dataDir) },
    Refresh:        a.refreshAll,
    InvalidateChat: func() { a.chatWin.Invalidate() },
    ShowToolbar:    a.toolbar.Show,
  })
}
