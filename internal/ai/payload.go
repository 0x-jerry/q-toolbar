package ai

import "github.com/0x-jerry/q-toolbar/internal/model"

type Delta struct {
  Content   string
  Reasoning string
}

type Request struct {
  BaseURL       string
  APIKey        string
  Model         string
  ThinkingLevel string
  Messages      []model.Message
}

type chatMessage struct {
  Role    string `json:"role"`
  Content string `json:"content"`
}

type chatPayload struct {
  Model           string         `json:"model"`
  Messages        []chatMessage  `json:"messages"`
  Stream          bool           `json:"stream"`
  StreamOptions   map[string]any `json:"stream_options,omitempty"`
  EnableThinking  *bool          `json:"enable_thinking,omitempty"`
  ReasoningEffort string         `json:"reasoning_effort,omitempty"`
}
