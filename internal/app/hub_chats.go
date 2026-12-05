package app

import (
	"github.com/egoist/mygo/ui"
)

func (a *App) viewChats(c *ui.Context) {
	t := c.Theme()

	ui.Row(c).Fill().Children(func() {
		ui.Column(c).Width(270).FillHeight().Children(func() {
			ui.Row(c).Padding(10, 12).Children(func() {
				search := ui.TextInput(c, &a.hubSearch).
					Placeholder(a.tr("chat.searchPlaceholder")).
					Grow(1)
				if search.Changed() {
					a.reloadChats()
				}
			})
			ui.Divider(c)

			ui.Scroll(c).Grow(1).Children(func() {
				ui.Column(c).Padding(6).Gap(2).Children(func() {
					if len(a.hubChats) == 0 {
						ui.Text(c, a.tr("chat.noChats")).TextColor(t.TextMuted).Padding(12)
						return
					}

					group := ""
					for _, chat := range a.hubChats {
						next := groupFor(chat.CreatedAt)
						if next != group {
							ui.Text(c, a.tr("chat."+next)).
								FontSize(11).
								TextColor(t.TextMuted).
								Padding(10, 8, 4, 8)
							group = next
						}

						row := ui.Box(c).Padding(8, 10).Radius(8)
						if a.chat != nil && a.chat.chat.ID == chat.ID {
							row = row.Background(t.SurfacePressed)
						}
						row = row.Children(func() {
							ui.Text(c, chat.Title).SingleLine()
						})
						row.OnClick(func() { a.loadChat(chat.ID) })
					}
				})
			})
		})

		ui.Divider(c)

		ui.Box(c).Grow(1).Fill().Children(func() {
			a.viewChatBody(c, false)
		})
	})
}
