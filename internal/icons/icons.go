package icons

import (
  "fmt"
  "sort"
  "strings"
  "sync"

  "github.com/egoist/mygo/ui"
)

var (
  once  sync.Once
  svgs  map[string]*ui.SVG
  names []string
)

func load() {
  svgs = make(map[string]*ui.SVG, len(bodies))
  names = make([]string, 0, len(bodies))
  for name, body := range bodies {
    svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d">%s</svg>`, Size, Size, body)
    svgs[name] = ui.MustParseSVG([]byte(svg))
    names = append(names, name)
  }
  sort.Strings(names)
}

func Get(name string) *ui.SVG {
  once.Do(load)
  return svgs[name]
}

func Has(name string) bool { return Get(name) != nil }

func Default() string { return "chat" }

func Names() []string {
  once.Do(load)
  return names
}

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
