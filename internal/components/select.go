package components

import "github.com/egoist/mygo/ui"

// Select binds a label list to an id list: Value holds the id, the widget
// shows its label.
type Select struct {
  Value    *string
  IDs      []string
  Labels   []string
  OnChange func(id string)
}

func (s Select) Render(c *ui.Context) ui.Element {
  if len(s.Labels) == 0 {
    return ui.Element{}
  }

  current := labelFor(s.IDs, s.Labels, *s.Value)
  el := ui.Select(c, &current, s.Labels)
  next := idFor(s.Labels, s.IDs, current)
  if next != *s.Value {
    *s.Value = next
    if s.OnChange != nil {
      s.OnChange(next)
    }
  }
  return el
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
