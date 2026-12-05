package hub

import (
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/components"
  "github.com/0x-jerry/q-toolbar/internal/model"
)

func (h *Controller) renderThinking(c *ui.Context, value *string, allowInherit bool) {
  ids := make([]string, 0, len(model.ThinkingLevels)+1)
  labels := make([]string, 0, len(model.ThinkingLevels)+1)
  if allowInherit {
    ids = append(ids, "")
    labels = append(labels, h.deps.T("prompt.inherit"))
  }
  for _, level := range model.ThinkingLevels {
    ids = append(ids, level)
    labels = append(labels, h.deps.T("thinking."+level))
  }

  components.Select{Value: value, IDs: ids, Labels: labels}.Render(c)
}
