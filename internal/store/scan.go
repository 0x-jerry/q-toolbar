package store

import "time"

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
