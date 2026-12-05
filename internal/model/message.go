package model

const (
  RoleUser      = "user"
  RoleAssistant = "assistant"
)

type Message struct {
  ID        int64
  ChatID    int64
  Role      string
  Content   string
  Reasoning string
  CreatedAt int64
}
