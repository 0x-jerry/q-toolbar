package library

import (
  "context"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

func (l *Library) CreateProvider(ctx context.Context, p *model.Provider) error {
  if err := l.store.CreateProvider(ctx, p); err != nil {
    return err
  }
  l.reload(ctx)
  return nil
}

func (l *Library) UpdateProvider(ctx context.Context, p model.Provider) error {
  if err := l.store.UpdateProvider(ctx, p); err != nil {
    return err
  }
  l.reload(ctx)
  return nil
}

func (l *Library) DeleteProvider(ctx context.Context, id int64) error {
  if err := l.store.DeleteProvider(ctx, id); err != nil {
    return err
  }
  l.reload(ctx)
  return nil
}
