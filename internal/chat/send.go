package chat

import (
  "context"
  "strings"

  "github.com/0x-jerry/q-toolbar/internal/ai"
  "github.com/0x-jerry/q-toolbar/internal/model"
)

func (s *Session) Send(text string) {
  text = strings.TrimSpace(text)
  if text == "" || s.streaming {
    return
  }
  s.refreshProviderState()
  if s.missing != "" {
    return
  }

  msg := model.Message{ChatID: s.chat.ID, Role: model.RoleUser, Content: text}
  if err := s.deps.Store.CreateMessage(context.Background(), &msg); err != nil {
    s.err = err.Error()
    return
  }

  s.messages = append(s.messages, msg)
  s.err = ""
  s.Start()
  s.deps.Changed()
}

func (s *Session) Start() {
  s.refreshProviderState()
  if s.missing != "" {
    return
  }
  provider := s.provider

  assistant := model.Message{ChatID: s.chat.ID, Role: model.RoleAssistant}
  if err := s.deps.Store.CreateMessage(context.Background(), &assistant); err != nil {
    s.err = err.Error()
    return
  }
  s.messages = append(s.messages, assistant)

  ctx, cancel := context.WithCancel(context.Background())
  s.streaming = true
  s.cancel = cancel

  request := ai.Request{
    BaseURL:       provider.BaseURL,
    APIKey:        provider.APIKey,
    Model:         modelFor(s.prompt, provider),
    ThinkingLevel: thinkingFor(s.prompt, provider),
    Messages:      apiMessages(s.prompt.Instruction, s.messages),
  }
  go s.stream(ctx, s.generation, s.chat.ID, assistant.ID, request)
}

func (s *Session) Stop() {
  if !s.streaming || s.cancel == nil {
    return
  }
  s.cancel()
}

func (s *Session) Regenerate(index int) {
  if !s.Active() || s.streaming || index < 0 || index >= len(s.messages) {
    return
  }

  var base int64
  if index > 0 {
    base = s.messages[index-1].ID
  }
  if err := s.deps.Store.DeleteMessagesAfter(context.Background(), s.chat.ID, base); err != nil {
    s.err = err.Error()
    return
  }
  s.messages = s.messages[:index]
  s.Start()
  s.deps.Changed()
}

// EditMessage keeps text as the message's content and drops the messages
// after it.
func (s *Session) EditMessage(id int64, text string) error {
  at := -1
  for i := range s.messages {
    if s.messages[i].ID == id {
      at = i
      break
    }
  }
  if at < 0 {
    return nil
  }

  ctx := context.Background()
  if err := s.deps.Store.UpdateMessage(ctx, id, text, s.messages[at].Reasoning); err != nil {
    return err
  }
  if err := s.deps.Store.DeleteMessagesAfter(ctx, s.chat.ID, id); err != nil {
    return err
  }
  s.messages = s.messages[:at+1]
  s.messages[at].Content = text
  return nil
}

func (s *Session) refreshProviderState() {
  providerID := s.chat.ProviderID
  if providerID == 0 {
    providerID = s.prompt.ProviderID
  }
  provider, ok := s.deps.Catalog.Provider(providerID)
  if !ok {
    s.missing = "provider"
    return
  }
  s.provider = provider
  if strings.TrimSpace(provider.APIKey) == "" {
    s.missing = "key"
    return
  }
  s.missing = ""
}
