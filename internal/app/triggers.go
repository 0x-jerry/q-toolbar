package app

import (
  "strings"

  "github.com/egoist/mygo"

  "github.com/0x-jerry/q-toolbar/internal/platform"
)

func (a *App) onSelection(text string) {
  if !a.cfg.EnableAutoTrigger {
    return
  }
  a.showSelection(text)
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
  a.showSelection(text)
}

// toggleToolbar is the global shortcut: hide the bar, or read the selection
// and show it when there is one.
func (a *App) toggleToolbar() {
  if a.toolbar.Visible() {
    a.toolbar.Hide()
    return
  }
  platform.ReadSelection(func(text string) {
    mygo.RunOnMain(func() { a.showSelection(text) })
  })
}

func (a *App) showSelection(text string) {
  text = strings.TrimSpace(text)
  if text == "" {
    return
  }
  a.selection = text
  a.toolbar.Show()
}

func (a *App) copy(text string) {
  mygo.Clipboard.WriteText(text)
  a.lastClipboard = text
}
