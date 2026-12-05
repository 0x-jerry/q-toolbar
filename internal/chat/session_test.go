package chat

import (
  "context"
  "path/filepath"
  "testing"

  "github.com/0x-jerry/q-toolbar/internal/ai"
  "github.com/0x-jerry/q-toolbar/internal/model"
  "github.com/0x-jerry/q-toolbar/internal/store"
)

type testCatalog struct {
  prompts   map[int64]model.Prompt
  providers map[int64]model.Provider
}

func (c testCatalog) Prompt(id int64) (model.Prompt, bool) {
  p, ok := c.prompts[id]
  return p, ok
}

func (c testCatalog) Provider(id int64) (model.Provider, bool) {
  p, ok := c.providers[id]
  return p, ok
}

func openSession(t *testing.T) (*store.Store, *Session) {
  t.Helper()
  st, err := store.Open(filepath.Join(t.TempDir(), "data.db"))
  if err != nil {
    t.Fatal(err)
  }
  t.Cleanup(func() { st.Close() })

  s := newSession(Deps{
    Store:   st,
    Stream:  func(context.Context, ai.Request, func(ai.Delta)) error { return nil },
    Update:  func(fn func()) { fn() },
    Changed: func() {},
  })
  return st, s
}

func seedChat(t *testing.T, st *store.Store, s *Session) (model.Prompt, model.Provider, model.Chat) {
  t.Helper()
  ctx := context.Background()

  provider := model.Provider{Name: "Local", BaseURL: "http://localhost", APIKey: "k", Model: "m"}
  if err := st.CreateProvider(ctx, &provider); err != nil {
    t.Fatal(err)
  }
  prompt := model.Prompt{Name: "Explain", ProviderID: provider.ID}
  if err := st.CreatePrompt(ctx, &prompt); err != nil {
    t.Fatal(err)
  }
  chat := model.Chat{Title: "Explain", PromptID: prompt.ID, ProviderID: provider.ID}
  if err := st.CreateChat(ctx, &chat); err != nil {
    t.Fatal(err)
  }
  s.deps.Catalog = testCatalog{
    prompts:   map[int64]model.Prompt{prompt.ID: prompt},
    providers: map[int64]model.Provider{provider.ID: provider},
  }
  return prompt, provider, chat
}

func TestEditFirstMessageKeepsIt(t *testing.T) {
  ctx := context.Background()
  st, s := openSession(t)
  _, _, chat := seedChat(t, st, s)

  user := model.Message{ChatID: chat.ID, Role: model.RoleUser, Content: "hi"}
  if err := st.CreateMessage(ctx, &user); err != nil {
    t.Fatal(err)
  }
  assistant := model.Message{ChatID: chat.ID, Role: model.RoleAssistant, Content: "hello"}
  if err := st.CreateMessage(ctx, &assistant); err != nil {
    t.Fatal(err)
  }

  if !s.Load(chat.ID) {
    t.Fatal("load failed")
  }
  if err := s.EditMessage(user.ID, "edited"); err != nil {
    t.Fatal(err)
  }

  messages, err := st.Messages(ctx, chat.ID)
  if err != nil {
    t.Fatal(err)
  }
  if len(messages) != 1 || messages[0].Content != "edited" {
    t.Fatalf("edited first message lost: %+v", messages)
  }
}

func TestEditLaterMessageKeepsEarlier(t *testing.T) {
  ctx := context.Background()
  st, s := openSession(t)
  _, _, chat := seedChat(t, st, s)

  var messages []model.Message
  for _, m := range []model.Message{
    {Role: model.RoleUser, Content: "one"},
    {Role: model.RoleAssistant, Content: "two"},
    {Role: model.RoleUser, Content: "three"},
    {Role: model.RoleAssistant, Content: "four"},
  } {
    m.ChatID = chat.ID
    if err := st.CreateMessage(ctx, &m); err != nil {
      t.Fatal(err)
    }
    messages = append(messages, m)
  }

  if !s.Load(chat.ID) {
    t.Fatal("load failed")
  }
  if err := s.EditMessage(messages[2].ID, "three edited"); err != nil {
    t.Fatal(err)
  }

  got, err := st.Messages(ctx, chat.ID)
  if err != nil {
    t.Fatal(err)
  }
  if len(got) != 3 {
    t.Fatalf("got %d messages, want 3: %+v", len(got), got)
  }
  if got[0].Content != "one" || got[1].Content != "two" || got[2].Content != "three edited" {
    t.Fatalf("unexpected messages: %+v", got)
  }
}

func TestLoadKeepsEmptyChat(t *testing.T) {
  ctx := context.Background()
  st, s := openSession(t)
  _, _, chat := seedChat(t, st, s)

  if !s.Load(chat.ID) {
    t.Fatal("first load failed")
  }
  if !s.Load(chat.ID) {
    t.Fatal("second load failed")
  }
  if _, err := st.Chat(ctx, chat.ID); err != nil {
    t.Fatalf("empty chat was discarded: %v", err)
  }
}
