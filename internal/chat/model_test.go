package chat

import (
  "testing"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

func TestAPIMessagesDropsStreamingPlaceholder(t *testing.T) {
  messages := []model.Message{
    {Role: model.RoleUser, Content: "hi"},
    {Role: model.RoleAssistant, Content: ""},
  }

  got := apiMessages("be brief", messages)
  if len(got) != 2 {
    t.Fatalf("got %d messages: %+v", len(got), got)
  }
  if got[0].Role != "system" || got[0].Content != "be brief" {
    t.Fatalf("missing system instruction: %+v", got[0])
  }
  if got[1].Role != model.RoleUser || got[1].Content != "hi" {
    t.Fatalf("unexpected user message: %+v", got[1])
  }
}

func TestModelAndThinkingFallback(t *testing.T) {
  provider := model.Provider{Model: "provider-model", ThinkingLevel: "low"}

  if got := modelFor(model.Prompt{}, provider); got != "provider-model" {
    t.Fatalf("got %q", got)
  }
  if got := modelFor(model.Prompt{ModelOverride: "prompt-model"}, provider); got != "prompt-model" {
    t.Fatalf("got %q", got)
  }
  if got := thinkingFor(model.Prompt{}, provider); got != "low" {
    t.Fatalf("got %q", got)
  }
  if got := thinkingFor(model.Prompt{ThinkingLevel: "high"}, provider); got != "high" {
    t.Fatalf("got %q", got)
  }
}
