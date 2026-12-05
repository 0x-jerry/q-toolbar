package toolbar

import (
  "testing"

  "github.com/0x-jerry/q-toolbar/internal/model"
)

func TestSize(t *testing.T) {
  prompts := func(n int) func() []model.Prompt {
    return func() []model.Prompt { return make([]model.Prompt, n) }
  }

  cases := []struct {
    n     int
    width int
  }{
    {0, 200},
    {1, 30},
    {2, 61},
    {12, 12*30 + 11},
    {13, 12*30 + 11},
  }
  for _, tc := range cases {
    c := &Controller{deps: Deps{Prompts: prompts(tc.n)}}
    w, h := c.size()
    if w != tc.width || h != Height {
      t.Errorf("%d prompts: got %dx%d, want %dx%d", tc.n, w, h, tc.width, Height)
    }
  }
}
