package hub

import (
  "testing"
  "time"
)

func TestGroupFor(t *testing.T) {
  now := time.Now()
  startToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

  cases := []struct {
    name string
    ts   time.Time
    want string
  }{
    {"today", now, "today"},
    {"yesterday", startToday.Add(-time.Hour), "yesterday"},
    {"earlier", startToday.AddDate(0, 0, -3), "earlier"},
  }
  for _, tc := range cases {
    if got := groupFor(tc.ts.Unix()); got != tc.want {
      t.Fatalf("%s: got %q, want %q", tc.name, got, tc.want)
    }
  }
}
