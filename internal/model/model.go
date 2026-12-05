package model

const (
  RoleUser      = "user"
  RoleAssistant = "assistant"
)

var ThinkingLevels = []string{"none", "low", "medium", "high", "xhigh", "max"}

func NormalizeThinking(level string) string {
  for _, l := range ThinkingLevels {
    if l == level {
      return level
    }
  }
  return "none"
}

type Provider struct {
  ID            int64
  Name          string
  BaseURL       string
  APIKey        string
  Model         string
  ThinkingLevel string
  CreatedAt     int64
  UpdatedAt     int64
}

type Prompt struct {
  ID            int64
  Name          string
  Icon          string
  Instruction   string
  ProviderID    int64
  ModelOverride string
  ThinkingLevel string
  SortOrder     int
  CreatedAt     int64
  UpdatedAt     int64
}

type Chat struct {
  ID         int64
  Title      string
  PromptID   int64
  ProviderID int64
  CreatedAt  int64
  UpdatedAt  int64
}

type Message struct {
  ID        int64
  ChatID    int64
  Role      string
  Content   string
  Reasoning string
  CreatedAt int64
}
