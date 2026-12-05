package store

import (
  "context"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

const chatColumns = `id, title, prompt_id, provider_id, created_at, updated_at`

func scanChat(v []any) model.Chat {
  return model.Chat{
    ID:         integer(v[0]),
    Title:      text(v[1]),
    PromptID:   integer(v[2]),
    ProviderID: integer(v[3]),
    CreatedAt:  integer(v[4]),
    UpdatedAt:  integer(v[5]),
  }
}

func (s *Store) Chats(ctx context.Context, keyword string, offset, limit int) ([]model.Chat, error) {
  rows, err := s.db.Query(ctx,
    `SELECT `+chatColumns+` FROM chats
     WHERE (? = '' OR title LIKE '%' || ? || '%')
     ORDER BY updated_at DESC, id DESC LIMIT ? OFFSET ?`,
    keyword, keyword, limit, offset)
  if err != nil {
    return nil, err
  }
  out := make([]model.Chat, 0, len(rows.Values))
  for _, row := range rows.Values {
    out = append(out, scanChat(row))
  }
  return out, nil
}

func (s *Store) CountChats(ctx context.Context, keyword string) (int, error) {
  rows, err := s.db.Query(ctx,
    `SELECT COUNT(*) FROM chats WHERE (? = '' OR title LIKE '%' || ? || '%')`, keyword, keyword)
  if err != nil {
    return 0, err
  }
  if len(rows.Values) == 0 {
    return 0, nil
  }
  return int(integer(rows.Values[0][0])), nil
}

func (s *Store) Chat(ctx context.Context, id int64) (model.Chat, error) {
  rows, err := s.db.Query(ctx, `SELECT `+chatColumns+` FROM chats WHERE id = ?`, id)
  if err != nil {
    return model.Chat{}, err
  }
  if len(rows.Values) == 0 {
    return model.Chat{}, ErrNotFound
  }
  return scanChat(rows.Values[0]), nil
}

func (s *Store) CreateChat(ctx context.Context, c *model.Chat) error {
  ts := now()
  res, err := s.db.Execute(ctx,
    `INSERT INTO chats (title, prompt_id, provider_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
    c.Title, c.PromptID, c.ProviderID, ts, ts)
  if err != nil {
    return err
  }
  c.ID, c.CreatedAt, c.UpdatedAt = res.LastInsertID, ts, ts
  return nil
}

func (s *Store) TouchChat(ctx context.Context, id int64) error {
  _, err := s.db.Execute(ctx, `UPDATE chats SET updated_at = ? WHERE id = ?`, now(), id)
  return err
}

func (s *Store) RenameChat(ctx context.Context, id int64, title string) error {
  _, err := s.db.Execute(ctx, `UPDATE chats SET title = ?, updated_at = ? WHERE id = ?`, title, now(), id)
  return err
}

func (s *Store) DeleteChat(ctx context.Context, id int64) error {
  if _, err := s.db.Execute(ctx, `DELETE FROM messages WHERE chat_id = ?`, id); err != nil {
    return err
  }
  _, err := s.db.Execute(ctx, `DELETE FROM chats WHERE id = ?`, id)
  return err
}
