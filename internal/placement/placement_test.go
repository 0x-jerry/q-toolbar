package placement

import (
  "testing"

  "github.com/egoist/mygo"
)

func TestInsideToolbarBounds(t *testing.T) {
  r := mygo.Rectangle{X: 100, Y: 200, Width: 200, Height: 56}

  cases := []struct {
    name string
    x, y int
    want bool
  }{
    {"middle", 150, 220, true},
    {"top left corner", 100, 200, true},
    {"just past the right edge", 300, 220, false},
    {"just past the bottom edge", 150, 256, false},
    {"left of it", 99, 220, false},
    {"above it", 150, 199, false},
  }
  for _, tc := range cases {
    if got := Inside(r, tc.x, tc.y); got != tc.want {
      t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
    }
  }
}

func TestInsetLeavesTheToolbarRow(t *testing.T) {
  r := mygo.Rectangle{X: 100, Y: 200, Width: 232, Height: 62}

  got := Inset(r, 16)
  want := mygo.Rectangle{X: 116, Y: 216, Width: 200, Height: 30}
  if got != want {
    t.Fatalf("got %+v, want %+v", got, want)
  }
}
