package hub

import "github.com/egoist/mygo/ui"

type confirmState struct {
  open    bool
  message string
  action  func()
}

func (h *Controller) ask(message string, action func()) {
  h.confirm = confirmState{open: true, message: message, action: action}
}

func (h *Controller) renderConfirm(c *ui.Context) {
  if !h.confirm.open {
    return
  }
  switch ui.AlertDialog(c, &h.confirm.open, h.deps.T("common.confirm"), h.confirm.message,
    h.deps.T("common.cancel"), h.deps.T("common.delete")) {
  case 1:
    action := h.confirm.action
    h.confirm.action = nil
    if action != nil {
      action()
    }
  case ui.AlertDismissed:
    h.confirm.action = nil
  }
}
