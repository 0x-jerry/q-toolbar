package components

import "github.com/egoist/mygo/ui"

type SwitchRow struct {
  Label    string
  Value    *bool
  OnChange func()
}

func (r SwitchRow) Render(c *ui.Context) ui.Element {
  return ui.Field(c, r.Label, func() {
    sw := ui.Switch(c, r.Value)
    if sw.Changed() && r.OnChange != nil {
      r.OnChange()
    }
  })
}
