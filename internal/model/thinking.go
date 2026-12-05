package model

var ThinkingLevels = []string{"none", "low", "medium", "high", "xhigh", "max"}

func NormalizeThinking(level string) string {
  for _, l := range ThinkingLevels {
    if l == level {
      return level
    }
  }
  return "none"
}
