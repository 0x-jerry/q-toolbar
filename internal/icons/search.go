package icons

import "strings"

func Search(query string) []string {
  once.Do(load)
  q := strings.ToLower(strings.TrimSpace(query))
  if q == "" {
    return names
  }
  out := make([]string, 0, 16)
  for _, name := range names {
    if strings.Contains(name, q) {
      out = append(out, name)
      continue
    }
    for _, alias := range aliases[name] {
      if strings.Contains(alias, q) {
        out = append(out, name)
        break
      }
    }
  }
  return out
}
