package store

import "errors"

var ErrNotFound = errors.New("not found")

type Store struct {
  db db
}

func (s *Store) Close() error { return s.db.Close() }
