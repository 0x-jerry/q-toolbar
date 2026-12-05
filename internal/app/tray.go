package app

import (
  "log"

  "github.com/egoist/mygo"
  "github.com/egoist/mygo/plugins/updater"
)

func (a *App) createTray() {
  tray, err := mygo.NewTray(mygo.TrayOptions{
    ID:      "main",
    Icon:    a.trayPNG,
    ToolTip: a.tr("app.name"),
    Menu:    a.trayMenu(),
  })
  if err != nil {
    log.Printf("create tray: %v", err)
    return
  }
  a.tray = tray
  tray.OnClick(func() {
    a.showHub()
  })
}

func (a *App) updateTray() {
  if a.tray != nil {
    a.tray.SetMenu(a.trayMenu())
  }
}

func (a *App) trayMenu() *mygo.Menu {
  return mygo.NewMenu([]*mygo.MenuItem{
    {
      Label: a.tr("tray.open"),
      Click: func(*mygo.MenuItem, *mygo.Window) { a.showHub() },
    },
    mygo.Separator(),
    {
      Label:   a.tr("tray.autoTrigger"),
      Type:    mygo.MenuItemCheckbox,
      Checked: a.cfg.EnableAutoTrigger,
      Click: func(item *mygo.MenuItem, _ *mygo.Window) {
        a.cfg.EnableAutoTrigger = item.Checked
        a.saveConfig()
        a.updateTray()
      },
    },
    {
      Label:   a.tr("tray.listenClipboard"),
      Type:    mygo.MenuItemCheckbox,
      Checked: a.cfg.EnableListenClipboard,
      Click: func(item *mygo.MenuItem, _ *mygo.Window) {
        a.cfg.EnableListenClipboard = item.Checked
        a.saveConfig()
        a.updateTray()
      },
    },
    mygo.Separator(),
    {
      Label: a.tr("tray.checkUpdates"),
      Click: func(*mygo.MenuItem, *mygo.Window) { updater.CheckForUpdates() },
    },
    mygo.Separator(),
    {
      Label: a.tr("tray.quit"),
      Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() },
    },
  })
}
