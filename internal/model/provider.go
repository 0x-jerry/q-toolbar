package model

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
