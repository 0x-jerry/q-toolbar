<p align="center"><img src="design/icon-128.png" width="96" alt="Quick Toolbar"></p>

# Quick Toolbar

A tray-resident Windows utility: select text anywhere, pick a prompt from a floating toolbar, and read a streaming answer from any OpenAI-compatible provider.

Built with Go and [MyGo](https://mygo.run) native UI — no webview, no Electron, no Tauri, one small binary.

## Features

- **Toolbar on demand**: a global shortcut (`Alt+Shift+Space` by default), a text selection, or a clipboard change summons a small toolbar at the cursor.
- **Prompt library**: named actions with an icon and an instruction; the selected text is sent as the message.
- **Streaming chat**: Markdown, reasoning sections, abort, regenerate, copy, pin, and open in the main window.
- **Any OpenAI-compatible provider**: base URL, API key, model, thinking level, optional proxy, model list refresh.
- **History**: searchable chats grouped by date, rename, delete, continue.
- **Native feel**: frameless windows, light/dark theme following the system, English and Chinese.
- **Tray app**: single instance, start with Windows, auto-update support.

From the main window, `Ctrl+T` shows the toolbar without leaving the app.

## Requirements

- Windows 10 or 11
- Go 1.27 or later

## Develop

```sh
go tool mygo dev
```

`go run .` also works; a dev binary keeps its data under `%APPDATA%\<binary name>`.

## Build

```sh
go tool mygo build
```

The executable and installer land in `build/windows-amd64/`.

## Data

The packaged app keeps `data.db` (SQLite) and `config.json` in `%APPDATA%\Quick Toolbar`.

## Updates

Auto-updates use MyGo's updater. To enable them:

1. Generate a key pair: `go tool mygo keygen` (keep the secret key out of the repository).
2. Add to `mygo.json`:

   ```json
   "updates": {
     "publicKey": "<contents of mygo-update.pub>",
     "github": "0x-jerry/q-toolbar"
   }
   ```

3. Build with `MYGO_UPDATER_PRIVATE_KEY=<contents of mygo-update.key>` and upload the release with `go tool mygo build -upload`.

Until then, the tray's "Check for updates…" item reports that updates are not enabled.

## Project layout

```
main.go              wiring
internal/app         composition root: lifecycle, windows, config, triggers
internal/components  app widgets, each a struct with Render(c)
internal/placement   floating-window placement beside the cursor
internal/library     prompt and provider cache with CRUD
internal/toolbar     the prompt bar beside the cursor
internal/chat        conversation session and chat views
internal/hub         main window: chats, prompts, settings
internal/tray        tray icon and menu
internal/ai          OpenAI-compatible streaming client
internal/store       SQLite schema and repositories
internal/selection   global mouse hook and UI Automation text reading
internal/icons       embedded Carbon icon subset
internal/config      settings
internal/i18n        English and Chinese messages
internal/model       providers, prompts, chats, messages
design/              logo sources and rendered previews
tools/               icon generators
```

UI components follow one pattern: a struct of properties and a
`Render(c *ui.Context) ui.Element` method. They hold no app state; the
feature controller owns it. See `internal/components/doc.go`.

## Assets

- `node tools/render-icons.cjs` re-renders `resources/icon.png` and `resources/tray.png` from `design/logo.svg` and `design/tray.svg`. It needs Microsoft Edge or Chrome for headless rendering.
- `node tools/genicons.cjs` regenerates the embedded Carbon icon subset from the vendored `design/carbon-icons.json`.
