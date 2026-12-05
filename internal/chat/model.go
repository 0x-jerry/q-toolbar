package chat

import (
  "strings"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

func apiMessages(instruction string, messages []model.Message) []model.Message {
  out := make([]model.Message, 0, len(messages)+1)
  if strings.TrimSpace(instruction) != "" {
    out = append(out, model.Message{Role: "system", Content: instruction})
  }
  if len(messages) > 0 {
    out = append(out, messages[:len(messages)-1]...)
  }
  return out
}

func modelFor(prompt model.Prompt, provider model.Provider) string {
  if strings.TrimSpace(prompt.ModelOverride) != "" {
    return prompt.ModelOverride
  }
  return provider.Model
}

func thinkingFor(prompt model.Prompt, provider model.Provider) string {
  if prompt.ThinkingLevel != "" {
    return prompt.ThinkingLevel
  }
  return provider.ThinkingLevel
}
