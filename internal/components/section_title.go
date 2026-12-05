package components

import "github.com/egoist/mygo/ui"

type SectionTitle struct {
  Text string
}

func (s SectionTitle) Render(c *ui.Context) ui.Element {
  return ui.Text(c, s.Text).FontSize(15).Bold().Padding(0, 0, 4, 0)
}
