package app

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/0x-jerry/q-toolbar/internal/icons"
	"github.com/0x-jerry/q-toolbar/internal/selection"
)

func (a *App) toolbarSize() (int, int) {
	n := len(a.prompts)
	if n > maxToolbarPrompts {
		n = maxToolbarPrompts
	}
	if n == 0 {
		return 240, 56
	}
	return 12 + n*44 + 12, 56
}

func (a *App) showToolbar() {
	w, h := a.toolbarSize()
	a.placeWindow(a.toolbar, w, h, false)
	a.toolbarIndex = 0
	a.toolbar.Invalidate()
	a.toolbar.Show()
	a.toolbar.Focus()
	a.toolbarShownAt = time.Now()
}

func (a *App) hideToolbar() {
	if a.toolbar != nil {
		a.toolbar.Hide()
	}
}

// onToolbarRelease hides the toolbar when a click lands anywhere else, so a
// panel that never takes focus still goes away on the next click. The release
// that summoned the toolbar is never a dismissal.
func (a *App) onToolbarRelease(ev selection.MouseRelease) {
	if a.toolbar == nil || !a.toolbar.IsVisible() || !ev.At.After(a.toolbarShownAt) {
		return
	}
	p := mygo.Screen.CursorScreenPoint()
	if inside(a.toolbar.Bounds(), p.X, p.Y) {
		return
	}
	a.hideToolbar()
}

func inside(r mygo.Rectangle, x, y int) bool {
	return x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height
}

func (a *App) toggleToolbar() {
	if a.toolbar.IsVisible() {
		a.hideToolbar()
		return
	}
	a.selection = ""
	a.showToolbar()
}

func (a *App) placeWindow(w *mygo.Window, width, height int, above bool) {
	w.SetContentSize(width, height)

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
	w.SetPosition(x, y)
}

func (a *App) viewToolbar(c *ui.Context) {
	t := c.Theme()
	c.Root().Background(t.Background)
	a.toolbarKeys(c)

	ui.Row(c).Fill().Padding(6).Gap(2).AlignItems(ui.Center).Children(func() {
		if len(a.prompts) == 0 {
			if ui.Button(c, a.tr("toolbar.setup")).Clicked() {
				a.hideToolbar()
				a.showHub("prompts")
			}
			return
		}

		visible := a.prompts
		if len(visible) > maxToolbarPrompts {
			visible = visible[:maxToolbarPrompts]
		}

		for i, prompt := range visible {
			btn := ui.Button(c, "").
				Label(prompt.Name).
				Tooltip(prompt.Name).
				Padding(6).
				Height(36).
				MinWidth(36).
				Radius(8)
			if i == a.toolbarIndex {
				btn = btn.Background(t.SurfacePressed)
			}
			btn = btn.Children(func() {
				if svg := icons.Get(prompt.Icon); svg != nil {
					ui.Icon(c, svg).FontSize(17)
				} else {
					ui.Text(c, initial(prompt.Name)).FontSize(13).Bold()
				}
				if i < 9 {
					ui.Text(c, strconv.Itoa(i+1)).
						FontSize(9).
						TextColor(t.TextMuted).
						Absolute().
						Top(3).
						Right(5)
				}
			})
			if btn.Clicked() {
				a.openChat(prompt.ID)
			}
		}
	})
}

func (a *App) toolbarKeys(c *ui.Context) {
	if c.Shortcut(0, ui.KeyEscape) {
		a.hideToolbar()
		return
	}

	n := len(a.prompts)
	if n == 0 {
		return
	}
	if n > maxToolbarPrompts {
		n = maxToolbarPrompts
	}

	if c.Shortcut(0, ui.KeyRight) || c.Shortcut(0, ui.KeyDown) {
		a.toolbarIndex = (a.toolbarIndex + 1) % n
	}
	if c.Shortcut(0, ui.KeyLeft) || c.Shortcut(0, ui.KeyUp) {
		a.toolbarIndex = (a.toolbarIndex - 1 + n) % n
	}
	if c.Shortcut(0, ui.KeyEnter) {
		a.openChat(a.prompts[a.toolbarIndex].ID)
		return
	}

	digits := []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6, ui.Key7, ui.Key8, ui.Key9}
	for i, key := range digits {
		if i < n && c.Shortcut(0, key) {
			a.openChat(a.prompts[i].ID)
			return
		}
	}
}

func initial(name string) string {
	runes := []rune(strings.TrimSpace(name))
	if len(runes) == 0 {
		return "?"
	}
	return strings.ToUpper(string(runes[0]))
}
