package hub

import (
  "context"
  "strings"

  "github.com/0x-jerry/q-toolbar/internal/icons"
  "github.com/0x-jerry/q-toolbar/internal/model"
)

type promptDraft struct {
  open         bool
  id           int64
  name         string
  icon         string
  instruction  string
  model        string
  thinking     string
  providerID   int64
  providerName string
  err          string
  iconQuery    string
  iconOpen     bool
}

func (h *Controller) newPromptDraft() {
  d := &h.promptDraft
  *d = promptDraft{
    open:      true,
    icon:      icons.Default(),
    thinking:  "",
    iconQuery: "",
  }
  if providers := h.deps.Library.Providers(); len(providers) > 0 {
    d.providerName = providers[0].Name
  }
}

func (h *Controller) editPromptDraft(prompt model.Prompt) {
  d := &h.promptDraft
  *d = promptDraft{
    open:         true,
    id:           prompt.ID,
    name:         prompt.Name,
    icon:         prompt.Icon,
    instruction:  prompt.Instruction,
    model:        prompt.ModelOverride,
    thinking:     prompt.ThinkingLevel,
    providerID:   prompt.ProviderID,
    providerName: h.deps.Library.ProviderName(prompt.ProviderID),
  }
  if d.icon == "" {
    d.icon = icons.Default()
  }
}

func (h *Controller) savePrompt() {
  d := &h.promptDraft
  name := strings.TrimSpace(d.name)
  if name == "" {
    d.err = h.deps.T("common.required")
    return
  }

  var providerID int64
  for _, provider := range h.deps.Library.Providers() {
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
    err = h.deps.Library.CreatePrompt(ctx, &prompt)
  } else {
    err = h.deps.Library.UpdatePrompt(ctx, prompt)
  }
  if err != nil {
    d.err = err.Error()
    return
  }

  d.open = false
  h.deps.Refresh()
}

func (h *Controller) deletePrompt(id int64) {
  if err := h.deps.Library.DeletePrompt(context.Background(), id); err != nil {
    return
  }
  h.deps.Refresh()
}

func (h *Controller) movePrompt(id int64, delta int) {
  if err := h.deps.Library.MovePrompt(context.Background(), id, delta); err != nil {
    return
  }
  h.deps.Refresh()
}
