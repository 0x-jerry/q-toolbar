package config

import (
  "os"
  "path/filepath"
  "testing"
)

func TestLoadDefaults(t *testing.T) {
  c := Load(filepath.Join(t.TempDir(), "missing.json"))
  if c.Theme != "system" || !c.EnableAutoTrigger || !c.EnableGesture ||
    !c.EnableGlobalShortcut || !c.EnableSelectionEvents {
    t.Fatalf("unexpected defaults: %+v", c)
  }
}

func TestSaveLoadRoundTrip(t *testing.T) {
  path := filepath.Join(t.TempDir(), "nested", "config.json")
  want := Default()
  want.Theme = "dark"
  want.Language = "zh"
  want.GlobalShortcut = "Ctrl+Alt+Q"
  want.Autostart = true

  if err := Save(path, want); err != nil {
    t.Fatal(err)
  }
  got := Load(path)
  if got != want {
    t.Fatalf("round trip mismatch:\n got %+v\nwant %+v", got, want)
  }
}

func TestCorruptFileFallsBack(t *testing.T) {
  path := filepath.Join(t.TempDir(), "config.json")
  if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
    t.Fatal(err)
  }
  if got := Load(path); got != Default() {
    t.Fatalf("expected defaults, got %+v", got)
  }
}
