package config

type Config struct {
  Theme                 string `json:"theme"`
  Language              string `json:"language"`
  Proxy                 string `json:"proxy"`
  EnableAutoTrigger     bool   `json:"enableAutoTrigger"`
  EnableGesture         bool   `json:"enableGesture"`
  EnableSelectionEvents bool   `json:"enableSelectionEvents"`
  EnableListenClipboard bool   `json:"enableListenClipboard"`
  EnableGlobalShortcut  bool   `json:"enableGlobalShortcut"`
  GlobalShortcut        string `json:"globalShortcut"`
  Autostart             bool   `json:"autostart"`
  PinnedChat            bool   `json:"pinnedChat"`
}

func Default() Config {
  return Config{
    Theme:                 "system",
    Language:              "",
    EnableAutoTrigger:     true,
    EnableGesture:         true,
    EnableSelectionEvents: true,
    EnableGlobalShortcut:  true,
    GlobalShortcut:        "Alt+Shift+Space",
  }
}
