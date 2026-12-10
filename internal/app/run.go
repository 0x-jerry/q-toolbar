package app

import (
  "github.com/egoist/mygo"
  "github.com/egoist/mygo/plugins/updater/native"

  "github.com/0x-jerry/q-toolbar/internal/platform"
)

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

  platform.Start(func(text string) {
    mygo.RunOnMain(func() { a.onSelection(text) })
  })
  platform.SetGesture(a.cfg.EnableGesture)
  platform.SetSelectionEvents(a.cfg.EnableSelectionEvents)
  platform.OnRelease(func(ev platform.MouseRelease) {
    mygo.RunOnMain(func() { a.toolbar.OnRelease(ev) })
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
