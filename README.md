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

Data locations, updates and the project layout are in [AGENTS.md](AGENTS.md).
