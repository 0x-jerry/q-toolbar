package app

import "github.com/0x-jerry/q-toolbar/internal/tray"

func (a *App) createTray() {
  a.tray = tray.New(a.trayPNG, tray.Deps{
    Config:     &a.cfg,
    T:          a.tr,
    ShowHub:    func() { a.showHub() },
    SaveConfig: a.saveConfig,
  })
}

func (a *App) updateTray() {
  if a.tray != nil {
    a.tray.Update()
  }
}
