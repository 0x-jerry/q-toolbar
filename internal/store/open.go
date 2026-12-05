package store

import (
  "context"
  "database/sql"
  "fmt"
  "os"
  "path/filepath"

  _ "modernc.org/sqlite"
)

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
