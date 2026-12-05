package app

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/0x-jerry/q-toolbar/internal/icons"
	"github.com/0x-jerry/q-toolbar/internal/model"
	"github.com/0x-jerry/q-toolbar/internal/selection"
)

const (
	toolbarItem         = 30
	toolbarDivider      = 1
	toolbarWindowRadius = 10
	toolbarHeight       = toolbarItem
)

func (a *App) toolbarSize() (int, int) {
	n := len(a.prompts)
	if n > maxToolbarPrompts {
		n = maxToolbarPrompts
	}
	if n == 0 {
		return 200, toolbarHeight
	}
	width := n*toolbarItem + (n-1)*toolbarDivider
	return width, toolbarHeight
}

func (a *App) showToolbar() {
	w, h := a.toolbarSize()
	a.placeWindow(a.toolbar, w, h, false)
	a.toolbarIndex = -1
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
	c.Root().Background(ui.Transparent)
	a.toolbarKeys(c)

	row := ui.Row(c).Fill().
		AlignItems(ui.Center).
		Radius(toolbarWindowRadius).
		Background(t.Background).
		ClipInset(0, 0, 0, 0, toolbarWindowRadius)
	if len(a.prompts) == 0 {
		row = row.Justify(ui.Center)
	}
	row.Children(func() {
		if len(a.prompts) == 0 {
			a.toolbarSetup(c)
			return
		}

		visible := a.prompts
		if len(visible) > maxToolbarPrompts {
			visible = visible[:maxToolbarPrompts]
		}

		for i, prompt := range visible {
			if i > 0 {
				ui.Box(c).Width(toolbarDivider).Height(12).Background(t.Border)
			}
			a.toolbarItem(c, i, prompt)
		}
	})
}

func (a *App) toolbarSetup(c *ui.Context) {
	t := c.Theme()
	label := a.tr("toolbar.setup")
	btn := ui.ButtonBase(c).
		Label(label).
		Padding(0, 10).
		Height(toolbarItem)

	hovered := btn.Hovered()
	fg := t.Text
	if hovered {
		btn = btn.Background(toolbarTint(t))
		fg = t.Accent
	}
	btn.Children(func() { ui.Text(c, label).FontSize(11).TextColor(fg) })

	if btn.Clicked() {
		a.hideToolbar()
		a.showHub("prompts")
	}
}

func toolbarTint(t *ui.Theme) ui.Color {
	if t.Dark {
		return t.Accent.Alpha(0.18)
	}
	return t.Accent.Alpha(0.12)
}

func (a *App) toolbarItem(c *ui.Context, i int, prompt model.Prompt) {
	t := c.Theme()
	item := ui.ButtonBase(c).
		Label(prompt.Name).
		Size(toolbarItem, toolbarItem)

	press := item.Pressed()
	hovered := item.Hovered()
	fg := t.Text
	switch {
	case press:
		item = item.Background(t.AccentPressed)
		fg = t.AccentText
	case i == a.toolbarIndex:
		item = item.Background(t.Accent)
		fg = t.AccentText
	case hovered:
		item = item.Background(toolbarTint(t))
		fg = t.Accent
	}

	item.Children(func() {
		if svg := icons.Get(prompt.Icon); svg != nil {
			ui.Icon(c, svg).FontSize(16).TextColor(fg)
		} else {
			ui.Text(c, initial(prompt.Name)).FontSize(12).Bold().TextColor(fg)
		}
		if i < 9 && hovered {
			ui.Text(c, strconv.Itoa(i+1)).
				FontSize(7).
				TextColor(fg.Alpha(0.6)).
				Absolute().
				Top(1).
				Right(2)
		}
	})
	if item.Clicked() {
		a.openChat(prompt.ID)
	}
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
		if a.toolbarIndex < 0 {
			a.toolbarIndex = n - 1
		} else {
			a.toolbarIndex = (a.toolbarIndex - 1 + n) % n
		}
	}
	if c.Shortcut(0, ui.KeyEnter) && a.toolbarIndex >= 0 && a.toolbarIndex < n {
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
