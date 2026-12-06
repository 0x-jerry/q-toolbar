package hub

import (
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/components"
  "github.com/0x-jerry/q-toolbar/internal/icons"
)

func (h *Controller) renderPromptForm(c *ui.Context) {
  d := &h.promptDraft
  if !d.open {
    return
  }
  t := c.Theme()

  components.Dialog{
    Open: &d.open,
    Body: func(c *ui.Context) {
      ui.Column(c).Width(560).MaxHeight(600).Children(func() {
        ui.Scroll(c).MaxHeight(480).Children(func() {
          ui.Column(c).Padding(20).Gap(10).Children(func() {
            title := h.deps.T("prompt.add")
            if d.id != 0 {
              title = h.deps.T("prompt.edit")
            }
            ui.Text(c, title).FontSize(16).Bold()

            ui.Field(c, h.deps.T("prompt.name"), func() {
              ui.TextInput(c, &d.name).AutoFocus()
            })
            ui.Field(c, h.deps.T("prompt.icon"), func() {
              h.renderIconPicker(c)
            })
            ui.Field(c, h.deps.T("prompt.provider"), func() {
              h.renderProviderSelect(c)
            })
            ui.Field(c, h.deps.T("prompt.instruction"), func() {
              ui.TextArea(c, &d.instruction).
                Lines(5, 10).
                Placeholder(h.deps.T("prompt.instructionPlaceholder"))
            })
            ui.Field(c, h.deps.T("prompt.modelOverride"), func() {
              ui.TextInput(c, &d.model).Placeholder(h.deps.T("prompt.inherit"))
            })
            ui.Field(c, h.deps.T("prompt.thinking"), func() {
              h.renderThinking(c, &d.thinking, true)
            })

            if d.err != "" {
              ui.Text(c, d.err).TextColor(t.Danger).FontSize(12)
            }
          })
        })

        ui.Divider(c)
        components.DialogFooter{
          Cancel:    h.deps.T("common.cancel"),
          Confirm:   h.deps.T("common.save"),
          Padded:    true,
          OnCancel:  func() { d.open = false },
          OnConfirm: h.savePrompt,
        }.Render(c)
      })
    },
  }.Render(c)
}

func (h *Controller) renderProviderSelect(c *ui.Context) {
  d := &h.promptDraft
  providers := h.deps.Library.Providers()
  if len(providers) == 0 {
    ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
      ui.Text(c, h.deps.T("provider.empty")).TextColor(c.Theme().TextMuted)
      if ui.Button(c, h.deps.T("provider.add")).Clicked() {
        d.open = false
        h.tab = "providers"
        h.openProviderDraft(0)
      }
    })
    return
  }

  names := make([]string, 0, len(providers))
  found := false
  for _, provider := range providers {
    names = append(names, provider.Name)
    if provider.Name == d.providerName {
      found = true
    }
  }

  current := d.providerName
  if !found {
    current = names[0]
  }
  ui.Select(c, &current, names)
  d.providerName = current
}

func (h *Controller) renderIconPicker(c *ui.Context) {
  d := &h.promptDraft
  t := c.Theme()

  anchor := ui.Button(c, "").
    Label(h.deps.T("prompt.icon")).
    Tooltip(h.deps.T("prompt.icon")).
    Padding(6).
    Radius(6).
    Children(func() {
      if svg := icons.Get(d.icon); svg != nil {
        ui.Icon(c, svg).FontSize(18).TextColor(t.Accent)
      }
    })

  if anchor.Clicked() {
    d.iconOpen = !d.iconOpen
  }

  ui.Popover(c, anchor, &d.iconOpen, func() {
    ui.Column(c).Width(320).Padding(8).Gap(6).Children(func() {
      ui.TextInput(c, &d.iconQuery).Placeholder(h.deps.T("common.search"))
      ui.Scroll(c).Height(180).Children(func() {
        ui.Row(c).Wrap().Gap(4).Children(func() {
          for _, name := range icons.Search(d.iconQuery) {
            btn := ui.Button(c, "").Label(name).Tooltip(name).Padding(5).Radius(6)
            if name == d.icon {
              btn = btn.Background(t.Accent)
            }
            btn = btn.Children(func() {
              ui.Icon(c, icons.Get(name)).FontSize(16)
            })
            if btn.Clicked() {
              d.icon = name
              d.iconOpen = false
            }
          }
        })
      })
    })
  })
}
