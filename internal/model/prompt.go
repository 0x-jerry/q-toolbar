package model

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
