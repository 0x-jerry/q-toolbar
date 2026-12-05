package app

import (
  "github.com/egoist/mygo/ui"
)

func iconButton(c *ui.Context, svg *ui.SVG, label string) ui.Element {
  btn := ui.Button(c, "").Label(label).Tooltip(label).Padding(5).Radius(6)
  if svg != nil {
    btn = btn.Children(func() {
      ui.Icon(c, svg).FontSize(14)
    })
  }
  return btn
}

func sectionTitle(c *ui.Context, text string) {
  ui.Text(c, text).FontSize(15).Bold().Padding(0, 0, 4, 0)
}

func labelFor(ids, labels []string, id string) string {
  for i, candidate := range ids {
    if candidate == id && i < len(labels) {
      return labels[i]
    }
  }
  if len(labels) > 0 {
    return labels[0]
  }
  return ""
}

func idFor(labels, ids []string, label string) string {
  for i, candidate := range labels {
    if candidate == label && i < len(ids) {
      return ids[i]
    }
  }
  if len(ids) > 0 {
    return ids[0]
  }
  return ""
}
