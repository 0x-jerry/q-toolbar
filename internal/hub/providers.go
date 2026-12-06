package hub

import (
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/components"
  "github.com/0x-jerry/q-toolbar/internal/icons"
  "github.com/0x-jerry/q-toolbar/internal/model"
)

func (h *Controller) renderProviders(c *ui.Context) {
  t := c.Theme()

  ui.Column(c).Fill().Children(func() {
    ui.Row(c).Padding(16, 16, 10, 16).Gap(8).AlignItems(ui.Center).Children(func() {
      ui.Text(c, h.deps.T("nav.providers")).FontSize(18).Bold().Grow(1)
      if ui.PrimaryButton(c, h.deps.T("provider.add")).Clicked() {
        h.openProviderDraft(0)
      }
    })
    ui.Divider(c)

    if len(h.deps.Library.Providers()) == 0 {
      ui.Column(c).Fill().Center().Gap(10).Children(func() {
        ui.Text(c, h.deps.T("provider.empty")).TextColor(t.TextMuted)
        if ui.Button(c, h.deps.T("provider.add")).Clicked() {
          h.openProviderDraft(0)
        }
      })
      return
    }

    ui.Scroll(c).Grow(1).Children(func() {
      ui.Column(c).Padding(12, 16).Gap(6).Children(func() {
        for _, provider := range h.deps.Library.Providers() {
          h.renderProviderRow(c, provider)
        }
      })
    })
  })

  h.renderProviderForm(c)
}

func (h *Controller) renderProviderRow(c *ui.Context, provider model.Provider) {
  t := c.Theme()

  ui.Row(c).Padding(8, 10).Gap(10).AlignItems(ui.Center).Background(t.Surface).Radius(8).Children(func() {
    ui.Column(c).Gap(2).Grow(1).Children(func() {
      ui.Text(c, provider.Name).Bold().SingleLine()
      ui.Text(c, provider.BaseURL+" · "+provider.Model).
        FontSize(11).
        TextColor(t.TextMuted).
        SingleLine()
    })
    components.IconButton{
      Icon:    icons.Get("edit"),
      Label:   h.deps.T("common.edit"),
      OnClick: func() { h.openProviderDraft(provider.ID) },
    }.Render(c)
    components.IconButton{
      Icon:  icons.Get("trash-can"),
      Label: h.deps.T("common.delete"),
      OnClick: func() {
        h.ask(h.deps.T("provider.deleteConfirm"), func() {
          h.deleteProvider(provider.ID)
        })
      },
    }.Render(c)
  })
}
