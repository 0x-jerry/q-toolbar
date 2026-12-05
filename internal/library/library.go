// Package library keeps the prompt and provider lists the app works from.
package library

import (
  "context"
  "errors"
  "log"

  "github.com/0x-jerry/q-toolbar/internal/model"
  "github.com/0x-jerry/q-toolbar/internal/store"
)

type Library struct {
  store     *store.Store
  prompts   []model.Prompt
  providers []model.Provider
}

func New(st *store.Store) *Library {
  return &Library{store: st}
}

func (l *Library) Reload(ctx context.Context) error {
  var errs []error
  if prompts, err := l.store.Prompts(ctx); err != nil {
    errs = append(errs, err)
  } else {
    l.prompts = prompts
  }
  if providers, err := l.store.Providers(ctx); err != nil {
    errs = append(errs, err)
  } else {
    l.providers = providers
  }
  return errors.Join(errs...)
}

func (l *Library) Prompts() []model.Prompt {
  return l.prompts
}

func (l *Library) Providers() []model.Provider {
  return l.providers
}

func (l *Library) Prompt(id int64) (model.Prompt, bool) {
  for _, p := range l.prompts {
    if p.ID == id {
      return p, true
    }
  }
  return model.Prompt{}, false
}

func (l *Library) Provider(id int64) (model.Provider, bool) {
  for _, p := range l.providers {
    if p.ID == id {
      return p, true
    }
  }
  return model.Provider{}, false
}

func (l *Library) ProviderName(id int64) string {
  provider, ok := l.Provider(id)
  if !ok {
    return ""
  }
  return provider.Name
}

func (l *Library) Seed(ctx context.Context) error {
  if len(l.providers) > 0 || len(l.prompts) > 0 {
    return nil
  }

  provider := model.Provider{
    Name:          "OpenAI",
    BaseURL:       "https://api.openai.com/v1",
    Model:         "gpt-4o-mini",
    ThinkingLevel: "none",
  }
  if err := l.store.CreateProvider(ctx, &provider); err != nil {
    return err
  }
  prompt := model.Prompt{
    Name:        "Explain",
    Icon:        "magic-wand",
    Instruction: "Explain the following text clearly and concisely.",
    ProviderID:  provider.ID,
  }
  if err := l.store.CreatePrompt(ctx, &prompt); err != nil {
    log.Printf("seed prompt: %v", err)
  }
  l.reload(ctx)
  return nil
}

func (l *Library) reload(ctx context.Context) {
  if err := l.Reload(ctx); err != nil {
    log.Printf("reload library: %v", err)
  }
}
