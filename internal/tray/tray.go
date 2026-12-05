// Package tray owns the tray icon and its menu.
package tray

import (
  "log"

  "github.com/egoist/mygo"
  "github.com/egoist/mygo/plugins/updater"

  "github.com/0x-jerry/q-toolbar/internal/config"
)

type Deps struct {
  Config     *config.Config
  T          func(key string, args ...any) string
  ShowHub    func()
  SaveConfig func()
}

type Controller struct {
  tray *mygo.Tray
  deps Deps
}

func New(icon []byte, deps Deps) *Controller {
  c := &Controller{deps: deps}
  t, err := mygo.NewTray(mygo.TrayOptions{
    ID:      "main",
    Icon:    icon,
    ToolTip: deps.T("app.name"),
    Menu:    c.menu(),
  })
  if err != nil {
    log.Printf("create tray: %v", err)
    return c
  }
  c.tray = t
  t.OnClick(func() { deps.ShowHub() })
  return c
}

func (c *Controller) Update() {
  if c.tray != nil {
    c.tray.SetMenu(c.menu())
  }
}

func (c *Controller) menu() *mygo.Menu {
  cfg := c.deps.Config
  return mygo.NewMenu([]*mygo.MenuItem{
    {
      Label: c.deps.T("tray.open"),
      Click: func(*mygo.MenuItem, *mygo.Window) { c.deps.ShowHub() },
    },
    mygo.Separator(),
    {
      Label:   c.deps.T("tray.autoTrigger"),
      Type:    mygo.MenuItemCheckbox,
      Checked: cfg.EnableAutoTrigger,
      Click: func(item *mygo.MenuItem, _ *mygo.Window) {
        cfg.EnableAutoTrigger = item.Checked
        c.deps.SaveConfig()
        c.Update()
      },
    },
    {
      Label:   c.deps.T("tray.listenClipboard"),
      Type:    mygo.MenuItemCheckbox,
      Checked: cfg.EnableListenClipboard,
      Click: func(item *mygo.MenuItem, _ *mygo.Window) {
        cfg.EnableListenClipboard = item.Checked
        c.deps.SaveConfig()
        c.Update()
      },
    },
    mygo.Separator(),
    {
      Label: c.deps.T("tray.checkUpdates"),
      Click: func(*mygo.MenuItem, *mygo.Window) { updater.CheckForUpdates() },
    },
    mygo.Separator(),
    {
      Label: c.deps.T("tray.quit"),
      Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() },
    },
  })
}
