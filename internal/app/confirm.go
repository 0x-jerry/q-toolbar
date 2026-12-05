package app

import "github.com/egoist/mygo/ui"

func (a *App) viewConfirm(c *ui.Context, owner string) {
  if !a.confirm.open || a.confirm.owner != owner {
    return
  }
  switch ui.AlertDialog(c, &a.confirm.open, a.tr("common.confirm"), a.confirm.message,
    a.tr("common.cancel"), a.tr("common.delete")) {
  case 1:
    action := a.confirm.action
    a.confirm.action = nil
    if action != nil {
      action()
    }
  case ui.AlertDismissed:
    a.confirm.action = nil
  }
}
