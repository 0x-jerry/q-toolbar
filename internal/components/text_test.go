package components

import "testing"

func TestInitial(t *testing.T) {
  cases := map[string]string{
    "":         "?",
    "   ":      "?",
    "explain":  "E",
    " 中文":     "中",
  }
  for name, want := range cases {
    if got := Initial(name); got != want {
      t.Errorf("Initial(%q) = %q, want %q", name, got, want)
    }
  }
}
