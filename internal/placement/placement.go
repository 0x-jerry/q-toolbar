// Package placement puts the app's floating windows beside the cursor.
package placement

import "github.com/egoist/mygo"

// Place puts w beside the cursor, width and height being the size of what
// it shows: pad is the room it keeps around them for a shadow.
func Place(w *mygo.Window, width, height int, above bool, pad int) {
  w.SetContentSize(width+2*pad, height+2*pad)

  cursor := mygo.Screen.CursorScreenPoint()
  area := mygo.Screen.DisplayNearestPoint(cursor).WorkArea

  x := cursor.X - 16
  y := cursor.Y + 16
  if above || y+height > area.Y+area.Height {
    y = cursor.Y - height - 16
  }
  if x+width > area.X+area.Width {
    x = area.X + area.Width - width - 8
  }
  if x < area.X {
    x = area.X + 8
  }
  if y < area.Y {
    y = area.Y + 8
  }
  w.SetPosition(x-pad, y-pad)
}

func Inside(r mygo.Rectangle, x, y int) bool {
  return x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height
}

func Inset(r mygo.Rectangle, pad int) mygo.Rectangle {
  return mygo.Rectangle{X: r.X + pad, Y: r.Y + pad, Width: r.Width - 2*pad, Height: r.Height - 2*pad}
}
