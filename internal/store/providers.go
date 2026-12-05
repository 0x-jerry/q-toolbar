package store

import (
  "context"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

const providerColumns = `id, name, base_url, api_key, model, thinking_level, created_at, updated_at`

func scanProvider(v []any) model.Provider {
  return model.Provider{
    ID:            integer(v[0]),
    Name:          text(v[1]),
    BaseURL:       text(v[2]),
    APIKey:        text(v[3]),
    Model:         text(v[4]),
    ThinkingLevel: text(v[5]),
    CreatedAt:     integer(v[6]),
    UpdatedAt:     integer(v[7]),
  }
}

func (s *Store) Providers(ctx context.Context) ([]model.Provider, error) {
  rows, err := s.db.Query(ctx, `SELECT `+providerColumns+` FROM providers ORDER BY name COLLATE NOCASE`)
  if err != nil {
    return nil, err
  }
  out := make([]model.Provider, 0, len(rows.Values))
  for _, row := range rows.Values {
    out = append(out, scanProvider(row))
  }
  return out, nil
}

func (s *Store) Provider(ctx context.Context, id int64) (model.Provider, error) {
  rows, err := s.db.Query(ctx, `SELECT `+providerColumns+` FROM providers WHERE id = ?`, id)
  if err != nil {
    return model.Provider{}, err
  }
  if len(rows.Values) == 0 {
    return model.Provider{}, ErrNotFound
  }
  return scanProvider(rows.Values[0]), nil
}

func (s *Store) CreateProvider(ctx context.Context, p *model.Provider) error {
  ts := now()
  res, err := s.db.Execute(ctx,
    `INSERT INTO providers (name, base_url, api_key, model, thinking_level, created_at, updated_at)
     VALUES (?, ?, ?, ?, ?, ?, ?)`,
    p.Name, p.BaseURL, p.APIKey, p.Model, model.NormalizeThinking(p.ThinkingLevel), ts, ts)
  if err != nil {
    return err
  }
  p.ID, p.CreatedAt, p.UpdatedAt = res.LastInsertID, ts, ts
  return nil
}

func (s *Store) UpdateProvider(ctx context.Context, p model.Provider) error {
  ts := now()
  _, err := s.db.Execute(ctx,
    `UPDATE providers SET name = ?, base_url = ?, api_key = ?, model = ?, thinking_level = ?, updated_at = ?
     WHERE id = ?`,
    p.Name, p.BaseURL, p.APIKey, p.Model, model.NormalizeThinking(p.ThinkingLevel), ts, p.ID)
  return err
}

func (s *Store) DeleteProvider(ctx context.Context, id int64) error {
  if _, err := s.db.Execute(ctx, `UPDATE prompts SET provider_id = 0 WHERE provider_id = ?`, id); err != nil {
    return err
  }
  _, err := s.db.Execute(ctx, `DELETE FROM providers WHERE id = ?`, id)
  return err
}
