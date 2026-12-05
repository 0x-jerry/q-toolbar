package library

import (
  "context"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

func (l *Library) CreatePrompt(ctx context.Context, p *model.Prompt) error {
  if err := l.store.CreatePrompt(ctx, p); err != nil {
    return err
  }
  l.reload(ctx)
  return nil
}

func (l *Library) UpdatePrompt(ctx context.Context, p model.Prompt) error {
  if err := l.store.UpdatePrompt(ctx, p); err != nil {
    return err
  }
  l.reload(ctx)
  return nil
}

func (l *Library) DeletePrompt(ctx context.Context, id int64) error {
  if err := l.store.DeletePrompt(ctx, id); err != nil {
    return err
  }
  l.reload(ctx)
  return nil
}

func (l *Library) MovePrompt(ctx context.Context, id int64, delta int) error {
  if err := l.store.MovePrompt(ctx, id, delta); err != nil {
    return err
  }
  l.reload(ctx)
  return nil
}
