package components

import "testing"

func TestLabelIDRoundTrip(t *testing.T) {
  ids := []string{"", "en", "zh"}
  labels := []string{"System", "English", "中文"}

  if got := labelFor(ids, labels, "zh"); got != "中文" {
    t.Fatalf("got %q", got)
  }
  if got := idFor(labels, ids, "English"); got != "en" {
    t.Fatalf("got %q", got)
  }
  if got := labelFor(ids, labels, "unknown"); got != "System" {
    t.Fatalf("unknown id should fall back to the first label, got %q", got)
  }
}
