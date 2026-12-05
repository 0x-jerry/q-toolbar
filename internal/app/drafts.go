package app

import (
  "github.com/0x-jerry/q-toolbar/internal/model"
)

type providerDraft struct {
  open     bool
  id       int64
  name     string
  baseURL  string
  apiKey   string
  model    string
  thinking string
  models   []string
  err      string
  loading  bool
}

type promptDraft struct {
  open         bool
  id           int64
  name         string
  icon         string
  instruction  string
  model        string
  thinking     string
  providerID   int64
  providerName string
  err          string
  iconQuery    string
  iconOpen     bool
}

type confirmState struct {
  open    bool
  owner   string
  message string
  action  func()
}

func (a *App) ask(owner, message string, action func()) {
  a.confirm = confirmState{open: true, owner: owner, message: message, action: action}
}

func (a *App) providerName(id int64) string {
  for _, p := range a.providers {
    if p.ID == id {
      return p.Name
    }
  }
  return ""
}

func (a *App) provider(id int64) (model.Provider, bool) {
  for _, p := range a.providers {
    if p.ID == id {
      return p, true
    }
  }
  return model.Provider{}, false
}

func (a *App) prompt(id int64) (model.Prompt, bool) {
  for _, p := range a.prompts {
    if p.ID == id {
      return p, true
    }
  }
  return model.Prompt{}, false
}
