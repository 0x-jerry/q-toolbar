package app

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/0x-jerry/q-toolbar/internal/icons"
)

func (a *App) viewHub(c *ui.Context) {
	t := c.Theme()
	c.Root().Background(t.Background)

	c.OnWindowShortcut(ui.Cmd, ui.KeyT, a.showToolbar)

	ui.Column(c).Fill().Children(func() {
		a.hubTitleBar(c)

		ui.Row(c).Grow(1).Children(func() {
			ui.Column(c).Width(170).FillHeight().Children(func() {
				ui.Sidebar(c, &a.hubTab, func() {
					ui.SidebarItem(c, "chats", icons.Get("chat"), a.tr("nav.chats"))
					ui.SidebarItem(c, "prompts", icons.Get("magic-wand"), a.tr("nav.prompts"))
					ui.SidebarItem(c, "settings", icons.Get("settings"), a.tr("nav.settings"))
				}).Grow(1)
			})

			ui.Divider(c)

			ui.Box(c).Grow(1).Fill().Children(func() {
				switch a.hubTab {
				case "prompts":
					a.viewPrompts(c)
				case "settings":
					a.viewSettings(c)
				default:
					a.viewChats(c)
				}
			})
		})
	})

	a.viewConfirm(c, "hub")
}

func (a *App) hubTitleBar(c *ui.Context) {
	t := c.Theme()

	ui.Row(c).Padding(8, 10).Gap(8).AlignItems(ui.Center).Background(t.Surface).Children(func() {
		if a.logo != nil {
			ui.Image(c, a.logo).Width(18).Height(18)
		}
		ui.Text(c, a.tr("app.name")).Bold().FontSize(12).DragWindow()

		ui.Box(c).Grow(1).Height(28).DragWindow()

		if iconButton(c, icons.Get("minimize"), a.tr("common.minimize")).Clicked() {
			a.hub.Minimize()
		}
		if iconButton(c, icons.Get("maximize"), a.tr("common.maximize")).Clicked() {
			a.hub.ToggleMaximize()
		}

		closeBtn := ui.Button(c, "").
			Label(a.tr("common.close")).
			Tooltip(a.tr("common.close")).
			Padding(5).
			Radius(6)
		if closeBtn.Hovered() {
			closeBtn = closeBtn.Background(t.Danger).TextColor(t.AccentText)
		}
		closeBtn = closeBtn.Children(func() {
			ui.Icon(c, icons.Get("close")).FontSize(14)
		})
		if closeBtn.Clicked() {
			a.hub.Hide()
		}
	})
	ui.Divider(c)
}

func (a *App) renameChat(s *chatSession) {
	title := strings.TrimSpace(s.chat.Title)
	if title == "" {
		return
	}
	if err := a.store.RenameChat(context.Background(), s.chat.ID, title); err != nil {
		s.err = err.Error()
		return
	}
	a.reloadChats()
}

func (a *App) deleteChat(id int64) {
	if a.chat != nil && a.chat.chat.ID == id {
		a.stopStream()
		a.chat = nil
	}
	if err := a.store.DeleteChat(context.Background(), id); err != nil {
		return
	}
	a.reloadChats()
	a.refreshChatWindows()
}

func groupFor(ts int64) string {
	created := time.Unix(ts, 0)
	now := time.Now()
	startToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	if !created.Before(startToday) {
		return "today"
	}
	if !created.Before(startToday.AddDate(0, 0, -1)) {
		return "yesterday"
	}
	return "earlier"
}
