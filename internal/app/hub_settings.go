package app

import (
  "context"
  "strings"
  "time"

  "github.com/egoist/mygo"
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/ai"
  "github.com/0x-jerry/q-toolbar/internal/icons"
  "github.com/0x-jerry/q-toolbar/internal/model"
)

func (a *App) viewSettings(c *ui.Context) {
  t := c.Theme()

  ui.Scroll(c).Fill().Children(func() {
    ui.Column(c).Padding(20, 24).Gap(14).Width(660).Children(func() {
      sectionTitle(c, a.tr("settings.general"))

      ui.Field(c, a.tr("settings.theme"), func() { a.selectTheme(c) })
      ui.Field(c, a.tr("settings.language"), func() { a.selectLanguage(c) })

      a.switchRow(c, a.tr("settings.autoTrigger"), &a.cfg.EnableAutoTrigger, func() {
        a.saveConfig()
        a.updateTray()
      })
      a.switchRow(c, a.tr("settings.listenClipboard"), &a.cfg.EnableListenClipboard, func() {
        a.saveConfig()
        a.updateTray()
      })

      ui.Field(c, a.tr("settings.shortcut"), func() {
        ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
          sw := ui.Switch(c, &a.cfg.EnableGlobalShortcut)
          if sw.Changed() {
            a.saveConfig()
            a.applyShortcut()
          }
          ui.TextInput(c, &a.cfg.GlobalShortcut).Grow(1)
          if ui.Button(c, a.tr("common.save")).Clicked() {
            a.saveConfig()
            a.applyShortcut()
          }
        })
        if a.shortcutErr != "" {
          ui.Text(c, a.shortcutErr).FontSize(11).TextColor(t.Danger)
        }
      })

      a.switchRow(c, a.tr("settings.autostart"), &a.cfg.Autostart, func() {
        a.saveConfig()
        a.applyAutostart()
      })

      ui.Field(c, a.tr("settings.proxy"), func() {
        ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
          ui.TextInput(c, &a.cfg.Proxy).
            Placeholder(a.tr("settings.proxyPlaceholder")).
            Grow(1)
          if ui.Button(c, a.tr("common.save")).Clicked() {
            a.saveConfig()
            a.client = ai.NewClient(a.cfg.Proxy)
          }
        })
      })

      ui.Row(c).Gap(8).Children(func() {
        if ui.Button(c, a.tr("settings.openDataFolder")).Clicked() {
          mygo.Shell.OpenPath(a.dataDir)
        }
        ui.Spacer(c).Grow(1)
        ui.Text(c, a.tr("settings.about")+" "+mygo.App.Version()).
          TextColor(t.TextMuted).
          FontSize(11)
      })

      ui.Divider(c)

      ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
        ui.Text(c, a.tr("settings.providers")).FontSize(15).Bold().Grow(1)
        if ui.PrimaryButton(c, a.tr("provider.add")).Clicked() {
          a.openProviderDraft(0)
        }
      })

      if len(a.providers) == 0 {
        ui.Text(c, a.tr("provider.empty")).TextColor(t.TextMuted)
      }
      for _, provider := range a.providers {
        a.providerRow(c, provider)
      }
    })
  })

  a.viewProviderEditor(c)
}

func (a *App) switchRow(c *ui.Context, label string, value *bool, apply func()) {
  ui.Field(c, label, func() {
    sw := ui.Switch(c, value)
    if sw.Changed() {
      apply()
    }
  })
}

func (a *App) selectTheme(c *ui.Context) {
  ids := []string{"system", "light", "dark"}
  labels := []string{
    a.tr("settings.themeSystem"),
    a.tr("settings.themeLight"),
    a.tr("settings.themeDark"),
  }

  current := labelFor(ids, labels, a.cfg.Theme)
  ui.Select(c, &current, labels)
  next := idFor(labels, ids, current)
  if next != a.cfg.Theme {
    a.cfg.Theme = next
    a.applyTheme()
    a.saveConfig()
  }
}

func (a *App) selectLanguage(c *ui.Context) {
  ids := []string{"", "en", "zh"}
  labels := []string{a.tr("settings.languageSystem"), "English", "中文"}

  current := labelFor(ids, labels, a.cfg.Language)
  ui.Select(c, &current, labels)
  next := idFor(labels, ids, current)
  if next != a.cfg.Language {
    a.cfg.Language = next
    mygo.App.SetLocale(next)
    a.saveConfig()
    a.updateTray()
    a.refreshAll()
  }
}

func (a *App) providerRow(c *ui.Context, provider model.Provider) {
  t := c.Theme()

  ui.Row(c).Padding(8, 10).Gap(10).AlignItems(ui.Center).Background(t.Surface).Radius(8).Children(func() {
    ui.Column(c).Gap(2).Grow(1).Children(func() {
      ui.Text(c, provider.Name).Bold().SingleLine()
      ui.Text(c, provider.BaseURL+" · "+provider.Model).
        FontSize(11).
        TextColor(t.TextMuted).
        SingleLine()
    })
    if iconButton(c, icons.Get("edit"), a.tr("common.edit")).Clicked() {
      a.openProviderDraft(provider.ID)
    }
    if iconButton(c, icons.Get("trash-can"), a.tr("common.delete")).Clicked() {
      a.ask("hub", a.tr("provider.deleteConfirm"), func() {
        a.deleteProvider(provider.ID)
      })
    }
  })
}

func (a *App) openProviderDraft(id int64) {
  if id == 0 {
    a.providerDraft = providerDraft{open: true, thinking: "none"}
    return
  }
  provider, ok := a.provider(id)
  if !ok {
    return
  }
  a.providerDraft = providerDraft{
    open:     true,
    id:       provider.ID,
    name:     provider.Name,
    baseURL:  provider.BaseURL,
    apiKey:   provider.APIKey,
    model:    provider.Model,
    thinking: provider.ThinkingLevel,
  }
}

func (a *App) saveProvider() {
  d := &a.providerDraft
  if strings.TrimSpace(d.name) == "" || strings.TrimSpace(d.baseURL) == "" || strings.TrimSpace(d.model) == "" {
    d.err = a.tr("provider.required")
    return
  }

  provider := model.Provider{
    ID:            d.id,
    Name:          strings.TrimSpace(d.name),
    BaseURL:       strings.TrimSpace(d.baseURL),
    APIKey:        strings.TrimSpace(d.apiKey),
    Model:         strings.TrimSpace(d.model),
    ThinkingLevel: d.thinking,
  }

  ctx := context.Background()
  var err error
  if d.id == 0 {
    err = a.store.CreateProvider(ctx, &provider)
  } else {
    err = a.store.UpdateProvider(ctx, provider)
  }
  if err != nil {
    d.err = err.Error()
    return
  }

  a.reload()
  d.open = false
  a.hub.Invalidate()
}

func (a *App) deleteProvider(id int64) {
  if err := a.store.DeleteProvider(context.Background(), id); err != nil {
    return
  }
  a.reload()
  a.hub.Invalidate()
}

func (a *App) fetchModels() {
  d := &a.providerDraft
  baseURL, apiKey := d.baseURL, d.apiKey
  if strings.TrimSpace(baseURL) == "" {
    return
  }

  d.loading = true
  d.err = ""

  go func() {
    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()

    models, err := a.client.Models(ctx, baseURL, apiKey)
    a.hub.Update(func() {
      d.loading = false
      if err != nil {
        d.err = err.Error()
        return
      }
      d.models = models
      if d.model == "" && len(models) > 0 {
        d.model = models[0]
      }
    })
  }()
}

func (a *App) viewProviderEditor(c *ui.Context) {
  d := &a.providerDraft
  if !d.open {
    return
  }
  t := c.Theme()

  ui.Modal(c, &d.open, func() {
    ui.Column(c).Width(520).Padding(20).Gap(10).Children(func() {
      title := a.tr("provider.add")
      if d.id != 0 {
        title = a.tr("provider.edit")
      }
      ui.Text(c, title).FontSize(16).Bold()

      ui.Field(c, a.tr("provider.name"), func() {
        ui.TextInput(c, &d.name).AutoFocus()
      })
      ui.Field(c, a.tr("provider.baseUrl"), func() {
        ui.TextInput(c, &d.baseURL).Placeholder("https://api.openai.com/v1")
      })
      ui.Field(c, a.tr("provider.apiKey"), func() {
        ui.TextInput(c, &d.apiKey).Password()
      })
      ui.Field(c, a.tr("provider.model"), func() {
        ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
          ui.TextInput(c, &d.model).Grow(1)
          if ui.Button(c, a.tr("common.refresh")).Clicked() {
            a.fetchModels()
          }
        })
        if d.loading {
          ui.Text(c, a.tr("common.loading")).FontSize(11).TextColor(t.TextMuted)
        }
        if len(d.models) > 0 {
          ui.Select(c, &d.model, d.models)
        }
      })
      ui.Field(c, a.tr("provider.thinking"), func() {
        a.selectThinking(c, &d.thinking, false)
      })

      if d.err != "" {
        ui.Text(c, d.err).TextColor(t.Danger).FontSize(12)
      }

      ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
        if ui.Button(c, a.tr("common.cancel")).Clicked() {
          d.open = false
        }
        if ui.PrimaryButton(c, a.tr("common.save")).Clicked() {
          a.saveProvider()
        }
      })
    })
  })
}
