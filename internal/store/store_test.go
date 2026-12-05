package store

import (
  "context"
  "io/fs"
  "path/filepath"
  "testing"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

func openTest(t *testing.T) *Store {
  t.Helper()
  s, err := Open(filepath.Join(t.TempDir(), "data.db"))
  if err != nil {
    t.Fatal(err)
  }
  t.Cleanup(func() { s.Close() })
  return s
}

func TestMigrationsApplyOnce(t *testing.T) {
  ctx := context.Background()
  path := filepath.Join(t.TempDir(), "data.db")
  names, err := fs.Glob(migrationsFS, "migrations/*.sql")
  if err != nil {
    t.Fatal(err)
  }
  applied := func(s *Store) int64 {
    rows, err := s.db.Query(ctx, `SELECT COUNT(*) FROM schema_migrations`)
    if err != nil {
      t.Fatal(err)
    }
    return integer(rows.Values[0][0])
  }
  reopen := func() *Store {
    s, err := Open(path)
    if err != nil {
      t.Fatal(err)
    }
    return s
  }

  s := reopen()
  if got := applied(s); got != int64(len(names)) {
    t.Fatalf("expected %d applied migrations, got %d", len(names), got)
  }
  if err := s.Close(); err != nil {
    t.Fatal(err)
  }

  s = reopen()
  if got := applied(s); got != int64(len(names)) {
    t.Fatalf("reopen reapplied migrations: got %d", got)
  }

  // A database created before migrations existed has the tables but no
  // schema_migrations rows; replaying 0001 must still succeed.
  if _, err := s.db.Execute(ctx, `DELETE FROM schema_migrations`); err != nil {
    t.Fatal(err)
  }
  if err := s.Close(); err != nil {
    t.Fatal(err)
  }

  s = reopen()
  defer s.Close()
  if got := applied(s); got != int64(len(names)) {
    t.Fatalf("expected %d migrations after replay, got %d", len(names), got)
  }
}

func TestProviderRoundTrip(t *testing.T) {
  ctx := context.Background()
  s := openTest(t)

  p := model.Provider{Name: "Local", BaseURL: "http://localhost:11434/v1", APIKey: "k", Model: "llama", ThinkingLevel: "high"}
  if err := s.CreateProvider(ctx, &p); err != nil {
    t.Fatal(err)
  }
  if p.ID == 0 {
    t.Fatal("expected id")
  }

  got, err := s.Provider(ctx, p.ID)
  if err != nil {
    t.Fatal(err)
  }
  if got.Name != "Local" || got.ThinkingLevel != "high" {
    t.Fatalf("unexpected provider: %+v", got)
  }

  p.Name = "Renamed"
  if err := s.UpdateProvider(ctx, p); err != nil {
    t.Fatal(err)
  }
  got, _ = s.Provider(ctx, p.ID)
  if got.Name != "Renamed" {
    t.Fatalf("rename lost: %+v", got)
  }

  if err := s.DeleteProvider(ctx, p.ID); err != nil {
    t.Fatal(err)
  }
  if _, err := s.Provider(ctx, p.ID); err != ErrNotFound {
    t.Fatalf("expected ErrNotFound, got %v", err)
  }
}

func TestPromptsOrderAndMove(t *testing.T) {
  ctx := context.Background()
  s := openTest(t)

  a := model.Prompt{Name: "A", Instruction: "a"}
  b := model.Prompt{Name: "B", Instruction: "b"}
  if err := s.CreatePrompt(ctx, &a); err != nil {
    t.Fatal(err)
  }
  if err := s.CreatePrompt(ctx, &b); err != nil {
    t.Fatal(err)
  }

  list, err := s.Prompts(ctx)
  if err != nil {
    t.Fatal(err)
  }
  if len(list) != 2 || list[0].Name != "A" || list[1].Name != "B" {
    t.Fatalf("unexpected order: %+v", list)
  }

  if err := s.MovePrompt(ctx, b.ID, -1); err != nil {
    t.Fatal(err)
  }
  list, _ = s.Prompts(ctx)
  if list[0].Name != "B" {
    t.Fatalf("move failed: %+v", list)
  }

  if err := s.MovePrompt(ctx, list[0].ID, -1); err != nil {
    t.Fatalf("move past edge should be a no-op: %v", err)
  }
}

func TestChatsAndMessages(t *testing.T) {
  ctx := context.Background()
  s := openTest(t)

  c := model.Chat{Title: "Explain - hello world", PromptID: 1, ProviderID: 2}
  if err := s.CreateChat(ctx, &c); err != nil {
    t.Fatal(err)
  }

  user := model.Message{ChatID: c.ID, Role: model.RoleUser, Content: "hello"}
  reply := model.Message{ChatID: c.ID, Role: model.RoleAssistant, Content: "hi", Reasoning: "think"}
  if err := s.CreateMessage(ctx, &user); err != nil {
    t.Fatal(err)
  }
  if err := s.CreateMessage(ctx, &reply); err != nil {
    t.Fatal(err)
  }

  msgs, err := s.Messages(ctx, c.ID)
  if err != nil {
    t.Fatal(err)
  }
  if len(msgs) != 2 || msgs[0].Role != model.RoleUser || msgs[1].Reasoning != "think" {
    t.Fatalf("unexpected messages: %+v", msgs)
  }

  if err := s.UpdateMessage(ctx, reply.ID, "done", "thought"); err != nil {
    t.Fatal(err)
  }
  msgs, _ = s.Messages(ctx, c.ID)
  if msgs[1].Content != "done" || msgs[1].Reasoning != "thought" {
    t.Fatalf("update lost: %+v", msgs[1])
  }

  found, err := s.Chats(ctx, "hello", 0, 10)
  if err != nil {
    t.Fatal(err)
  }
  if len(found) != 1 {
    t.Fatalf("search failed: %+v", found)
  }
  if n, _ := s.CountChats(ctx, "missing"); n != 0 {
    t.Fatalf("expected 0, got %d", n)
  }

  if err := s.DeleteChat(ctx, c.ID); err != nil {
    t.Fatal(err)
  }
  msgs, _ = s.Messages(ctx, c.ID)
  if len(msgs) != 0 {
    t.Fatalf("messages should be gone: %+v", msgs)
  }
}
