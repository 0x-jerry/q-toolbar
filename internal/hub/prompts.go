package hub

import (
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/components"
  "github.com/0x-jerry/q-toolbar/internal/icons"
  "github.com/0x-jerry/q-toolbar/internal/model"
)

func (h *Controller) renderPrompts(c *ui.Context) {
  t := c.Theme()

  ui.Column(c).Fill().Children(func() {
    ui.Row(c).Padding(16, 16, 10, 16).Gap(8).AlignItems(ui.Center).Children(func() {
      ui.Text(c, h.deps.T("nav.prompts")).FontSize(18).Bold().Grow(1)
      if ui.PrimaryButton(c, h.deps.T("prompt.add")).Clicked() {
        h.newPromptDraft()
      }
    })
    ui.Divider(c)

    if len(h.deps.Library.Prompts()) == 0 {
      ui.Column(c).Fill().Center().Gap(10).Children(func() {
        ui.Text(c, h.deps.T("prompt.empty")).TextColor(t.TextMuted)
        if ui.Button(c, h.deps.T("prompt.add")).Clicked() {
          h.newPromptDraft()
        }
      })
      return
    }

    ui.Scroll(c).Grow(1).Children(func() {
      ui.Column(c).Padding(12, 16).Gap(6).Children(func() {
        for i, prompt := range h.deps.Library.Prompts() {
          h.renderPromptRow(c, i, prompt)
        }
      })
    })
  })

  h.renderPromptForm(c)
}

func (h *Controller) renderPromptRow(c *ui.Context, index int, prompt model.Prompt) {
  t := c.Theme()

  ui.Row(c).Padding(8, 10).Gap(10).AlignItems(ui.Center).Background(t.Surface).Radius(8).Children(func() {
    if svg := icons.Get(prompt.Icon); svg != nil {
      ui.Icon(c, svg).FontSize(16).TextColor(t.Accent)
    } else {
      ui.Text(c, components.Initial(prompt.Name)).Bold()
    }

    ui.Column(c).Gap(2).Grow(1).Children(func() {
      ui.Text(c, prompt.Name).Bold().SingleLine()
      detail := h.deps.Library.ProviderName(prompt.ProviderID)
      if prompt.ModelOverride != "" {
        detail += " · " + prompt.ModelOverride
      }
      if detail != "" {
        ui.Text(c, detail).FontSize(11).TextColor(t.TextMuted).SingleLine()
      }
    })

    if index > 0 {
      components.IconButton{
        Icon:  icons.Get("arrow-up"),
        Label: h.deps.T("prompt.moveUp"),
        OnClick: func() {
          h.movePrompt(prompt.ID, -1)
        },
      }.Render(c)
    }
    if index < len(h.deps.Library.Prompts())-1 {
      components.IconButton{
        Icon:  icons.Get("arrow-down"),
        Label: h.deps.T("prompt.moveDown"),
        OnClick: func() {
          h.movePrompt(prompt.ID, 1)
        },
      }.Render(c)
    }
    components.IconButton{
      Icon:    icons.Get("edit"),
      Label:   h.deps.T("common.edit"),
      OnClick: func() { h.editPromptDraft(prompt) },
    }.Render(c)
    components.IconButton{
      Icon:  icons.Get("trash-can"),
      Label: h.deps.T("common.delete"),
      OnClick: func() {
        h.ask(h.deps.T("prompt.deleteConfirm"), func() {
          h.deletePrompt(prompt.ID)
        })
      },
    }.Render(c)
  })
}
