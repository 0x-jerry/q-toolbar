package store

import (
  "context"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

const messageColumns = `id, chat_id, role, content, reasoning, created_at`

func scanMessage(v []any) model.Message {
  return model.Message{
    ID:        integer(v[0]),
    ChatID:    integer(v[1]),
    Role:      text(v[2]),
    Content:   text(v[3]),
    Reasoning: text(v[4]),
    CreatedAt: integer(v[5]),
  }
}

func (s *Store) Messages(ctx context.Context, chatID int64) ([]model.Message, error) {
  rows, err := s.db.Query(ctx,
    `SELECT `+messageColumns+` FROM messages WHERE chat_id = ? ORDER BY id`, chatID)
  if err != nil {
    return nil, err
  }
  out := make([]model.Message, 0, len(rows.Values))
  for _, row := range rows.Values {
    out = append(out, scanMessage(row))
  }
  return out, nil
}

func (s *Store) CreateMessage(ctx context.Context, m *model.Message) error {
  ts := now()
  res, err := s.db.Execute(ctx,
    `INSERT INTO messages (chat_id, role, content, reasoning, created_at) VALUES (?, ?, ?, ?, ?)`,
    m.ChatID, m.Role, m.Content, m.Reasoning, ts)
  if err != nil {
    return err
  }
  m.ID, m.CreatedAt = res.LastInsertID, ts
  return nil
}

func (s *Store) UpdateMessage(ctx context.Context, id int64, content, reasoning string) error {
  _, err := s.db.Execute(ctx,
    `UPDATE messages SET content = ?, reasoning = ? WHERE id = ?`, content, reasoning, id)
  return err
}

func (s *Store) DeleteMessage(ctx context.Context, id int64) error {
  _, err := s.db.Execute(ctx, `DELETE FROM messages WHERE id = ?`, id)
  return err
}

func (s *Store) DeleteMessagesAfter(ctx context.Context, chatID, id int64) error {
  _, err := s.db.Execute(ctx, `DELETE FROM messages WHERE chat_id = ? AND id > ?`, chatID, id)
  return err
}
