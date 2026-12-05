package store

import (
  "context"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

const promptColumns = `id, name, icon, instruction, provider_id, model_override, thinking_level, sort_order, created_at, updated_at`

func scanPrompt(v []any) model.Prompt {
  return model.Prompt{
    ID:            integer(v[0]),
    Name:          text(v[1]),
    Icon:          text(v[2]),
    Instruction:   text(v[3]),
    ProviderID:    integer(v[4]),
    ModelOverride: text(v[5]),
    ThinkingLevel: text(v[6]),
    SortOrder:     int(integer(v[7])),
    CreatedAt:     integer(v[8]),
    UpdatedAt:     integer(v[9]),
  }
}

func (s *Store) Prompts(ctx context.Context) ([]model.Prompt, error) {
  rows, err := s.db.Query(ctx, `SELECT `+promptColumns+` FROM prompts ORDER BY sort_order, id`)
  if err != nil {
    return nil, err
  }
  out := make([]model.Prompt, 0, len(rows.Values))
  for _, row := range rows.Values {
    out = append(out, scanPrompt(row))
  }
  return out, nil
}

func (s *Store) Prompt(ctx context.Context, id int64) (model.Prompt, error) {
  rows, err := s.db.Query(ctx, `SELECT `+promptColumns+` FROM prompts WHERE id = ?`, id)
  if err != nil {
    return model.Prompt{}, err
  }
  if len(rows.Values) == 0 {
    return model.Prompt{}, ErrNotFound
  }
  return scanPrompt(rows.Values[0]), nil
}

func (s *Store) CreatePrompt(ctx context.Context, p *model.Prompt) error {
  if p.SortOrder == 0 {
    rows, err := s.db.Query(ctx, `SELECT COALESCE(MAX(sort_order), 0) + 1 FROM prompts`)
    if err != nil {
      return err
    }
    if len(rows.Values) > 0 {
      p.SortOrder = int(integer(rows.Values[0][0]))
    }
  }
  ts := now()
  res, err := s.db.Execute(ctx,
    `INSERT INTO prompts (name, icon, instruction, provider_id, model_override, thinking_level, sort_order, created_at, updated_at)
     VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
    p.Name, p.Icon, p.Instruction, p.ProviderID, p.ModelOverride, thinkingOverride(p.ThinkingLevel), p.SortOrder, ts, ts)
  if err != nil {
    return err
  }
  p.ID, p.CreatedAt, p.UpdatedAt = res.LastInsertID, ts, ts
  return nil
}

func (s *Store) UpdatePrompt(ctx context.Context, p model.Prompt) error {
  ts := now()
  _, err := s.db.Execute(ctx,
    `UPDATE prompts SET name = ?, icon = ?, instruction = ?, provider_id = ?, model_override = ?, thinking_level = ?, updated_at = ?
     WHERE id = ?`,
    p.Name, p.Icon, p.Instruction, p.ProviderID, p.ModelOverride, thinkingOverride(p.ThinkingLevel), ts, p.ID)
  return err
}

func (s *Store) DeletePrompt(ctx context.Context, id int64) error {
  _, err := s.db.Execute(ctx, `DELETE FROM prompts WHERE id = ?`, id)
  return err
}

// MovePrompt moves a prompt one place up (delta -1) or down (delta +1).
func (s *Store) MovePrompt(ctx context.Context, id int64, delta int) error {
  list, err := s.Prompts(ctx)
  if err != nil {
    return err
  }
  index := -1
  for i, p := range list {
    if p.ID == id {
      index = i
      break
    }
  }
  target := index + delta
  if index < 0 || target < 0 || target >= len(list) {
    return nil
  }

  a, b := list[index], list[target]
  if _, err := s.db.Execute(ctx, `UPDATE prompts SET sort_order = ? WHERE id = ?`, b.SortOrder, a.ID); err != nil {
    return err
  }
  _, err = s.db.Execute(ctx, `UPDATE prompts SET sort_order = ? WHERE id = ?`, a.SortOrder, b.ID)
  return err
}

func thinkingOverride(level string) string {
  if level == "" {
    return ""
  }
  return model.NormalizeThinking(level)
}
