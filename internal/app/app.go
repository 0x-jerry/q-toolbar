package app

import (
  "context"
  "log"
  "os"
  "path/filepath"

  "github.com/egoist/mygo"
  "github.com/egoist/mygo/ui"

  "github.com/0x-jerry/q-toolbar/internal/ai"
  "github.com/0x-jerry/q-toolbar/internal/chat"
  "github.com/0x-jerry/q-toolbar/internal/config"
  "github.com/0x-jerry/q-toolbar/internal/hub"
  "github.com/0x-jerry/q-toolbar/internal/library"
  "github.com/0x-jerry/q-toolbar/internal/store"
  "github.com/0x-jerry/q-toolbar/internal/toolbar"
  "github.com/0x-jerry/q-toolbar/internal/tray"
)

type App struct {
  icon    []byte
  trayPNG []byte
  logo    ui.ImageSource

  cfgPath string
  dataDir string
  cfg     config.Config
  store   *store.Store
  client  *ai.Client

  hubWin     *mygo.Window
  toolbarWin *mygo.Window
  chatWin    *mygo.Window
  tray       *tray.Controller

  library *library.Library
  toolbar *toolbar.Controller
  chat    *chat.Controller
  hub     *hub.Controller

  selection     string
  lastClipboard string

  shortcutErr string

  quitting bool
}

func New(icon, trayPNG []byte) (*App, error) {
  dataDir, err := mygo.App.Path(mygo.PathUserData)
  if err != nil {
    return nil, err
  }

  dbPath := filepath.Join(dataDir, "data.db")
  _, statErr := os.Stat(dbPath)
  fresh := os.IsNotExist(statErr)

  st, err := store.Open(dbPath)
  if err != nil {
    return nil, err
  }

  a := &App{
    icon:    icon,
    trayPNG: trayPNG,
    cfgPath: filepath.Join(dataDir, "config.json"),
    dataDir: dataDir,
    store:   st,
  }
  if logo, err := ui.DecodeImage(icon); err == nil {
    a.logo = logo
  }
  a.cfg = config.Load(a.cfgPath)
  a.client = ai.NewClient(a.cfg.Proxy)
  a.library = library.New(st)
  if err := a.library.Reload(context.Background()); err != nil {
    log.Printf("load library: %v", err)
  }
  if fresh {
    if err := a.library.Seed(context.Background()); err != nil {
      log.Printf("seed library: %v", err)
    }
  }
  return a, nil
}
