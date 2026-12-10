package app

import (
  "log"
  "strings"

  "github.com/egoist/mygo"

  "github.com/0x-jerry/q-toolbar/internal/ai"
  "github.com/0x-jerry/q-toolbar/internal/config"
  "github.com/0x-jerry/q-toolbar/internal/platform"
)

func (a *App) saveConfig() {
  if err := config.Save(a.cfgPath, a.cfg); err != nil {
    log.Printf("save config: %v", err)
  }
  // Every settings write is a chance the triggers changed.
  platform.SetGesture(a.cfg.EnableGesture)
  platform.SetSelectionEvents(a.cfg.EnableSelectionEvents)
}

func (a *App) applyTheme() {
  mygo.Theme.SetSource(mygo.ThemeSource(a.cfg.Theme))
}

func (a *App) applyShortcut() {
  mygo.GlobalShortcut.UnregisterAll()
  a.shortcutErr = ""
  if !a.cfg.EnableGlobalShortcut || strings.TrimSpace(a.cfg.GlobalShortcut) == "" {
    return
  }
  err := mygo.GlobalShortcut.Register(a.cfg.GlobalShortcut, func() {
    mygo.RunOnMain(a.toolbar.Toggle)
  })
  if err != nil {
    a.shortcutErr = err.Error()
    log.Printf("register shortcut %q: %v", a.cfg.GlobalShortcut, err)
    return
  }
}

func (a *App) applyAutostart() {
  if mygo.IsDev() {
    return
  }
  if err := mygo.App.SetOpenAtLogin(a.cfg.Autostart); err != nil {
    log.Printf("set open at login: %v", err)
  }
}

func (a *App) applyLanguage() {
  mygo.App.SetLocale(a.cfg.Language)
  a.saveConfig()
  a.updateTray()
  a.refreshAll()
}

func (a *App) setProxy() {
  a.saveConfig()
  a.client = ai.NewClient(a.cfg.Proxy)
}
