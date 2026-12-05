package config

import (
  "encoding/json"
  "os"
  "path/filepath"
)

type Config struct {
  Theme                 string `json:"theme"`
  Language              string `json:"language"`
  Proxy                 string `json:"proxy"`
  EnableAutoTrigger     bool   `json:"enableAutoTrigger"`
  EnableListenClipboard bool   `json:"enableListenClipboard"`
  EnableGlobalShortcut  bool   `json:"enableGlobalShortcut"`
  GlobalShortcut        string `json:"globalShortcut"`
  Autostart             bool   `json:"autostart"`
  PinnedChat            bool   `json:"pinnedChat"`
}

func Default() Config {
  return Config{
    Theme:                "system",
    Language:             "",
    EnableAutoTrigger:    true,
    EnableGlobalShortcut: true,
    GlobalShortcut:       "Alt+Shift+Space",
  }
}

func Load(path string) Config {
  c := Default()
  data, err := os.ReadFile(path)
  if err != nil {
    return c
  }
  if err := json.Unmarshal(data, &c); err != nil {
    return Default()
  }
  return c
}

func Save(path string, c Config) error {
  if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
    return err
  }
  data, err := json.MarshalIndent(c, "", "  ")
  if err != nil {
    return err
  }
  tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*")
  if err != nil {
    return err
  }
  name := tmp.Name()
  if _, err := tmp.Write(data); err != nil {
    tmp.Close()
    os.Remove(name)
    return err
  }
  if err := tmp.Close(); err != nil {
    os.Remove(name)
    return err
  }
  return os.Rename(name, path)
}
