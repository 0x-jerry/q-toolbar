package store

import (
  "context"
  "database/sql"
)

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
