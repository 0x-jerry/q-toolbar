package app

import (
  "github.com/egoist/mygo"

  "github.com/0x-jerry/q-toolbar/internal/i18n"
)

func (a *App) lang() string {
  if a.cfg.Language != "" {
    return i18n.Match(a.cfg.Language)
  }
  return i18n.Match(mygo.App.Locale())
}

func (a *App) tr(key string, args ...any) string {
  return i18n.T(a.lang(), key, args...)
}
