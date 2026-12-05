package app

import (
  "time"

  "github.com/egoist/mygo/ui"
  "github.com/egoist/mygo/ui/markdown"

  "github.com/0x-jerry/q-toolbar/internal/icons"
  "github.com/0x-jerry/q-toolbar/internal/model"
)

func (a *App) viewChatWindow(c *ui.Context) {
  a.viewChatBody(c, true)
}

func (a *App) viewChatBody(c *ui.Context, panel bool) {
  t := c.Theme()
  c.Root().Background(t.Background)

  s := a.chat
  if s == nil {
    ui.Text(c, a.tr("chat.selectChat")).TextColor(t.TextMuted).Margin(ui.Auto)
    return
  }

  a.chatKeys(c, s, panel)

  ui.Column(c).Fill().Children(func() {
    a.chatHeader(c, s, panel)
    ui.Divider(c)

    s.list.FollowEnd = true
    s.list.FollowAnimation = &ui.Smooth
    s.list.Key = func(i int) any {
      // An edit drops the rows after the message it edits as the frame
      // builds them.
      if i >= len(s.messages) {
        return i
      }
      return s.messages[i].ID
    }

    ui.List(c, &s.list, len(s.messages), func(i int) {
      a.chatRow(c, s, i)
    }).Grow(1).Padding(10, 12).Gap(6).Children(func() {
      if len(s.messages) == 0 {
        ui.Text(c, a.tr("chat.empty")).TextColor(t.TextMuted).Margin(ui.Auto)
      }
    })

    if s.err != "" || s.missing != "" {
      a.chatNotice(c, s)
    }

    a.composerView(c, s)
  })

  a.viewConfirm(c, "chat")
  a.viewMessageEdit(c, s)
}

func (a *App) chatHeader(c *ui.Context, s *chatSession, panel bool) {
  t := c.Theme()
  header := ui.Row(c).Gap(2).AlignItems(ui.Center)
  if panel {
    // The caption buttons fill the header, so the window's own band sets
    // its padding.
    header = header.PaddingLeft(12).DragWindow()
  } else {
    header = header.Padding(6, 12)
  }
  header.Children(func() {
    if svg := icons.Get(s.prompt.Icon); svg != nil {
      ui.Icon(c, svg).FontSize(16).TextColor(t.Accent)
    }

    if !panel {
      if ui.EditableText(c, &s.chat.Title).Grow(1).Changed() {
        a.renameChat(s)
      }
      if iconButton(c, icons.Get("launch"), a.tr("chat.openInWindow")).Clicked() {
        a.showChat()
      }
      return
    }

    ui.Text(c, s.chat.Title).Bold().SingleLine().Grow(1)

    pinIcon := "pin"
    pinLabel := a.tr("chat.pin")
    if a.cfg.PinnedChat {
      pinIcon = "pin-filled"
      pinLabel = a.tr("chat.unpin")
    }
    if captionButton(c, icons.Line(pinIcon), pinLabel, false).Clicked() {
      a.cfg.PinnedChat = !a.cfg.PinnedChat
      a.saveConfig()
    }
    if captionButton(c, icons.Line("open-panel-left"), a.tr("chat.openInHub"), false).Clicked() {
      a.showHub("chats")
    }
    if captionButton(c, icons.Line("close"), a.tr("common.close"), true).Clicked() {
      a.hideChat()
    }
  })
}

// captionButtonWidth and captionButtonHeight size the controls of the chat
// window's header as the system sizes the caption buttons of a window.
const (
  captionButtonWidth  = 46
  captionButtonHeight = 36
)

// captionButton draws a control of the chat window's header in the manner of
// Windows 11's caption buttons: a flat, wide target holding a thin glyph, which
// fills on hover, and turns red for the close button.
func captionButton(c *ui.Context, svg *ui.SVG, label string, closes bool) ui.Element {
  t := c.Theme()
  btn := ui.ButtonBase(c).
    Label(label).
    Tooltip(label).
    Size(captionButtonWidth, captionButtonHeight)

  fg := t.Text
  switch {
  case closes && (btn.Hovered() || btn.Pressed()):
    btn = btn.Background(t.Danger)
    fg = t.AccentText
  case btn.Pressed():
    btn = btn.Background(t.SurfacePressed)
  case btn.Hovered():
    btn = btn.Background(t.SurfaceHover)
  }

  btn.Children(func() {
    if svg != nil {
      ui.Icon(c, svg).FontSize(16).TextColor(fg)
    }
  })
  return btn
}

func (a *App) chatRow(c *ui.Context, s *chatSession, index int) {
  if index >= len(s.messages) {
    return
  }
  t := c.Theme()
  m := s.messages[index]
  row := ui.Column(c).Padding(2, 4).Gap(4)

  row.Children(func() {
    if m.Role == model.RoleUser {
      ui.Row(c).Justify(ui.End).Children(func() {
        ui.Text(c, m.Content).
          Padding(8, 10).
          Background(t.Surface).
          Radius(10).
          MaxWidth(320)
      })
      ui.Row(c).Justify(ui.End).Gap(2).Children(func() {
        a.copyButton(c, s, m)
        editBtn := iconButton(c, icons.Get("edit"), a.tr("chat.editMessage"))
        editBtn.Disabled(s.streaming)
        if editBtn.Clicked() {
          a.editMessage(index)
        }
      })
      return
    }

    if m.Reasoning != "" {
      open := ui.Local(row, "reasoning", func() bool { return false })
      ui.Collapsible(c, a.tr("chat.reasoning"), open, func() {
        markdown.View(c, m.Reasoning, &s.md)
      })
    }

    last := index == len(s.messages)-1
    switch {
    case m.Content == "" && s.streaming && last:
      ui.Spinner(c)
    case m.Content == "":
      ui.Text(c, "…").TextColor(t.TextMuted)
    case s.streaming && last:
      markdown.Stream(c, m.Content, &s.md)
    default:
      markdown.View(c, m.Content, &s.md)
    }

    if m.Content == "" && s.streaming {
      return
    }

    ui.Row(c).Gap(2).Children(func() {
      a.copyButton(c, s, m)

      if m.Role != model.RoleAssistant || !last {
        return
      }
      if iconButton(c, icons.Get("renew"), a.tr("chat.regenerate")).Clicked() {
        a.regenerate(index)
      }
    })
  })
}

// copyButton copies a message, and shows on the button that it did for a
// while.
func (a *App) copyButton(c *ui.Context, s *chatSession, m model.Message) {
  icon, label := icons.Get("copy"), a.tr("common.copy")
  var tint []ui.Color
  if s.showsCopied(c, m.ID) {
    icon, label = icons.Get("checkmark"), a.tr("common.copied")
    tint = []ui.Color{c.Theme().Success}
  }
  if iconButton(c, icon, label, tint...).Clicked() {
    a.copy(m.Content)
    s.markCopied(c, m.ID)
  }
}

// copiedFor is how long a message's copy button shows that it copied.
const copiedFor = 2 * time.Second

// markCopied shows on the message's copy button that it copied, and asks for
// the frame that puts the icon back once copiedFor has gone.
func (s *chatSession) markCopied(c *ui.Context, id int64) {
  if s.copied == nil {
    s.copied = map[int64]time.Time{}
  }
  s.copied[id] = c.Now()
  c.After(copiedFor)
}

// showsCopied reports whether the copy button of message id still shows that
// it copied.
func (s *chatSession) showsCopied(c *ui.Context, id int64) bool {
  at, ok := s.copied[id]
  return ok && c.Now().Sub(at) < copiedFor
}

func (a *App) chatNotice(c *ui.Context, s *chatSession) {
  t := c.Theme()
  ui.Row(c).Padding(8, 12).Gap(8).AlignItems(ui.Center).Background(t.Surface).Children(func() {
    message := s.err
    if s.missing == "provider" {
      message = a.tr("error.providerMissing")
    } else if s.missing == "key" {
      message = a.tr("error.noKey")
    }
    ui.Text(c, message).FontSize(12).TextColor(t.Danger).Grow(1)
    if s.missing != "" {
      if ui.Button(c, a.tr("error.openSettings")).Clicked() {
        a.showHub("settings")
      }
    }
  })
}

func (a *App) composerView(c *ui.Context, s *chatSession) {
  ui.Row(c).Padding(8, 10).Gap(6).AlignItems(ui.End).Children(func() {
    ui.TextArea(c, &s.input).
      Lines(1, 8).
      Grow(1).
      Placeholder(a.tr("chat.placeholder")).
      OnTextKey(func(k ui.TextKey) bool {
        if k.Key != ui.KeyEnter || k.Mods != 0 {
          return false
        }
        text := k.Text()
        s.input = ""
        k.SetText("")
        a.sendChat(s, text)
        return true
      }).
      Bind(&s.composer)

    if s.streaming {
      if iconButton(c, icons.Get("stop-filled-alt"), a.tr("chat.stop")).Clicked() {
        a.stopStream()
      }
      return
    }
    if iconButton(c, icons.Get("send"), a.tr("chat.send")).Clicked() {
      text := s.input
      s.input = ""
      a.sendChat(s, text)
    }
  })
}

func (a *App) chatKeys(c *ui.Context, s *chatSession, panel bool) {
  if !c.Shortcut(0, ui.KeyEscape) {
    return
  }
  if s.streaming {
    a.stopStream()
    return
  }
  if panel {
    a.hideChat()
  }
}
