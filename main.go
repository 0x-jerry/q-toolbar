package main

import (
  _ "embed"
  "log"

  "github.com/0x-jerry/q-toolbar/internal/app"
)

//go:embed resources/icon.png
var icon []byte

//go:embed resources/tray.png
var trayIcon []byte

func main() {
  a, err := app.New(icon, trayIcon)
  if err != nil {
    log.Fatal(err)
  }
  if err := a.Run(); err != nil {
    log.Fatal(err)
  }
}
