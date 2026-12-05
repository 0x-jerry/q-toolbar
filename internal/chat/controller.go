package chat

import (
  "time"

  "github.com/egoist/mygo"
  "github.com/egoist/mygo/ui"
  "github.com/egoist/mygo/ui/markdown"

  "github.com/0x-jerry/q-toolbar/internal/placement"
)

type Controller struct {
  win     *mygo.Window
  deps    Deps
  session *Session

  list     ui.ListState
  md       markdown.Options
  input    string
  composer ui.Handle
  copied   map[int64]time.Time
  edit     messageEdit
}

func New(win *mygo.Window, deps Deps) *Controller {
  return &Controller{win: win, deps: deps, session: newSession(deps)}
}

func (c *Controller) RenderWindow(ctx *ui.Context) {
  c.renderBody(ctx, true)
}

func (c *Controller) RenderBody(ctx *ui.Context) {
  c.renderBody(ctx, false)
}

func (c *Controller) Open(promptID int64, selection string) bool {
  seed, ok := c.session.Open(promptID, selection)
  if ok {
    c.resetView()
    c.input = seed
  }
  return ok
}

func (c *Controller) Load(id int64) bool {
  ok := c.session.Load(id)
  if ok {
    c.resetView()
  }
  return ok
}

func (c *Controller) Reset() {
  c.session.Reset()
  c.resetView()
}

func (c *Controller) resetView() {
  c.list = ui.ListState{}
  c.md = markdown.Options{}
  c.input = ""
  c.composer = ui.Handle{}
  c.copied = nil
  c.edit = messageEdit{}
}

func (c *Controller) ActiveID() int64 {
  return c.session.ActiveID()
}

func (c *Controller) Stop() {
  c.session.Stop()
}

func (c *Controller) Show() {
  placement.Place(c.win, 440, 640, false, 0)
  c.win.Invalidate()
  c.win.Show()
  c.win.Focus()
}

func (c *Controller) Hide() {
  c.session.DiscardEmpty(0)
  c.session.Stop()
  c.win.Hide()
}
