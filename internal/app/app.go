package app

import (
  "context"
  "fmt"
  "log"
  "os"
  "path/filepath"
  "strings"
  "time"

  "github.com/egoist/mygo"
  "github.com/egoist/mygo/plugins/updater/native"
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/ai"
  "github.com/0x-jerry/q-toolbar/internal/config"
  "github.com/0x-jerry/q-toolbar/internal/i18n"
  "github.com/0x-jerry/q-toolbar/internal/model"
  "github.com/0x-jerry/q-toolbar/internal/selection"
  "github.com/0x-jerry/q-toolbar/internal/store"
)

const maxToolbarPrompts = 12

type App struct {
  icon    []byte
  trayPNG []byte
  logo    ui.ImageSource

  cfgPath string
  dataDir string
  cfg     config.Config
  store   *store.Store
  client  *ai.Client

  hub     *mygo.Window
  toolbar *mygo.Window
  chatWin *mygo.Window
  tray    *mygo.Tray

  prompts   []model.Prompt
  providers []model.Provider

  selection      string
  lastClipboard  string
  toolbarIndex   int
  toolbarShownAt time.Time

  chat *chatSession

  hubTab    string
  hubChats  []model.Chat
  hubSearch string

  providerDraft providerDraft
  promptDraft   promptDraft
  confirm       confirmState
  edit          messageEdit

  shortcutErr string

  quitting bool
}

func New(icon, trayPNG []byte) (*App, error) {
  dataDir, err := mygo.App.Path(mygo.PathUserData)
  if err != nil {
    return nil, err
  }

  dbPath := filepath.Join(dataDir, "data.db")
  _, statErr := os.Stat(dbPath)
  fresh := os.IsNotExist(statErr)

  st, err := store.Open(dbPath)
  if err != nil {
    return nil, err
  }

  a := &App{
    icon:    icon,
    trayPNG: trayPNG,
    cfgPath: filepath.Join(dataDir, "config.json"),
    dataDir: dataDir,
    store:   st,
    hubTab:  "chats",
  }
  if logo, err := ui.DecodeImage(icon); err == nil {
    a.logo = logo
  }
  a.cfg = config.Load(a.cfgPath)
  a.client = ai.NewClient(a.cfg.Proxy)
  a.reload()
  if fresh {
    a.seed()
  }
  a.reloadChats()
  return a, nil
}

func (a *App) Run() error {
  mygo.Use(native.Plugin)

  if !mygo.App.RequestSingleInstanceLock() {
    return nil
  }

  mygo.App.OnWindowAllClosed(func() {})
  mygo.App.OnSecondInstance(func([]string, string) { a.showHub() })
  mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
    a.quitting = true
    a.stopStream()
  })
  mygo.App.WhenReady(a.ready)

  return mygo.App.Run()
}

func (a *App) ready() {
  a.applyTheme()
  a.createWindows()
  a.createTray()
  a.applyShortcut()
  a.applyAutostart()

  selection.Start(func(text string) {
    mygo.RunOnMain(func() { a.onSelection(text) })
  })
  selection.OnRelease(func(ev selection.MouseRelease) {
    mygo.RunOnMain(func() { a.onToolbarRelease(ev) })
  })
  mygo.Clipboard.OnChanged(func() {
    mygo.RunOnMain(a.onClipboard)
  })
  mygo.Theme.OnUpdated(func() {
    mygo.RunOnMain(a.refreshAll)
  })
  mygo.App.OnQuit(func() { a.store.Close() })

  if !mygo.App.WasOpenedAtLogin() {
    a.showHub()
  }
}

func (a *App) createWindows() {
  a.hub = mygo.NewWindow(mygo.WindowOptions{
    Title:          "Quick Toolbar",
    Width:          900,
    Height:         640,
    MinWidth:       720,
    MinHeight:      480,
    Hidden:         true,
    TitleBarStyle:  mygo.TitleBarHidden,
    TitleBarHeight: hubTitleBarHeight,
    CornerRadius:   12,
    Content:        ui.View(a.viewHub),
  })
  a.hub.OnClose(func(e *mygo.CloseEvent) {
    if !a.quitting {
      e.PreventDefault()
      a.hub.Hide()
    }
  })

  a.toolbar = mygo.NewWindow(mygo.WindowOptions{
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
    Height:        toolbarHeight,
    Content:       ui.View(a.viewToolbar),
  })
  a.toolbar.OnBlur(a.hideToolbar)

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
    Content:      ui.View(a.viewChatWindow),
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
}

func (a *App) refreshAll() {
  for _, w := range []*mygo.Window{a.hub, a.toolbar, a.chatWin} {
    if w != nil {
      w.Invalidate()
    }
  }
}

func (a *App) reload() {
  ctx := context.Background()
  if prompts, err := a.store.Prompts(ctx); err == nil {
    a.prompts = prompts
  }
  if providers, err := a.store.Providers(ctx); err == nil {
    a.providers = providers
  }
}

func (a *App) reloadChats() {
  chats, err := a.store.Chats(context.Background(), a.hubSearch, 0, 100)
  if err != nil {
    log.Printf("load chats: %v", err)
    return
  }
  a.hubChats = chats
}

func (a *App) seed() {
  if len(a.providers) > 0 || len(a.prompts) > 0 {
    return
  }
  ctx := context.Background()

  provider := model.Provider{
    Name:          "OpenAI",
    BaseURL:       "https://api.openai.com/v1",
    Model:         "gpt-4o-mini",
    ThinkingLevel: "none",
  }
  if err := a.store.CreateProvider(ctx, &provider); err != nil {
    log.Printf("seed provider: %v", err)
    return
  }
  prompt := model.Prompt{
    Name:        "Explain",
    Icon:        "magic-wand",
    Instruction: "Explain the following text clearly and concisely.",
    ProviderID:  provider.ID,
  }
  if err := a.store.CreatePrompt(ctx, &prompt); err != nil {
    log.Printf("seed prompt: %v", err)
  }
  a.reload()
}

func (a *App) saveConfig() {
  if err := config.Save(a.cfgPath, a.cfg); err != nil {
    log.Printf("save config: %v", err)
  }
}

func (a *App) applyTheme() {
  mygo.Theme.SetSource(mygo.ThemeSource(a.cfg.Theme))
}

func (a *App) applyShortcut() {
  mygo.GlobalShortcut.UnregisterAll()
  if !a.cfg.EnableGlobalShortcut || strings.TrimSpace(a.cfg.GlobalShortcut) == "" {
    return
  }
  err := mygo.GlobalShortcut.Register(a.cfg.GlobalShortcut, func() {
    mygo.RunOnMain(a.toggleToolbar)
  })
  if err != nil {
    a.shortcutErr = err.Error()
    log.Printf("register shortcut %q: %v", a.cfg.GlobalShortcut, err)
    return
  }
  a.shortcutErr = ""
}

func (a *App) applyAutostart() {
  if mygo.IsDev() {
    return
  }
  if err := mygo.App.SetOpenAtLogin(a.cfg.Autostart); err != nil {
    log.Printf("set open at login: %v", err)
  }
}

func (a *App) lang() string {
  if a.cfg.Language != "" {
    return i18n.Match(a.cfg.Language)
  }
  return i18n.Match(mygo.App.Locale())
}

func (a *App) tr(key string, args ...any) string {
  return i18n.T(a.lang(), key, args...)
}

func (a *App) onSelection(text string) {
  if !a.cfg.EnableAutoTrigger {
    return
  }
  text = strings.TrimSpace(text)
  if text == "" {
    return
  }
  a.selection = text
  a.showToolbar()
}

func (a *App) onClipboard() {
  if !a.cfg.EnableListenClipboard {
    return
  }
  text := strings.TrimSpace(mygo.Clipboard.ReadText())
  if text == "" || text == a.lastClipboard {
    return
  }
  a.lastClipboard = text
  a.selection = text
  a.showToolbar()
}

func (a *App) copy(text string) {
  mygo.Clipboard.WriteText(text)
  a.lastClipboard = text
}

func (a *App) showHub(tab ...string) {
  if len(tab) > 0 {
    a.hubTab = tab[0]
  }
  a.reloadChats()
  a.hub.Show()
  a.hub.Focus()
}

func snippet(s string) string {
  s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
  runes := []rune(s)
  if len(runes) > 40 {
    return string(runes[:40]) + "…"
  }
  return s
}

func titleFor(prompt model.Prompt, selection string) string {
  if strings.TrimSpace(selection) == "" {
    return prompt.Name
  }
  return fmt.Sprintf("%s - %s", prompt.Name, snippet(selection))
}
