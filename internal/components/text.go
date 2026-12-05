package components

import "strings"

// Initial is the one letter shown for an item without an icon.
func Initial(name string) string {
  runes := []rune(strings.TrimSpace(name))
  if len(runes) == 0 {
    return "?"
  }
  return strings.ToUpper(string(runes[0]))
}
