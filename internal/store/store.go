package store

import (
  "context"
  "database/sql"
  "errors"
  "fmt"
  "os"
  "path/filepath"
  "time"

  _ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("not found")

type Store struct {
  db db
}

// db adapts database/sql to the materialized rows the queries scan.
type db struct{ *sql.DB }

type rows struct {
  Columns []string
  Values  [][]any
}

type result struct {
  LastInsertID int64
}

func (d db) Query(ctx context.Context, q string, args ...any) (rows, error) {
  r, err := d.QueryContext(ctx, q, args...)
  if err != nil {
    return rows{}, err
  }
  defer r.Close()

  cols, err := r.Columns()
  if err != nil {
    return rows{}, err
  }
  out := rows{Columns: cols, Values: [][]any{}}
  for r.Next() {
    vals := make([]any, len(cols))
    ptrs := make([]any, len(cols))
    for i := range vals {
      ptrs[i] = &vals[i]
    }
    if err := r.Scan(ptrs...); err != nil {
      return rows{}, err
    }
    out.Values = append(out.Values, vals)
  }
  return out, r.Err()
}

func (d db) Execute(ctx context.Context, q string, args ...any) (result, error) {
  r, err := d.ExecContext(ctx, q, args...)
  if err != nil {
    return result{}, err
  }
  id, err := r.LastInsertId()
  if err != nil {
    return result{}, err
  }
  return result{LastInsertID: id}, nil
}

func Open(path string) (*Store, error) {
  if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
    return nil, err
  }

  sqlDB, err := sql.Open("sqlite", path)
  if err != nil {
    return nil, err
  }
  // One shared connection serializes writes; busy_timeout covers transient
  // contention. WAL keeps readers going while a single writer holds it.
  sqlDB.SetMaxOpenConns(1)
  for _, pragma := range []string{
    "PRAGMA journal_mode=WAL",
    "PRAGMA foreign_keys=ON",
    "PRAGMA busy_timeout=5000",
    "PRAGMA synchronous=NORMAL",
  } {
    if _, err := sqlDB.Exec(pragma); err != nil {
      sqlDB.Close()
      return nil, fmt.Errorf("apply pragma %q: %w", pragma, err)
    }
  }

  s := &Store{db: db{sqlDB}}
  if err := s.migrate(context.Background()); err != nil {
    sqlDB.Close()
    return nil, err
  }
  return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func now() int64 { return time.Now().Unix() }

func text(v any) string {
  if s, ok := v.(string); ok {
    return s
  }
  return ""
}

func integer(v any) int64 {
  switch n := v.(type) {
  case int64:
    return n
  case float64:
    return int64(n)
  }
  return 0
}
