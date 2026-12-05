package config

import (
  "encoding/json"
  "os"
  "path/filepath"
)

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
