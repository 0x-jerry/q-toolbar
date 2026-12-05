package i18n

import (
  "embed"
  "encoding/json"
  "fmt"
  "sort"
  "strings"
)

//go:embed locales/*.json
var files embed.FS

var messages = map[string]map[string]string{}

func init() {
  entries, err := files.ReadDir("locales")
  if err != nil {
    return
  }
  for _, entry := range entries {
    data, err := files.ReadFile("locales/" + entry.Name())
    if err != nil {
      continue
    }
    var tree map[string]any
    if err := json.Unmarshal(data, &tree); err != nil {
      continue
    }
    flat := map[string]string{}
    flatten("", tree, flat)
    messages[strings.TrimSuffix(entry.Name(), ".json")] = flat
  }
}

func flatten(prefix string, node map[string]any, out map[string]string) {
  for key, value := range node {
    full := key
    if prefix != "" {
      full = prefix + "." + key
    }
    switch v := value.(type) {
    case string:
      out[full] = v
    case map[string]any:
      flatten(full, v, out)
    }
  }
}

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

func lookup(lang, key string) string {
  if lang == "" {
    lang = "en"
  }
  return messages[lang][key]
}
