package i18n

import (
  "fmt"
  "sort"
  "strings"
)

// Match returns the closest shipped language for a locale such as "zh-Hans-CN".
func Match(locale string) string {
  lower := strings.ToLower(locale)
  if strings.HasPrefix(lower, "zh") {
    return "zh"
  }
  return "en"
}

func Languages() []string {
  out := make([]string, 0, len(messages))
  for lang := range messages {
    out = append(out, lang)
  }
  sort.Strings(out)
  return out
}

func T(lang, key string, args ...any) string {
  text := lookup(lang, key)
  if text == "" {
    text = lookup("en", key)
  }
  if text == "" {
    return key
  }
  if len(args) > 0 {
    return fmt.Sprintf(text, args...)
  }
  return text
}
