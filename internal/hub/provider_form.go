package hub

import (
  "context"
  "strings"
  "time"

  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/components"
  "github.com/0x-jerry/q-toolbar/internal/icons"
  "github.com/0x-jerry/q-toolbar/internal/model"
)

type providerDraft struct {
  open     bool
  id       int64
  name     string
  baseURL  string
  apiKey   string
  model    string
  thinking string
  models   []string
  showKey  bool
  err      string
  loading  bool
}

func (h *Controller) openProviderDraft(id int64) {
  if id == 0 {
    h.providerDraft = providerDraft{open: true, thinking: "none"}
    return
  }
  provider, ok := h.deps.Library.Provider(id)
  if !ok {
    return
  }
  h.providerDraft = providerDraft{
    open:     true,
    id:       provider.ID,
    name:     provider.Name,
    baseURL:  provider.BaseURL,
    apiKey:   provider.APIKey,
    model:    provider.Model,
    thinking: provider.ThinkingLevel,
  }
}

func (h *Controller) saveProvider() {
  d := &h.providerDraft
  if strings.TrimSpace(d.name) == "" || strings.TrimSpace(d.baseURL) == "" || strings.TrimSpace(d.model) == "" {
    d.err = h.deps.T("provider.required")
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
    err = h.deps.Library.CreateProvider(ctx, &provider)
  } else {
    err = h.deps.Library.UpdateProvider(ctx, provider)
  }
  if err != nil {
    d.err = err.Error()
    return
  }

  d.open = false
  h.deps.Refresh()
}

func (h *Controller) deleteProvider(id int64) {
  if err := h.deps.Library.DeleteProvider(context.Background(), id); err != nil {
    return
  }
  h.deps.Refresh()
}

func (h *Controller) fetchModels() {
  d := &h.providerDraft
  baseURL, apiKey := d.baseURL, d.apiKey
  if strings.TrimSpace(baseURL) == "" {
    return
  }

  d.loading = true
  d.err = ""

  go func() {
    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()

    models, err := h.deps.Models(ctx, baseURL, apiKey)
    h.win.Update(func() {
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

func (h *Controller) renderProviderForm(c *ui.Context) {
  d := &h.providerDraft
  if !d.open {
    return
  }
  t := c.Theme()

  components.Dialog{
    Open: &d.open,
    Body: func(c *ui.Context) {
      ui.Column(c).Width(520).Padding(20).Gap(10).Children(func() {
        title := h.deps.T("provider.add")
        if d.id != 0 {
          title = h.deps.T("provider.edit")
        }
        ui.Text(c, title).FontSize(16).Bold()

        ui.Field(c, h.deps.T("provider.name"), func() {
          ui.TextInput(c, &d.name).AutoFocus()
        })
        ui.Field(c, h.deps.T("provider.baseUrl"), func() {
          ui.TextInput(c, &d.baseURL).Placeholder("https://api.openai.com/v1")
        })
        ui.Field(c, h.deps.T("provider.apiKey"), func() {
          ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
            input := ui.TextInput(c, &d.apiKey).Grow(1)
            if !d.showKey {
              input.Password()
            }
            icon, label, tint := icons.Line("view"), h.deps.T("provider.showKey"), &t.TextMuted
            if d.showKey {
              icon, label, tint = icons.Line("view-off"), h.deps.T("provider.hideKey"), nil
            }
            components.IconButton{
              Icon:  icon,
              Label: label,
              Tint:  tint,
              OnClick: func() {
                d.showKey = !d.showKey
              },
            }.Render(c)
          })
        })
        ui.Field(c, h.deps.T("provider.model"), func() {
          ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
            ui.TextInput(c, &d.model).Grow(1)
            if ui.Button(c, h.deps.T("common.refresh")).Clicked() {
              h.fetchModels()
            }
          })
          if d.loading {
            ui.Text(c, h.deps.T("common.loading")).FontSize(11).TextColor(t.TextMuted)
          }
          if len(d.models) > 0 {
            ui.Select(c, &d.model, d.models)
          }
        })
        ui.Field(c, h.deps.T("provider.thinking"), func() {
          h.renderThinking(c, &d.thinking, false)
        })

        if d.err != "" {
          ui.Text(c, d.err).TextColor(t.Danger).FontSize(12)
        }

        components.DialogFooter{
          Cancel:    h.deps.T("common.cancel"),
          Confirm:   h.deps.T("common.save"),
          OnCancel:  func() { d.open = false },
          OnConfirm: h.saveProvider,
        }.Render(c)
      })
    },
  }.Render(c)
}
