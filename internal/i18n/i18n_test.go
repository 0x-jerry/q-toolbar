package i18n

import "testing"

func TestCatalogParity(t *testing.T) {
  en, zh := messages["en"], messages["zh"]
  if len(en) == 0 || len(zh) == 0 {
    t.Fatal("catalogs did not load")
  }
  for key := range en {
    if zh[key] == "" {
      t.Errorf("zh is missing %q", key)
    }
  }
  for key := range zh {
    if en[key] == "" {
      t.Errorf("en is missing %q", key)
    }
  }
}

func TestMatchAndFallback(t *testing.T) {
  if Match("zh-Hans-CN") != "zh" || Match("en-US") != "en" || Match("fr") != "en" {
    t.Fatal("unexpected locale match")
  }
  if got := T("zh", "nav.chats"); got != "会话" {
    t.Fatalf("got %q", got)
  }
  if got := T("fr", "nav.chats"); got != "Chats" {
    t.Fatalf("fallback failed: %q", got)
  }
  if got := T("en", "missing.key"); got != "missing.key" {
    t.Fatalf("missing key should return itself, got %q", got)
  }
}
