package app

import "github.com/egoist/mygo"

func (a *App) openChat(promptID int64) {
  a.toolbar.Hide()
  if a.chat.Open(promptID, a.selection) {
    a.showChat()
  }
}

func (a *App) showChat() {
  a.chat.Show()
}

func (a *App) hideChat() {
  a.chat.Hide()
}

func (a *App) showHub(tab ...string) {
  a.hub.Show(tab...)
}

func (a *App) stopStream() {
  if a.chat != nil {
    a.chat.Stop()
  }
}

func (a *App) refreshAll() {
  for _, w := range []*mygo.Window{a.hubWin, a.toolbarWin, a.chatWin} {
    if w != nil {
      w.Invalidate()
    }
  }
}

func (a *App) refreshChatWindows() {
  if a.chatWin != nil {
    a.chatWin.Invalidate()
  }
  if a.hubWin != nil {
    a.hubWin.Invalidate()
  }
}

func (a *App) chatUpdate(fn func()) {
  a.chatWin.Update(fn)
  if a.hubWin != nil {
    a.hubWin.Invalidate()
  }
}

func (a *App) chatChanged() {
  a.refreshChatWindows()
  if a.hub != nil {
    a.hub.ReloadChats()
  }
}
