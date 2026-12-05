package chat

import (
  "testing"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

func TestTitle(t *testing.T) {
  prompt := model.Prompt{Name: "Explain"}
  if got := Title(prompt, "  "); got != "Explain" {
    t.Fatalf("got %q", got)
  }
  if got := Title(prompt, "one\ntwo"); got != "Explain - one two" {
    t.Fatalf("got %q", got)
  }

  long := ""
  for i := 0; i < 60; i++ {
    long += "a"
  }
  if got := Title(prompt, long); len([]rune(got)) != len("Explain - ")+41 {
    t.Fatalf("long title not truncated: %q", got)
  }
}
