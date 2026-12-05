package components

import "github.com/egoist/mygo/ui"

type DialogFooter struct {
  Cancel          string
  Confirm         string
  ConfirmDisabled bool
  Padded          bool
  OnCancel        func()
  OnConfirm       func()
}

func (f DialogFooter) Render(c *ui.Context) ui.Element {
  row := ui.Row(c).Justify(ui.End).Gap(8)
  if f.Padded {
    row = row.Padding(12, 20)
  }
  row.Children(func() {
    if ui.Button(c, f.Cancel).Clicked() && f.OnCancel != nil {
      f.OnCancel()
    }
    save := ui.PrimaryButton(c, f.Confirm)
    save.Disabled(f.ConfirmDisabled)
    if save.Clicked() && f.OnConfirm != nil {
      f.OnConfirm()
    }
  })
  return row
}
