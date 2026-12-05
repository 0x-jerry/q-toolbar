// Package chat owns the conversation session and the chat views.
package chat

import (
  "context"
  "log"
  "strings"

  "github.com/0x-jerry/q-toolbar/internal/ai"
  "github.com/0x-jerry/q-toolbar/internal/model"
  "github.com/0x-jerry/q-toolbar/internal/store"
)

type Catalog interface {
  Prompt(id int64) (model.Prompt, bool)
  Provider(id int64) (model.Provider, bool)
}

type Deps struct {
  Store   *store.Store
  Catalog Catalog
  Stream  func(ctx context.Context, req ai.Request, onDelta func(ai.Delta)) error
  Update  func(fn func())
  Changed func()

  T         func(key string, args ...any) string
  Pinned    func() bool
  SetPinned func(bool)
  Copy      func(string)
  ShowHub   func(tab string)
  Hide      func()
}

type Session struct {
  deps Deps

  chat     model.Chat
  prompt   model.Prompt
  provider model.Provider
  messages []model.Message

  streaming  bool
  cancel     context.CancelFunc
  err        string
  missing    string
  generation int
}

func newSession(d Deps) *Session {
  return &Session{deps: d}
}

func (s *Session) Active() bool { return s.chat.ID != 0 }

func (s *Session) ActiveID() int64 { return s.chat.ID }

func (s *Session) Chat() model.Chat { return s.chat }

func (s *Session) Prompt() model.Prompt { return s.prompt }

func (s *Session) Messages() []model.Message { return s.messages }

func (s *Session) Streaming() bool { return s.streaming }

func (s *Session) Err() string { return s.err }

func (s *Session) Missing() string { return s.missing }

func (s *Session) SetError(err error) {
  if err != nil {
    s.err = err.Error()
  }
}

// Open starts a chat for promptID, sending selection when the provider is
// ready. It returns the text the composer starts with.
func (s *Session) Open(promptID int64, selection string) (string, bool) {
  prompt, ok := s.deps.Catalog.Prompt(promptID)
  if !ok {
    return "", false
  }

  s.DiscardEmpty(0)
  s.Stop()

  provider, hasProvider := s.deps.Catalog.Provider(prompt.ProviderID)
  chat := model.Chat{Title: Title(prompt, selection), PromptID: prompt.ID, ProviderID: prompt.ProviderID}
  if err := s.deps.Store.CreateChat(context.Background(), &chat); err != nil {
    log.Printf("create chat: %v", err)
    return "", false
  }

  s.generation++
  s.chat, s.prompt, s.provider, s.messages = chat, prompt, provider, nil
  s.err, s.missing = "", ""
  s.applyMissing(hasProvider)

  seed := ""
  if s.missing != "" && strings.TrimSpace(selection) != "" {
    seed = selection
  }
  if s.missing == "" && strings.TrimSpace(selection) != "" {
    s.Send(selection)
  }

  s.deps.Changed()
  return seed, true
}

func (s *Session) Load(id int64) bool {
  s.DiscardEmpty(id)
  s.Stop()

  ctx := context.Background()
  chat, err := s.deps.Store.Chat(ctx, id)
  if err != nil {
    return false
  }
  messages, err := s.deps.Store.Messages(ctx, id)
  if err != nil {
    return false
  }
  prompt, _ := s.deps.Catalog.Prompt(chat.PromptID)
  provider, hasProvider := s.deps.Catalog.Provider(chat.ProviderID)

  s.generation++
  s.chat, s.prompt, s.provider, s.messages = chat, prompt, provider, messages
  s.err, s.missing = "", ""
  s.applyMissing(hasProvider)

  s.deps.Changed()
  return true
}

func (s *Session) Reset() {
  s.Stop()
  s.generation++
  s.reset()
}

// DiscardEmpty deletes the current chat when it never got a message.
// exceptID is the chat a load is about to read, which must survive.
func (s *Session) DiscardEmpty(exceptID int64) {
  if !s.Active() || s.streaming || len(s.messages) > 0 {
    return
  }
  if s.chat.ID == exceptID {
    return
  }
  if err := s.deps.Store.DeleteChat(context.Background(), s.chat.ID); err != nil {
    return
  }
  s.generation++
  s.reset()
  s.deps.Changed()
}

func (s *Session) Rename(title string) {
  title = strings.TrimSpace(title)
  if title == "" {
    return
  }
  if err := s.deps.Store.RenameChat(context.Background(), s.chat.ID, title); err != nil {
    s.err = err.Error()
    return
  }
  s.chat.Title = title
  s.deps.Changed()
}

func (s *Session) applyMissing(hasProvider bool) {
  switch {
  case !hasProvider:
    s.missing = "provider"
  case strings.TrimSpace(s.provider.APIKey) == "":
    s.missing = "key"
  }
}

func (s *Session) reset() {
  s.chat = model.Chat{}
  s.prompt = model.Prompt{}
  s.provider = model.Provider{}
  s.messages = nil
  s.err, s.missing = "", ""
  s.streaming = false
  s.cancel = nil
}
