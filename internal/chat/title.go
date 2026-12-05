package chat

import (
  "fmt"
  "strings"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

func Title(prompt model.Prompt, selection string) string {
  if strings.TrimSpace(selection) == "" {
    return prompt.Name
  }
  return fmt.Sprintf("%s - %s", prompt.Name, snippet(selection))
}

func snippet(s string) string {
  s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
  runes := []rune(s)
  if len(runes) > 40 {
    return string(runes[:40]) + "…"
  }
  return s
}
