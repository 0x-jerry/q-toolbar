package hub

import (
  "github.com/egoist/mygo"
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/components"
  "github.com/0x-jerry/q-toolbar/internal/icons"
  "github.com/0x-jerry/q-toolbar/internal/model"
)

func (h *Controller) renderSettings(c *ui.Context) {
  t := c.Theme()
  cfg := h.deps.Config

  ui.Scroll(c).Fill().Children(func() {
    ui.Column(c).Padding(20, 24).Gap(14).Width(660).Children(func() {
      components.SectionTitle{Text: h.deps.T("settings.general")}.Render(c)

      ui.Field(c, h.deps.T("settings.theme"), func() { h.renderTheme(c) })
      ui.Field(c, h.deps.T("settings.language"), func() { h.renderLanguage(c) })

      components.SwitchRow{
        Label: h.deps.T("settings.autoTrigger"),
        Value: &cfg.EnableAutoTrigger,
        OnChange: func() {
          h.deps.SaveConfig()
          h.deps.UpdateTray()
        },
      }.Render(c)
      components.SwitchRow{
        Label: h.deps.T("settings.listenClipboard"),
        Value: &cfg.EnableListenClipboard,
        OnChange: func() {
          h.deps.SaveConfig()
          h.deps.UpdateTray()
        },
      }.Render(c)

      ui.Field(c, h.deps.T("settings.shortcut"), func() {
        ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
          sw := ui.Switch(c, &cfg.EnableGlobalShortcut)
          if sw.Changed() {
            h.deps.SaveConfig()
            h.deps.ApplyShortcut()
          }
          ui.TextInput(c, &cfg.GlobalShortcut).Grow(1)
          if ui.Button(c, h.deps.T("common.save")).Clicked() {
            h.deps.SaveConfig()
            h.deps.ApplyShortcut()
          }
        })
        if err := h.deps.ShortcutError(); err != "" {
          ui.Text(c, err).FontSize(11).TextColor(t.Danger)
        }
      })

      components.SwitchRow{
        Label: h.deps.T("settings.autostart"),
        Value: &cfg.Autostart,
        OnChange: func() {
          h.deps.SaveConfig()
          h.deps.ApplyAutostart()
        },
      }.Render(c)

      ui.Field(c, h.deps.T("settings.proxy"), func() {
        ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
          ui.TextInput(c, &cfg.Proxy).
            Placeholder(h.deps.T("settings.proxyPlaceholder")).
            Grow(1)
          if ui.Button(c, h.deps.T("common.save")).Clicked() {
            h.deps.SetProxy()
          }
        })
      })

      ui.Row(c).Gap(8).Children(func() {
        if ui.Button(c, h.deps.T("settings.openDataFolder")).Clicked() {
          h.deps.OpenDataFolder()
        }
        ui.Spacer(c).Grow(1)
        ui.Text(c, h.deps.T("settings.about")+" "+mygo.App.Version()).
          TextColor(t.TextMuted).
          FontSize(11)
      })

      ui.Divider(c)

      ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
        ui.Text(c, h.deps.T("settings.providers")).FontSize(15).Bold().Grow(1)
        if ui.PrimaryButton(c, h.deps.T("provider.add")).Clicked() {
          h.openProviderDraft(0)
        }
      })

      if len(h.deps.Library.Providers()) == 0 {
        ui.Text(c, h.deps.T("provider.empty")).TextColor(t.TextMuted)
      }
      for _, provider := range h.deps.Library.Providers() {
        h.renderProviderRow(c, provider)
      }
    })
  })

  h.renderProviderForm(c)
}

func (h *Controller) renderTheme(c *ui.Context) {
  ids := []string{"system", "light", "dark"}
  labels := []string{
    h.deps.T("settings.themeSystem"),
    h.deps.T("settings.themeLight"),
    h.deps.T("settings.themeDark"),
  }

  components.Select{
    Value:  &h.deps.Config.Theme,
    IDs:    ids,
    Labels: labels,
    OnChange: func(string) {
      h.deps.ApplyTheme()
      h.deps.SaveConfig()
    },
  }.Render(c)
}

func (h *Controller) renderLanguage(c *ui.Context) {
  ids := []string{"", "en", "zh"}
  labels := []string{h.deps.T("settings.languageSystem"), "English", "中文"}

  components.Select{
    Value:    &h.deps.Config.Language,
    IDs:      ids,
    Labels:   labels,
    OnChange: func(string) { h.deps.ApplyLanguage() },
  }.Render(c)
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
