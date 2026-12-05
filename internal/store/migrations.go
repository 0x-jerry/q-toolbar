package store

import (
  "context"
  "embed"
  "fmt"
  "io/fs"
  "path/filepath"
  "sort"
  "strings"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func (s *Store) migrate(ctx context.Context) error {
  if _, err := s.db.Execute(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
    version TEXT PRIMARY KEY,
    applied_at INTEGER NOT NULL
  )`); err != nil {
    return fmt.Errorf("create schema_migrations: %w", err)
  }

  rows, err := s.db.Query(ctx, `SELECT version FROM schema_migrations`)
  if err != nil {
    return err
  }
  applied := make(map[string]bool, len(rows.Values))
  for _, row := range rows.Values {
    applied[text(row[0])] = true
  }

  names, err := fs.Glob(migrationsFS, "migrations/*.sql")
  if err != nil {
    return err
  }
  sort.Strings(names)
  for _, name := range names {
    version := strings.TrimSuffix(filepath.Base(name), ".sql")
    if applied[version] {
      continue
    }
    script, err := migrationsFS.ReadFile(name)
    if err != nil {
      return err
    }
    if err := s.applyMigration(ctx, version, string(script)); err != nil {
      return err
    }
  }
  return nil
}

func (s *Store) applyMigration(ctx context.Context, version, script string) error {
  tx, err := s.db.BeginTx(ctx, nil)
  if err != nil {
    return err
  }
  defer tx.Rollback()

  if _, err := tx.ExecContext(ctx, script); err != nil {
    return fmt.Errorf("apply migration %s: %w", version, err)
  }
  if _, err := tx.ExecContext(ctx,
    `INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`, version, now()); err != nil {
    return fmt.Errorf("record migration %s: %w", version, err)
  }
  return tx.Commit()
}
