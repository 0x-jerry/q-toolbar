package icons

import (
  "fmt"
  "sync"

  "github.com/egoist/mygo/ui"
)

// Line icons are the thin, single-weight glyphs of the window controls, drawn
// as Windows 11 draws the caption buttons of a window: one stroke of one
// weight, no fill, rounded ends, on a 24 unit grid.
const lineSize = 24

// lineStroke is the stroke width in the grid's units, which shows as about one
// DIP when the icon is drawn at 16.
const lineStroke = 1.6

var lineBodies = map[string]string{
  "pin":             `<path d="M7.5 2.5h9"/><path d="M9 2.5v6l-3 5h12l-3-5v-6"/><path d="M12 13.5v8"/>`,
  "pin-filled":      `<path fill="currentColor" d="M9 2.5h6v6l3 5H6l3-5z"/><path d="M12 13.5v8"/>`,
  "open-panel-left": `<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M9.5 4v16"/>`,
  "close":           `<path d="M6 6l12 12M18 6 6 18"/>`,
  "view":            `<path d="M2.5 12s3.6-5.5 9.5-5.5 9.5 5.5 9.5 5.5-3.6 5.5-9.5 5.5S2.5 12 2.5 12z"/><circle cx="12" cy="12" r="2.6"/>`,
  "view-off":        `<path d="M2.5 12s3.6-5.5 9.5-5.5 9.5 5.5 9.5 5.5-3.6 5.5-9.5 5.5S2.5 12 2.5 12z"/><circle cx="12" cy="12" r="2.6"/><path d="M4 4l16 16"/>`,
}

var (
  lineOnce sync.Once
  lineSVGs map[string]*ui.SVG
)

func loadLine() {
  lineSVGs = make(map[string]*ui.SVG, len(lineBodies))
  for name, body := range lineBodies {
    svg := fmt.Sprintf(
      `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" fill="none" stroke="currentColor" stroke-width="%g" stroke-linecap="round" stroke-linejoin="round">%s</svg>`,
      lineSize, lineSize, lineStroke, body,
    )
    lineSVGs[name] = ui.MustParseSVG([]byte(svg))
  }
}

// Line returns the thin icon called name, or nil when the set has none. It is
// kept apart from Get so that the prompt icon picker offers only the filled
// Carbon set.
func Line(name string) *ui.SVG {
  lineOnce.Do(loadLine)
  return lineSVGs[name]
}
