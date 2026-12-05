package app

import (
  "context"
  "strings"

  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/icons"
  "github.com/0x-jerry/q-toolbar/internal/model"
)

func (a *App) viewPrompts(c *ui.Context) {
  t := c.Theme()

  ui.Column(c).Fill().Children(func() {
    ui.Row(c).Padding(16, 16, 10, 16).Gap(8).AlignItems(ui.Center).Children(func() {
      ui.Text(c, a.tr("nav.prompts")).FontSize(18).Bold().Grow(1)
      if ui.PrimaryButton(c, a.tr("prompt.add")).Clicked() {
        a.newPromptDraft()
      }
    })
    ui.Divider(c)

    if len(a.prompts) == 0 {
      ui.Column(c).Fill().Center().Gap(10).Children(func() {
        ui.Text(c, a.tr("prompt.empty")).TextColor(t.TextMuted)
        if ui.Button(c, a.tr("prompt.add")).Clicked() {
          a.newPromptDraft()
        }
      })
      return
    }

    ui.Scroll(c).Grow(1).Children(func() {
      ui.Column(c).Padding(12, 16).Gap(6).Children(func() {
        for i, prompt := range a.prompts {
          a.promptRow(c, i, prompt)
        }
      })
    })
  })

  a.viewPromptEditor(c)
}

func (a *App) promptRow(c *ui.Context, index int, prompt model.Prompt) {
  t := c.Theme()

  ui.Row(c).Padding(8, 10).Gap(10).AlignItems(ui.Center).Background(t.Surface).Radius(8).Children(func() {
    if svg := icons.Get(prompt.Icon); svg != nil {
      ui.Icon(c, svg).FontSize(16).TextColor(t.Accent)
    } else {
      ui.Text(c, initial(prompt.Name)).Bold()
    }

    ui.Column(c).Gap(2).Grow(1).Children(func() {
      ui.Text(c, prompt.Name).Bold().SingleLine()
      detail := a.providerName(prompt.ProviderID)
      if prompt.ModelOverride != "" {
        detail += " · " + prompt.ModelOverride
      }
      if detail != "" {
        ui.Text(c, detail).FontSize(11).TextColor(t.TextMuted).SingleLine()
      }
    })

    if index > 0 {
      if iconButton(c, icons.Get("arrow-up"), a.tr("prompt.moveUp")).Clicked() {
        a.movePrompt(prompt.ID, -1)
      }
    }
    if index < len(a.prompts)-1 {
      if iconButton(c, icons.Get("arrow-down"), a.tr("prompt.moveDown")).Clicked() {
        a.movePrompt(prompt.ID, 1)
      }
    }
    if iconButton(c, icons.Get("edit"), a.tr("common.edit")).Clicked() {
      a.editPromptDraft(prompt)
    }
    if iconButton(c, icons.Get("trash-can"), a.tr("common.delete")).Clicked() {
      a.ask("hub", a.tr("prompt.deleteConfirm"), func() {
        a.deletePrompt(prompt.ID)
      })
    }
  })
}

func (a *App) newPromptDraft() {
  d := &a.promptDraft
  *d = promptDraft{
    open:      true,
    icon:      icons.Default(),
    thinking:  "",
    iconQuery: "",
  }
  if len(a.providers) > 0 {
    d.providerName = a.providers[0].Name
  }
}

func (a *App) editPromptDraft(prompt model.Prompt) {
  d := &a.promptDraft
  *d = promptDraft{
    open:         true,
    id:           prompt.ID,
    name:         prompt.Name,
    icon:         prompt.Icon,
    instruction:  prompt.Instruction,
    model:        prompt.ModelOverride,
    thinking:     prompt.ThinkingLevel,
    providerID:   prompt.ProviderID,
    providerName: a.providerName(prompt.ProviderID),
  }
  if d.icon == "" {
    d.icon = icons.Default()
  }
}

func (a *App) savePrompt() {
  d := &a.promptDraft
  name := strings.TrimSpace(d.name)
  if name == "" {
    d.err = a.tr("common.required")
    return
  }

  var providerID int64
  for _, provider := range a.providers {
    if provider.Name == d.providerName {
      providerID = provider.ID
      break
    }
  }

  prompt := model.Prompt{
    ID:            d.id,
    Name:          name,
    Icon:          d.icon,
    Instruction:   strings.TrimSpace(d.instruction),
    ProviderID:    providerID,
    ModelOverride: strings.TrimSpace(d.model),
    ThinkingLevel: d.thinking,
  }

  ctx := context.Background()
  var err error
  if d.id == 0 {
    err = a.store.CreatePrompt(ctx, &prompt)
  } else {
    err = a.store.UpdatePrompt(ctx, prompt)
  }
  if err != nil {
    d.err = err.Error()
    return
  }

  a.reload()
  d.open = false
  a.hub.Invalidate()
}

func (a *App) deletePrompt(id int64) {
  if err := a.store.DeletePrompt(context.Background(), id); err != nil {
    return
  }
  a.reload()
  a.hub.Invalidate()
}

func (a *App) movePrompt(id int64, delta int) {
  if err := a.store.MovePrompt(context.Background(), id, delta); err != nil {
    return
  }
  a.reload()
  a.hub.Invalidate()
}

func (a *App) viewPromptEditor(c *ui.Context) {
  d := &a.promptDraft
  if !d.open {
    return
  }
  t := c.Theme()

  ui.Modal(c, &d.open, func() {
    ui.Column(c).Width(560).MaxHeight(600).Children(func() {
      ui.Scroll(c).MaxHeight(480).Children(func() {
        ui.Column(c).Padding(20).Gap(10).Children(func() {
          title := a.tr("prompt.add")
          if d.id != 0 {
            title = a.tr("prompt.edit")
          }
          ui.Text(c, title).FontSize(16).Bold()

          ui.Field(c, a.tr("prompt.name"), func() {
            ui.TextInput(c, &d.name).AutoFocus()
          })
          ui.Field(c, a.tr("prompt.icon"), func() {
            a.iconPicker(c)
          })
          ui.Field(c, a.tr("prompt.provider"), func() {
            a.promptProviderSelect(c)
          })
          ui.Field(c, a.tr("prompt.instruction"), func() {
            ui.TextArea(c, &d.instruction).
              Lines(5, 10).
              Placeholder(a.tr("prompt.instructionPlaceholder"))
          })
          ui.Field(c, a.tr("prompt.modelOverride"), func() {
            ui.TextInput(c, &d.model).Placeholder(a.tr("prompt.inherit"))
          })
          ui.Field(c, a.tr("prompt.thinking"), func() {
            a.selectThinking(c, &d.thinking, true)
          })

          if d.err != "" {
            ui.Text(c, d.err).TextColor(t.Danger).FontSize(12)
          }
        })
      })

      ui.Divider(c)
      ui.Row(c).Padding(12, 20).Justify(ui.End).Gap(8).Children(func() {
        if ui.Button(c, a.tr("common.cancel")).Clicked() {
          d.open = false
        }
        if ui.PrimaryButton(c, a.tr("common.save")).Clicked() {
          a.savePrompt()
        }
      })
    })
  })
}

func (a *App) promptProviderSelect(c *ui.Context) {
  d := &a.promptDraft
  if len(a.providers) == 0 {
    ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
      ui.Text(c, a.tr("provider.empty")).TextColor(c.Theme().TextMuted)
      if ui.Button(c, a.tr("provider.add")).Clicked() {
        d.open = false
        a.hubTab = "settings"
        a.openProviderDraft(0)
      }
    })
    return
  }

  names := make([]string, 0, len(a.providers))
  found := false
  for _, provider := range a.providers {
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

func (a *App) iconPicker(c *ui.Context) {
  d := &a.promptDraft
  t := c.Theme()

  anchor := ui.Button(c, "").
    Label(a.tr("prompt.icon")).
    Tooltip(a.tr("prompt.icon")).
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
      ui.TextInput(c, &d.iconQuery).Placeholder(a.tr("common.search"))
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

func (a *App) selectThinking(c *ui.Context, value *string, allowInherit bool) {
  ids := make([]string, 0, len(model.ThinkingLevels)+1)
  labels := make([]string, 0, len(model.ThinkingLevels)+1)
  if allowInherit {
    ids = append(ids, "")
    labels = append(labels, a.tr("prompt.inherit"))
  }
  for _, level := range model.ThinkingLevels {
    ids = append(ids, level)
    labels = append(labels, a.tr("thinking."+level))
  }

  label := labelFor(ids, labels, *value)
  ui.Select(c, &label, labels)
  *value = idFor(labels, ids, label)
}
