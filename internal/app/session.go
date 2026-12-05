package app

import (
  "context"
  "errors"
  "log"
  "strings"
  "time"

  "github.com/egoist/mygo/ui"
  "github.com/egoist/mygo/ui/markdown"

  "github.com/0x-jerry/q-toolbar/internal/ai"
  "github.com/0x-jerry/q-toolbar/internal/model"
)

type chatSession struct {
  chat     model.Chat
  prompt   model.Prompt
  provider model.Provider
  messages []model.Message

  list     ui.ListState
  md       markdown.Options
  input    string
  composer ui.Handle

  streaming bool
  cancel    context.CancelFunc
  err       string
  missing   string
}

func (a *App) openChat(promptID int64) {
  prompt, ok := a.prompt(promptID)
  if !ok {
    return
  }

  a.discardEmptyChat()
  a.stopStream()
  a.hideToolbar()

  provider, hasProvider := a.provider(prompt.ProviderID)
  title := titleFor(prompt, a.selection)

  chat := model.Chat{Title: title, PromptID: prompt.ID, ProviderID: prompt.ProviderID}
  if err := a.store.CreateChat(context.Background(), &chat); err != nil {
    log.Printf("create chat: %v", err)
    return
  }

  s := &chatSession{chat: chat, prompt: prompt, provider: provider}
  switch {
  case !hasProvider:
    s.missing = "provider"
  case strings.TrimSpace(provider.APIKey) == "":
    s.missing = "key"
  }
  a.chat = s

  if s.missing != "" && strings.TrimSpace(a.selection) != "" {
    s.input = a.selection
  }
  if s.missing == "" && strings.TrimSpace(a.selection) != "" {
    a.sendChat(s, a.selection)
  }

  a.showChat()
  a.refreshChatWindows()
}

func (a *App) showChat() {
  a.placeWindow(a.chatWin, 440, 640, false, 0)
  a.chatWin.Invalidate()
  a.chatWin.Show()
  a.chatWin.Focus()
}

func (a *App) hideChat() {
  a.discardEmptyChat()
  if a.chat != nil {
    a.stopStream()
  }
  if a.chatWin != nil {
    a.chatWin.Hide()
  }
}

// discardEmptyChat keeps the history free of chats the user opened and
// closed without saying anything.
func (a *App) discardEmptyChat() {
  s := a.chat
  if s == nil || s.streaming || len(s.messages) > 0 {
    return
  }
  if err := a.store.DeleteChat(context.Background(), s.chat.ID); err == nil {
    a.chat = nil
    a.reloadChats()
  }
}

func (a *App) refreshChatWindows() {
  if a.chatWin != nil {
    a.chatWin.Invalidate()
  }
  if a.hub != nil {
    a.hub.Invalidate()
  }
}

func (a *App) loadChat(id int64) {
  a.discardEmptyChat()
  a.stopStream()

  ctx := context.Background()
  chat, err := a.store.Chat(ctx, id)
  if err != nil {
    return
  }
  messages, err := a.store.Messages(ctx, id)
  if err != nil {
    return
  }
  prompt, _ := a.prompt(chat.PromptID)
  provider, hasProvider := a.provider(chat.ProviderID)

  s := &chatSession{chat: chat, prompt: prompt, provider: provider, messages: messages}
  if !hasProvider {
    s.missing = "provider"
  } else if strings.TrimSpace(provider.APIKey) == "" {
    s.missing = "key"
  }
  a.chat = s
  a.refreshChatWindows()
}

func (a *App) sendChat(s *chatSession, text string) {
  text = strings.TrimSpace(text)
  if text == "" || s.streaming {
    return
  }
  a.refreshProviderState(s)
  if s.missing != "" {
    return
  }

  msg := model.Message{ChatID: s.chat.ID, Role: model.RoleUser, Content: text}
  if err := a.store.CreateMessage(context.Background(), &msg); err != nil {
    s.err = err.Error()
    return
  }

  s.messages = append(s.messages, msg)
  s.err = ""
  a.startStream(s)
  a.refreshChatWindows()
}

func (a *App) refreshProviderState(s *chatSession) {
  providerID := s.chat.ProviderID
  if providerID == 0 {
    providerID = s.prompt.ProviderID
  }
  provider, ok := a.provider(providerID)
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

func (a *App) startStream(s *chatSession) {
  a.refreshProviderState(s)
  if s.missing != "" {
    return
  }
  provider := s.provider

  assistant := model.Message{ChatID: s.chat.ID, Role: model.RoleAssistant}
  if err := a.store.CreateMessage(context.Background(), &assistant); err != nil {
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
    Messages:      apiMessages(s),
  }
  go a.stream(ctx, s, assistant.ID, request)
}

func (a *App) stream(ctx context.Context, s *chatSession, assistantID int64, request ai.Request) {
  var content, reasoning strings.Builder
  lastFlush := time.Now()

  flush := func() {
    if err := a.store.UpdateMessage(context.Background(), assistantID, content.String(), reasoning.String()); err != nil {
      log.Printf("save message: %v", err)
    }
  }

  err := a.client.Stream(ctx, request, func(d ai.Delta) {
    content.WriteString(d.Content)
    reasoning.WriteString(d.Reasoning)

    if time.Since(lastFlush) > 250*time.Millisecond {
      lastFlush = time.Now()
      flush()
    }

    text, thought := content.String(), reasoning.String()
    a.chatWin.Update(func() {
      if a.chat != s || len(s.messages) == 0 {
        return
      }
      last := &s.messages[len(s.messages)-1]
      last.Content = text
      last.Reasoning = thought
    })
  })
  flush()

  a.chatWin.Update(func() {
    if a.chat != s {
      return
    }
    s.streaming = false
    s.cancel = nil
    if err != nil && !errors.Is(err, context.Canceled) {
      s.err = err.Error()
    }
  })
  a.hub.Update(func() {
    a.reloadChats()
    a.store.TouchChat(context.Background(), s.chat.ID)
  })
}

func (a *App) stopStream() {
  s := a.chat
  if s == nil || !s.streaming || s.cancel == nil {
    return
  }
  s.cancel()
}

func (a *App) regenerate(index int) {
  s := a.chat
  if s == nil || s.streaming || index < 0 || index >= len(s.messages) {
    return
  }

  var base int64
  if index > 0 {
    base = s.messages[index-1].ID
  }
  if err := a.store.DeleteMessagesAfter(context.Background(), s.chat.ID, base); err != nil {
    s.err = err.Error()
    return
  }
  s.messages = s.messages[:index]
  a.startStream(s)
  a.refreshChatWindows()
}

func (a *App) deleteFrom(index int) {
  s := a.chat
  if s == nil || index < 0 || index >= len(s.messages) {
    return
  }

  var base int64
  if index > 0 {
    base = s.messages[index-1].ID
  }
  if err := a.store.DeleteMessagesAfter(context.Background(), s.chat.ID, base); err != nil {
    s.err = err.Error()
    return
  }
  s.messages = s.messages[:index]
  a.refreshChatWindows()
}

func apiMessages(s *chatSession) []model.Message {
  out := make([]model.Message, 0, len(s.messages)+1)
  if strings.TrimSpace(s.prompt.Instruction) != "" {
    out = append(out, model.Message{Role: "system", Content: s.prompt.Instruction})
  }
  if len(s.messages) > 0 {
    out = append(out, s.messages[:len(s.messages)-1]...)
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
