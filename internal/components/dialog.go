package components

import "github.com/egoist/mygo/ui"

// Dialog is the modal wrapper; Body keeps the dialog's own layout.
type Dialog struct {
  Open *bool
  Body func(c *ui.Context)
}

func (d Dialog) Render(c *ui.Context) ui.Element {
  return ui.Modal(c, d.Open, func() { d.Body(c) })
}
