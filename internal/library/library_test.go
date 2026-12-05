package library

import (
  "context"
  "path/filepath"
  "testing"

  "github.com/0x-jerry/q-toolbar/internal/model"
  "github.com/0x-jerry/q-toolbar/internal/store"
)

func openTest(t *testing.T) (*store.Store, *Library) {
  t.Helper()
  st, err := store.Open(filepath.Join(t.TempDir(), "data.db"))
  if err != nil {
    t.Fatal(err)
  }
  t.Cleanup(func() { st.Close() })
  return st, New(st)
}

func TestReloadAndLookup(t *testing.T) {
  ctx := context.Background()
  st, lib := openTest(t)

  provider := model.Provider{Name: "Local", BaseURL: "http://localhost:11434/v1", Model: "llama"}
  if err := st.CreateProvider(ctx, &provider); err != nil {
    t.Fatal(err)
  }
  prompt := model.Prompt{Name: "Explain", ProviderID: provider.ID}
  if err := st.CreatePrompt(ctx, &prompt); err != nil {
    t.Fatal(err)
  }

  if err := lib.Reload(ctx); err != nil {
    t.Fatal(err)
  }
  if len(lib.Prompts()) != 1 || len(lib.Providers()) != 1 {
    t.Fatalf("unexpected lists: %+v %+v", lib.Prompts(), lib.Providers())
  }
  if got, ok := lib.Prompt(prompt.ID); !ok || got.Name != "Explain" {
    t.Fatalf("prompt lookup: %+v %v", got, ok)
  }
  if got, ok := lib.Provider(provider.ID); !ok || got.Model != "llama" {
    t.Fatalf("provider lookup: %+v %v", got, ok)
  }
  if got := lib.ProviderName(provider.ID); got != "Local" {
    t.Fatalf("provider name: %q", got)
  }
  if _, ok := lib.Prompt(999); ok {
    t.Fatal("unknown prompt should not resolve")
  }
}

func TestCRUDReloadsCache(t *testing.T) {
  ctx := context.Background()
  _, lib := openTest(t)

  provider := model.Provider{Name: "Local", BaseURL: "http://localhost:11434/v1", Model: "llama"}
  if err := lib.CreateProvider(ctx, &provider); err != nil {
    t.Fatal(err)
  }
  prompt := model.Prompt{Name: "A", ProviderID: provider.ID}
  if err := lib.CreatePrompt(ctx, &prompt); err != nil {
    t.Fatal(err)
  }
  if len(lib.Prompts()) != 1 {
    t.Fatalf("create did not reload: %+v", lib.Prompts())
  }

  prompt.Name = "B"
  if err := lib.UpdatePrompt(ctx, prompt); err != nil {
    t.Fatal(err)
  }
  if got, _ := lib.Prompt(prompt.ID); got.Name != "B" {
    t.Fatalf("update did not reload: %+v", got)
  }

  second := model.Prompt{Name: "C", ProviderID: provider.ID}
  if err := lib.CreatePrompt(ctx, &second); err != nil {
    t.Fatal(err)
  }
  if err := lib.MovePrompt(ctx, second.ID, -1); err != nil {
    t.Fatal(err)
  }
  if lib.Prompts()[0].Name != "C" {
    t.Fatalf("move did not reload: %+v", lib.Prompts())
  }

  if err := lib.DeletePrompt(ctx, second.ID); err != nil {
    t.Fatal(err)
  }
  if len(lib.Prompts()) != 1 {
    t.Fatalf("delete did not reload: %+v", lib.Prompts())
  }

  if err := lib.DeleteProvider(ctx, provider.ID); err != nil {
    t.Fatal(err)
  }
  if len(lib.Providers()) != 0 {
    t.Fatalf("provider delete did not reload: %+v", lib.Providers())
  }
}

func TestSeedOnlyWhenEmpty(t *testing.T) {
  ctx := context.Background()
  _, lib := openTest(t)

  if err := lib.Seed(ctx); err != nil {
    t.Fatal(err)
  }
  if len(lib.Prompts()) != 1 || len(lib.Providers()) != 1 {
    t.Fatalf("unexpected seed: %+v %+v", lib.Prompts(), lib.Providers())
  }

  if err := lib.Seed(ctx); err != nil {
    t.Fatal(err)
  }
  if len(lib.Prompts()) != 1 || len(lib.Providers()) != 1 {
    t.Fatalf("seed ran twice: %+v %+v", lib.Prompts(), lib.Providers())
  }
}
