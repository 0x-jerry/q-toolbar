package app

import (
  "strings"

  "github.com/egoist/mygo"
)

func (a *App) onSelection(text string) {
  if !a.cfg.EnableAutoTrigger {
    return
  }
  text = strings.TrimSpace(text)
  if text == "" {
    return
  }
  a.selection = text
  a.toolbar.Show()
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
  a.toolbar.Show()
}

func (a *App) copy(text string) {
  mygo.Clipboard.WriteText(text)
  a.lastClipboard = text
}
