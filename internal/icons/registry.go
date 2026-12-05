package icons

import (
  "fmt"
  "sort"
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
